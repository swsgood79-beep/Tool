"""독립형 ERP 검사성적서 입력 도우미 0.66"""
import ctypes, ntpath, os, sys, time, threading, queue, subprocess
from pathlib import Path
import tkinter as tk
from tkinter import ttk, messagebox
import engine as e
import sample_values, batch_editor
import br_rules, br_speed
import bridge, lookup, screen_reader, inspection, json
from dataclasses import replace
from tkinter import filedialog
SETTINGS=Path(os.environ.get("LOCALAPPDATA",os.environ.get("TMPDIR",".")))/"ERP_AutoInput"/"connection.json"

BG="#edf2f8"; WHITE="#ffffff"; INK="#162e4b"; BLUE="#135fc5"; TEAL="#006f64"; MUTED="#49627d"
FONT="Malgun Gothic" if os.name=="nt" else "Noto Sans CJK KR"
RULES=Path(e.base_dir())/"규칙.csv"
def label(parent,text,size=10,b=False,fg=INK,**kw):
    return tk.Label(parent,text=text,font=(FONT,size,"bold" if b else "normal"),
                    fg=fg,bg=kw.pop("bg",parent.cget("bg")),**kw)
def btn(parent,text,cmd,primary=False):
    return tk.Button(parent,text=text,command=cmd,bd=0,padx=12,pady=6,cursor="hand2",
        bg=BLUE if primary else "#e5eef9",fg=WHITE if primary else INK,
        activebackground="#bcdcff",font=(FONT,10,"bold"))
def table(parent,headings,widths,height,center):
    box=tk.Frame(parent,bg=WHITE)
    box.pack(fill="both",expand=True)
    cols=[str(i) for i in range(len(widths))]
    tr=ttk.Treeview(box,columns=cols,show="headings",height=height,selectmode="browse")
    for i,(h,w) in enumerate(zip(headings,widths)):
        tr.heading(str(i),text=h)
        tr.column(str(i),width=w,minwidth=min(w,50),anchor="center" if i in center else "w",stretch=i not in center)
    scroll=ttk.Scrollbar(box,orient="vertical",command=tr.yview)
    scroll.pack(side="right",fill="y")
    bar=ttk.Scrollbar(box,orient="horizontal",command=tr.xview)
    bar.pack(side="bottom",fill="x")
    def scroll_x(first,last):
        bar.set(first,last)
        if float(first)<=0 and float(last)>=1:
            if bar.winfo_manager():bar.pack_forget()
        elif not bar.winfo_manager():
            bar.pack(side="bottom",fill="x",before=tr)
    tr.config(yscrollcommand=scroll.set,xscrollcommand=scroll_x)
    tr.pack(fill="both",expand=True)
    for k,bg,fg in [("fill","#eaf3ff",BLUE),("part","#e2f6f1",TEAL),("even","#f6f9fd",INK),("done","#dbf2e8",TEAL)]:
        tr.tag_configure(k,background=bg,foreground=fg)
    return tr

def saved_folder(options):
    if not isinstance(options,dict) or options.get('method')!='erp':return None
    if 'folder' in options:
        return options['folder'] if isinstance(options['folder'],str) else None
    file=options.get('ini')
    if not file:return ''
    if not isinstance(file,str):return None
    directory=ntpath.dirname(file)
    if ntpath.basename(directory).lower()!='ini':return None
    return ntpath.dirname(directory)

class App:
    def __init__(self,root):
        self.root=root
        root.title("검사성적서 입력 도우미   0.66")
        self.build=root.title().split(".")[-1]
        root.configure(bg=BG)
        root.geometry(f"{min(root.winfo_screenwidth()-40,1340)}x{min(root.winfo_screenheight()-85,860)}")
        root.minsize(880,560)
        root.option_add('*Font',(FONT,10))
        st=ttk.Style()
        st.theme_use("clam")
        st.configure("Review.TCheckbutton",background=WHITE,foreground=INK,font=(FONT,10),padding=2)
        st.map("Review.TCheckbutton",background=[("active","#eaf3ff")])
        st.configure("Treeview",rowheight=28,font=(FONT,10),foreground=INK,fieldbackground=WHITE,
                     background=WHITE,borderwidth=0)
        st.configure("Treeview.Heading",font=(FONT,10,"bold"),background="#e3ecf7",foreground=INK,padding=6,relief="flat")
        st.map("Treeview",background=[("selected",BLUE)],foreground=[("selected",WHITE)])
        self.msg=queue.Queue()
        self.erp_tasks=None
        self.job=None
        self.jobs=[]
        self.batch_choices={}
        self.batch_actual={}
        self.batch_edits={}
        self.batch_examples={}
        self.busy=False
        self.armed=None
        self.writing=False
        self.stamp=None
        self.changed=0
        self.order=tk.StringVar()
        self.folder=None
        self.compat=False
        self.closing=False
        self.warning=""
        self.plan=None
        self.examples={}
        self.choice=inspection.Choices()
        self.order_drive={}
        try:
            prefs=json.loads(SETTINGS.read_text(encoding="utf8"))
            self.folder=saved_folder(prefs)
            if self.folder is not None:self.compat=prefs.get("compat",True) is True
        except (OSError,ValueError):pass
        self.status=tk.StringVar()
        self.live=False
        header=tk.Frame(root,bg="#112f55",padx=18,pady=13)
        header.pack(fill="x")
        label(header,"검사성적서 입력 도우미",16,True,WHITE).pack(side="left")
        self.mode=label(header,"샘플 모드",10,True,"#9eebda",padx=18)
        self.mode.pack(side="left")
        btn(header,"연결 설정",self.connect).pack(side="right")
        self.reference_button=btn(header,"속도표",self.speed_table)
        self.reference_button.pack(side="right",padx=7)
        self.conn_note=label(header,"",9,True,"#ffdb99")
        self.conn_note.pack(side="left")
        btn(header,"품번 붙여넣기",self.paste_product).pack(side="right")
        self.scan_button=btn(header,"화면 감지  F7",self.probe,True)
        self.scan_button.pack(side="right",padx=7)
        row=tk.Frame(root,bg=WHITE,padx=16,pady=10)
        row.pack(fill="x")
        label(row,"수주번호",10,True).pack(side="left",padx=(0,8))
        ent=ttk.Entry(row,textvariable=self.order,width=18,font=(FONT,12))
        ent.pack(side="left",ipady=3)
        ent.bind("<Return>",lambda _:self.search())
        ent.bind("<FocusIn>",lambda _:ent.selection_range(0,"end"))
        btn(row,"ERP 조회",self.search,True).pack(side="left",padx=6)
        btn(row,"수주 일괄 입력",self.batch,True).pack(side="left",padx=(0,6))
        btn(row,"샘플 보기",self.demo).pack(side="left")
        label(row,"로봇품번  /  시리얼",10,True).pack(side="left",padx=(20,8))
        self.pick=ttk.Combobox(row,state="readonly",font=(FONT,10))
        self.pick.pack(side="left",fill="x",expand=True,ipady=4)
        self.pick.bind("<<ComboboxSelected>>",lambda _:self.select(prompt=True))
        footer=tk.Frame(root,bg=WHITE,padx=15,pady=10)
        footer.pack(fill="x",side="bottom")
        self.action=btn(footer,"입력 시뮬레이션",self.arm,True)
        self.action.pack(side="right")
        self.restart=False
        self.update_ready=False
        self.update_button=btn(footer,"업데이트 확인",self.check_update)
        self.update_button.pack(side="right",padx=8)
        self.diag_text=""
        self.copy_diag=btn(footer,"진단 복사",self.copy_diagnostics)
        self.meter=ttk.Progressbar(footer,mode="determinate",length=140)
        label(footer,"",10,True,BLUE,textvariable=self.status,wraplength=695,justify="left").pack(side="left")
        body=tk.Frame(root,bg=BG)
        body.pack(fill="both",expand=True,padx=14,pady=14)
        body.columnconfigure(1,weight=1)
        body.rowconfigure(0,weight=1)
        left=tk.Frame(body,bg=WHITE,highlightbackground="#becfe1",highlightthickness=1,padx=12,pady=12,width=390)
        left.grid(row=0,column=0,sticky="ns",padx=(0,12))
        left.grid_propagate(False)
        left.columnconfigure(0,weight=1)
        left.rowconfigure(3,weight=1)
        label(left,"선택한 제품",10,True,MUTED).grid(row=0,column=0,sticky="w")
        self.model=label(left,"",13,True,wraplength=330,justify="left")
        self.model.grid(row=1,column=0,sticky="w",pady=(4,0))
        self.desc=label(left,"",10,False,MUTED,wraplength=330,justify="left")
        self.desc.grid(row=2,column=0,sticky="w",pady=(5,10))
        panel=tk.Frame(left,bg=WHITE)
        panel.grid(row=3,column=0,sticky="nsew")
        bar=tk.Frame(panel,bg=WHITE)
        bar.pack(fill="x",pady=(0,5))
        self.part_title=label(bar,"청구 부품",11,True)
        self.part_title.pack(side="left")
        self.raw=btn(bar,"청구 원본 보기",self.show_raw)
        self.raw.pack(side="right")
        self.parts=table(panel,["품명","부품 품번","수량"],[108,181,48],5,{2})
        self.parts.bind("<<TreeviewSelect>>",self.part_info)
        self.info=label(left,"",9,False,MUTED,wraplength=325,justify="left",anchor="w")
        self.info.grid(row=4,column=0,sticky="ew",pady=8)
        tools=tk.Frame(left,bg=WHITE)
        tools.grid(row=5,column=0,sticky='ew')
        tools.columnconfigure(0,weight=1)
        motor=batch_editor.drive_group(tools,label,"모터")
        gear=batch_editor.drive_group(tools,label,"감속기")
        motor.master.grid(row=0,column=0,sticky="ew",pady=(0,4))
        gear.master.grid(row=1,column=0,sticky="ew")
        self.mits=btn(motor,"미쯔비시",lambda:self.choose(motor="미쯔비시"))
        self.none=btn(motor,"사급품 없음",lambda:self.choose(motor="사급품 없음"))
        self.motor_blank=btn(motor,"빈칸",lambda:self.choose(motor_blank=True))
        self.red=btn(gear,"사급품 없음",lambda:self.choose(reducer=True))
        self.reducer_blank=btn(gear,"빈칸",lambda:self.choose(reducer_blank=True))
        actions=tk.Frame(tools,bg=WHITE)
        actions.grid(row=2,column=0,sticky='ew',pady=(6,0))
        self.exc=btn(actions,"센서 B / LM",self.exceptions)
        self.order_drive_button=btn(actions,"수주 전체 적용",self.apply_order_drive)
        for button in (self.mits,self.none,self.motor_blank,self.red,self.reducer_blank,self.exc,btn(actions,"초기화",self.select),self.order_drive_button):
            button.configure(padx=5,pady=3,font=(FONT,9,"bold"))
            button.pack(side="left",fill="x",expand=True,padx=2)
        self.notice=label(left,"",9,True,"#854800",bg="#fff4d9",anchor="w",justify="left",wraplength=310,padx=8,pady=8)
        self.notice.grid(row=7,column=0,sticky="ew",pady=(8,0))
        right=tk.Frame(body,bg=WHITE,highlightbackground="#becfe1",highlightthickness=1,padx=12,pady=12)
        right.grid(row=0,column=1,sticky="nsew")
        top=tk.Frame(right,bg=WHITE)
        top.pack(fill="x",pady=(0,10))
        label(top,"성적서 입력 미리보기",13,True).pack(side="left")
        self.count=label(top,"",10,True,TEAL)
        self.count.pack(side="right")
        self.sample_button=btn(top,"측정값 다시 뽑기",self.sample_preview,True)
        self.sample_button.config(padx=9,pady=3,font=(FONT,9,"bold"))
        self.noise_button=btn(top,"소음 실측 입력",self.ar_noise_dialog)
        self.noise_button.config(padx=9,pady=3,font=(FONT,9,"bold"))
        self.speed=label(right,"",10,True,TEAL,bg="#dcf5ee",padx=8,pady=6,anchor="w",wraplength=675,justify="left")
        self.speed.pack(fill="x",pady=(0,6))
        self.detail=label(right,"",9,False,MUTED,wraplength=660,justify="left",anchor="w")
        self.detail.pack(side="bottom",fill="x",pady=(6,0))
        self.preview=table(right,["No","검사 항목","기준치","측정값 후보","비고","근거 / 확인 사항"],[34,201,123,103,86,162],17,{0})
        self.preview.tag_configure("reference",background="#fff6dd",foreground="#805000")
        self.preview.tag_configure("sample",background="#f0ebff",foreground="#55338b")
        self.preview.tag_configure("clear",background="#fff1e6",foreground="#943600")
        self.preview.tag_configure("pending",background="#f4f6fa",foreground=MUTED)
        self.preview.bind("<<TreeviewSelect>>",self.detail_info)
        if not RULES.exists(): e.write_sample_rules(RULES)
        self.order.trace_add("write",lambda *_:self.clear())
        self.stop=threading.Event()
        self.demo()
        self.registered_keys=False
        if os.name=="nt":
            threading.Thread(target=bridge.hotkeys,args=(self.post,{7:0x76}),daemon=True).start()
        root.after(100,self.poll)
        root.bind("<Escape>",lambda _:self.cancel())
        root.protocol("WM_DELETE_WINDOW",self.close)
    def check_update(self):
        if self.closing or self.busy or self.writing or self.armed or self.root.grab_current():
            return
        if self.update_ready:
            if os.environ.get("ERP_UPDATE_LAUNCHER")!="1":
                self.status.set("새 버전이 준비됐습니다. 종료 후 ERP_AutoInput.exe를 실행하세요.")
                return
            if messagebox.askyesno("업데이트 적용","새 버전으로 다시 시작할까요?\n현재 도우미의 미리보기와 입력 선택은 초기화됩니다. ERP 창은 그대로 유지됩니다.",parent=self.root):
                if self.busy or self.writing or self.armed:return
                self.restart=True
                self.close()
            return
        self.update_button.config(text="확인 중…",state="disabled")
        def download():
            try:
                result=subprocess.run([str(RULES.with_name("ERP_AutoInput.exe")),"--check-update",self.build],
                    timeout=30,creationflags=getattr(subprocess,"CREATE_NO_WINDOW",0)).returncode
            except (OSError,subprocess.TimeoutExpired):
                result=11
            self.post("update",result)
        threading.Thread(target=download,daemon=True).start()
    def update_result(self,result):
        self.update_ready=result==10
        self.update_button.config(text="업데이트 적용" if self.update_ready else "업데이트 확인",state="normal")
        if self.closing or self.busy or self.writing or self.armed:return
        self.status.set({0:"최신 버전을 사용 중입니다.",10:"새 버전이 준비됐습니다. ‘업데이트 적용’을 누르거나 다음에 실행하면 됩니다."}.get(result,
            "업데이트를 확인하지 못했습니다. 지금 버전으로 계속 사용하고 잠시 후 다시 확인하세요."))
    def close(self):
        self.closing=True
        self.stop.set()
        if self.busy:
            self.status.set("진행 중인 작업이 끝나면 종료됩니다.")
            self.root.after(200,self.close)
        else:
            if self.erp_tasks is not None:self.erp_tasks.put(None)
            self.root.destroy()
    def cancel(self):
        self.armed=None
        self.stop.set()
        if self.live:self.mode.config(text="ERP 조회 · 입력 잠김")
        self.changed+=1
        self.status.set("중지 요청 · 실제 ERP에서 이미 입력한 칸은 직접 확인하세요.")
    def clear(self):
        self.changed+=1
        self.jobs=[]
        self.batch_choices={}
        self.batch_actual={}
        self.batch_edits={}
        self.batch_examples={}
        self.plan=None
        self.warning=""
        self.job=None
        self.copy_diag.pack_forget()
        self.armed=None
        self.live=False
        self.pick.set("")
        self.pick.configure(values=())
        self.parts.delete(*self.parts.get_children())
        self.preview.delete(*self.preview.get_children())
        for w in (self.model,self.desc,self.info,self.count,self.notice,self.speed,self.detail): w.config(text="")
        self.part_title.config(text="청구 부품")
        self.raw.config(state="disabled",text="청구 원본 보기")
        self.conn_note.config(text="")
        self.reset_buttons()
        self.mode.config(text="조회 대기")
        self.status.set("수주번호 전체를 입력하고 ERP 조회를 누르세요.")
        self.action.config(text="조회 대기",state="disabled")
        if hasattr(self,"stop"):self.stop.set()
    def popup(self,title):
        if self.armed:self.status.set("입력 대기가 취소되었습니다. 다시 준비하세요.")
        self.armed=None
        if self.live:self.mode.config(text="ERP 조회 · 입력 잠김")
        w=tk.Toplevel(self.root)
        w.title(title)
        w.transient(self.root)
        w.grab_set()
        w.configure(bg=WHITE,padx=18,pady=14)
        return w
    def prepare_automation(self):
        # Load the UIA client during the order lookup. Do not locate, focus or
        # read an ERP window until the user requests detection or entry.
        if self.erp_tasks is not None or os.name!="nt":return
        tasks=self.erp_tasks=queue.Queue()
        def run():
            initialized=False
            try:
                try:
                    import pythoncom
                    pythoncom.CoInitialize()
                    initialized=True
                    from pywinauto.uia_defines import IUIA
                    IUIA()
                except Exception:
                    # The regular worker retries initialization and reports errors.
                    pass
                while True:
                    task=tasks.get()
                    if task is None:return
                    task()
                    del task
            finally:
                if initialized:pythoncom.CoUninitialize()
        threading.Thread(target=run,daemon=True).start()
    def run_db(self,folder,order,done,test=False,compat=None):
        if self.busy:return
        self.busy=True
        revision=self.changed
        mode=self.compat if compat is None else compat
        if not test:self.prepare_automation()
        if not test:self.conn_note.config(text="인증서 검증 생략" if mode else "")
        def worker():
            try:val,err=lookup.lookup(order,folder,mode,test),None
            except ValueError as ex:val,err=None,ex
            except Exception:val,err=None,ValueError("조회 도구 실행 오류 · 프로그램 폴더와 실행 환경을 확인하세요.")
            self.post("db",(finish,val,err))
        def finish(val,err):
            self.busy=False
            if not self.closing and revision==self.changed:done(val,err)
        threading.Thread(target=worker,daemon=True).start()
    def connect(self,again=False):
        if self.busy:return
        w=self.popup("ERP 연결 설정")
        folder=tk.StringVar(value=self.folder or "")
        label(w,"ERP 설치 폴더",14,True).pack(anchor="w")
        label(w,"자동 찾기는 실행 중인 ERP와 기본 설치 경로를 확인합니다.\n직접 지정할 때는 ERP 실행 파일이 들어 있는 폴더를 선택하세요.",10,False,MUTED,justify="left").pack(anchor="w",pady=(6,12))
        row=tk.Frame(w,bg=WHITE)
        row.pack(fill="x")
        path=tk.StringVar()
        state=label(w,"",10,True,TEAL,bg=BG,justify="left",anchor="w",wraplength=500,padx=10,pady=9)
        state.pack(fill="x",pady=10)
        def show(value):
            folder.set(value)
            path.set(value or "자동 찾기")
            state.config(text="연결 확인은 수주번호 없이 실행할 수 있습니다.",fg=MUTED)
        def pick():
            f=filedialog.askdirectory(parent=w,title="ERP 설치 폴더 선택",mustexist=True)
            if f:show(ntpath.normpath(f))
        choose=btn(row,"폴더 지정",pick)
        choose.pack(side="right")
        auto=btn(row,"자동 찾기",lambda:show(""))
        auto.pack(side="right",padx=6)
        ttk.Entry(row,textvariable=path,state="readonly",width=38).pack(side="left",fill="x",expand=True,ipady=4)
        show(folder.get())
        compat=tk.BooleanVar(value=self.compat if self.folder is not None else False)
        mode_check=ttk.Checkbutton(w,text="ERP 서버 인증서 검증 생략  ·  암호화 유지",variable=compat,
            command=lambda:show(folder.get()))
        mode_check.pack(anchor="w",pady=(0,4))
        label(w,"검증 생략 시 서버 신원을 확인하지 않습니다. 승인된 사내망에서만 사용하세요.",9,False,MUTED).pack(anchor="w",pady=(0,12))
        def save():
            if self.busy:return
            self.compat=compat.get()
            self.folder=folder.get()
            try:
                SETTINGS.parent.mkdir(parents=True,exist_ok=True)
                SETTINGS.write_text(json.dumps(dict(method="erp",folder=self.folder,compat=self.compat)),encoding="utf8")
            except OSError:messagebox.showwarning("설정","이 세션에만 적용됩니다.",parent=w)
            w.destroy()
            self.clear()
            if self.order.get()=="DEMO-001":self.order.set("")
            if again:self.search()
        def close():
            if not self.busy:w.destroy()
        def check():
            if self.busy:return
            state.config(text="ERP 설정을 읽고 DB 연결을 확인하고 있습니다…",fg=BLUE)
            for b in controls:b.config(state="disabled")
            def after(val,err):
                if not w.winfo_exists():return
                for b in controls:b.config(state="normal")
                if err:
                    state.config(text=str(err),fg="#a73422")
                else:
                    state.config(text="DB 연결 성공"+(" · 암호화 · 인증서 검증 생략" if compat.get() else "")+" · 저장 후 수주를 조회하세요.",fg=TEAL)
            self.run_db(folder.get(),"",after,test=True,compat=compat.get())
        w.protocol("WM_DELETE_WINDOW",close)
        checkbtn=btn(w,"연결 확인",check)
        checkbtn.pack(side="left")
        keep=btn(w,"저장 후 조회" if again else "설정 저장",save,True)
        keep.pack(side="right")
        cancel=btn(w,"취소",close)
        cancel.pack(side="right",padx=6)
        controls=[choose,auto,keep,cancel,checkbtn,mode_check]
    def speed_table(self):
        if self.busy:return
        if self.reference_button.cget("text") in ("BR 실측 입력","MR 실측 입력"):return self.br_dialog()
        w=self.popup("AR 속도표")
        label(w,"내장 속도표  ·  37개 사양",13,True).pack(anchor="w")
        label(w,"AR040은 050과 공용입니다. 선택한 사양의 기준 스트로크별 속도를 확인할 수 있습니다.",9,False,MUTED).pack(anchor="w",pady=6)
        keys=list(inspection.DATA)
        pick=ttk.Combobox(w,state="readonly",values=[f"AR{n:03}   /   {m} W   /   Ø{d}   /   리드 {l} mm" for n,m,d,l in keys])
        pick.pack(fill="x",ipady=5,pady=(0,6))
        p=e.product_for(self.job) if self.job else None
        line=tk.Frame(w,bg=WHITE)
        line.pack(fill="x",pady=(1,4))
        label(line,"스트로크 (mm)",10,True).pack(side="left")
        stroke=tk.StringVar(value=p["스트로크"] if p and p['계열']=='AR' else '')
        ttk.Entry(line,width=9,textvariable=stroke).pack(side="left",ipady=3,padx=8)
        reading=label(line,"",10,True,BLUE)
        reading.pack(side="left")
        label(w,"여기서 사양을 바꿔 계산한 값은 미리보기에 반영되지 않습니다.",9,False,MUTED).pack(anchor="w")
        note=label(w,"",10,True,TEAL)
        note.pack(anchor="w",pady=6)
        tr=table(w,["기준 스트로크 (mm)","속도 (mm/s)"],[195,180],12,set())
        def show(*_):
            tr.delete(*tr.get_children())
            size,watts,diam,lead=keys[pick.current()]
            limit,maximum,pts=inspection.DATA[keys[pick.current()]]
            exact=inspection.EXACT_SPEEDS.get(keys[pick.current()],{})
            raw=stroke.get().strip()
            value=""
            if raw.isascii() and raw.isdigit() and len(raw)<7:
                spec={"크기":size,"리드":"","스트로크":raw}
                value,_=inspection.speed(spec,f"{diam:02}{lead:02}",table_watts=watts)
            reading.config(text=f"{value} mm/s" if value else "범위 확인" if raw else "치수 입력")
            note.config(text=f"최대 스트로크 {limit} mm    ·    최대 속도 {maximum:g} mm/s")
            if exact:
                note.config(text=f"기준 스트로크 {limit} mm 이하 · 별도 등록 {', '.join(map(str,exact))} mm")
            for st,val in sorted({**pts,**exact}.items()):
                tr.insert("","end",values=(st,f"{val:g}"))
        stroke.trace_add("write",show)
        pick.bind("<<ComboboxSelected>>",show)
        pick.current(0)
        if p and p["계열"]=="AR":
            key=inspection.speed_key(p,self.job)
            if key not in keys:
                size=50 if p["크기"]==40 else p["크기"]
                watts=inspection.motor(p["모터"])[0]
                lead=inspection.LEADS.get(p["리드"])
                key=next((k for k in keys if k[0]==size and (not watts or k[1]==watts) and (not lead or k[3]==lead)),None)
                if not key:
                    key=next((k for k in keys if k[0]==size),None)
                stroke.set("")
            if key in keys:pick.current(keys.index(key))
        show()
    def show_raw(self):
        if self.busy or not self.job:return
        j=self.job
        w=self.popup("청구 원본 대조")
        w.geometry(f"{min(1120,self.root.winfo_screenwidth()-60)}x{min(650,self.root.winfo_screenheight()-100)}")
        label(w,("ERP 조회" if self.live else "샘플")+"  ·  "+j.order+"  /  "+j.product,12,True).pack(anchor="w")
        label(w,f"사업장 {j.unit}   ·   수주 순번 {j.seq}   ·   시리얼 {j.serial or '미연결'}   ·   원본 {len(j.raw)}행   ·   관심 부품 {len(j.parts)}행",10,False,MUTED).pack(anchor="w",pady=7)
        label(w,"초록색 행은 성적서에 사용하는 품명입니다. 청구 수량은 수주 순번 기준이며 실제 장착 부품을 대조하세요.",9,False,TEAL).pack(anchor="w",pady=(0,8))
        tr=table(w,["청구일 / 번호","순번","품명","부품 품번","규격","수량"],[180,65,180,285,145,60],12,{1,5})
        for p in j.raw:tr.insert("","end",values=(p.request,p.row,p.name,p.code,p.spec,p.qty),tags=("part" if e.role(p.name) else "",))
    def demo(self):
        if self.busy:return
        self.order.set("DEMO-001")
        self.loaded(inspection.demos()+inspection.br_demos(),False)
    def post(self,event,data):
        self.msg.put((event,data))
    def paste_product(self):
        if self.busy:return
        self.armed=None
        try: found=screen_reader.codes(self.root.clipboard_get())
        except tk.TclError:found=set()
        if len(found)!=1:
            self.status.set("로봇품번 한 개만 복사한 후 다시 누르세요.")
            return
        self.show_product(found.pop(),"붙여넣기")

    def show_product(self,code,source):
        self.armed=None
        if self.live:
            matches=[i for i,j in enumerate(self.jobs) if j.product.strip().upper()==code]
            if len(matches)==1:
                self.pick.current(matches[0])
                self.select(prompt=True)
                self.status.set(f"{source} 완료 · {code} · 시리얼을 대조하세요. F7로 검사표 확인")
            else:
                self.job=None
                self.pick.set('')
                self.render()
                for w in (self.model,self.desc,self.info,self.count,self.notice,self.speed,self.detail):w.configure(text="")
                self.mode.config(text="ERP 조회  ·  입력 잠김")
                self.status.set(f"{code} · "+("같은 품번이 여러 개예요. 시리얼을 선택하세요." if matches else "조회한 수주에 없는 품번입니다."))
            return
        if self.order.get()=="DEMO-001":self.order.set("")
        self.loaded([e.Job("",code,"","","SCREEN","",())],False)
        self.status.set(f"{source} 완료 · {code} · 미리보기 전용입니다.")

    def copy_diagnostics(self):
        if not self.diag_text or self.busy:return
        try:
            self.root.clipboard_clear()
            self.root.clipboard_append(self.diag_text)
            self.status.set("진단 내용을 복사했습니다. 채팅에 Ctrl+V로 붙여넣으세요.")
        except tk.TclError:
            self.status.set("복사 실패 · 실행 폴더의 감지로그.txt를 확인하세요.")
    def probe(self):
        if self.busy:return
        if self.live and self.job and self.plan:
            return self.handle(7,automatic=True)
        self.armed=None
        if os.name!="nt":
            self.status.set("ERP 화면 감지는 Windows 전용입니다.")
            return
        self.busy=True
        self.stop.clear()
        self.scan_button.config(text="감지 중…",state="disabled")
        self.mode.config(text="화면 감지 중")
        self.status.set("열린 ERP 창에서 품번을 찾고 있어요. 창을 전환하지 않아도 됩니다.")
        def worker():
            info=["검사성적서 입력 도우미 0.66 · 화면 감지"]
            code=None
            try:
                code=screen_reader.probe(info)
                msg="품번 감지 완료"
            except ValueError as ex:msg=str(ex)
            except Exception as ex:
                msg=f"감지 오류({type(ex).__name__}) · 감지로그.txt를 확인하세요."
            try:RULES.with_name("감지로그.txt").write_text("\n".join(info+[msg]),encoding="utf-8-sig")
            except OSError:msg+=" · 로그 저장 실패"
            self.post("probe",(code,msg))
        threading.Thread(target=worker,daemon=True).start()
    def batch(self):
        if self.busy:return
        if not self.live or self.warning or not self.jobs or self.folder is None:
            return self.status.set(self.warning or "수주번호를 입력하고 ERP 조회를 먼저 해 주세요.")
        import batch_ui
        return batch_ui.Dialog(self,RULES,btn,label,table)

    def search(self):
        if self.busy:return
        order=self.order.get().strip().upper()
        if not order:return self.status.set("수주번호를 입력하세요.")
        if order=="DEMO-001":return self.demo()
        if self.folder is None:return self.connect(True)
        self.clear()
        self.status.set("ERP에 연결해 수주와 부품을 조회하는 중입니다.")
        def after(val,err):
            if err:
                self.status.set(str(err))
                self.mode.config(text="조회 실패")
                self.notice.config(text=str(err))
            else:self.loaded(val[0],True,val[1])
        self.run_db(self.folder,order,after)
    def loaded(self,jobs,live,warning=""):
        self.warning=warning
        if not jobs:
            self.status.set("DB 연결 성공 · 조회 0건입니다. ERP에 표시된 영문 접두사까지 포함해 입력하세요.")
            return
        self.jobs=jobs
        self.batch_choices={}
        self.batch_actual={}
        self.batch_edits={}
        self.batch_examples={}
        self.live=live
        if live and not self.registered_keys and os.name=="nt":
            threading.Thread(target=bridge.hotkeys,args=(self.post,{8:0x77}),daemon=True).start()
            self.registered_keys=True
        self.mode.config(text="ERP 조회  ·  입력 잠김" if live else "샘플 모드  ·  ERP 연결 안 함")
        self.pick.configure(values=[f"{j.product}    /    {j.serial or '시리얼 없음'}    ·    {j.seq}행  ({i+1})" for i,j in enumerate(jobs)])
        if live and len(jobs)>1:
            self.pick.set("")
            self.status.set(f"ERP 조회 완료 · {len(jobs)}개 항목 중 로봇품번과 시리얼을 선택하세요.")
            self.mode.config(text="ERP 조회 · 제품 선택")
            if warning:self.notice.config(text=warning)
            return
        self.pick.current(0)
        self.select(prompt=live)
    def select(self,prompt=False):
        if not self.jobs or self.pick.current()<0:return
        self.stop.set()
        index=self.pick.current()
        self.job=self.jobs[index]
        self.examples=self.batch_examples.get(index,{}) if self.live else {}
        self.choice=inspection.Choices(**self.order_drive.get(self.order_drive_key(),{}))
        self.render()
        if prompt and self.live and self.plan:
            self.exceptions()
    def part_info(self,_):
        rows=self.parts.selection()
        if rows and self.job:
            p=self.job.parts[int(rows[0])]
            self.info.config(text=f"{p.code}  ·  {p.spec or '규격 공란'}\n청구 {p.request}")
    def choose(self,**kwargs):
        if self.busy or not self.job:return
        key,val=next(iter(kwargs.items()))
        if getattr(self.choice,key)==val:val=getattr(inspection.Choices(),key)
        changes={key:val}
        if key in ('motor_blank','reducer_blank') and val:
            drive=key.removesuffix('_blank')
            changes[drive]=getattr(inspection.Choices(),drive)
            changes[drive+'_model']=''
        elif key in ('motor','reducer') and val:
            changes[key+'_model']=''
            changes[key+'_blank']=False
        self.choice=replace(self.choice,**changes)
        self.render()
    def order_drive_key(self):
        if not self.job or not self.job.order.strip():
            return None
        return self.live,self.job.order.strip().upper()

    def order_drive_settings(self):
        return {field:getattr(self.choice,field) for field in inspection.DRIVE_FIELDS}

    def can_apply_order_drive(self):
        key=self.order_drive_key()
        return (self.plan is not None and key is not None
                and len(self.jobs)>1
                and all(job.order.strip().upper()==key[1] for job in self.jobs)
                and any(self.order_drive_settings().values()))

    def apply_order_drive(self):
        if self.busy or not self.can_apply_order_drive():
            return
        key=self.order_drive_key()
        settings=self.order_drive_settings()
        motor=settings["motor_model"] or settings["motor"] or "미설정"
        reducer=settings["reducer_model"] or ("사급품 없음" if settings["reducer"] else "미설정")
        if settings["motor_blank"]:motor="빈칸 (기존 기준치·측정값 삭제)"
        if settings["reducer_blank"]:reducer="빈칸 (기존 기준치·측정값 삭제)"
        self.armed=None
        if not messagebox.askyesno("수주 전체 적용",
                f"{key[1]} 수주의 로봇 {len(self.jobs)}건에 현재 설정을 적용할까요?\n\n"
                f"모터  {motor}\n감속기  {reducer}\n\n"
                "미쯔비시는 각 로봇의 모터 코드로 모델을 확인합니다.",
                default="no",parent=self.root):
            return
        self.order_drive[key]=settings
        for i,c in self.batch_choices.items():self.batch_choices[i]=replace(c,**settings)
        self.status.set(f"{key[1]} 수주 {len(self.jobs)}건의 모터·감속기 설정에 적용했습니다.")

    def exceptions(self):
        if not self.plan or self.busy or not self.job:return
        self.armed=None
        if self.plan.needs_b:
            codes=", ".join(p.code for p in inspection.rows_for(self.job,"센서 B"))
            ok=messagebox.askyesno("센서 확인",f"ERP에 SENSOR A 값이 보이지 않습니다.\nSENSOR B  {codes}\nB값만 적용할까요?",default="no",parent=self.root)
            self.choice=replace(self.choice,sensor_b=ok)
        p=e.product_for(self.job)
        if p and p["크기"]==300 and p["계열"] in ("AR","BR"):
            result=messagebox.askyesnocancel("LM Guide 규격 확인",f"{p['시리즈']}의 LM Guide 볼트 규격을 확인하세요.\n예    M6 (101)\n아니요    M8 (246)\n취소    빈칸 유지",default="cancel",parent=self.root)
            self.choice=replace(self.choice,lm={True:"M6",False:"M8",None:""}[result])
        self.render()
    def reset_buttons(self):
        p=e.product_for(self.job) if self.job else None
        ar=p and p["계열"]=="AR" and self.plan
        enabled=bool(ar or (br_rules.supported(p) and self.plan))
        for button,title,active in ((self.mits,"모터",self.choice.motor=="미쯔비시"),
                                    (self.none,"모터",self.choice.motor=="사급품 없음"),
                                    (self.motor_blank,"모터",self.choice.motor_blank),
                                    (self.red,"감속기",self.choice.reducer),
                                    (self.reducer_blank,"감속기",self.choice.reducer_blank)):
            batch_editor.paint_option(button,title,enabled and active,enabled)
        self.order_drive_button.config(state="normal" if self.can_apply_order_drive() else "disabled")
        geared=br_rules.supported(p) and self.plan
        self.reference_button.config(text=f"{p['계열']} 실측 입력" if geared else "속도표")
        if self.plan and sample_values.bands(p):
            self.sample_button.config(state="normal" if self.preview_ranges() else "disabled")
            self.sample_button.pack(side="right",padx=7)
        else:self.sample_button.pack_forget()
        if ar and 2 in self.plan.references:self.noise_button.pack(side="right",padx=10)
        else:self.noise_button.pack_forget()
        self.exc.config(text="LM 규격" if geared and not self.plan.needs_b else "센서 B / LM",state="normal" if (ar or geared) and (self.plan.needs_b or p["크기"]==300) else "disabled")
    def preview_ranges(self):
        if not self.job or not self.plan:return {}
        ranges=sample_values.bands(e.product_for(self.job))
        return {i:spec for i,spec in ranges.items() if not self.plan.result[i]}
    def sample_preview(self):
        if self.busy or self.root.grab_current():return
        ranges=self.preview_ranges()
        if not ranges:return
        self.armed=None
        if self.live:self.mode.config(text="ERP 조회 · 항목 선택" if self.can_arm() else "ERP 조회 · 입력 잠김")
        # Change only the visible preview. Preserve the active row, scroll
        # position, manual readings and the actual inspection draft.
        last={i:self.examples[i] for i in ranges if i in self.examples}
        fresh=sample_values.draw(ranges,last)
        self.examples.update(fresh)
        rows=self.preview.get_children()
        for i,(value,_) in fresh.items():
            self.preview.set(rows[i],"3",value if self.live else "예시 "+value)
        self.detail.config(text="보라색은 미실측 값입니다. 직접 입력한 값은 유지됩니다." if self.live else "샘플은 ERP에 전송되지 않습니다.")
        self.status.set("미리보기 갱신  ·  "+"    ".join(
            f"{name} {fresh[i][0]}" for i,name in ((2,"소음"),(4,"반복정밀도"),(7,"LM 평행도")) if i in fresh))

    def ar_noise_dialog(self):
        if self.busy or not self.job or not self.plan:return
        job,plan=self.job,self.plan
        p=e.product_for(job)
        if not p or p['계열']!='AR' or 2 not in plan.references:return
        w=self.popup("Sound Level · 소음 실측 입력")
        label(w,job.product,12,True).pack(anchor="w")
        label(w,f"{p['방식']}형   ·   {p['스트로크']} mm   ·   {plan.hints[2].split(' · ')[-1]}",10,True,TEAL,
              bg="#dcf5ee",padx=9,pady=7,anchor="w").pack(fill="x",pady=10)
        row=tk.Frame(w,bg=WHITE)
        row.pack(anchor="w")
        label(row,"소음 실측값",10,True).pack(side="left")
        field=ttk.Entry(row,width=12)
        field.pack(side="left",padx=9,ipady=4)
        field.insert(0,self.choice.noise)
        field.focus_set()
        label(row,"dB",10).pack(side="left")
        label(w,"직접 측정한 값을 넣으세요. 비우면 범위 내 선정값으로 돌아갑니다.",9,False,MUTED).pack(anchor="w",pady=10)
        def apply():
            if self.job is not job or self.plan is not plan or self.busy:
                w.destroy()
                return
            try:value=br_rules.reading(field.get(),"소음")
            except ValueError as ex:return messagebox.showwarning("입력 확인",str(ex),parent=w)
            self.choice=replace(self.choice,noise=value)
            w.destroy()
            self.render()
        btn(w,"미리보기 반영",apply,True).pack(side="right")
        btn(w,"취소",w.destroy).pack(side="right",padx=6)
        w.bind("<Return>",lambda _:apply())
    def br_dialog(self):
        if self.busy or not self.job or not self.plan:return
        prod=e.product_for(self.job)
        if not br_rules.supported(prod):return
        w=self.popup(f"{prod['계열']} 실측 입력")
        label(w,self.job.product,12,True).pack(anchor="w")
        label(w,"IDLE 품번은 소음·반복정밀도·호밍 측정값에 N/A를 적용합니다." if inspection.is_idle(prod) else "반복정밀도와 LM 평행도에는 ±가 붙습니다. 실측란을 비우면 선정값을 사용합니다.",10,False,MUTED).pack(anchor="w",pady=9)
        speeds=br_speed.candidates(prod)
        rpm=tk.IntVar(value=self.choice.br_rpm)
        block=tk.Frame(w,bg="#eaf3ff",padx=10,pady=6)
        block.pack(fill="x",pady=(0,5))
        rcode=prod['감속기'] or '감속비 없음'
        auto=br_speed.rpm_for(prod)
        pcd=br_speed.model_row(prod)[0]
        label(block,f"Max Speed   ·   P.C.D {pcd} mm   ·   {rcode}   ·   {prod['모터'] or '모터 확인'}",10,True,BLUE).pack(anchor="w")
        if speeds:
            opts=tk.Frame(block,bg=block['bg'])
            opts.pack(anchor='w')
            for value,calc in speeds.items():
                tag=" (자동)" if value==auto else ""
                tk.Radiobutton(opts,variable=rpm,value=value,text=f"{value:,} RPM → {calc} mm/s{tag}",
                    bg=block['bg'],fg=INK,activebackground=block['bg'],font=(FONT,9)).pack(side="left",padx=(0,9))
            if not rpm.get() and auto:rpm.set(auto)
        else:
            label(block,"유효한 감속비가 없습니다. 도면에서 속도를 확인하세요.",9,False,MUTED).pack(anchor="w")
        grid=tk.Frame(w,bg=WHITE)
        grid.pack(fill="x",pady=6)
        entries={}
        for col,txt in enumerate(("검사 항목","범위","실측값")):
            label(grid,txt,10,True,BLUE).grid(row=0,column=col,sticky="w")
        for row,(idx,title,key) in enumerate(((2,"소음 (dB)","noise"),(4,"반복정밀도 (㎛)","accuracy"),(7,"LM 평행도 (㎛)","parallel")),1):
            label(grid,title,10).grid(row=row,column=0,padx=(0,14),sticky="w")
            label(grid,self.plan.hints[idx].split(" · ")[-1],10,False,MUTED).grid(row=row,column=1,sticky="w",padx=(0,18))
            if self.plan.result[idx]=='N/A':
                label(grid,"N/A",10,True).grid(row=row,column=2,sticky="w")
                continue
            field=ttk.Entry(grid,width=12)
            field.grid(row=row,column=2,ipady=4,pady=4)
            field.insert(0,getattr(self.choice,key))
            entries[key]=field
        extra=[("속도 직접 지정","비우면 자동 계산","drawing_speed")]
        if not inspection.sensor_source(self.job):
            extra.append(("센서 품번","실물 확인","sensor_model"))
        extra.extend([("모터 모델",prod["모터"] or "실물 확인","motor_model"),
                      ("감속기 모델",prod["감속기"] or "실물 확인","reducer_model")])
        for row,(title,hint,key) in enumerate(extra,4):
            label(grid,title,10).grid(row=row,column=0,padx=(0,14),sticky="w")
            label(grid,hint,10,False,MUTED).grid(row=row,column=1,sticky="w")
            field=ttk.Entry(grid,width=21)
            field.grid(row=row,column=2,ipady=4,pady=4,sticky="ew")
            field.insert(0,getattr(self.choice,key))
            entries[key]=field
        label(w,"모델을 직접 적으면 해당 사급품·모터 버튼 선택이 해제됩니다.",9,False,MUTED).pack(anchor="w",pady=3)
        next(iter(entries.values())).focus_set()
        def apply():
            updated=replace(self.choice,br_rpm=0 if rpm.get()==auto else rpm.get(),**{key:field.get().strip() for key,field in entries.items()})
            if updated.motor_model:updated=replace(updated,motor="",motor_blank=False)
            if updated.reducer_model:updated=replace(updated,reducer=False,reducer_blank=False)
            try:inspection.make(self.job,updated,e.load_rules(RULES))
            except ValueError as ex:return messagebox.showwarning("입력 확인",str(ex),parent=w)
            self.choice=updated
            w.destroy()
            self.render()
        btn(w,"미리보기 반영",apply,True).pack(side="right",pady=(10,0))
        btn(w,"취소",w.destroy).pack(side="right",padx=6,pady=(10,0))
        w.bind("<Return>",lambda _:apply())
    def detail_info(self,_):
        rows=self.preview.selection()
        if rows:self.detail.config(text="   ·   ".join(v for v in self.preview.item(rows[0],"values")[1:] if v))
    def render(self):
        self.armed=None
        self.plan=None
        if self.busy:self.stop.set()
        self.preview.delete(*self.preview.get_children())
        self.parts.delete(*self.parts.get_children())
        self.action.config(state="disabled",text="입력 잠김")
        self.raw.config(state="disabled",text="청구 원본 보기")
        self.part_title.config(text="청구 부품")
        self.reset_buttons()
        for w in (self.detail,self.count,self.speed):w.config(text="")
        if not self.job:return
        j=self.job
        self.model.config(text=j.product)
        prod=e.product_for(j)
        self.desc.config(text=f"시리얼  {j.serial or '없음'}\n"+(e.describe(prod) if prod else "지원 전 형번"))
        self.raw.config(text=f"청구 원본 {len(j.raw)}행 보기",state="normal" if j.raw else "disabled")
        self.part_title.config(text=f"청구 부품  {len(j.parts)}행")
        for k,p in enumerate(j.parts):
            self.parts.insert("","end",iid=str(k),values=(p.name,p.code,p.qty),tags=("even" if k%2 else "",))
        self.info.config(text="행을 누르면 청구번호와 규격을 볼 수 있습니다." if j.parts else "연결된 대상 부품이 없습니다.")
        self.mode.config(text="ERP 조회 · 입력 잠김" if self.live else ("화면 품번 · 미리보기" if j.unit=="SCREEN" else "샘플 모드 · ERP 연결 안 함"))
        try:
            self.stamp=RULES.stat().st_mtime_ns
            self.plan=inspection.make(j,self.choice,e.load_rules(RULES))
            if self.live and self.pick.current()>=0 and self.jobs[self.pick.current()] is j:
                self.batch_choices[self.pick.current()]=self.choice
        except Exception as ex:
            self.notice.config(text="입력 보류")
            self.status.set(str(ex))
            return
        self.reset_buttons()
        d=self.plan
        notices=d.warnings.copy()
        blocker=self.input_blocker() if self.live else ""
        if blocker:notices.insert(0,blocker)
        elif self.live and j.registered:notices.insert(0,"성적서 기본정보 있음 · 교체 항목 확인")
        if j.unit=="SCREEN":notices=["수주 조회 후 청구 부품이 연결됩니다."]
        self.notice.config(text=" · ".join(notices[:3]) or ("실제 부품과 대조하세요. 자동 저장하지 않습니다." if self.live else "샘플입니다. ERP에 전송되지 않습니다."))
        geared=br_rules.supported(prod)
        if self.live and not blocker:self.mode.config(text="ERP 조회 · 항목 선택")
        if not self.examples:
            self.examples=sample_values.draw(sample_values.bands(prod))
        if self.live and self.pick.current()>=0 and self.jobs[self.pick.current()] is j:
            self.batch_examples[self.pick.current()]=self.examples
        for i,name in enumerate(d.names):
            tag="part" if d.notes[i] or i in (3,9,14,15,16) and d.result[i] else "fill" if d.std[i] else "even" if i%2 else ""
            if not d.result[i] and i in d.references:tag="reference"
            elif not d.result[i] and i in d.pending:tag="pending"
            hint=d.hints[i]
            if i in d.references:
                hint=("실측 · " if d.result[i] else "실측 전 · ")+hint.split(" · ")[-1]
            value=d.preview_value(i)
            note=d.notes[i]
            if not d.result[i] and i in self.examples:
                number,span=self.examples[i]
                if self.live:
                    value=number
                    hint="미실측 · "+span
                else:
                    value="예시 "+number
                    hint="샘플 · "+span
                tag="sample"
            if i in d.blank_rows:
                tag="clear"
                hint="빈칸 지정 · 기존 값 삭제"
            self.preview.insert("","end",values=(i+1,name,d.std[i],value,note,hint),tags=(tag,))
        speed=(d.std[3]+" mm/s") if d.std[3] else "보류"
        self.speed.config(text=f"Max Speed    {speed}    ·    {d.hints[3] or '속도표 확인'}" if prod['계열']=='AR' else "기타 계열  ·  규칙.csv 기준")
        self.count.config(text=f"{len(d.names)}개 항목")
        self.detail.config(text="측정값 후보는 직접 확인한 항목만 입력합니다. 행을 누르면 전체 내용이 보입니다.")
        if prod["계열"]=="AR":
            self.detail.config(text="보라색은 미실측 값입니다.")
        if geared:
            refs=sum(not d.result[i] for i in d.references)
            ready=sum(bool(value) for value in d.result)
            pending=len(d.names)-ready-refs-len(d.blank_rows)
            self.speed.config(text=f"Max Speed   {speed}   ·   {d.hints[3]}     |     후보 {ready+refs}건    미실측 {refs}건    확인 필요 {pending}건")
            self.detail.config(text=f"보라색은 미실측 값입니다. 상단 ‘{prod['계열']} 실측 입력’에 기록한 값이 우선합니다.")
        if not self.live and self.examples:
            self.detail.config(text="‘측정값 다시 뽑기’로 보라색 예시를 바꿀 수 있습니다. ERP에는 전송되지 않습니다.")
            self.speed.config(text=f"Max Speed   {speed}   ·   {d.hints[3]}     |     샘플 미리보기")
        if j.unit=="SCREEN":
            self.status.set("품번 감지 완료 · 청구 부품과 시리얼은 수주번호로 조회하세요.")
        elif self.live:
            self.action.config(text="ERP 자동 입력",state="disabled" if blocker else "normal")
            self.status.set(f"ERP 조회 · {j.order} · 수주 {j.seq}행 · 청구 원본 {len(j.raw)}행을 대조하세요." if j.raw else "이 품번과 수주 순번에 일치하는 청구 내역이 없습니다.")
        else:
            self.action.config(text="청구 원본 예시 보기",state="normal")
            self.status.set("샘플입니다. 수주번호를 바꾸고 ERP 조회를 누르면 실제 청구 내역을 확인할 수 있습니다.")
    def input_blocker(self):
        j=self.job
        if not (j and self.live and self.plan):return "수주를 조회하고 제품을 선택하세요."
        if self.warning:return self.warning
        reason=j.input_blocker()
        if reason:return reason
        if sum((x.product,x.serial)==(j.product,j.serial) for x in self.jobs)!=1:
            return "품번과 시리얼이 일치하는 생산지시를 하나로 식별할 수 없습니다."
        return ""
    def can_arm(self):
        return not self.input_blocker()
    def arm(self):
        if self.busy or not self.job or self.job.unit=="SCREEN":return
        if not self.live:return self.show_raw()
        # Reuse the preview already on screen unless its rules changed.
        try:refresh=self.plan is None or RULES.stat().st_mtime_ns!=self.stamp
        except OSError:refresh=True
        if refresh:self.render()
        if not self.can_arm():return
        j,d=self.job,self.plan
        # Freeze exactly the current displayed selections, without drawing again.
        assigned={i:self.examples[i][0] for i in self.preview_ranges()}
        sample_values.validate(e.product_for(j),assigned)
        offered=[assigned.get(i,v) for i,v in enumerate(d.result)]
        token=object()
        if self.erp_tasks is not None:
            self.erp_tasks.put(lambda:bridge.prepare_table(token,j))
        w=self.popup("ERP 자동 입력")
        label(w,"ERP 검사성적서 자동 입력",14,True).pack(anchor="w")
        label(w,f"{j.product}   /   {j.serial}",11,True,BLUE).pack(anchor="w",pady=(3,8))
        label(w,"ERP의 ‘검사성적서 등록 및 조회’에서 해당 제품의 입력 표를 열어 두세요.",10,False,MUTED).pack(anchor="w")
        notice=("선정값 포함 시 교체는 기본 해제됩니다. 교체하면 기존 실측값도 바뀝니다."
                if assigned else "기존 값을 유지하려면 아래 교체 옵션을 해제하세요.")
        if d.blank_rows and not assigned:notice="기존 값을 유지하려면 ‘빈칸’ 항목과 교체 옵션을 모두 해제하세요."
        label(w,notice,10,False,MUTED).pack(anchor="w",pady=(2,8))
        if d.blank_rows:
            label(w,"‘빈칸’에 체크하면 교체 옵션과 관계없이 기준치와 측정값을 지웁니다. 비고는 유지됩니다.",
                  9,True,"#943600",bg="#fff1e6",padx=6,pady=4).pack(fill="x",pady=(0,4))
        vals={}
        approved=tk.BooleanVar(value=False)
        strip=tk.Frame(w,bg="#eaf3ff",padx=8,pady=4)
        strip.pack(fill="x")
        counts=label(strip,"",10,True,BLUE)
        counts.pack(side="left")
        def selection_changed():
            approved.set(False)
            total=sum(v.get() for v in vals.values())
            n=sum(vals[i].get() for i in assigned)
            clear=sum(vals[i].get() for i in d.blank_rows)
            counts.config(text=f"선택 {total}개 (선정 {n}개)  ·  빈칸 지정 {clear}개" if d.blank_rows else
                          f"선택 {total}개 (선정 {n}개)  ·  기준치 {sum(map(bool,d.std))}개  ·  비고 {sum(map(bool,d.notes))}개")
        overwrite=tk.BooleanVar(value=not bool(assigned))
        ttk.Checkbutton(w,style='Review.TCheckbutton',variable=overwrite,command=selection_changed,
            text='일반 항목의 기존 측정값·기준치·비고 교체 (선정값 포함)' if d.blank_rows else
                 '체크한 항목의 기존 측정값·기준치·비고 교체 (선정값 포함, 비어 있는 제안은 제외)').pack(anchor='w')
        def toggle_all():
            checked=not all(v.get() for v in vals.values())
            for v in vals.values():v.set(checked)
            selection_changed()
        toggle=btn(strip,"전체 선택 / 해제",toggle_all)
        toggle.config(padx=7,pady=3,font=(FONT,9,"bold"))
        toggle.pack(side="right")
        # Two short columns keep the confirmation controls visible on small displays.
        grid=tk.Frame(w,bg=WHITE)
        grid.pack(fill="x",pady=(6,4))
        rows=[i for i,v in enumerate(offered) if v or i in d.blank_rows]
        half=(len(rows)+1)//2
        for pos,i in enumerate(rows):
            vals[i]=tk.BooleanVar(value=True)
            display="빈칸 (기존 값 삭제)" if i in d.blank_rows else offered[i]
            check=ttk.Checkbutton(grid,style='Review.TCheckbutton',text=f"{i+1:2}. {d.names[i]}   →   {display}"+("  [선정]" if i in assigned else ""),variable=vals[i],command=selection_changed)
            check.grid(row=pos%half,column=pos//half,sticky="w",padx=(0,12),pady=2)
        selection_changed()
        ttk.Checkbutton(w,style="Review.TCheckbutton",text=("품번·시리얼과 입력값을 확인했고, 선정값은 사내 기준상 기재 가능한 항목입니다." if assigned else "품번·시리얼과 입력값을 확인했습니다."),variable=approved).pack(anchor="w",pady=9)
        def start(automatic,first_only=False):
            clicked=time.monotonic()
            if self.job is not j or self.plan is not d or not self.can_arm() or self.busy:
                w.destroy()
                self.status.set("내용이 바뀌었습니다. 다시 준비하세요.")
                return
            if not approved.get():return
            checked={i for i,v in vals.items() if v.get()}
            clear=() if first_only else tuple(sorted(checked & d.blank_rows))
            filled=checked-d.blank_rows
            confirmed={i:offered[i] for i in filled if i not in assigned}
            included={i:x for i,x in assigned.items() if vals[i].get() and not first_only}
            selected=self.plan.proposal(confirmed)
            self.armed=(j,self.plan,self.stamp,time.monotonic()+60,selected,first_only,token,included,
                        tuple(sorted(filled)) if overwrite.get() and not first_only else (),clear)
            w.destroy()
            if automatic:
                self.handle(8,automatic=True,clicked=clicked)
            else:
                self.mode.config(text="입력 대기 · 1회")
                self.status.set("60초 이내에 ERP 검사성적서 표를 선택하고 F8을 누르세요. Esc 중지")
        bar=tk.Frame(w,bg=WHITE)
        bar.pack(fill="x",pady=(3,0))
        auto=btn(bar,"확인 후 자동 입력",lambda:start(True),True)
        auto.pack(side="right")
        hotkey=btn(bar,"F8 대기",lambda:start(False))
        hotkey.pack(side="right",padx=6)
        btn(bar,"취소",w.destroy).pack(side="right")
        trial=btn(bar,"첫 칸만 입력",lambda:start(True,True))
        trial.pack(side="right")
        label(bar,"Esc 중지 · 저장은 직접",9,False,MUTED).pack(side="left",padx=(0,8))
        label(w,"첫 칸만 입력은 Pay Load만 처리합니다. 편집 중인 N/A는 다시 쓰지 않고 확정합니다.",9,False,MUTED).pack(anchor="w",pady=(6,0))
        def enable(*args):
            state="normal" if approved.get() else "disabled"
            auto.config(state=state,bg=BLUE if approved.get() else "#e5eef9",disabledforeground=MUTED)
            hotkey.config(state=state)
            trial.config(state=state if 0 in vals and vals[0].get() else "disabled")
        approved.trace_add("write",enable)
        enable()
        w.bind("<Escape>",lambda _:w.destroy())
        w.update_idletasks()
        x=max(0,min(w.winfo_screenwidth()-w.winfo_reqwidth(),self.root.winfo_rootx()+(self.root.winfo_width()-w.winfo_reqwidth())//2))
        y=max(0,min(w.winfo_screenheight()-w.winfo_reqheight()-55,self.root.winfo_rooty()+(self.root.winfo_height()-w.winfo_reqheight())//2))
        w.geometry(f"+{x}+{y}")
    def handle(self,key,automatic=False,clicked=None):
        if clicked is None:clicked=time.monotonic()
        if self.root.grab_current():return
        if key==7 and (not self.live or not self.job or not self.plan):
            return self.probe()
        if self.busy or not self.live or not self.job or not self.plan:return
        self.copy_diag.pack_forget()
        ready,self.armed=self.armed,None
        j=self.job
        plan=self.plan
        self.mode.config(text="ERP 조회  ·  입력 잠김")
        if key!=7 and (not ready or ready[0]!=j or ready[1]!=plan or ready[3]<time.monotonic()
                         or not RULES.exists() or RULES.stat().st_mtime_ns!=ready[2] or not self.can_arm()):
            self.status.set("먼저 도우미에서 ‘ERP 자동 입력’을 누르고 ‘F8 대기’를 선택하세요.")
            return
        first_only=bool(key==8 and ready and ready[5])
        self.busy=True
        self.stop.clear()
        if key==8:
            self.writing=True
            self.mode.config(text="ERP 자동 입력 중")
            self.action.config(text="입력 중 …",state="disabled")
            self.meter.configure(value=0,maximum=1)
            self.meter.pack(side="right",padx=8)
        self.status.set("ERP의 제품과 검사 항목을 확인 중입니다. 창을 바꾸지 마세요.")
        def worker():
            grid=None
            success=False
            try:
                import pythoncom
                pythoncom.CoInitialize()
                if self.stop.is_set():raise ValueError("입력을 취소했습니다.")
                if key==8:ctypes.windll.user32.GetAsyncKeyState(27)
                target=bridge.activate_erp() if automatic else None
                if automatic and key==8 and len(ready)>6:
                    grid=bridge.take_table(ready[6],target)
                if grid is None:grid=bridge.PrimeGrid(target)
                if key==7:
                    grid.verify(j,plan.names)
                    grid.diagnose()
                    msg=f"F7 감지 성공 · 입력 표 {grid.table.CurrentRowCount}행 확인 · 입력한 값 없음"
                else:
                    def stopped():
                        if self.stop.is_set():return True
                        if ctypes.windll.user32.GetAsyncKeyState(27)&0x8001:return True
                        try:stamp=RULES.stat().st_mtime_ns
                        except OSError:raise ValueError("규칙 파일을 읽지 못했습니다.")
                        if stamp!=ready[2]:
                            raise ValueError("규칙 파일이 변경되었습니다.")
                        return False
                    times={}
                    def progress(n,total):
                        if n==total:times["end"]=time.monotonic()
                        self.post("progress",(n,total))
                    n,k=bridge.write_cells(grid,j,plan.names,plan.std,plan.notes,stopped,results=ready[4],first_only=first_only,
                        progress=progress,assigned=ready[7],selected_rows=ready[8],clear_rows=ready[9])
                    finished=time.monotonic()
                    elapsed=finished-clicked
                    first=getattr(grid,"first_send",None)
                    msg=f"{n}칸 입력 확인" if n else "새로 입력하거나 교체할 값이 없습니다."
                    if n and isinstance(first,(float,int)) and clicked<=first<=times.get("end",finished):
                        msg+=f" · 준비 {first-clicked:.2f}초 · 입력 {times.get('end',finished)-first:.2f}초"
                    msg+=f" · 총 {elapsed:.2f}초 · 기존 값·미지원 {k}칸 유지"
                    if n:msg+=" · 확인 후 직접 저장하세요."
                    if first_only:
                        msg=("Pay Load 측정값 N/A 확인 · 나머지 칸은 입력하지 않았습니다." if n else
                             "Pay Load 측정값이 이미 있어 입력하지 않았습니다. 기존 값을 확인하세요.")
                success=True
            except ValueError as ex:msg=str(ex)
            except Exception as ex: msg=f"화면 연동 중지({type(ex).__name__}) · ERP에서 입력 상태를 확인하세요."
            finally:
                if key==7 or first_only or not success:
                    diag=["도우미 0.66 · "+("F7 검사표 확인" if key==7 else "첫 칸만 입력" if first_only else "자동 입력 중지")]
                    diag.extend(getattr(grid,"info",[]))
                    if grid is not None:diag.extend(vars(grid).get("trace",[]))
                    diag.append(msg)
                    self.post("diagnostics","\n".join(diag))
                    try:
                        RULES.with_name("감지로그.txt").write_text("\n".join(diag),encoding="utf-8-sig")
                        if not success and "진단 복사" not in msg:msg+=" · 진단 복사 가능"
                    except OSError:msg+=" · 감지로그 저장 실패"
                if "pythoncom" in locals():
                    try:pythoncom.CoUninitialize()
                    except Exception:pass
                self.post("finish",msg)
        if self.erp_tasks is not None:self.erp_tasks.put(worker)
        else:threading.Thread(target=worker,daemon=True).start()
    def poll(self):
        while not self.msg.empty():
            k,data=self.msg.get()
            if k=="key":self.handle(data)
            elif k=="update":self.update_result(data)
            elif k=="diagnostics":
                self.diag_text=data
                self.copy_diag.pack(side="right",padx=8)
            elif k=="probe":
                self.busy=False
                self.scan_button.config(text="화면 감지  F7",state="normal")
                code,message=data
                self.mode.config(text="ERP 조회  ·  입력 잠김" if self.live else "읽기 전용")
                if self.stop.is_set():self.status.set("감지를 중지했습니다.")
                elif code:self.show_product(code,"화면 감지")
                else:
                    if not self.live:self.clear()
                    self.status.set(message)
            elif k=="progress":
                n,total=data
                self.meter.configure(maximum=max(1,total),value=n)
                if total:self.status.set(f"ERP 입력 중  {n}/{total}칸  ·  Esc 중지")
            elif k=="db":data[0](*data[1:])
            elif k=="load":
                self.busy=False
                if self.changed==data[0]:self.loaded(data[1][0],True,data[1][1])
            else:
                if k in ("fail","finish"): self.busy=False
                if k=="finish" and self.writing:
                    self.writing=False
                    self.meter.pack_forget()
                    if self.live and self.job:
                        self.render()
                self.status.set(data)
        if self.armed and time.monotonic()>self.armed[3]:
            self.armed=None
            self.render()
            self.status.set("F8 대기 시간이 끝났습니다. ‘ERP 자동 입력’을 다시 눌러 주세요.")
        if self.job and not self.busy:
            try:
                if RULES.stat().st_mtime_ns!=self.stamp:self.render()
            except OSError:
                self.armed=None
                self.action.config(state="disabled")
                self.status.set("규칙.csv가 없습니다.")
        self.root.after(40 if self.writing or self.armed else 120,self.poll)

if __name__=="__main__":
    if os.name=="nt":
        try:ctypes.windll.shcore.SetProcessDpiAwareness(1)
        except Exception:pass
    root=tk.Tk()
    app=App(root)
    root.mainloop()
    if app.restart:sys.exit(42)
