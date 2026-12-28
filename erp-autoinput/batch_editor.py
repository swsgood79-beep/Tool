"""Per-order drive settings and per-serial review of unsaved inspection cells."""
from dataclasses import replace
import tkinter as tk
from tkinter import ttk,messagebox
import br_rules,inspection,order_batch as batch
from sample_values import visible_note

UNCHANGED='현재 설정 유지'
NONE='사급품 없음'
MITS='미쯔비시'
MODEL='모델 직접 입력'
BLANK='빈칸'

# The same group heading and selection color are used in all three editors.
DRIVE_COLORS={'모터':('#195bb7','#e8f1ff','#80a9e2'),
              '감속기':('#007265','#ddf5f0','#69b9ac')}

def drive_group(parent,label,title):
    accent,tint,line=DRIVE_COLORS[title]
    frame=tk.Frame(parent,bg='white',highlightthickness=1,highlightbackground=line)
    label(frame,title,10,True,accent,bg=tint,padx=10,pady=2).pack(side='left',fill='y')
    body=tk.Frame(frame,bg='white')
    body.pack(side='left',fill='both',expand=True,padx=3,pady=3)
    return body

def paint_option(button,title,active,enabled):
    accent,tint,_=DRIVE_COLORS[title]
    button.config(bg=accent if active else '#f0f4f9',fg='white' if active else '#203d5b',
                  activebackground=accent if active else tint,activeforeground='white' if active else accent,
                  disabledforeground=tint if active else '#657b91',state='normal' if enabled else 'disabled')

def settings(motor,model,reducer,gear):
    out={}
    if motor!=UNCHANGED:
        if motor not in (MODEL,MITS,NONE,BLANK):raise ValueError('모터 설정을 선택하세요.')
        out.update(motor='' if motor in (MODEL,BLANK) else motor,motor_blank=motor==BLANK,
                   motor_model=br_rules.model(model) if motor==MODEL else '')
    if reducer!=UNCHANGED:
        if reducer not in (MODEL,NONE,BLANK):raise ValueError('감속기 설정을 선택하세요.')
        out.update(reducer=reducer==NONE,reducer_blank=reducer==BLANK,
                   reducer_model=br_rules.model(gear) if reducer==MODEL else '')
    if not out:raise ValueError('변경할 모터나 감속기를 선택하세요.')
    return out

def speed_peers(view,idx):
    """Return matching editable serials. Keep each ERP row and approval independent."""
    job=view.jobs[idx]
    def key(j):
        return (j.order.strip().upper(),j.unit,j.product.strip().upper())
    targets=[]
    skipped=0
    for i,other in enumerate(view.jobs):
        if i==idx or key(job)!=key(other):continue
        if i not in view.plans or i in view.finished:
            skipped+=1
            continue
        d,old=view.plans[i]
        source=batch.row_source(d,old,3)
        _,_,prior,proposal=source
        prev=view.edits.get(i,{}).get(3)
        if (prior[1] or batch.differences(3,prior,proposal)
                or (prev and (not prev.shared or prev.source!=source))):
            skipped+=1
            continue
        targets.append(i)
    return targets,skipped

def copy_speed(view,idx,peers,measured,standard):
    """Stage reviewed Max Speed fields only. Never transfer another serial's remark or keep flag."""
    current,_=speed_peers(view,idx)
    if current!=peers:raise ValueError('동일 품번의 대상이 변경됐습니다. 창을 다시 여세요.')
    measured=batch.speed(measured)
    staged={}
    for i in peers:
        d,old=view.plans[i]
        prior=batch.row_source(d,old,3)[2]
        changes={1:measured}
        if standard and not prior[0]:changes[0]=standard
        edit=batch.review(d,old,3,changes)
        staged[i]={**view.edits.get(i,{}),3:replace(edit,shared=True)}
    return staged

def drive_choice(view,i):
    defaults=view.app.order_drive.get((True,view.order.strip().upper()),{})
    return view.app.batch_choices.get(i,inspection.Choices(**defaults))

def drive_settings(c):
    fields={}
    if c.motor or c.motor_model or c.motor_blank:fields.update(motor=c.motor,motor_model=c.motor_model,motor_blank=c.motor_blank)
    if c.reducer or c.reducer_model or c.reducer_blank:fields.update(reducer=c.reducer,reducer_model=c.reducer_model,reducer_blank=c.reducer_blank)
    return fields

def confirm_drives(view,updates,parent):
    m=updates.get('motor_model') or updates.get('motor',UNCHANGED)
    r=updates.get('reducer_model') or (NONE if updates.get('reducer') else UNCHANGED)
    if updates.get('motor_blank'):m='빈칸 (기존 값 삭제)'
    if updates.get('reducer_blank'):r='빈칸 (기존 값 삭제)'
    return messagebox.askyesno('수주 전체 적용',
        f'{view.order} 수주의 전체 축에 설정을 적용할까요?\n\n모터    {m}\n감속기    {r}\n\n저장하면 선택한 기준치와 측정값을 교체합니다. 작성 완료된 축도 포함합니다.',
        parent=parent,default='no')

def change_drives(view,updates,all_jobs):
    """Build the revised set first. A failure must not leave a partial order setting."""
    order=view.order.strip().upper()
    if not order or any(j.order.strip().upper()!=order for j in view.jobs):
        raise ValueError('한 수주에만 적용할 수 있습니다.')
    indices=range(len(view.jobs)) if all_jobs else [view.current]
    key=(True,order)
    defaults=view.app.order_drive.get(key,{})
    changed={}
    new_plans={}
    for i in indices:
        if i in view.finished:continue
        c=view.app.batch_choices.get(i,inspection.Choices(**defaults))
        c=replace(c,**updates)
        if i in view.plans:
            d=inspection.make(view.jobs[i],c,view.rule_data,auto_sensor_b=True)
            prev,old=view.plans[i]
            if prev.names!=d.names:raise ValueError('검사 항목 구성이 변경됐습니다. 다시 조회하세요.')
            new_plans[i]=(d,old)
        changed[i]=c
    if all_jobs:view.app.order_drive[key]={**defaults,**updates}
    view.app.batch_choices.update(changed)
    for idx in new_plans:
        for row,key in ((12,'motor'),(13,'reducer')):
            if key in updates:
                getattr(view,'edits',{}).get(idx,{}).pop(row,None)
                if hasattr(view,'drive_changes'):view.drive_changes.setdefault(idx,set()).add(row)
    view.plans.update(new_plans)
    return len(new_plans)

class Popup:
    def __init__(self,view,title):
        self.view=view
        self.i=view.current
        self.btn=view.btn
        self.label=view.label
        self.win=w=tk.Toplevel(view.w)
        w.configure(bg='white',padx=18,pady=15)
        w.title(title)
        w.transient(view.w)
        w.protocol('WM_DELETE_WINDOW',self.close)
        w.bind('<Escape>',lambda _:self.close())
        w.grab_set()
        self.label(w,title,13,True).pack(anchor='w')
        j=view.jobs[self.i]
        self.label(w,f'{view.order}  ·  {j.serial}  ·  {j.product}',10,True,'#12645e',wraplength=625,justify='left').pack(anchor='w',pady=(6,12))
        self.error=self.label(w,'',10,False,'#a33618',wraplength=620,justify='left')
        self.footer=tk.Frame(w,bg='white')
        self.footer.pack(side='bottom',fill='x',pady=(6,0))
        self.error.pack(side='bottom',anchor='w',pady=(6,0))
        self.btn(self.footer,'취소',self.close).pack(side='right')

    def place(self):
        w=self.win
        w.update_idletasks()
        p=self.view.w
        x=p.winfo_rootx()+(p.winfo_width()-w.winfo_reqwidth())//2
        y=p.winfo_rooty()+(p.winfo_height()-w.winfo_reqheight())//2
        w.geometry(f'+{max(0,x)}+{max(0,y)}')

    def close(self):
        self.win.destroy()
        self.view.w.grab_set()

    def finish(self,text,idx=None):
        self.close()
        v=self.view
        v.show()
        if idx is not None and v.details.exists(str(idx)):
            v.details.selection_set(str(idx))
            v.details.see(str(idx))
        v.status.config(text=text)

class Drives(Popup):
    def __init__(self,view):
        super().__init__(view,'모터·감속기 설정')
        w=self.win
        c=drive_choice(view,self.i)
        motor=c.motor_model or c.motor or '미설정'
        reducer=c.reducer_model or (NONE if c.reducer else '미설정')
        if c.motor_blank:motor=BLANK
        if c.reducer_blank:reducer=BLANK
        self.label(w,f'현재 축    모터  {motor}     감속기  {reducer}',10).pack(anchor='w',pady=(0,8))
        self.fields=[]
        ttk.Style(w).configure('Drive.TRadiobutton',background='white')
        for title,items in [('모터',(UNCHANGED,MITS,NONE,BLANK,MODEL)),('감속기',(UNCHANGED,NONE,BLANK,MODEL))]:
            line=drive_group(w,self.label,title)
            line.master.pack(fill='x',pady=5)
            picked=tk.StringVar(master=w,value=UNCHANGED)
            field=ttk.Entry(line,width=20,state='disabled')
            for item in items:
                ttk.Radiobutton(line,text=item,variable=picked,value=item,style='Drive.TRadiobutton').pack(side='left',padx=3)
            field.pack(side='right',ipady=3,padx=(8,0))
            picked.trace_add('write',lambda *_,c=picked,f=field:f.configure(state='normal' if c.get()==MODEL else 'disabled'))
            self.fields.extend([picked,field])
        self.label(w,'미쯔비시를 선택하면 각 품번의 모터 코드로 모델을 찾습니다.\n저장 시 선택한 기준치와 측정값을 교체합니다. 빈칸을 선택하면 두 값을 지웁니다.',9,fg='#49627d',justify='left').pack(anchor='w',pady=8)
        self.btn(self.footer,'수주 전체 적용',lambda:self.apply(True),True).pack(side='left')
        if self.i in view.plans and self.i not in view.finished:
            self.btn(self.footer,'현재 축만 적용',lambda:self.apply(False)).pack(side='left',padx=6)
        self.place()

    def apply(self,whole):
        v=self.view
        try:
            updates=settings(*(x.get() for x in self.fields))
            if whole and not confirm_drives(v,updates,self.win):return
            n=change_drives(v,updates,whole)
        except ValueError as ex:
            self.error.config(text=str(ex))
            return
        for i in v.display_rows() if whole else (self.i,):v.refresh(i)
        self.finish(f'모터·감속기 설정 반영 · 검사표 {n}개 · 아직 ERP에 저장하지 않았습니다.')

class Item(Popup):
    def __init__(self,view,row):
        self.r=row
        i=view.current
        d,old=view.plans[i]
        p,_=view.draft(i)
        self.source=batch.row_source(d,old,row)
        name,_,prior,proposed=self.source
        super().__init__(view,f'{row+1}행  ·  '+name+('  (mm/s)' if row==3 else ''))
        w=self.win
        if d.hints[row]:
            self.label(w,d.hints[row],10,fg='#5a6471',wraplength=620,justify='left').pack(anchor='w',pady=(0,8))
        grid=tk.Frame(w,bg='#e7eff9',padx=8,pady=8)
        grid.pack(fill='x')
        for k,title in enumerate(('항목','ERP 저장값','도우미 제안','반영할 값')):
            self.label(grid,title,10,True,anchor='w').grid(row=0,column=k,padx=6,pady=4,sticky='w')
        ttk.Style(w).map('Saved.TEntry',fieldbackground=[('readonly','#d8e4f1')],foreground=[('readonly','#405978')])
        self.fields=[]
        self.initial=(p.std[row],p.result[row],visible_note(row,p.notes[row]))
        self.locked=set()
        self.conflicts=() if old.complete() else batch.conflicts(d,row,prior,proposed)
        for k,title in enumerate(('기준치','측정값','비고')):
            suggested=proposed[k]
            if k==1 and row in p.assigned:suggested=p.result[row]+' (선정)'
            saved=visible_note(row,prior[k]) if k==2 else prior[k]
            for col,text in enumerate((title,saved or '—',suggested or '—')):
                self.label(grid,text,10,col==0,'#96460e' if k in self.conflicts else '#162e4b',
                           width=8 if col==0 else 17,wraplength=132,justify='left',anchor='w').grid(row=k+1,column=col,padx=6,pady=5,sticky='w')
            field=ttk.Entry(grid,width=21)
            field.insert(0,self.initial[k])
            reading=k==1 and row in batch.READINGS
            if (reading and row not in view.editable(i)) or (row in p.blank_rows and k<2):
                field.configure(state='readonly',style='Saved.TEntry')
                self.locked.add(k)
            field.grid(row=k+1,column=3,padx=6,pady=5,ipady=3,sticky='ew')
            self.fields.append(field)
            if k not in self.locked and proposed[k] and proposed[k]!=self.initial[k]:
                def use_suggestion(entry=field,value=proposed[k]):
                    entry.delete(0,'end')
                    entry.insert(0,value)
                self.btn(grid,'제안 적용',use_suggestion).grid(row=k+1,column=4,padx=3)
        self.label(w,'직접 바꾼 칸은 저장할 때 ERP 기존 값을 교체합니다.',9,fg='#944210').pack(anchor='w',pady=(6,0))
        if row==3:
            self.label(w,'확인한 속도를 mm/s 단위로 입력하세요. 기준치가 비어 있으면 입력한 측정값을 기준치에도 반영합니다.',9,fg='#49627d',wraplength=585,justify='left').pack(anchor='w',pady=(9,2))
        previous=view.edits.get(i,{}).get(row)
        self.keep=tk.BooleanVar(master=w,value=bool(previous and previous.source==self.source and previous.keep))
        self.keep.trace_add('write',lambda *_:self.error.config(text=''))
        if self.conflicts:
            ttk.Checkbutton(w,text='수정하지 않은 기준치·비고는 ERP 기존 값 유지',variable=self.keep,
                            style='Review.TCheckbutton').pack(anchor='w',pady=(10,2))
        self.peers=[]
        self.share=tk.BooleanVar(master=w,value=False)
        if row==3 and 1 not in self.locked:
            self.peers,excluded=speed_peers(view,i)
            if self.peers:
                self.share.set(True)
                ttk.Checkbutton(w,text=f'동일 품번 전체 적용 · 현재 축 포함 {1+len(self.peers)}개',
                    variable=self.share,style='Review.TCheckbutton').pack(anchor='w',pady=(8,0))
                self.label(w,'체크하지 않은 축도 포함합니다. 공통으로 확인된 속도만 적용하세요. 비고는 복사하지 않습니다.',
                           9,fg='#49627d',wraplength=585,justify='left').pack(anchor='w')
            if excluded:self.label(w,f'기존 입력·확인 필요 등 {excluded}개 축은 일괄 적용에서 제외합니다.',9,fg='#884500').pack(anchor='w')
        if not self.peers:
            self.label(w,'수정한 내용은 이 시리얼의 입력안에 반영되며 일괄 저장 시 적용됩니다.',9,fg='#49627d').pack(anchor='w',pady=(6,0))
        apply_button=self.btn(self.footer,'동일 품번 반영' if self.peers else '현재 항목 반영',self.apply,True)
        apply_button.pack(side='left')
        self.share.trace_add('write',lambda *_:apply_button.configure(text='동일 품번 반영' if self.share.get() else '현재 항목 반영'))
        if previous or (row in batch.READINGS and row in view.actual.get(i,{})):
            self.btn(self.footer,'수정 취소 · 원래 제안',self.reset).pack(side='left',padx=6)
        self.place()
        for k in (1,0,2):
            if k not in self.locked:
                self.fields[k].focus_set()
                self.fields[k].selection_range(0,'end')
                break
        self.win.bind('<Return>',lambda _:self.apply())

    def reset(self):
        v,i,r=self.view,self.i,self.r
        v.edits.get(i,{}).pop(r,None)
        if r in batch.READINGS:v.actual.get(i,{}).pop(r,None)
        v.refresh(i)
        self.finish('현재 항목의 수정을 취소했습니다.',r)

    def apply(self):
        v,i,r=self.view,self.i,self.r
        d,old=v.plans[i]
        actual=v.actual.get(i,{}).copy()
        if batch.row_source(d,old,r)!=self.source:
            return self.error.config(text='저장값 또는 설정이 변경됐습니다. 항목을 다시 여세요.')
        edits=v.edits.get(i,{}).copy()
        if old.complete():
            initial,_=batch.correction_plan(d,old,actual if v.replace_readings else {},
                        selected=v.redrawn.get(i,{}) if v.replace_readings else {},drives=v.drive_changes.get(i,()))
        else:initial,_=batch.prepare(d,old,actual,v.examples[i],replace_readings=v.replace_readings)
        base=(initial.std[r],initial.result[r],visible_note(r,initial.notes[r]))
        changes={k:f.get().strip() for k,f in enumerate(self.fields)
                 if k not in self.locked and f.get().strip()!=base[k]}
        staged={}
        try:
            if r==3 and 1 not in self.locked:
                entered=batch.speed(self.fields[1].get())
                previous=edits.get(3)
                # Keep an inferred standard in step when correcting an earlier manual speed.
                if (previous and not base[0] and previous.changes[0]==previous.changes[1]
                        and changes.get(0)==previous.changes[0] and 1 in changes):
                    changes.pop(0,None)
                if self.share.get():
                    staged=copy_speed(v,i,self.peers,entered,changes.get(0))
            if r in batch.READINGS and 1 in changes:
                actual[r]=br_rules.reading(changes.pop(1),batch.READINGS[r],r!=2)
                if not actual[r]:raise ValueError('실측값을 입력하거나 수정을 취소하세요.')
            edit=batch.review(d,old,r,changes,self.keep.get(),allow_existing=True)
            if r==3 and not self.fields[1].get().strip():raise ValueError('Max Speed 측정값을 입력하세요.')
            if staged and not edit.keep and 2 not in changes:
                edit=replace(edit,shared=True)
            if changes or edit.keep:edits[r]=edit
            else:edits.pop(r,None)
        except ValueError as ex:
            self.error.config(text=str(ex))
            return
        v.edits.update(staged)
        for peer in staged:v.refresh(peer)
        v.edits[i]=edits
        v.actual[i]=actual
        v.refresh(i)
        if staged:
            self.finish(f'Max Speed {entered} mm/s · 동일 품번 {len(staged)+1}개 축에 반영 · ERP 저장 전',r)
        else:self.finish(f'{v.jobs[i].serial} · {r+1}행 반영 · ERP 저장 전',r)
