using System;
using System.Collections.Generic;
using System.Drawing;
using System.Linq;
using System.IO;
using System.Reflection;
using System.Threading;
using System.Windows.Forms;
[assembly:System.Runtime.Versioning.TargetFramework(".NETFramework,Version=v4.8")]
[assembly:AssemblyTitle("공정검사 성적서")]
[assembly:AssemblyVersion("1.8.4.0")]
namespace AlphaSpecs {
 internal static class App {
    [STAThread] static void Main(){
        Application.EnableVisualStyles();Application.SetCompatibleTextRenderingDefault(false);
        if(UpdateFeed.LaunchInstalled())return;
        Application.Run(new FormMain());
    }
 }
 internal partial class FormMain:Window {
    internal TextBox order,date,worker;
    internal ListBox robot;
    internal ComboBox ticket,designer;
    internal ListView list;
    internal CheckBox compat;
    internal Button search,preview,print,previewAll,printAll,folderButton;
    Label note,summary;
    string location="",warning="";
    readonly string root=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"AlphaRobot","ProcessOrder");
    bool loading,sync;
    Sheet current;
    Label banner,heading,robotCount,partTitle,selected;
    internal Label projectName;
    Panel divider;
    Button selectAll,selectNone;
    internal Button robotsToggle,editReport;
    readonly ToolTip tip=new ToolTip{AutoPopDelay=16000,InitialDelay=400,ReshowDelay=120};
    readonly Font robotFont,metaFont,projectFont;
    double split=.33;
    bool dragging;
    internal FormMain():base("공정검사 성적서    1.8.4",1160,704){
#if TEST
        root=Path.GetFullPath("tests/mock-user");
#endif
        SuspendLayout();
        MaximizeBox=true;FormBorderStyle=FormBorderStyle.Sizable;
        AutoScroll=false;AutoScrollMinSize=Size.Empty;
        MinimumSize=SizeFromClientSize(new Size(936,580));
        robotFont=new Font(Font.FontFamily,9.6F,FontStyle.Bold);
        metaFont=new Font(Font.FontFamily,9F);
        banner=Caption("    공정검사 성적서     /     조립 전 배포용",0,0,1160,48,true);
        banner.BackColor=Navy;banner.ForeColor=Color.White;banner.Font=new Font(Font.FontFamily,13,FontStyle.Bold);
        updateButton=Btn("업데이트 확인",990,6,152,CheckForUpdate);
        updateButton.BringToFront();
        notesButton=Btn("최종고객 특이사항",814,6,162,EditNotes,true);
        notesButton.BringToFront();
        remarksBar=Caption("",18,575,1124,36);
        remarksBar.BackColor=Pale;remarksBar.Cursor=Cursors.Hand;
        remarksBar.Click+=(s,e)=>EditNotes();
        Caption("수주번호",18,60,84,34,true);
        order=Put(new TextBox{MaxLength=64,CharacterCasing=CharacterCasing.Upper},108,64,196,30);
        search=Btn("ERP 조회",314,58,112,Lookup,true);
        folderButton=Btn("ERP 폴더",436,58,107,PickFolder);
        compat=Put(new CheckBox{Text="사내망 호환  ·  서버 인증서 검증 생략"},813,59,325,34);
        Caption("이동표번호",18,106,90,30);
        ticket=Put(new ComboBox{MaxLength=48,DropDownStyle=ComboBoxStyle.DropDown},108,108,196,30);
        date=Field("검사일자",320,396,121);
        Caption("설계자",537,106,62,30);
        designer=Put(new ComboBox{MaxLength=22,DropDownStyle=ComboBoxStyle.DropDown},599,108,120,30);
        tip.SetToolTip(designer,"해당 로봇의 ERP 청구자입니다. 직접 수정할 수 있습니다.");
        worker=Field("작업자",738,797,121);
        projectFont=new Font(Font.FontFamily,13,FontStyle.Bold);
        projectName=Caption("",18,145,1124,34);
        projectName.Font=projectFont;
        projectName.ForeColor=Teal;
        heading=Caption("로봇 품번",18,189,83,34,true);
        robotCount=Caption("",100,189,126,34,true);robotCount.ForeColor=Teal;
        robot=Put(new ListBox{DrawMode=DrawMode.OwnerDrawFixed,ItemHeight=54,IntegralHeight=false,
            SelectionMode=SelectionMode.One,BorderStyle=BorderStyle.FixedSingle,BackColor=Color.White},18,230,368,426);
        robotsToggle=Btn("전체 선택",286,187,96,ToggleAllRobots);
        robot.DrawItem+=DrawRobot;
        robot.MouseDown+=(s,e)=>{
            if(e.Button!=MouseButtons.Left||e.X>=36)return;
            int i=robot.IndexFromPoint(e.Location);
            if(i>=0)ToggleRobot(i);
        };
        robot.KeyDown+=(s,e)=>{
            if(e.KeyCode==Keys.Space){
                e.SuppressKeyPress=true;
                ToggleRobot(robot.SelectedIndex);
            }
        };
        int hover=-1;
        robot.MouseMove+=(sender,e)=>{
            int i=robot.IndexFromPoint(e.Location);
            if(i==hover)return;
            hover=i;tip.SetToolTip(robot,i<0?"":robot.Items[i].ToString());
        };
        robot.MouseLeave+=(sender,e)=>hover=-1;
        partTitle=Caption("인쇄할 부품",400,189,108,34,true);
        summary=Caption("",508,189,190,34,true);summary.ForeColor=Teal;
        selectAll=Btn("전체 선택",940,187,96,()=>SelectParts(true));
        selectNone=Btn("전체 해제",1044,187,96,()=>SelectParts(false));
        editReport=Btn("양식 편집",800,187,132,EditReport,true);
        tip.SetToolTip(editReport,"모든 로봇에 쓰는 성적서 양식을 수정합니다.");
        list=Put(new ListView{View=View.Details,CheckBoxes=true,FullRowSelect=true,HideSelection=false,MultiSelect=false,
            GridLines=true,ShowItemToolTips=true,HeaderStyle=ColumnHeaderStyle.Nonclickable},400,230,740,426);
        list.Columns.Add("인쇄  부품군",136);list.Columns.Add("품명 / 확인 항목",162);list.Columns.Add("부품 품번 / 선택 사항",227);list.Columns.Add("규격 / 작성 방법",187);
        var heights=new ImageList{ImageSize=new Size(1,26)};list.SmallImageList=heights;
        Disposed+=(sender,e)=>{heights.Dispose();robotFont.Dispose();metaFont.Dispose();projectFont.Dispose();tip.Dispose();};
        divider=Put(new Panel{Cursor=Cursors.VSplit},386,230,14,420);
        divider.Paint+=(sender,e)=>{
            using(var pen=new Pen(Color.FromArgb(135,159,177),2)){
                int x=divider.Width/2,y=divider.Height/2;
                e.Graphics.DrawLine(pen,x,y-19,x,y+19);
            }
        };
        divider.MouseDown+=(sender,e)=>{if(e.Button==MouseButtons.Left)dragging=divider.Capture=true;};
        divider.MouseUp+=(sender,e)=>{dragging=false;divider.Capture=false;};
        divider.MouseCaptureChanged+=(sender,e)=>{if(!divider.Capture)dragging=false;};
        divider.MouseMove+=(sender,e)=>{
            if(!dragging)return;
            split=(double)(divider.Left+e.X-25)/Math.Max(1,ClientSize.Width-50);Arrange();
        };
        divider.DoubleClick+=(sender,e)=>{split=.33;Arrange();};
        tip.SetToolTip(divider,"좌우로 끌어 폭 조절  ·  두 번 클릭하면 기본 폭");
        selected=Caption("인쇄 대상 로봇을 선택하세요.",18,623,800,29,true);
        note=Caption("수주번호를 앞 영문자까지 입력하고 ERP 조회를 누르세요.",18,651,800,42);
        preview=Btn("미리보기",650,640,94,()=>Output(false,false));
        print=Btn("현재 인쇄",752,640,105,()=>Output(true,false));
        previewAll=Btn("체크 미리보기",875,640,125,()=>Output(false,true));
        printAll=Btn("체크 인쇄",1008,640,134,()=>Output(true,true),true);
        tip.SetToolTip(preview,"현재 선택한 로봇의 성적서를 봅니다.");
        tip.SetToolTip(print,"현재 선택한 로봇 한 건을 인쇄합니다.");
        tip.SetToolTip(previewAll,"왼쪽에서 체크한 로봇의 성적서를 순서대로 봅니다.");
        tip.SetToolTip(printAll,"왼쪽에서 체크한 로봇만 목록 순서대로 인쇄합니다.");
        Resize+=(sender,e)=>Arrange();
        ResumeLayout(false);Arrange();
        try{
            var file=Path.Combine(root,"folder.txt");
            if(File.Exists(file))location=File.ReadAllText(file);
            compat.Checked=File.Exists(Path.Combine(root,"compat.opt"));
        }catch{}
        robot.SelectedIndexChanged+=(s,e)=>Choose();
        order.TextChanged+=(s,e)=>ResetLookup();
        order.KeyDown+=(s,e)=>{if(e.KeyCode==Keys.Enter){e.SuppressKeyPress=true;Lookup();}};

        list.ItemChecked+=(s,e)=>{if(!sync&&e.Item.Tag is Part){((Part)e.Item.Tag).Selected=e.Item.Checked;Counts();}};
        ticket.TextChanged+=(s,e)=>Store();
        foreach(var t in new Control[]{designer,worker,date})t.TextChanged+=(s,e)=>Store();
        compat.CheckedChanged+=(s,e)=>{
            ResetLookup();
            try{Directory.CreateDirectory(root);var path=Path.Combine(root,"compat.opt");if(compat.Checked)File.WriteAllText(path,"1");else File.Delete(path);}catch{Info("인증서 옵션을 이번 실행에만 적용합니다.",true);}
        };
        LoadTemplate();
        Choose();order.Select();
        if(templateLoadFailed)Info("공통 양식 파일을 읽지 못했습니다. 기본 양식을 사용합니다.",true);
    }
    TextBox Field(string label,int x,int left,int w){
        Caption(label,x,106,left-x,30);return Put(new TextBox{MaxLength=22},left,108,w,30);
    }
    internal void SetSplit(double ratio){split=ratio;Arrange();}
    void Arrange(){
        if(WindowState==FormWindowState.Minimized||divider==null)return;
        int w=ClientSize.Width,h=ClientSize.Height,available=w-50;
        if(w<930||h<570)return;
        int left=Math.Max(290,Math.Min(available-584,(int)(available*split)));
        int right=18+left+14,space=available-left,tableH=h-356;
        banner.Width=w;compat.Left=w-344;updateButton.Left=w-170;notesButton.Left=w-344;remarksBar.SetBounds(18,h-120,w-36,36);
        projectName.Width=w-36;
        robot.SetBounds(18,230,left,tableH);
        divider.SetBounds(18+left,230,14,tableH);divider.Invalidate();
        robotsToggle.Left=robot.Right-96;
        robotCount.Width=robotsToggle.Left-robotCount.Left-2;
        editReport.Left=w-356;
        partTitle.Left=right;summary.SetBounds(right+106,189,space-450,34);
        selectAll.Left=w-216;selectNone.Left=w-114;
        list.SetBounds(right,230,space,tableH);
        int cols=space-SystemInformation.VerticalScrollBarWidth-6;
        int c0=Math.Min(164,Math.Max(132,cols*19/100)),c1=(cols-c0)*27/100,c2=(cols-c0)*40/100;
        int[] widths={c0,c1,c2,cols-c0-c1-c2};
        for(int i=0;i<4;i++)if(list.Columns[i].Width!=widths[i])list.Columns[i].Width=widths[i];
        selected.SetBounds(18,h-77,w-546,30);
        note.SetBounds(18,h-48,w-546,42);
        preview.Location=new Point(w-510,h-60);print.Location=new Point(w-408,h-60);
        previewAll.Location=new Point(w-285,h-60);printAll.Location=new Point(w-152,h-60);
        robot.Invalidate();
    }
    void DrawRobot(object sender,DrawItemEventArgs e){
        if(e.Index<0||e.Index>=robot.Items.Count)return;
        var sheet=(Sheet)robot.Items[e.Index];
        bool on=(e.State&DrawItemState.Selected)!=0;
        var rect=e.Bounds;
        using(var fill=new SolidBrush(on?Teal:Color.White))e.Graphics.FillRectangle(fill,rect);
        var box=new Rectangle(rect.Left+9,rect.Top+(rect.Height-18)/2,18,18);
        e.Graphics.FillRectangle(Brushes.White,box);
        ControlPaint.DrawCheckBox(e.Graphics,box,sheet.Marked?ButtonState.Checked:ButtonState.Normal);
        var flags=TextFormatFlags.SingleLine|TextFormatFlags.EndEllipsis|TextFormatFlags.NoPrefix|TextFormatFlags.VerticalCenter;
        var label=new Rectangle(rect.Left+34,rect.Top+3,rect.Width-40,24);
        TextRenderer.DrawText(e.Graphics,sheet.Robot,robotFont,label,on?Color.White:Navy,flags);
        var sub=new Rectangle(rect.Left+34,rect.Top+26,rect.Width-40,23);
        string meta=sheet.Line+"행   ·   사업장 "+sheet.Unit+"   ·   인쇄 항목 "+sheet.Parts.Count+"종";
        TextRenderer.DrawText(e.Graphics,meta,metaFont,sub,on?Color.FromArgb(222,249,245):Color.FromArgb(76,97,120),flags);
        using(var rule=new Pen(Color.FromArgb(220,229,237)))e.Graphics.DrawLine(rule,rect.Left,rect.Bottom-1,rect.Right,rect.Bottom-1);
    }
    void PickFolder(){
        using(var dlg=new FolderBrowserDialog{Description="ERP 실행 파일 또는 ini 폴더 선택",ShowNewFolderButton=false,SelectedPath=location}){
            if(dlg.ShowDialog(this)!=DialogResult.OK)return;
            location=dlg.SelectedPath;ResetLookup();
            try{Directory.CreateDirectory(root);File.WriteAllText(Path.Combine(root,"folder.txt"),location);Info("ERP 폴더를 지정했습니다. 수주번호로 조회하세요.");}
            catch{Info("ERP 폴더를 이번 실행에만 적용합니다.");}
        }
    }
    void Info(string text,bool bad=false){note.Text=text;note.ForeColor=bad?Color.Maroon:Teal;}
    void ResetLookup(){
        robot.Items.Clear();warning="";Choose();Info("수주번호를 확인한 뒤 ERP 조회를 누르세요.");
    }
    void Lookup(){
        if(loading||updating)return;
        ResetLookup();
        string key=order.Text.Trim();string dir=location;bool trust=compat.Checked;
        if(key.Length==0){Info("수주번호를 입력하세요.",true);return;}
        loading=true;updateButton.Enabled=order.Enabled=search.Enabled=folderButton.Enabled=compat.Enabled=false;Info("수주에 연결된 로봇과 청구 부품을 조회하고 있습니다.");
        var t=new Thread(()=>{
            Orders data=null;string error=null;
            try{data=new Orders(key);data.Fetch(dir,trust);}
            catch(InvalidDataException e){error=e.Message;}
            catch{error="ERP 조회에 실패했습니다. 연결 설정을 확인하세요.";}
            try{BeginInvoke((Action)(()=>{
                loading=false;updateButton.Enabled=order.Enabled=search.Enabled=folderButton.Enabled=compat.Enabled=true;
                if(error!=null){Info(error,true);return;}
                LoadOrder(data);
            }));}catch(InvalidOperationException){}
        });
        t.IsBackground=true;t.Start();
    }
    internal void LoadOrder(Orders data){
        warning=data.Warning;
        var items=data.List();
        if(items.Count==0){Info("조회한 수주에 생산지시와 청구 내역이 없습니다. 수주번호를 확인하세요.",true);return;}
        LoadNotes(items);
        foreach(var item in items)item.Marked=false;
        robot.BeginUpdate();robot.Items.AddRange(items.ToArray());robot.EndUpdate();robot.Enabled=true;
        robot.SelectedIndex=0;robot.TopIndex=0;
    }
    void Store(){
        if(sync||current==null)return;
        current.Ticket=ticket.Text.Trim();current.Designer=designer.Text.Trim();current.Date=date.Text.Trim();current.Worker=worker.Text.Trim();
    }
    void Choose(){
        sync=true;current=robot.SelectedItem as Sheet;
        bool yes=current!=null;robot.Enabled=robot.Items.Count>0;
        projectName.Text=!yes?"":current.Project==""?"프로젝트명 미등록":"프로젝트    "+current.Project;
        tip.SetToolTip(projectName,yes?current.Project:"");
        UpdateRobots();
        selected.Text=yes?"현재 로봇    "+current.Robot+"    ·    "+current.Line+"행    ·    사업장 "+current.Unit:"로봇을 선택하세요.";
        tip.SetToolTip(selected,selected.Text);
        selectAll.Enabled=selectNone.Enabled=yes&&current.Parts.Count>0;
        ticket.Items.Clear();if(yes)ticket.Items.AddRange(current.Tickets.ToArray());
        designer.Items.Clear();if(yes)designer.Items.AddRange(current.Requesters.ToArray());
        ticket.Text=yes?current.Ticket:"";designer.Text=yes?current.Designer:"";worker.Text=yes?current.Worker:"";date.Text=yes?current.Date:"";
        ticket.Enabled=designer.Enabled=worker.Enabled=date.Enabled=yes;

        sync=false;ShowNote();RefreshParts();
        if(!yes)return;
        var manualOnly=current.Parts.All(p=>p.FormOnly);
        var msg=manualOnly?"인쇄할 ERP 부품이 없어 모터 수기란만 표시합니다. 청구현황을 확인하세요.":
            current.Tickets.Count>1?"생산지시가 여러 건입니다. 이동표번호를 고르거나 빈칸으로 출력하세요.":
            current.Ticket==""?"이동표번호는 비워 두거나 직접 입력하세요.":"생산지시번호와 순번으로 구성한 이동표번호를 확인하세요.";
        if(current.Designer=="")msg=(current.Requesters.Count>1?"이 품번의 청구자가 여러 명입니다. 설계자를 선택하세요.":"청구자 미확인 · 설계자 직접 입력 가능")+"   "+msg;
        Info((warning!=""?warning+"   ·   ":"")+msg,warning!=""||manualOnly);
    }
    internal void SelectParts(bool select){
        if(current==null)return;
        foreach(var p in current.Parts)p.Selected=select&&p.Printable;
        RefreshParts();
    }
    internal void RefreshParts(){
        if(sync)return;
        sync=true;list.BeginUpdate();list.Items.Clear();
        if(current!=null)foreach(var p in current.Parts.OrderBy(p=>Array.IndexOf(InspectionPlan.Groups,p.Group))){

            var item=new ListViewItem(new[]{PartCategory.Labels[p.Group],p.Name,p.FormOnly?Motor.Brands:p.Code,p.DisplaySpec}){Tag=p,Checked=p.Selected,ToolTipText=p.Name+"   "+p.Value};
            if(list.Items.Count%2==1)item.BackColor=Pale;
            if(p.Group==5){item.BackColor=Color.FromArgb(222,245,239);item.ToolTipText=Motor.Options+"  /  □ 방향 확인";}
            list.Items.Add(item);
        }
        list.EndUpdate();sync=false;Counts();
    }
    void Counts(){
        int n=current==null?0:current.Parts.Count(p=>p.Selected);
        summary.Text=current==null?"":n+" / "+current.Parts.Count+"종 선택";
        preview.Enabled=print.Enabled=n>0;
    }
    internal void ToggleRobot(int index){
        if(index<0||index>=robot.Items.Count)return;
        var item=(Sheet)robot.Items[index];
        item.Marked=!item.Marked;
        UpdateRobots();
    }
    internal void ToggleAllRobots(){
        bool mark=robot.Items.Cast<Sheet>().Any(x=>!x.Marked);
        foreach(Sheet item in robot.Items)item.Marked=mark;
        UpdateRobots();
    }
    void UpdateRobots(){
        int total=robot.Items.Count,n=robot.Items.Cast<Sheet>().Count(x=>x.Marked);
        robotCount.Text=n+" / "+total+"건 체크";
        robotsToggle.Enabled=total>0;
        robotsToggle.Text=total>0&&total==n?"전체 해제":"전체 선택";
        printAll.Text=n>0?"체크 인쇄 ("+n+"건)":"체크 인쇄";
        previewAll.Enabled=printAll.Enabled=n>0;
        robot.Invalidate();
    }
    internal Sheet[] Targets(bool all){
        Store();
        return all ? robot.Items.Cast<Sheet>().Where(x=>x.Marked).ToArray() : new[]{current};
    }
    void Output(bool direct,bool all){
        if(current==null || loading || updating)return;
        try{
            Sheet[] targets=Targets(all);
            if(targets.Length==0)return;
            if(all){
                var active=targets.Where(s=>s.Parts.Any(p=>p.Selected)).ToArray();
                if(active.Length==0){Warn("인쇄할 부품을 하나 이상 선택하세요.");return;}
                if(active.Length<targets.Length){
                    string msg="체크한 "+targets.Length+"건 중 부품을 모두 해제한 "+(targets.Length-active.Length)
                        +"건은 제외됩니다.\n"+active.Length+"건으로 계속할까요?";
                    if(MessageBox.Show(this,msg,"체크한 인쇄 대상 확인",MessageBoxButtons.YesNo,MessageBoxIcon.Question,
                        MessageBoxDefaultButton.Button2)!=DialogResult.Yes)return;
                    targets=active;
                }
            }
            UseWaitCursor=true;
            using(var doc=CreateDocument(targets)){
                doc.Prepare();
                UseWaitCursor=false;
                if(direct)Preview.PrintPages(this,doc);
                else using(var p=new Preview(doc))p.ShowDialog(this);
            }
        }catch(Exception ex){UseWaitCursor=false;Warn(ex.Message);}
        finally{UseWaitCursor=false;}
    }
 }
}
