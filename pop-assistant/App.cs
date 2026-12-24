using System;
using System.IO;
using System.Linq;
using System.Drawing;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;
using System.Collections.Generic;



[assembly:System.Reflection.AssemblyVersion("0.18.0.0")]
sealed partial class App:Form {
    readonly Color navy=Color.FromArgb(18,46,74),teal=Color.FromArgb(0,111,104),blue=Color.FromArgb(27,92,169);
    sealed class AxisGrid:DataGridView {public AxisGrid(){DoubleBuffered=true;}}
    DataGridView grid=new AxisGrid();
    readonly NumericUpDown pause=new NumericUpDown{Minimum=0,Maximum=2000,Increment=50,TextAlign=HorizontalAlignment.Right};
    readonly HashSet<int> checkedRows=new HashSet<int>();
    readonly HashSet<string> loadedJobs=new HashSet<string>();
    int serialCount;
    ComboBox qc=new ComboBox(),prod=new ComboBox(),combo=new ComboBox();

    const string Same="조립 담당과 동일";
    string CombineName{get{return combo.Text==Same?"":combo.Text;}}
    void Choices(ComboBox box,string[] primary){
        box.DropDownStyle=ComboBoxStyle.DropDown;
        box.IntegralHeight=false;box.DropDownHeight=245;box.MaxDropDownItems=10;
        box.Items.AddRange(primary);
    }
    void AddPeople(string[] people){
        foreach(var box in new[]{qc,prod,combo}){
            var old=box.Text;
            foreach(var val in people)if(!box.Items.Contains(val))box.Items.Add(val);
            if(box.Text!=old)box.Text=old;
        }
    }
    void ReadPeople(){
        if(busy)return;
        try{
            var pop=new Pop(()=>{},s=>{});
            var names=pop.People();
            AddPeople(names);
            status.Text="열린 POP 사원창에서 "+names.Length+"명을 추가했습니다. 사원창은 그대로 두었습니다. POP에서 진행 중인 작업을 마무리하세요.";
        }catch(Exception){status.Text="평소 작업 중 POP 사원 검색창이 열려 있을 때 누르세요. 이름을 직접 입력해도 됩니다.";}
    }
    Label title=new Label(),status=new Label(),count=new Label();
    Button stop,restoreButton,allButton,clearButton,registerButton;
    bool previewing,registerNext;
    readonly CheckBox inspectAll=new CheckBox{Text="모든 축 공정 미리 조회",AutoSize=true};
    void EnableSelection(bool yes){
        grid.Enabled=qc.Enabled=prod.Enabled=combo.Enabled=yes;
        restoreButton.Enabled=allButton.Enabled=clearButton.Enabled=registerButton.Enabled=yes;
    }
    void ListReady(double seconds){
        previewing=true;EnableSelection(true);restoreButton.Enabled=false;
        allButton.Text="표시된 축 선택";Counts();
        status.Text="수주 목록 조회 중 · 첫 축 "+seconds.ToString("0.0")+"초 · 지금 보이는 축부터 선택할 수 있습니다.";
    }
    void AppendAxis(Axis x,double seconds){
        updating=true;
        try{axes.Add(x);ShowAxis(x);}finally{updating=false;}
        if(axes.Count==1)ListReady(seconds);
        else{
            loadedJobs.Add(x.Job);
            if(Rules.Serial(x.Serial))serialCount++;
            if(axes.Count%10==0)DisplayCounts();
        }
        if(axes.Count>1)status.Text="수주 목록 조회 중 · "+axes.Count+"축 확인 · 등록을 누르면 나머지 조회를 중지합니다.";
    }
    void RegisterSelection(){
        if(!busy){Start(ActionMode.Register);return;}
        if(!previewing||token.IsCancellationRequested)return;
        grid.EndEdit();
        if(Chosen().Count==0){status.Text="먼저 등록할 축을 체크하세요.";return;}
        try{new Crew(qc.Text,prod.Text,CombineName);}catch(Problem e){status.Text=e.Message;return;}
        registerNext=true;EnableSelection(false);
        token.Cancel();
        status.Text="진행 중인 조회를 마치고 선택한 축의 등록 확인창을 엽니다. 취소는 Esc입니다.";
    }
    bool busy,hot,updating;
    CancellationTokenSource token;
    string stopReason;
    // POP must keep keyboard focus throughout registration.
    sealed class ProgressPanel:Form {
        readonly Label text;
        protected override bool ShowWithoutActivation{get{return true;}}
        protected override CreateParams CreateParams{
            get{
                var options=base.CreateParams;
                options.ExStyle|=0x08000000|0x80|0x20|0x80000;
                return options;
            }
        }
        public ProgressPanel(Form parent){
            ShowInTaskbar=false;TopMost=true;FormBorderStyle=FormBorderStyle.None;
            StartPosition=FormStartPosition.Manual;Font=parent.Font;
            BackColor=Color.FromArgb(18,46,74);Opacity=0.96;
            text=new Label{Dock=DockStyle.Fill,ForeColor=Color.White,TextAlign=ContentAlignment.MiddleCenter};
            Controls.Add(text);
            var area=Screen.FromControl(parent).WorkingArea;
            int w=Math.Min(area.Width,Math.Max(440,Font.Height*26));
            Bounds=new Rectangle(area.Right-w-8,area.Bottom-Font.Height*4-8,w,Font.Height*4);
        }
        public void Report(string stage,string step,int sec){
            text.Text="POP 등록   ·   "+step+"   ·   "+sec+"초 경과   ·   Esc 정지\n"+stage;
        }
    }
    List<Axis> axes=new List<Axis>();
    List<Control> toggle=new List<Control>();
    string diagnostic="";
    string issue="";
    string history=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"PopAssistant","last.txt");
    Button Btn(string text,int x,int y,int w,Color c,Action cb){
        var b=new Button{Text=text,BackColor=c,ForeColor=Color.White,FlatStyle=FlatStyle.Flat};
        b.FlatAppearance.BorderSize=0;b.Click+=(s,e)=>cb();b.Cursor=Cursors.Hand;
        Put(b,x,y,w,36);toggle.Add(b);return b;
    }
    void Put(Control c,int x,int y,int w,int h){c.SetBounds(x,y,w,h);Controls.Add(c);}
    Label L(string t,int x,int y,int w,int h=26){
        var l=new Label{Text=t,TextAlign=ContentAlignment.MiddleLeft,AutoEllipsis=true};
        Put(l,x,y,w,h);return l;
    }
    void Field(Control b,string text,int x,int w){
        L(text,x,117,w);Put(b,x,145,w,29);toggle.Add(b);
    }
    void AnchorBottom(Control c){c.Anchor=AnchorStyles.Bottom|AnchorStyles.Left;}
    App(){
        Text="POP 공정 등록 도우미   "+UpdateFeed.Display(UpdateFeed.Current);
        Font=new Font("Malgun Gothic",10);BackColor=Color.FromArgb(244,248,252);ForeColor=navy;
        ClientSize=new Size(1020,680);StartPosition=FormStartPosition.CenterScreen;KeyPreview=true;
        title=L("   POP 공정 등록 도우미     /     일반 · 조합 자동 구분",0,0,578,56);
        title.Font=new Font(Font.FontFamily,14,FontStyle.Bold);title.BackColor=navy;title.ForeColor=Color.White;
        title.Anchor=AnchorStyles.Left|AnchorStyles.Top;
        Btn("수주 전체 불러오기",18,69,213,teal,()=>Start(ActionMode.LoadOrder));
        restoreButton=Btn("지난 선택 복원",239,69,160,navy,Restore);
        allButton=Btn("전체 선택",419,69,133,navy,()=>SelectAll(true));
        clearButton=Btn("선택 해제",560,69,133,navy,()=>SelectAll(false));
        Btn("사원창 읽기",713,69,145,teal,ReadPeople);
        Btn("진단 복사",866,69,136,navy,Diagnose);
        Choices(qc,Operators.List("Q"));
        Choices(prod,Operators.List("A"));
        Choices(combo,new[]{Same}.Concat(Operators.List("A")).ToArray());combo.SelectedIndex=0;
        Field(qc,"수입검사 · 출하검사",18,221);Field(prod,"기구부조립 · 포장",251,221);
        Field(combo,"축조합조립 (기본은 조립 담당)",484,265);
        Field(pause,"체크 간격 (ms)",763,112);
        pause.Value=PopPace.Load(Operators.Root);
        var instant=Btn("최고속 · 0",886,141,116,teal,()=>pause.Value=0);
        instant.Height=33;
        pause.ValueChanged+=(s,e)=>{
            if(!PopPace.Store(Operators.Root,(int)pause.Value))
                status.Text="체크 간격을 이 PC에 저장하지 못했습니다. 현재 실행에는 적용됩니다.";
        };
        updateInfo=L("v"+UpdateFeed.Display(UpdateFeed.Current),578,0,260,56);
        updateInfo.ForeColor=Color.White;updateInfo.BackColor=navy;updateInfo.TextAlign=ContentAlignment.MiddleRight;
        updateInfo.Padding=new Padding(0,0,12,0);updateInfo.Anchor=AnchorStyles.Top|AnchorStyles.Left|AnchorStyles.Right;
        updateButton=Btn("업데이트 확인",838,0,182,teal,()=>CheckUpdate(true));updateButton.Height=56;updateButton.Anchor=AnchorStyles.Top|AnchorStyles.Right;
        Shown+=(s,e)=>CheckUpdate(false);
        Put(inspectAll,18,182,205,28);toggle.Add(inspectAll);
        L("기본은 빠른 조회 · 박스 라벨 출력 자동 취소      |      체크 간격  0 = POP 확인 즉시  /  100 = 0.1초 추가",233,178,770,30);
        grid.AllowUserToAddRows=grid.AllowUserToDeleteRows=grid.AllowUserToResizeRows=grid.RowHeadersVisible=false;
        grid.MultiSelect=false;grid.SelectionMode=DataGridViewSelectionMode.FullRowSelect;grid.BackgroundColor=Color.White;
        grid.GridColor=Color.FromArgb(216,226,235);grid.BorderStyle=BorderStyle.FixedSingle;
        grid.EnableHeadersVisualStyles=false;grid.ColumnHeadersDefaultCellStyle.BackColor=Color.FromArgb(225,235,245);
        grid.ColumnHeadersDefaultCellStyle.ForeColor=navy;grid.ColumnHeadersHeight=34;grid.RowTemplate.Height=31;
        grid.DefaultCellStyle.SelectionBackColor=Color.FromArgb(209,233,247);grid.DefaultCellStyle.SelectionForeColor=navy;
        grid.AlternatingRowsDefaultCellStyle.BackColor=Color.FromArgb(246,249,252);
        grid.Columns.Add(new DataGridViewCheckBoxColumn{HeaderText="선택",Width=56});
        foreach(string name in new[]{"수주번호","축 지시No","품번","시리얼","진행 상태"})grid.Columns.Add(new DataGridViewTextBoxColumn{HeaderText=name,ReadOnly=true});
        int[] widths={56,114,177,206,140,267};
        for(int i=0;i<6;i++){grid.Columns[i].Width=widths[i];grid.Columns[i].SortMode=DataGridViewColumnSortMode.NotSortable;}
        grid.Columns[3].AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill;grid.Columns[3].MinimumWidth=150;
        grid.CurrentCellDirtyStateChanged+=(s,e)=>{if(grid.IsCurrentCellDirty)grid.CommitEdit(DataGridViewDataErrorContexts.Commit);};
        grid.CellValueChanged+=(s,e)=>{if(!updating&&e.ColumnIndex==0&&e.RowIndex>=0){
            if(object.Equals(grid.Rows[e.RowIndex].Cells[0].Value,true))checkedRows.Add(e.RowIndex);
            else checkedRows.Remove(e.RowIndex);
            DisplayCounts();
        }};
        Put(grid,18,214,984,290);grid.Anchor=AnchorStyles.Left|AnchorStyles.Top|AnchorStyles.Bottom|AnchorStyles.Right;
        count=L("",18,510,980,32);count.ForeColor=teal;AnchorBottom(count);
        status=L("기존 매크로를 끄고 POP에서 수주 한 건을 검색하세요. 수주 전체 불러오기를 누르면 축별 공정 상태도 표시됩니다.",18,542,984,62);
        status.Anchor=AnchorStyles.Left|AnchorStyles.Right|AnchorStyles.Bottom;status.BackColor=Color.White;status.Padding=new Padding(10,0,10,0);
        registerButton=Btn("선택 축 POP 등록 · 이어서",18,621,241,teal,RegisterSelection);AnchorBottom(registerButton);
        stop=Btn("정지   Esc",269,621,137,Color.FromArgb(177,52,43),()=>Cancel("정지 버튼"));toggle.Remove(stop);AnchorBottom(stop);stop.Enabled=false;
        AnchorBottom(L("불러오기는 조회만 합니다. 등록 시 마우스가 POP 체크칸으로 이동합니다. Esc는 다음 입력을 멈춥니다.",420,621,590,36));
        FormClosing+=(s,e)=>{if(busy){Cancel("창 닫기");e.Cancel=true;}};
        KeyDown+=(s,e)=>{if(e.KeyCode==Keys.Escape&&busy){e.Handled=true;Cancel("Esc");}};
        AutoScaleMode=AutoScaleMode.Dpi;MinimumSize=Size;Load+=(s,e)=>combo.SelectedIndex=0;Counts();
    }
    protected override void WndProc(ref Message m){
        if(m.Msg==0x312&&m.WParam.ToInt32()==72){Cancel("Esc");return;}
        base.WndProc(ref m);
    }
    void Cancel(string reason){if(busy){registerNext=false;Interlocked.CompareExchange(ref stopReason,reason,null);token.Cancel();status.Text="정지 요청됨 · 진행 중인 POP 응답을 기다리는 중입니다.";}}
    List<int> Chosen(){return Enumerable.Range(0,axes.Count).Where(i=>grid.Rows[i].Cells[0].Value is bool b&&b).ToList();}
    // Counters are display-only. Always read the actual checkboxes again before registration.
    void DisplayCounts(){count.Text="생산지시 "+loadedJobs.Count+"건    ·    불러온 축 "+axes.Count+"개    ·    선택 "+checkedRows.Count+"개    ·    시리얼 표시 "+serialCount+"개";}
    void Counts(){
        loadedJobs.Clear();checkedRows.Clear();serialCount=0;
        foreach(var a in axes){loadedJobs.Add(a.Job);if(Rules.Serial(a.Serial))serialCount++;}
        checkedRows.UnionWith(Chosen());
        DisplayCounts();
    }
    void ShowAxis(Axis x){
        var idx=grid.Rows.Add(false,x.Order,x.Id,x.Part,x.Serial,x.Preview);
        var cell=grid.Rows[idx].Cells[5];
        cell.ToolTipText=x.Preview;
        if(x.NeedsReview)cell.Style.ForeColor=cell.Style.SelectionForeColor=Color.FromArgb(170,56,20);
    }
    void Fill(List<Axis> items){
        updating=true;grid.Rows.Clear();axes=items;
        foreach(var x in items)ShowAxis(x);
        updating=false;Counts();
    }
    void SelectAll(bool value){
        if(value&&!busy&&axes.Any(a=>a.Interrupted)){
            Start(ActionMode.Recheck);
            return;
        }
        ApplySelection(value);
    }
    void ApplySelection(bool value){
        grid.EndEdit();
        updating=true;
        int selected=0,packed=0;
        try{
            for(int i=0;i<axes.Count;i++){
                var a=axes[i];
                bool pick=value&&a.Selectable;
                if(pick)selected++;
                if(a.Packed==true&&!a.NeedsReview)packed++;
                var cell=grid.Rows[i].Cells[0];
                if(!object.Equals(cell.Value,pick))cell.Value=pick;
            }
        }finally{updating=false;}
        Counts();
        int review=axes.Count-selected-packed;
        status.Text=value?"등록 대상 "+selected+"축 선택 · 포장 완료 "+packed+"축 제외 · 확인 필요 "+review+"축 제외":"선택을 해제했습니다.";
    }
    void FinishRow(int i,State state){
        if(!Rules.Serial(axes[i].Serial)&&Rules.Serial(state.Serial))serialCount++;
        checkedRows.Remove(i);
        axes[i].Observe(state);
        grid.Rows[i].Cells[4].Value=state.Serial;
        grid.Rows[i].Cells[0].Value=false;
    }
    void InterruptRow(int i){
        ReviewRow(i);
        checkedRows.Remove(i);
        axes[i].Interrupted=true;
        grid.Rows[i].Cells[0].Value=false;
        var cell=grid.Rows[i].Cells[5];
        cell.Value=cell.ToolTipText="정지 · 전체 선택 시 이 축만 확인";
    }
    void ApplyRecheck(int i,State s){
        var a=axes[i];
        a.Observe(s);
        grid.Rows[i].Cells[4].Value=s.Serial;
        var cell=grid.Rows[i].Cells[5];
        cell.Value=cell.ToolTipText=a.Preview;
        cell.Style.ForeColor=cell.Style.SelectionForeColor=navy;
    }
    void ReviewRow(int i){
        axes[i].Interrupted=false;
        axes[i].PendingPreview=false;axes[i].NeedsReview=true;
        axes[i].Packed=null;
        var cell=grid.Rows[i].Cells[5];
        cell.Style.ForeColor=cell.Style.SelectionForeColor=Color.FromArgb(170,56,20);
    }
    void Save(List<int> chosen){
        Directory.CreateDirectory(Path.GetDirectoryName(history));
        File.WriteAllLines(history+".new",chosen.Select(i=>axes[i].Order+"|"+axes[i].Id));
        if(File.Exists(history))File.Replace(history+".new",history,null);else File.Move(history+".new",history);
    }
    void Restore(){
        try{
            Rules.Need(axes.Count>0&&File.Exists(history),"먼저 같은 수주의 축을 불러오세요. 이전에 등록을 시작한 기록이 필요합니다.");
            var ids=File.ReadAllLines(history);
            Rules.Need(ids.Length>0&&ids.All(id=>axes.Any(x=>x.Order+"|"+x.Id==id)),"지난 선택에 포함된 축이 없습니다. 같은 수주 전체를 불러오세요.");
            updating=true;for(int i=0;i<axes.Count;i++)grid.Rows[i].Cells[0].Value=ids.Contains(axes[i].Order+"|"+axes[i].Id);
            updating=false;Counts();status.Text="이전 대상을 복원했습니다. 담당자를 선택하고 선택 축 POP 등록을 누르면 다시 확인합니다.";
        }catch(Exception ex){status.Text=ex.Message;}
    }
    void Diagnose(){
        try{
            if(diagnostic==""){try{diagnostic=new Pop(()=>{},s=>{}).Diagnostic(Handle);}catch{if(issue=="")throw;}}
            Clipboard.SetText(diagnostic+"\r\n"+issue);status.Text="화면 구조와 구간별 진단 결과를 복사했습니다. 채팅창에 붙여 넣으세요.";
        }catch{status.Text="POP 기본 화면이 열려 있는지 확인하세요.";}
    }
    void Ui(Action a){if(!IsDisposed)Invoke(a);}
    void Busy(bool yes){
        if(yes){
            stopReason=null;token=new CancellationTokenSource();
            hot=Win.RegisterHotKey(Handle,72,0,27);
            Rules.Need(hot,"Esc 전역 정지키를 등록할 수 없습니다. 다른 매크로를 닫아 주세요.");
        }else if(hot){Win.UnregisterHotKey(Handle,72);hot=false;}
        busy=yes;stop.Enabled=yes;grid.Enabled=!yes;foreach(var c in toggle)c.Enabled=!yes;updateButton.Enabled=!yes&&!checking;
    }
    enum ActionMode { LoadOrder, Register, Recheck }
    async void Start(ActionMode mode){
        if(busy)return;
        grid.EndEdit();var selected=Chosen();
        int cur=-1;bool began=false;Pop active=null;
        var processing=System.Diagnostics.Stopwatch.StartNew();
        ProgressPanel panel=null;System.Windows.Forms.Timer ticker=null;
        try{
            Crew crew=null;
            int delay=(int)pause.Value;bool fullPreview=inspectAll.Checked;

            if(mode==ActionMode.Register)Rules.Need(selected.Count>0,"목록에서 대상 축을 체크하세요.");
            if(mode==ActionMode.Register){
                crew=new Crew(qc.Text,prod.Text,CombineName);
                string prompt=(selected.Any(i=>axes[i].PendingPreview)?"일괄 조회한 축은 등록 직전에 상태를 확인하고 포장 완료 축은 건너뜁니다.\n":"")+"체크 간격 "+(delay==0?"POP 확인 즉시":delay+" ms 추가 대기")+"\n수주 "+axes[selected[0]].Order+"  ·  선택 "+selected.Count+"축\n검사   "+qc.Text+"\n조립·포장   "+prod.Text+"\n축조합조립   "+(string.IsNullOrWhiteSpace(CombineName)?prod.Text:CombineName)+
                "\n\n실제로 검사·조립·포장을 마친 축만 등록하세요.\nPOP의 체크칸을 찾아 마우스로 직접 클릭합니다. 실행 중에는 마우스를 움직이지 마세요.\nPOP가 작업자와 시각을 기록하고 시리얼을 발급합니다.\n출하검사 종료 체크 시 POP가 완료수량을 반영합니다. 도우미는 수량을 직접 수정하지 않습니다.\n박스 라벨 출력은 취소합니다. Esc를 눌러도 이미 전송한 요청은 남습니다.\n\n작업과 담당자를 확인했고 실제 등록을 시작하시겠습니까?";
                if(MessageBox.Show(this,prompt,"실제 POP 등록 확인",MessageBoxButtons.YesNo,MessageBoxIcon.Warning,MessageBoxDefaultButton.Button2)!=DialogResult.Yes)return;
                Save(selected);
            }
            Busy(true);began=true;previewing=false;registerNext=false;
            if(mode==ActionMode.LoadOrder)Fill(new List<Axis>());
            issue="";diagnostic="";
            status.Text=mode==ActionMode.Recheck?"정지한 축만 다시 확인 중 · POP 체크는 변경하지 않습니다.":"POP 확인 중 · 창을 바꾸지 마세요. 정지는 Esc";
            var ct=token.Token;
            Action check=()=>{ct.ThrowIfCancellationRequested();if(Win.GetAsyncKeyState(27)<0){Interlocked.CompareExchange(ref stopReason,"Esc",null);throw new OperationCanceledException();}};
            Action<string> log=t=>Ui(()=>status.Text=t);
            var helper=Handle;var indicator=IntPtr.Zero;processing.Restart();
            int position=0;
            if(mode==ActionMode.Register){

                panel=new ProgressPanel(this);
                panel.Report("POP 연결 중","등록 준비",0);
                indicator=panel.Handle;
                status.Text="POP 연결 중 · 자동 전환되지 않으면 POP 기본 창의 제목 표시줄을 클릭하세요.";
                ticker=new System.Windows.Forms.Timer{Interval=200};
                ticker.Tick+=(sender,args)=>{
                    var pop=Volatile.Read(ref active);
                    int n=Volatile.Read(ref position);
                    panel.Report(ct.IsCancellationRequested?"정지 요청됨":pop==null?"POP 연결 중":pop.Stage,
                        n==0?"등록 준비":n+" / "+selected.Count+"축",(int)processing.Elapsed.TotalSeconds);
                };
                ticker.Start();
            }
            await Task.Run(()=>{
                var pop=new Pop(check,log);pop.PauseMs=delay;Volatile.Write(ref active,pop);pop.Found=names=>BeginInvoke((Action)(()=>AddPeople(names)));
                pop.Prepare(helper,mode==ActionMode.Register,h=>Ui(()=>{
                    var fg=Win.GetForegroundWindow();
                    if(!ct.IsCancellationRequested&&(fg==helper||(indicator!=IntPtr.Zero&&fg==indicator)))
                        Win.SetForegroundWindow(h);
                }),indicator,()=>Ui(()=>{if(panel!=null&&!ct.IsCancellationRequested)panel.Show();}));

                if(mode==ActionMode.Recheck){
                    var stopped=Enumerable.Range(0,axes.Count).Where(i=>axes[i].Interrupted).ToList();
                    var states=new List<State>();
                    foreach(int i in stopped){
                        check();
                        states.Add(pop.Recheck(axes[i]));
                    }
                    check();
                    Ui(()=>{
                        ct.ThrowIfCancellationRequested();
                        for(int n=0;n<stopped.Count;n++)ApplyRecheck(stopped[n],states[n]);
                        ApplySelection(true);
                        status.Text="정지 "+stopped.Count+"축 재확인 · "+status.Text;
                        issue="정지 축 "+stopped.Count+"개만 재확인 · "+processing.ElapsedMilliseconds+"ms";
                    });
                    return;
                }
                if(mode==ActionMode.LoadOrder){
                    var items=pop.LoadOrder(x=>Ui(()=>{
                        if(!ct.IsCancellationRequested)AppendAxis(x,processing.Elapsed.TotalSeconds);
                    }),!fullPreview);
                    check();
                    int review=items.Count(x=>x.NeedsReview),pendingPreview=items.Count(x=>x.PendingPreview);
                    issue=pop.LoadTiming+"\r\n"+pop.PreviewIssue;
                    Ui(()=>{
                        if(ct.IsCancellationRequested)return;
                        allButton.Text="전체 선택";Counts();
                        status.Text="수주 조회 완료 · "+items.Count+"축 · "+processing.Elapsed.TotalSeconds.ToString("0.0")+"초"+
                            (review>0?" · 확인 필요 "+review+"축 (진단 복사)":"")+
                            (pendingPreview>0?"\n일괄 조회 "+pendingPreview+"축 · 등록할 때 공정을 확인합니다. 포장 완료와 확인 필요 항목은 제외합니다.":
                            "\n‘전체 선택’은 미완료 축만 체크합니다. 포장 완료와 확인 필요 항목은 제외됩니다.");
                    });
                    return;
                }
                int completed=0,skipped=0,deferred=0;
                foreach(int i in selected){
                    check();cur=i;
                    Axis a=axes[i];
                    int step=completed+deferred+1;
                    // Keep rendering off the critical click path. FinishRow still runs synchronously.
                    Action<string> show=t=>BeginInvoke((Action)(()=>{
                        if(ct.IsCancellationRequested||!busy||position!=step)return;
                        var row=grid.Rows[i];var cell=row.Cells[5];
                        cell.Value=t;cell.ToolTipText=t;
                        if(cell.Style.ForeColor!=navy)cell.Style.ForeColor=cell.Style.SelectionForeColor=navy;
                        if(!row.Displayed)grid.FirstDisplayedScrollingRowIndex=i;
                        status.Text=a.Id+"    "+t+"    ("+step+" / "+selected.Count+")";
                    }));
                    Volatile.Write(ref position,completed+deferred+1);
                    show("현재 축 확인 중");pop.GoForRun(a);
                    State s;
                    try{s=Runner.Run(pop,a,crew,t=>{if(t.Contains("건너뜀"))skipped++;if(t.Contains("재조회"))pop.RecordVerification(t);show(t);},check);}
                    catch(Deferred){
                        show("미시작 · 재시도 5회 후 보류");
                        Ui(()=>ReviewRow(i));deferred++;cur=-1;
                        if(completed==0||deferred>=2)throw new Problem("시작 체크에 응답이 없습니다. POP 화면과 진단 결과를 확인하세요.");
                        continue;
                    }
                    Ui(()=>{
                        updating=true;
                        try{FinishRow(i,s);}finally{updating=false;}
                        if((completed+deferred+1)%10==0)DisplayCounts();
                    });
                    completed++;cur=-1;
                }
                issue="등록 "+completed+"축 · "+processing.Elapsed.TotalSeconds.ToString("0.0")+"초 · "+pop.Timing;
                log("완료 "+completed+"축   ·   새로 등록 "+(completed-skipped)+"축   ·   기완료 "+skipped+"축 건너뜀   ·   보류 "+deferred+"축 · 전체 재검색 "+pop.Searches+"회 · "+processing.Elapsed.TotalSeconds.ToString("0.0")+"초");
            });
        }catch(Exception e){
            string msg=e is Problem?e.Message:"화면 읽기 또는 실행 오류 "+e.GetType().Name+" · 진단 복사를 이용하세요.";
            if(e is OperationCanceledException)msg=(stopReason??"작업 취소")+" · 정지됨 · POP에서 진행 상태를 확인하세요.";
            if(began&&mode==ActionMode.LoadOrder){
                if(previewing&&e is OperationCanceledException){
                    Counts();
                    msg="조회 중지 · 확인한 "+axes.Count+"축만 표시합니다. 전체 목록은 다시 불러오세요.";
                }else{
                    registerNext=false;
                    Fill(new List<Axis>());
                    if(e is OperationCanceledException)msg=(stopReason??"작업 취소")+" · 수주 조회를 중지했습니다. POP에 공정을 등록하지 않았습니다.";
                }
            }
            if(began&&mode==ActionMode.Recheck){
                msg="정지 축 재확인 보류 · "+msg+"\n같은 수주인지 확인하고 열린 POP 창을 처리한 뒤 ‘전체 선택’을 다시 누르세요.";
            }
            if(began&&active!=null&&mode==ActionMode.Register)msg+="\n"+active.RequestNote;
            if(began)issue=processing.Elapsed.TotalSeconds.ToString("0.0")+"초 · "+(active==null?"":active.Stage+" · "+active.WindowNote+" · ")+msg;
            if(began&&active!=null&&active.ActionTrace!="")issue+="\r\n"+active.Timing+"\r\n"+active.ActionTrace.TrimEnd();
            if(began&&active!=null&&active.LastProcess!="")issue+="\r\n선택 축 · "+active.LastProcess;
            if(cur>=0&&cur<grid.Rows.Count){
                if(e is OperationCanceledException&&mode==ActionMode.Register){
                    InterruptRow(cur);
                    msg="정지 · ‘전체 선택’을 누르면 멈춘 축만 다시 확인합니다. 열린 POP 팝업은 먼저 확인하세요.\n"+(active==null?"":active.RequestNote);
                }else{
                    ReviewRow(cur);
                    var cell=grid.Rows[cur].Cells[5];
                    cell.Value="확인 필요 · "+msg.Split('\n')[0];cell.ToolTipText=msg;
                }
            }
            status.Text=msg;
        }finally{
            if(ticker!=null){ticker.Stop();ticker.Dispose();}
            if(panel!=null)panel.Dispose();
            if(began){
                bool pending=previewing&&registerNext&&stopReason==null;
                if(axes.Count==0)allButton.Text="전체 선택";
                previewing=false;registerNext=false;
                Busy(false);if(mode==ActionMode.Register)Counts();Activate();
                if(pending&&Win.GetAsyncKeyState(27)>=0)Start(ActionMode.Register);
            }
        }
    }
    [STAThread] static void Main(){
        System.Net.ServicePointManager.SecurityProtocol=System.Net.SecurityProtocolType.Tls12;
        bool restartRequested=false;
        Operators.ImportLocal();
        if(UpdateFeed.LaunchInstalled())return;
        using(var guard=new Mutex(true,@"Local\PopAssistant_Registration",out bool owns)){
            if(!owns){MessageBox.Show("이미 실행 중입니다.");return;}
            Win.SetProcessDPIAware();Application.EnableVisualStyles();Application.SetCompatibleTextRenderingDefault(false);
            var window=new App();
            Application.Run(window);
            restartRequested=window.restart;
            guard.ReleaseMutex();
        }
        if(restartRequested)UpdateFeed.LaunchInstalled();
    }
}
