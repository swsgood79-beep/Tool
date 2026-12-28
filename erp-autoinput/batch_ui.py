"""Order review dialog. Drafts are scoped to the active ERP lookup, in memory."""
import ctypes
import os
import re
import threading
import time
import tkinter as tk
from tkinter import ttk,messagebox
import inspection,engine,lookup,br_rules,sample_values
import order_batch as batch
import batch_editor
from certificate_ui import CertificateUI,prepare_navigation

SORT_FIELDS={'1':('시리얼','serial'),'2':('로봇품번','product')}

def natural_key(text):
    return tuple(int(chunk) if k%2 else chunk
                 for k,chunk in enumerate(re.split('([0-9]+)',text.strip().casefold())))

def pasted(text,allowed):
    changes={}
    for n,line in enumerate(text.splitlines(),1):
        if not line.strip():continue
        values=[v.strip() for v in line.split('\t')]
        serial=values[0].upper()
        if n==1 and serial in ('시리얼','SERIAL_NO','SERIAL NO'):continue
        if len(values)!=4 or serial not in allowed or serial in changes:
            raise ValueError(f'{n}행 · 시리얼 중복, 대상 또는 열 수를 확인하세요.')
        change={}
        for i,v in zip(batch.READINGS,values[1:]):
            if not v:continue
            if i not in allowed[serial]:
                if v.upper()=='N/A':continue
                raise ValueError(f'{n}행 · {batch.READINGS[i]} 입력 불가')
            change[i]=br_rules.reading(v,batch.READINGS[i],i!=2)
        changes[serial]=change
    if not any(changes.values()):raise ValueError('붙여넣을 실측값이 없습니다.')
    return changes

def changes_for(d,r,prior):
    out=[]
    for title,before,after in zip(batch.FIELDS,prior,(d.std[r],d.result[r],d.notes[r])):
        if (r,title) in d.overwrite and before and before!=after:
            if title=='비고':before=sample_values.visible_note(r,before)
            if before!=after:out.append(f'{title} {before or "빈칸"} → {after or "빈칸"}')
    return out

class Dialog:
    replace_readings=False
    def __init__(self,app,rules,btn,label,table):
        self.app=app
        self.jobs=list(app.jobs)
        self.job_index={id(j):i for i,j in enumerate(self.jobs)}
        self.btn,self.label=btn,label
        self.edits=app.batch_edits
        self.order=self.jobs[0].order
        self.rules=rules
        self.folder,self.compat=app.folder,app.compat
        self.w=w=app.popup('수주 일괄 입력  ·  '+self.order)
        w.geometry(f'{min(1190,w.winfo_screenwidth()-50)}x{min(840,w.winfo_screenheight()-90)}')
        w.minsize(880,570)
        w.protocol('WM_DELETE_WINDOW',self.close)
        w.bind('<Escape>',lambda _:app.stop.set())
        self.entries={}
        self.plans={}
        self.blocked={}
        self.picked=set()
        self.held=set()
        self.sort_column=None
        self.descending=False
        # Only stale records awaiting a reload are unavailable.
        self.finished=set()
        self.completed=set()
        self.unmeasured=set()
        self.redrawn={}
        self.drive_changes={}
        self.current=None
        self.buttons=[]
        self.actual=app.batch_actual
        self.examples=app.batch_examples
        w.configure(bg='#eff4fa',padx=10,pady=9)
        w.columnconfigure(0,weight=1)
        w.rowconfigure(2,weight=4,uniform='tables')
        w.rowconfigure(4,weight=6,uniform='tables')
        def panel(row,color='white',border='#b9cbe0',gap=6,**kw):
            frame=tk.Frame(w,bg=color,highlightbackground=border,highlightthickness=1,**kw)
            frame.grid(row=row,column=0,sticky='nsew',pady=(0,gap))
            return frame
        def button(parent,title,cmd,primary=False,side='left',gap=3):
            b=btn(parent,title,cmd,primary)
            b.config(padx=8,pady=5,activeforeground='#102d50')
            b.pack(side=side,padx=gap)
            self.buttons.append(b)
            return b
        top=panel(0,'#153458','#153458',padx=8,pady=6)
        label(top,self.order,12,True,'white',padx=5).pack(side='left',padx=(0,9))
        self.count=label(top,'',10,True,'#d6f7ff',padx=4)
        self.count.pack(side='right')
        pick=tk.Frame(top,bg=top['bg'])
        pick.pack(side='left')
        for text,action in [('전체 선택',lambda:self.all(False)),('준비된 축 선택',self.all),
                            ('선택 해제',self.clear),('실측값 붙여넣기',self.paste),('저장값 다시 조회',self.reload)]:
            if text=='실측값 붙여넣기':
                tk.Frame(pick,bg='#7692af',width=1,height=21).pack(side='left',padx=7)
            button(pick,text,action).config(bg='#2c5179',fg='white',activebackground='#436e9d',activeforeground='white')
        tools=tk.Frame(w,bg=w['bg'])
        tools.grid(row=1,column=0,sticky='ew',pady=(0,6))
        motor=batch_editor.drive_group(tools,label,'모터')
        gear=batch_editor.drive_group(tools,label,'감속기')
        motor.master.pack(side='left',fill='y',padx=(0,9))
        gear.master.pack(side='left',fill='y')
        self.mits=button(motor,'미쯔비시',lambda:self.choose_drive('motor',batch_editor.MITS))
        self.none=button(motor,'사급품 없음',lambda:self.choose_drive('motor',batch_editor.NONE))
        self.motor_blank=button(motor,'빈칸',lambda:self.choose_drive('motor',batch_editor.BLANK))
        self.red=button(gear,'사급품 없음',lambda:self.choose_drive('reducer',True))
        self.reducer_blank=button(gear,'빈칸',lambda:self.choose_drive('reducer',batch_editor.BLANK))
        actions=tk.Frame(tools,bg=tools['bg'])
        actions.pack(side='right')
        self.reset_drive=button(actions,'초기화',lambda:self.choose_drive(None,None))
        custom=button(actions,'모델 직접 설정',self.drives)
        self.use_order=button(actions,'수주 전체 적용',self.apply_drives,True)
        for b in (self.reset_drive,custom):
            b.config(bg='#dce7f5')
        self.list=table(panel(2),['선택','시리얼','로봇품번','소음','반복정밀도','LM 평행도','Max Speed','상태'],[56,125,215,60,94,94,100,213],6,[0,3,4,5,6])
        for col in SORT_FIELDS:
            self.list.heading(col,command=lambda key=col:self.sort(key))
        self.list.tag_configure('held',background='#fff1cb',foreground='#824600')
        self.list.bind('<<TreeviewSelect>>',self.show)
        self.list.bind('<Button-1>',self.click)
        self.list.bind('<space>',self.space)
        inp=panel(3,padx=6,pady=5,border='#9bb7d6')
        edit=tk.Frame(inp,bg='white')
        edit.pack(fill='x')
        self.title=label(edit,'',10,True,'#164d8f',bg='#e7f1ff',padx=10,pady=6)
        self.title.pack(side='left',padx=(0,5))
        fields=tk.Frame(edit,bg='white')
        fields.pack(side='left')
        for i,name in batch.READINGS.items():
            label(fields,name,10,True).pack(side='left',padx=(8,4))
            field=ttk.Entry(fields,width=8)
            field.pack(side='left',ipady=4,padx=(0,5))
            field.bind('<Return>',lambda _:self.apply())
            self.entries[i]=field
        apply=tk.Frame(edit,bg='white')
        apply.pack(side='right')
        button(apply,'반영 후 다음 축',self.apply,True)
        button(apply,'선택 축 다시 뽑기',self.redraw).config(bg='#eae2ff',fg='#542497',activebackground='#dacbfc')
        info=tk.Frame(inp,bg='white')
        info.pack(fill='x',pady=(4,0))
        self.replace_readings=True
        self.replace_var=tk.BooleanVar(master=w,value=True)
        opt=ttk.Checkbutton(info,text='기존 소음·반복정밀도·LM 평행도 교체',style='Review.TCheckbutton',variable=self.replace_var,command=self.toggle_replacement)
        opt.pack(side='left',padx=(0,14))
        self.buttons.append(opt)
        self.details_note=label(info,'보라색은 미실측 값입니다. 실측값이 있으면 입력하거나 붙여넣으세요.',9,fg='#6631a3')
        self.details_note.pack(anchor='w')
        self.details=table(panel(4),['No','검사 항목','기준치','측정값','비고','근거 / 확인 사항'],[44,220,97,104,105,228],10,[0])
        style=ttk.Style(w)
        style.configure('Axis.Treeview.Heading',background='#d8e6f6',foreground='#12365c',padding=5)
        style.configure('Check.Treeview.Heading',background='#d7e9eb',foreground='#123f46',padding=5)
        for tr,theme in ((self.list,'Axis'),(self.details,'Check')):
            tr.config(style=theme+'.Treeview')
            tr.tag_configure('done',background='#eaf7f4',foreground='#135b52')
        foot=panel(5,gap=0)
        self.status=label(foot,'',9,True,'#1a4979',bg='#e3edf9',anchor='w',justify='left',wraplength=820,padx=9,pady=4)
        self.status.pack(fill='x')
        controls=tk.Frame(foot,bg='white',padx=4,pady=6)
        controls.pack(fill='x')
        button(controls,'현재 행 화면 확인',lambda:self.start(True))
        button(controls,'Max Speed 입력',lambda:self.edit_row(3))
        button(controls,'확인 항목 수정',self.edit_problem)
        close=btn(controls,'닫기',self.close)
        close.pack(side='right',padx=(9,3))
        stop=btn(controls,'중지  Esc',app.stop.set)
        stop.config(bg='#aa3027',fg='white',activeforeground='white',activebackground='#92291e')
        stop.pack(side='right',padx=3)
        button(controls,'선택 축 입력·저장',lambda:self.start(False),True,side='right')
        # Fit toolbars independently of the number of rows in either table.
        family=w.tk.splitlist(self.title['font'])[0]
        def fit(event):
            if event.widget is not w or getattr(self,'_layout_width',None)==event.width:return
            self._layout_width=event.width
            small=event.width<1070
            self.status.configure(wraplength=event.width-54)
            font=(family,9 if small else 10,'bold')
            for b in self.buttons+[stop,close]:
                if isinstance(b,tk.Button):
                    b.config(padx=4 if small else 9,pady=4 if small else 5,
                             font=font)
            self.count.config(font=font)
            for field in self.entries.values():field.config(width=6 if small else 8)
        w.bind('<Configure>',fit,add='+')
        self.details.bind('<Double-Button-1>',self.double)
        self.details.bind('<Return>',lambda _:self.edit_row(int(self.details.focus())) if self.details.focus() else None)
        self.details.tag_configure('clear',background='#fff1e6',foreground='#9d3900')
        self.details.tag_configure('review',background='#ffe8c4',foreground='#843500')
        self.details.tag_configure('sample',background='#f2ebff',foreground='#61249d')
        self.details.tag_configure('missing',background='#fff0cd',foreground='#974a00')
        self.reload()

    def editing_allowed(self,drive=False):
        i=self.current
        if self.app.busy or i is None:return False
        if not drive and (i not in self.plans or i in self.finished):
            self.status.config(text=self.blocked.get(i,'ERP 저장값이 바뀌었습니다. 저장값 다시 조회를 누르세요.'))
            return False
        if self.dirty(i):
            try:self.capture(i)
            except ValueError as ex:
                self.status.config(text=str(ex))
                return False
            self.refresh(i)
            self.show()
        return True

    def paint_drives(self):
        c=batch_editor.drive_choice(self,self.current)
        editable=self.current in self.plans and self.current not in self.finished and not self.app.busy
        for b,on in ((self.mits,c.motor==batch_editor.MITS),(self.none,c.motor==batch_editor.NONE),(self.red,c.reducer),
                     (self.motor_blank,c.motor_blank),(self.reducer_blank,c.reducer_blank)):
            title='감속기' if b in (self.red,self.reducer_blank) else '모터'
            batch_editor.paint_option(b,title,on,editable)
        self.reset_drive.config(state='normal' if editable else 'disabled')
        self.use_order.config(state='normal' if editable and batch_editor.drive_settings(c) else 'disabled')

    def choose_drive(self,key,value):
        if not self.editing_allowed():return
        c=batch_editor.drive_choice(self,self.current)
        if key is None:
            default=inspection.Choices(**self.app.order_drive.get((True,self.order.strip().upper()),{}))
            updates={k:getattr(default,k) for k in inspection.DRIVE_FIELDS}
        else:
            clear=value==batch_editor.BLANK and not getattr(c,key+'_blank')
            if value==batch_editor.BLANK or getattr(c,key)==value:value=getattr(inspection.Choices(),key)
            updates={key:value,key+'_model':'',key+'_blank':clear}
        try:batch_editor.change_drives(self,updates,False)
        except ValueError as ex:return self.status.config(text=str(ex))
        self.refresh(self.current)
        self.show()
        if self.current not in self.held:
            self.status.config(text=self.jobs[self.current].serial+' · 현재 축에 반영했습니다. 다른 축에도 적용하려면 수주 전체 적용을 누르세요.')

    def apply_drives(self):
        if not self.editing_allowed():return
        updates=batch_editor.drive_settings(batch_editor.drive_choice(self,self.current))
        if not updates or not batch_editor.confirm_drives(self,updates,self.w):return
        try:n=batch_editor.change_drives(self,updates,True)
        except ValueError as ex:return self.status.config(text=str(ex))
        for i in self.display_rows():self.refresh(i)
        self.show()
        self.status.config(text=f'모터·감속기 설정 · 검사표 {n}개 반영 · ERP 저장 전')

    def drives(self):
        if self.editing_allowed(True):return batch_editor.Drives(self)

    def edit_row(self,r):
        if self.editing_allowed() and self.details.exists(str(r)):
            self.details.selection_set(str(r))
            self.details.see(str(r))
            if r in (12,13):
                d,old=self.plans[self.current]
                _,_,prior,proposed=batch.row_source(d,old,r)
                if not prior[1] and not proposed[1] and not batch.differences(r,prior,proposed):
                    return batch_editor.Drives(self)
            return batch_editor.Item(self,r)

    def double(self,event):
        row=self.details.identify_row(event.y)
        if row and self.details.identify_region(event.x,event.y)=='cell':
            self.edit_row(int(row))
            return 'break'

    def edit_problem(self):
        if not self.editing_allowed():return
        for row in self.details.get_children():
            if any(x in self.details.item(row,'tags') for x in ('review','missing')):
                return self.edit_row(int(row))
        if self.details.selection():
            return self.edit_row(int(self.details.selection()[0]))
        self.status.config(text='확인이 필요한 빈칸이 없습니다. 수정할 검사 항목을 더블클릭하세요.')

    def display_rows(self):
        return [int(row) for row in self.list.get_children()]

    def sort(self,column):
        if self.app.busy:return
        self.descending=column==self.sort_column and not self.descending
        self.sort_column=column
        self.arrange()
        if self.current is not None:self.list.see(str(self.current))

    def arrange(self):
        # Stable tree IDs keep drafts and check marks attached to the original job.
        if self.sort_column is None:return
        attr=SORT_FIELDS[self.sort_column][1]
        rows=sorted(self.list.get_children(),
                    key=lambda row:natural_key(getattr(self.jobs[int(row)],attr)),
                    reverse=self.descending)
        self.list.set_children('',*rows)
        for col,(title,_) in SORT_FIELDS.items():
            arrow=(' ▼' if self.descending else ' ▲') if col==self.sort_column else ''
            self.list.heading(col,text=title+arrow)

    def close(self):
        if self.app.busy:
            self.app.stop.set()
            self.status.config(text='중지 요청 · 전송한 저장 요청의 결과를 확인하세요.')
        else:
            self.w.destroy()
            idx=self.app.pick.current()
            if idx in self.examples and self.app.job is self.jobs[idx]:
                choice=self.app.batch_choices.get(idx,self.app.choice)
                if self.app.choice!=choice or self.app.examples is not self.examples[idx]:
                    self.app.choice=choice
                    self.app.examples=self.examples[idx]
                    self.app.render()

    def lock(self,busy):
        self.app.busy=busy
        for b in self.buttons:b.config(state='disabled' if busy else 'normal')
        if busy:
            self.app.stop.clear()
            for e in self.entries.values():e.config(state='disabled')
        else:self.show()

    def reload(self):
        if self.app.busy:return
        self.lock(True)
        self.status.config(text='시리얼별 저장 내역을 조회하고 있습니다.')
        self.last_rows=self.list.get_children()
        self.list.delete(*self.last_rows)
        self.details.delete(*self.details.get_children())
        self.current=None
        self.picked.clear()
        self.held.clear()
        self.plans.clear()
        self.finished.clear()
        self.completed.clear()
        self.redrawn.clear()
        self.drive_changes.clear()
        self.blocked.clear()
        def fetch():
            try:
                data=lookup.certificates(self.order,self.folder,self.compat)
                self.app.post('db',(self.loaded,data))
            except Exception as ex:
                self.app.post('db',(self.end,str(ex) if isinstance(ex,ValueError) else '성적서 조회 오류'))
        threading.Thread(target=fetch,daemon=True).start()

    def loaded(self,data):
        try:
            self.unmeasured=batch.prior_unmeasured(self.jobs)
            self.stamp=self.rules.stat().st_mtime_ns
            rules=self.rule_data=engine.load_rules(self.rules)
            defaults=self.app.order_drive.get((True,self.order.strip().upper()),{})
            for i,(job,reason) in enumerate(zip(self.jobs,batch.unique(self.jobs))):
                try:
                    if reason or job.order!=self.order:raise ValueError(reason or '다른 수주')
                    c=self.app.batch_choices.get(i,inspection.Choices(**defaults))
                    d=inspection.make(job,c,rules,auto_sensor_b=True)
                    old=batch.record(job,data,d.names)
                    if i not in self.examples:
                        self.examples[i]=sample_values.draw(sample_values.bands(engine.product_for(job)))
                    self.plans[i]=d,old
                    if old.complete():
                        self.completed.add(i)
                        self.actual.pop(i,None)
                        self.edits.pop(i,None)
                except ValueError as ex:self.blocked[i]=str(ex)
                self.list.insert('','end',iid=str(i))
                self.refresh(i)
            if self.last_rows and len(self.last_rows)==len(self.jobs):
                self.list.set_children('',*self.last_rows)
            self.arrange()
            rows=self.display_rows()
            start=next((i for i in rows if i in self.plans and i not in self.finished),rows[0])
            self.list.focus(str(start))
            self.list.selection_set(str(start))
            self.list.see(str(start))
            self.end('ERP ‘검사성적서등록및조회’에서 같은 수주를 검색하고 품번과 SERIAL_NO 목록을 열어 두세요.')
        except Exception as ex:self.end('검토 목록 생성 실패 · '+str(ex))

    def toggle_replacement(self):
        if self.app.busy or (self.current in self.plans and self.dirty(self.current)):
            self.replace_var.set(self.replace_readings)
            self.status.config(text='진행 중인 작업이나 수정한 실측값을 먼저 반영하세요.')
            return
        self.replace_readings=self.replace_var.get()
        for i in self.display_rows():
            if i not in self.finished:self.refresh(i)
        self.show()
        self.status.config(text='소음·반복정밀도·LM 평행도도 교체합니다. 저장 전 변경값을 확인하세요.'
                           if self.replace_readings else '기존 소음·반복정밀도·LM 평행도 측정값을 유지합니다.')

    def draft(self,i):
        d,old=self.plans[i]
        if old.complete():
            return batch.correction_plan(d,old,self.actual.get(i,{}) if self.replace_readings else {},
                    selected=self.redrawn.get(i,{}) if self.replace_readings else {},
                    edits=self.edits.get(i),drives=self.drive_changes.get(i,()))
        return batch.prepare(d,old,self.actual.get(i,{}),self.examples[i],self.edits.get(i),replace_readings=self.replace_readings and i not in self.finished)

    def dirty(self,i):
        return any(self.entries[k].get().strip()!=self.baseline[k] for k in self.editable(i))

    def redraw(self,*,completed_only=False):
        if self.app.busy:return
        def feedback(message,details=''):
            self.details_note.config(text=message,fg='#6631a3')
            self.status.config(text=message+(' · '+details if details else ''))
        if not self.picked:
            return feedback('왼쪽 선택 칸에서 다시 뽑을 축을 체크하세요.')
        # Keep pending measurements local to their serial. A bad edit must
        # not discard the text or stop other checked serials from updating.
        invalid=''
        captured=False
        if self.current in self.picked and self.dirty(self.current):
            try:self.capture(self.current)
            except ValueError as ex:invalid=str(ex)
            else:captured=True
        updates={}
        changed=0
        skipped=0
        protected=0
        for i in self.display_rows():
            if i not in self.picked:continue
            if completed_only and i not in self.completed:continue
            if i not in self.plans or i in self.finished or (invalid and i==self.current):
                skipped+=1
                continue
            plan,_=self.draft(i)
            bands=sample_values.bands(engine.product_for(self.jobs[i]))
            d,old=self.plans[i]
            stored=None
            if old.complete():
                eligible=self.editable(i) & bands.keys()
                keys=[r for r in bands if r in eligible and not self.actual.get(i,{}).get(r)]
                def normalized(r,value):
                    if not batch.numeric_reading(r,value):return value
                    return bands[r][2]+format(float(value.strip().removeprefix('±')),'g')
                previous={r:(normalized(r,plan.result[r]),'') for r in keys}
                stored={r:normalized(r,old.values[r][1]) for r in keys}
            else:
                keys=list(plan.assigned)
                previous={r:self.examples[i][r] for r in keys}
            protected+=len(bands)-len(keys)
            if not keys:continue
            ranges={r:bands[r] for r in keys}
            fresh=sample_values.draw(ranges,previous,different_each=True,stored=stored)
            count=sum(fresh[r][0]!=plan.result[r] for r in fresh)
            if not count:continue
            changed+=count
            if old.complete():self.redrawn[i]={r:pair[0] for r,pair in fresh.items()}
            updates[i]={**self.examples[i],**fresh}
        for i,draw in updates.items():
            if not self.plans[i][1].complete():self.examples[i]=draw
        for i in updates:self.refresh(i)
        if captured and self.current not in updates:self.refresh(self.current)
        if captured or self.current in updates:self.show()
        if completed_only:
            if invalid:feedback('현재 축 입력 확인 · '+invalid)
            elif updates:feedback(f'완료 {len(updates)}축 · 미실측 선정값 {changed}칸 변경 예정')
            else:feedback('완료 축에 새로 선정할 항목이 없습니다. 직접 입력한 실측값은 유지합니다.')
            return invalid
        reason=[]
        if protected:reason.append(f'직접 입력·기존 값 {protected}칸 유지')
        if skipped:reason.append(f'처리 제외 {skipped}축')
        if invalid:reason.append('현재 축 입력 확인 · '+invalid)
        if updates:
            summary=f'{len(updates)}개 축 · 보라색 선정값 {changed}칸 변경'
            if invalid:summary+=' · 현재 축 입력 확인'
            reason.append('ERP 저장 전')
        elif invalid:summary='현재 축 입력 확인 · '+invalid
        elif skipped==len(self.picked):summary='체크한 축의 상태를 확인하세요.'
        elif protected:summary='선정값 없음 · 직접 입력한 값과 교체 대상이 아닌 기존 값은 유지합니다.'
        else:summary='체크한 축에 다시 뽑을 수 있는 검사 항목이 없습니다.'
        feedback(summary,' · '.join(reason))

    def editable(self,i):
        if i not in self.plans or i in self.finished:return set()
        d,old=self.plans[i]
        if old.complete():return batch.correction_rows(d,old) if self.replace_readings else set()
        return {r for r in batch.READINGS if d.result[r]!='N/A' and
                (not old.values or not old.values[r][1] or
                 self.replace_readings)}

    def refresh(self,i,status=None):
        j=self.jobs[i]
        self.held.discard(i)
        values=['']*4
        tag='even' if i%2 else ''
        if i in self.plans:
            plan,errors=self.draft(i)
            values=[plan.result[r] for r in batch.READINGS]+[plan.result[3] or '확인 필요']
            if i in self.finished:
                tag='done'
                default='저장값 다시 조회 필요'
            elif plan.corrections and not errors:
                default=f'수정 {len(plan.corrections)}칸'+(f' · 선정 {len(plan.assigned)}개' if plan.assigned else '')
                tag='fill'
            elif self.plans[i][1].complete() and not errors:
                tag='done'
                default='작성 완료 · 수정 가능'
            elif errors:
                default=', '.join(errors)
                self.held.add(i)
            else:
                default='입력 준비'+(f' · 선정 {len(plan.assigned)}칸' if plan.assigned else '')
                if plan.alternative_speed:default+=' · Max Speed 대체 계산'
        else:
            default=self.blocked[i]
            self.held.add(i)
        if i in self.held:
            default=('보류 · ' if i in self.picked else '확인 필요 · ')+default
            if i in self.picked:tag='held'
        mark='☑' if i in self.picked else '□'
        self.list.item(str(i),values=(mark,j.serial,j.product,*values,status or default),tags=(tag,))
        held=len(self.picked & self.held)
        self.count.config(text=f'전체 {len(self.jobs)}  ·  선택 {len(self.picked)}  ·  보류 {held}  ·  완료 {len(self.completed)}')

    def show(self,*_):
        sel=self.list.selection()
        if self.app.busy or not sel:return
        if self.current!=int(sel[0]) and self.current in self.plans and self.dirty(self.current):
            try:self.capture(self.current)
            except ValueError as ex:
                pending={k:self.entries[k].get() for k in self.editable(self.current)}
                self.list.selection_set(str(self.current))
                def restore():
                    for r,value in pending.items():
                        self.entries[r].delete(0,'end')
                        self.entries[r].insert(0,value)
                self.w.after_idle(restore)
                self.status.config(text=str(ex))
                return
            self.refresh(self.current)
        i=self.current=int(sel[0])
        self.paint_drives()
        self.title.config(text=self.jobs[i].serial)
        self.details.delete(*self.details.get_children())
        for field in self.entries.values():
            field.config(state='normal')
            field.delete(0,'end')
            field.config(state='disabled')
        if i not in self.plans:
            self.status.config(text=self.blocked[i])
            return
        p,errors=self.draft(i)
        if errors and i not in self.finished:
            self.status.config(text='확인 필요 · '+', '.join(errors))
        d,old=self.plans[i]
        self.baseline={r:p.result[r] for r in self.editable(i)}
        for r,v in self.baseline.items():
            self.entries[r].config(state='normal',foreground='#6631a3' if r in p.assigned else '#162e4b')
            self.entries[r].insert(0,v)
        for k,r in enumerate(batch.included(d,old)):
            value=p.result[r]
            tag='done' if old.values and old.values[k][1] else 'fill' if value else 'missing'
            hint=p.hints[r]
            if r in p.assigned:
                tag='sample'
                hint='미실측 · '+self.examples[i][r][1]
            elif r in batch.READINGS and value and value!='N/A':
                hint='ERP 기존 값' if tag=='done' else '실측 입력'
            prior=old.values[k] if old.values else ('','','')
            proposed=(d.std[r],d.result[r],d.notes[r])
            edit=self.edits.get(i,{}).get(r)
            changed=edit and edit.source!=batch.row_source(d,old,r)
            conflict=() if old.complete() else batch.conflicts(p,r,prior,proposed)
            if changed or (conflict and not (edit and edit.keep)):
                tag='review'
                hint=p.hints[r]
            elif edit and edit.keep:
                hint='ERP 기존 값 유지 · 확인 완료'
            elif r in batch.READINGS and value and value!='N/A' and r not in p.assigned:
                try:
                    if p.std[r] and float(value.strip().removeprefix('±'))>float(p.std[r].removeprefix('±')):
                        tag='review'
                        hint='기준 초과 · 실측 확인'
                except ValueError:tag='review'
            if i not in self.finished and p.replace_readings and r in batch.READINGS and prior[1] and prior[1]!=value:
                hint=f'ERP {prior[1]} → {value} · '+('선정값' if r in p.assigned else '실측 입력')
            if not changed and not conflict and i not in self.finished:
                before_after=changes_for(p,r,prior)
                if r in p.blank_rows:
                    tag='clear'
                    hint='빈칸 지정 · 기존 기준치와 측정값 삭제'
                elif old.complete() and r in p.assigned:
                    tag='sample'
                    hint=f'미실측 · {prior[1]} → {value}'
                elif before_after:
                    tag='fill'
                    hint='교체 · '+', '.join(before_after)
                elif r in p.unresolved:
                    tag='review'
                    hint=p.hints[r]
            note=sample_values.visible_note(r,p.notes[r])
            if r not in p.assigned and prior[1]==value and (note!=p.notes[r] or
                    (i,r,value) in self.unmeasured):
                tag='sample' if tag=='done' else tag
                hint='미실측 · '+hint
            self.details.insert('','end',iid=str(r),values=(r+1,p.names[r],p.std[r],'빈칸' if r in p.blank_rows else value or '확인 필요',note,hint),tags=(tag,))

    def capture(self,i):
        values=self.actual.get(i,{}).copy()
        for k in self.editable(i):
            text=self.entries[k].get().strip()
            if text==self.baseline[k]:continue
            if not text and self.plans[i][1].complete():
                values.pop(k,None)
                self.redrawn.get(i,{}).pop(k,None)
                continue
            values[k]=br_rules.reading(text,batch.READINGS[k],k!=2)
        self.actual[i]=values

    def apply(self):
        i=self.current
        if self.app.busy or i not in self.plans or i in self.finished:return
        try:self.capture(i)
        except ValueError as ex:return self.status.config(text=str(ex))
        self.refresh(i)
        self.show()
        _,issues=self.draft(i)
        if issues:return self.status.config(text='확인 필요 · '+', '.join(issues))
        self.status.config(text='검사값 반영 · '+self.jobs[i].serial)
        rows=self.display_rows()
        for k in rows[rows.index(i)+1:]:
            if k in self.plans and k not in self.finished:
                self.list.focus(str(k))
                self.list.selection_set(str(k))
                self.list.see(str(k))
                break

    def paste(self):
        ids={self.jobs[i].serial.upper():i for i in self.plans if i not in self.finished}
        try:
            changes=pasted(self.w.clipboard_get(),{s:self.editable(i) for s,i in ids.items()})
        except (tk.TclError,ValueError) as ex:return self.status.config(text='붙여넣기 실패 · '+str(ex))
        for serial,vals in changes.items():
            i=ids[serial]
            self.actual.setdefault(i,{}).update(vals)
            self.refresh(i)
        self.show()
        self.status.config(text=f'{len(changes)}개 축에 반영했습니다. 아래 표에서 값을 확인하세요.')

    def click(self,event):
        if self.list.identify_region(event.x,event.y)=='cell' and self.list.identify_column(event.x)=='#1':
            row=self.list.identify_row(event.y)
            if row:
                if self.app.busy:return 'break'
                if self.current!=int(row) and not self.dirty(self.current):
                    self.list.selection_set(row)
                self.toggle(int(row))
                # Checking a row must not discard an uncommitted reading.
                self.list.focus_set()
                self.list.focus(row)
                return 'break'

    def space(self,event):
        row=self.list.focus()
        self.toggle(int(row) if row else self.current)
        return 'break'

    def toggle(self,i):
        if self.app.busy or i is None:return
        if i in self.finished:
            return self.status.config(text='ERP 저장값이 바뀌었습니다. 저장값 다시 조회를 누르세요.')
        self.picked.symmetric_difference_update({i})
        self.refresh(i)
        msg=self.list.item(str(i),'values')[-1] if i in self.picked else '선택 해제'
        self.status.config(text=self.jobs[i].serial+' · '+msg)

    def all(self,ready_only=True):
        if self.app.busy:return
        self.picked=set(self.display_rows())-self.finished
        if ready_only:self.picked.difference_update(self.held)
        # Stage revisions at selection time only. Preview, confirmation and
        # dispatch must use the exact same values, including after a cancel.
        done=self.picked & self.completed
        invalid=''
        if not ready_only and done and self.replace_readings:
            invalid=self.redraw(completed_only=True)
        for i in self.display_rows():self.refresh(i)
        modified=sum(bool(self.draft(i)[0].corrections) for i in done-self.held)
        keep=len(done-self.held)-modified
        self.status.config(text=(f'{len(self.picked)}개 선택 · 완료 축 수정 {modified}개 · 완료 축 유지 {keep}개 · 확인 필요 {len(self.picked & self.held)}개'
                                 +(' · 현재 축 입력 확인 · '+invalid if invalid else '')))

    def clear(self):
        if self.app.busy:return
        self.picked.clear()
        for i in self.display_rows():self.refresh(i)
        self.status.config(text='선택을 해제했습니다.')

    def start(self,probe):
        if self.app.busy:return
        indices=[self.current] if probe else [i for i in self.display_rows() if i in self.picked]
        if not indices or any(i is None or i in self.finished for i in indices):
            return self.status.config(text='입력할 축을 체크하세요.')
        if probe and self.current not in self.plans:
            return self.status.config(text=self.blocked[self.current])
        if not probe and self.current in indices and self.current in self.plans:
            if self.dirty(self.current):
                try:self.capture(self.current)
                except ValueError as ex:return self.status.config(text=str(ex))
                self.refresh(self.current)
                self.show()
        self.status.config(text='선택한 축의 입력값과 저장 가능 여부를 확인하고 있습니다.')
        self.w.update_idletasks()
        tasks=[]
        unchanged=0
        for i in indices:
            if i not in self.plans:continue
            plan,issues=self.draft(i)
            if issues and not probe:continue
            if not probe:plan=batch.clean_notes(plan,self.plans[i][1])
            if not probe and self.plans[i][1].complete() and not plan.corrections:
                unchanged+=1
                continue
            tasks.append((self.jobs[i],plan,self.plans[i][1]))
        if not tasks and set(indices)<=self.completed:
            return self.status.config(text='저장할 변경이 없습니다. 값을 수정하거나 선택 축 다시 뽑기를 누르세요. 보류 항목은 상태 열을 확인하세요.')
        if not tasks:
            return self.status.config(text=f'선택 {len(indices)}개 모두 보류 · 상태 열에서 누락된 값이나 검사 항목을 확인하세요. ERP에 입력하지 않았습니다.')
        count=sum(len(d.assigned) for j,d,old in tasks)
        selection=(f'규칙 범위에서 임의로 뽑은 선정값 {count}칸을 포함합니다.\n'
                   '사내 기준에서 선정값 기재가 허용된 항목인지 확인하세요. 실측 결과로 사용할 수 없습니다.\n\n' if count else '')
        mode='기존 값은 유지하고 빈칸만 입력합니다.'
        if self.replace_readings and not probe:
            changes=[]
            for j,d,old in tasks:
                if old.complete():continue
                for r,name in batch.READINGS.items():
                    before=old.values[r][1] if old.values else ''
                    if before and before!=d.result[r]:
                        changes.append(f'{j.serial}  {name}  {before} → {d.result[r]}'+(' (선정값)' if r in d.assigned else ''))
            mode=('보라색 선정값도 기존 실측값을 바꿀 수 있습니다.\n' if count else '')+('기존 소음·반복정밀도·LM 평행도는 도우미의 숫자값으로 교체합니다.\n'
                  '화면에만 있는 값도 포함합니다. 그 외에는 직접 지정한 칸만 교체합니다.')
            if changes:
                selection+=f'ERP 저장값 교체 {len(changes)}칸\n'+'\n'.join(changes[:5])+'\n'
                if len(changes)>5:selection+=f'외 {len(changes)-5}칸 · 각 축 상세에서 확인하세요.\n'
                selection+='\n'
        if any(d.overwrite for _,d,old in tasks if not old.complete()):
            if not self.replace_readings:mode='직접 지정한 칸만 교체하고 그 외에는 빈칸만 채웁니다.'
            changes=[]
            blanks=[]
            for j,d,old in tasks:
                if old.complete():continue
                for k,r in enumerate(batch.included(d,old)):
                    if r in d.blank_rows:blanks.append(f'{j.serial} {d.names[r]}')
                    if old.values:
                        changes.extend(f'{j.serial} {d.names[r]} {text}' for text in changes_for(d,r,old.values[k]))
            selection='직접 선택·수정한 칸은 화면에만 있는 값도 교체합니다.\n'+selection
            if blanks:
                selection=f'빈칸 지정 {len(blanks)}개 항목 · 기존 기준치와 측정값을 지웁니다.\n'+', '.join(blanks[:3])+(' 외' if len(blanks)>3 else '')+'\n'+selection
            if changes:
                selection+=f'직접 지정한 기존 값 교체 {len(changes)}칸\n'+'\n'.join(changes[:4])+'\n'
                if len(changes)>4:selection+='전체 변경 사항은 각 축 상세에서 확인하세요.\n'
        revisions=[(j,d) for j,d,old in tasks if d.corrections]
        if revisions:
            changes=[f'{j.serial}  {d.names[r]} {batch.FIELDS[col]}  {before or "빈칸"} → {after or "빈칸"}'
                     for j,d in revisions for r,col,raw,after in d.corrections
                     for before in [sample_values.visible_note(r,raw) if col==2 else raw] if before!=after]
            selection+=f'작성 완료 축 {len(revisions)}개 수정 · {sum(len(d.corrections) for _,d in revisions)}칸 변경\n'+'\n'.join(changes[:5])+'\n'
            if len(changes)>5:selection+='나머지 변경은 각 축 상세에서 확인하세요.\n'
            if len(revisions)==len(tasks):mode='변경한 칸만 저장합니다.'
            if any(d.assigned for _,d in revisions):
                selection='주의 · 완료 축의 기존 측정값을 새 선정값(미실측)으로 교체합니다.\n'+selection
                selection+='완료 축의 선정값은 미실측입니다. ERP 비고에 새 문구를 넣지 않습니다.\n'
        labels=sum(len(batch.old_labels(d,old)) for _,d,old in tasks)
        if labels:
            selection+=f'기존 자동 문구 {labels}칸을 ERP 비고에서 제거합니다. 다른 메모는 유지합니다. 이전 비고와 미실측 구분은 이 PC에 따로 보관합니다.\n'
            if not count and all(len(d.corrections)==len(batch.old_labels(d,old)) and d.corrections for _,d,old in tasks):
                mode='측정값을 바꾸지 않고 비고만 정리합니다.'
        substitutes=sum(1 for _,d,old in tasks if d.alternative_speed)
        if substitutes:
            selection+=f'Max Speed 대체 계산 {substitutes}축 · 리드와 스트로크에 따른 계산값입니다.\n도면과 검사 결과에 맞는지 확인하세요.\n\n'
        warm=None
        prepared=[]
        cancel=threading.Event()
        queued=False
        try:
            if not probe:
                if os.name=='nt' and self.app.erp_tasks is not None:
                    warm=lookup.CertificateSession(self.order,self.folder,self.compat,lambda:False)
                    self.app.erp_tasks.put(warm.warm)
                    self.app.erp_tasks.put(lambda:prepare_navigation(prepared,cancel))
                if not messagebox.askyesno('ERP 수주 일괄 저장',
                    f'{self.order}  ·  선택 {len(indices)}개 중 {len(tasks)}개를 표시 순서로 저장합니다. 완료 유지 {unchanged}개 · 보류 {len(indices)-len(tasks)-unchanged}개.\n\n'
                    +selection+'선정값 사용 범위와 실제 검사 결과(OK, Check 포함)를 확인하셨나요?\n'
                    +mode+'\n시리얼마다 ERP 저장을 한 번 실행합니다.\n'
                    'ERP에 저장하지 않은 수정 사항이 있으면 취소하세요.',
                    parent=self.w,default='no'):
                    return self.status.config(text='취소했습니다. ERP에 입력하지 않았습니다.')
            self.started=time.monotonic()
            self.lock(True)
            self.status.config(text='ERP 창 연결 중 · 진행 중에는 창을 바꾸지 마세요.')
            self.app.prepare_automation()
            if self.app.erp_tasks is None:return self.end('Windows에서만 실행할 수 있습니다.')
            self.app.erp_tasks.put(lambda:self.worker(tasks,probe,not probe,warm=warm,prepared=prepared))
            queued=True
        finally:
            if warm and not queued:
                cancel.set()
                self.app.erp_tasks.put(prepared.clear)
                self.app.erp_tasks.put(lambda:warm.close(True))

    def worker(self,tasks,probe,approved,warm=None,prepared=None):
        last='준비'
        phase='준비'
        since=self.started
        elapsed=dict.fromkeys(('준비','이동','입력','저장 전','저장'),0.)
        def mark(next_phase):
            nonlocal phase,since
            now=time.monotonic()
            elapsed[phase]+=now-since
            phase,since=next_phase,now
        def stopped():
            if ctypes.windll.user32.GetAsyncKeyState(27)&0x8001:self.app.stop.set()
            if self.rules.stat().st_mtime_ns!=self.stamp:raise ValueError('규칙이 변경됐습니다. 다시 조회하세요.')
            return self.app.stop.is_set()
        def report(job,msg):
            nonlocal last
            last=job.serial+' · '+msg
            mark({'시리얼 이동 · 일반 탭 확인':'이동','빈칸 입력 중':'입력','측정값 교체 및 입력 중':'입력',
                  '저장 전 대조':'저장 전','저장 요청 · 결과 확인 중':'저장'}.get(msg,'준비'))
            self.app.post('db',(self.update,job,msg))
        def read(j,d):
            data=session.read(j.serial)
            return batch.record(j,data,d.names)
        try:
            session=warm or lookup.CertificateSession(self.order,self.folder,self.compat,stopped)
            session.stop=stopped
            with session:
                ctypes.windll.user32.GetAsyncKeyState(27)
                if stopped():raise ValueError('사용자가 중지했습니다.')
                session.begin_read(tasks[0][0].serial)
                ui=CertificateUI(stopped,prepared)
                ui.search_status=lambda job,msg:self.app.post('db',(self.update,job,msg))
                if prepared:prepared.clear()
                batch.run(tasks,ui,read,stopped,report,probe,approved=approved,begin_read=session.begin_read,review_notes=not probe,
                          on_saved=lambda j,proof:self.app.post('db',(self.saved,j,proof)))
            mark('이동')
            message='화면 확인 종료 · 입력·저장 없이 확인했습니다.' if probe else f'처리 완료 {len(tasks)}개 · 보류 {len(self.picked & self.held)}개'
            try:
                ui.return_to_list()
                mark('준비')
                parts=ui.metrics
                elapsed['이동']=max(0,elapsed['이동']-sum(parts.values()))
                times={'준비':elapsed['준비'],**parts,'표 확인':elapsed['이동'],
                       '입력':elapsed['입력'],'저장 전':elapsed['저장 전'],'저장':elapsed['저장']}
                delays=getattr(ui,'first_delays',[])
                if delays:message+=f' · 일반 탭 → 첫 입력 평균 {sum(delays)/len(delays):.2f}초'
                split=getattr(ui,'first_parts',[])
                if split:
                    scan,plan,edit,fast=map(sum,zip(*split))
                    n=len(split)
                    message+=f' (화면 {scan/n:.2f} · 대조 {plan/n:.2f} · 편집 {edit/n:.2f}초, 표 직접 확인 {fast}/{n}축)'
                message+=' · '+' / '.join(f'{name} {duration:.2f}초' for name,duration in times.items() if duration)
            except Exception as ex:
                detail=str(ex) if isinstance(ex,ValueError) else type(ex).__name__
                message+=' · 목록 복귀 중지 · '+detail
        except Exception as ex:
            detail=str(ex) if isinstance(ex,ValueError) else type(ex).__name__
            message=f'중지 · {last} · {detail}  ERP 확인 후 저장값을 다시 조회하세요.'
        finally:
            if prepared:prepared.clear()
        self.app.post('db',(self.end,message))

    def saved(self,job,proof):
        i=self.job_index[id(job)]
        d,previous=self.plans[i]
        if hasattr(self,'unmeasured'):
            proposal,_=self.draft(i)
            for r in batch.READINGS:
                value=proof.values[r][1]
                if r in proposal.assigned or (previous.values and value==previous.values[r][1]
                        and previous.values[r][2]!=sample_values.visible_note(r,previous.values[r][2])):
                    self.unmeasured.add((i,r,value))
        self.plans[i]=d,proof
        self.edits.pop(i,None)
        self.redrawn.pop(i,None)
        self.drive_changes.pop(i,None)
        if proof.complete():
            self.completed.add(i)
            self.actual.pop(i,None)
        else:self.completed.discard(i)

    def update(self,j,msg):
        i=self.job_index[id(j)]
        if msg in ('저장 확인 완료','기존 작성 완료'):
            if msg=='기존 작성 완료':self.finished.add(i)
            self.picked.discard(i)
            self.refresh(i,msg)
        else:self.list.set(str(i),'7',msg)
        if self.list.focus()!=str(i) or self.list.selection()!=(str(i),):
            self.list.focus(str(i))
            self.list.selection_set(str(i))
            self.list.see(str(i))
        self.status.config(text=j.serial+' · '+msg)

    def end(self,message):
        self.lock(False)
        self.status.config(text=message)
        self.app.status.set(message)
