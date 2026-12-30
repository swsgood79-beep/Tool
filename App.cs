using System;
using System.Collections.Generic;
using System.Data.SqlClient;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Threading.Tasks;
using System.Windows.Forms;
using System.Reflection;
[assembly:AssemblyTitle("알파 청구 통계")]
[assembly:AssemblyVersion("1.0.0.0")]
namespace AlphaClaims {
internal sealed class Dashboard:Form {
    [STAThread] static void Main(){
        Application.EnableVisualStyles();Application.SetCompatibleTextRenderingDefault(false);
        Application.Run(new Dashboard());
    }
    static Color Navy=Color.FromArgb(21,45,74),Blue=Color.FromArgb(29,98,207),Teal=Color.FromArgb(0,119,111),Gray=Color.FromArgb(82,104,128);
    internal DateTimePicker start,end;
    internal TextBox code,name;
    internal CheckBox exact;
    internal DataGridView rank,month,detail;
    Label status,caption,summary,scope,source;
    Button save,go,example,pick;
    Panel filters,chart;
    TabControl tabs;
    internal List<Part> parts=new List<Part>();
    internal Part selected;
    Filter current;
    bool busy;
    string folder="";
    string config=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"AlphaClaims","folder.txt");
    static string N(decimal v)=>v.ToString("#,##0.######");
    T Put<T>(Control p,T c,int x,int y,int w,int h)where T:Control{
        c.SetBounds(x,y,w,h);p.Controls.Add(c);return c;
    }
    Label TextAt(Control p,string s,int x,int y,int w,int h,float size=10,bool bold=false){
        return Put(p,new Label{Text=s,Font=new Font(Font.FontFamily,size,bold?FontStyle.Bold:FontStyle.Regular),AutoEllipsis=true,UseMnemonic=false,TextAlign=ContentAlignment.MiddleLeft},x,y,w,h);
    }
    Button Btn(Control p,string s,int x,int y,int w,Action a,bool primary=false){
        var b=Put(p,new Button{Text=s,FlatStyle=FlatStyle.Flat,ForeColor=primary?Color.White:Navy,BackColor=primary?Blue:Color.FromArgb(232,240,251),Cursor=Cursors.Hand},x,y,w,34);
        b.FlatAppearance.BorderSize=0;b.Click+=(o,e)=>a();return b;
    }
    DateTimePicker Day(int x)=>Put(filters,new DateTimePicker{Format=DateTimePickerFormat.Custom,CustomFormat="yyyy-MM-dd",MinDate=new DateTime(2000,1,1),MaxDate=new DateTime(2099,12,31)},x,44,134,30);
    DataGridView Grid(Control p,int x,int y,int w,int h,string[] titles,int[] widths){
        var g=Put(p,new DataGridView{BackgroundColor=Color.White,BorderStyle=BorderStyle.None,RowHeadersVisible=false,ReadOnly=true,AllowUserToAddRows=false,AllowUserToDeleteRows=false,AllowUserToResizeRows=false,MultiSelect=false,VirtualMode=true,SelectionMode=DataGridViewSelectionMode.FullRowSelect,EnableHeadersVisualStyles=false,CellBorderStyle=DataGridViewCellBorderStyle.SingleHorizontal,GridColor=Color.FromArgb(224,233,244)},x,y,w,h);
        g.RowTemplate.Height=32;g.ColumnHeadersHeight=36;g.ColumnHeadersDefaultCellStyle.BackColor=Color.FromArgb(225,235,248);g.ColumnHeadersDefaultCellStyle.ForeColor=Navy;
        g.DefaultCellStyle.SelectionBackColor=Color.FromArgb(208,233,255);g.DefaultCellStyle.SelectionForeColor=Navy;
        g.AlternatingRowsDefaultCellStyle.BackColor=Color.FromArgb(247,250,253);
        for(int i=0;i<titles.Length;i++)g.Columns.Add(new DataGridViewTextBoxColumn{HeaderText=titles[i],Width=widths[i],SortMode=DataGridViewColumnSortMode.NotSortable});
        return g;
    }
    internal Dashboard(){
        Text="알파 청구 통계  1.0";Font=new Font("맑은 고딕",10);ForeColor=Navy;BackColor=Color.FromArgb(241,245,250);
        AutoScaleMode=AutoScaleMode.None;ClientSize=new Size(1200,730);MinimumSize=new Size(1130,670);StartPosition=FormStartPosition.CenterScreen;
        var top=Put(this,new Panel{BackColor=Navy},0,0,1200,64);top.Anchor=AnchorStyles.Top|AnchorStyles.Left|AnchorStyles.Right;
        TextAt(top,"알파   /   청구 통계",21,9,240,44,16,true).ForeColor=Color.White;
        source=TextAt(top,"사업장 100   ·   ERP 읽기 전용",275,12,420,40);source.ForeColor=Color.LightBlue;
        pick=Btn(top,"ERP 폴더",822,15,108,Choose);example=Btn(top,"예시 조회",939,15,106,async()=>await LoadData(true));save=Btn(top,"엑셀 저장",1054,15,125,Export,true);
        foreach(var b in new[]{pick,example,save})b.Anchor=AnchorStyles.Top|AnchorStyles.Right;
        save.Enabled=false;
        filters=Put(this,new Panel{BackColor=Color.White},0,64,1200,93);filters.Anchor=top.Anchor;
        TextAt(filters,"청구일",20,5,110,32,10,true);
        start=Day(20);end=Day(167);Preset(0);
        Btn(filters,"최근 1년",315,39,91,()=>Preset(0));Btn(filters,"올해",412,39,65,()=>Preset(1));Btn(filters,"작년",483,39,65,()=>Preset(2));
        TextAt(filters,"부품 품번",570,5,105,32,10,true);
        exact=Put(filters,new CheckBox{Text="정확히 일치",Checked=true},679,6,130,30);
        code=Put(filters,new TextBox{MaxLength=200},570,44,230,30);
        TextAt(filters,"품명 포함",812,5,140,32,10,true);
        name=Put(filters,new TextBox{MaxLength=200},812,44,165,30);
        go=Btn(filters,"ERP 조회",990,39,108,async()=>await LoadData(false),true);AcceptButton=go;
        scope=TextAt(this,"품목 순위   ·   검색어를 비우면 전체 조회",19,163,485,43,11,true);
        rank=Grid(this,18,210,486,456,new[]{"순위","품번","청구수량","단위","품명","구분"},new[]{52,166,92,53,144,57});
        rank.Anchor=AnchorStyles.Top|AnchorStyles.Left|AnchorStyles.Bottom;
        rank.Columns[0].DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleCenter;
        rank.CellValueNeeded+=(o,e)=>{if(e.RowIndex<0||e.RowIndex>=parts.Count)return;var p=parts[e.RowIndex];e.Value=new object[]{p.Rank,p.Info.Code,N(p.Total),p.Info.Unit,p.Info.Name,p.Info.Type}[e.ColumnIndex];};
        rank.SelectionChanged+=(o,e)=>{if(rank.SelectedRows.Count>0)SelectPart(rank.SelectedRows[0].Index);};
        caption=TextAt(this,"왼쪽에서 품번을 선택하세요",525,163,656,43,12,true);
        summary=TextAt(this,"",525,207,656,59,11,true);summary.BackColor=Color.White;summary.ForeColor=Teal;
        chart=Put(this,new Panel{BackColor=Color.White},525,266,656,160);chart.Paint+=PaintChart;
        tabs=Put(this,new TabControl(),525,439,656,227);tabs.Anchor=AnchorStyles.Top|AnchorStyles.Left|AnchorStyles.Bottom|AnchorStyles.Right;
        foreach(Control c in new Control[]{caption,summary,chart})c.Anchor=top.Anchor;
        chart.Resize+=(o,e)=>chart.Invalidate();
        tabs.TabPages.Add("월별 추이");tabs.TabPages.Add("수주별 청구 상세");
        month=Grid(tabs.TabPages[0],0,0,620,190,new[]{"월","청구수량","전년 동기","증감 수량"},new[]{120,155,155,150});
        detail=Grid(tabs.TabPages[1],0,0,620,190,new[]{"청구일","수주번호","청구수량","청구번호","순번","로봇 품번","수주 순번"},new[]{116,148,92,124,58,170,90});
        month.Dock=detail.Dock=DockStyle.Fill;
        foreach(var pair in new[]{rank,detail})pair.Columns[2].DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleRight;
        month.CellValueNeeded+=(o,e)=>{if(selected==null||e.RowIndex<0||e.RowIndex>=selected.Months.Count)return;var m=selected.Months[e.RowIndex];e.Value=new[]{m.Label,N(m.Qty),N(m.Prior),N(m.Qty-m.Prior)}[e.ColumnIndex];};
        detail.CellValueNeeded+=(o,e)=>{if(selected==null||e.RowIndex<0||e.RowIndex>=selected.Lines.Length)return;var l=selected.Lines[e.RowIndex];e.Value=new[]{l.Day.ToString("yyyy-MM-dd"),l.Order,N(l.Qty),l.Request,l.Seq,l.Robot,l.OrderLine}[e.ColumnIndex];};
        status=TextAt(this,"ERP를 실행한 뒤 조회하세요. ‘예시 조회’는 ERP에 연결하지 않습니다.",20,669,1160,30,10,true);
        var note=TextAt(this,"청구일 기준 · 불출량과 별도 · 등록 수량의 부호를 유지하며 취소 건은 별도로 제외하지 않습니다. 최근 1년 월평균은 총수량 ÷ 12입니다.",20,698,1160,26,9);
        note.ForeColor=Gray;note.Anchor=status.Anchor=AnchorStyles.Left|AnchorStyles.Bottom|AnchorStyles.Right;
        foreach(Control c in new Control[]{start,end,code,name,exact}){
            if(c is DateTimePicker)((DateTimePicker)c).ValueChanged+=(o,e)=>Changed();
            else if(c==exact)exact.CheckedChanged+=(o,e)=>Changed();else c.TextChanged+=(o,e)=>Changed();
        }
        try{if(File.Exists(config))folder=File.ReadAllText(config);}catch{}
        FormClosing+=(o,e)=>{if(busy&&e.CloseReason==CloseReason.UserClosing){e.Cancel=true;status.Text="처리 완료 후 닫아 주세요.";}}; 
    }
    void Preset(int i){
        var now=DateTime.Today;
        start.Value=i==0?now.AddDays(1).AddYears(-1):new DateTime(now.Year-(i==2?1:0),1,1);
        end.Value=i==2?new DateTime(now.Year-1,12,31):now;
    }
    void Choose(){
        using(var dlg=new FolderBrowserDialog{Description="PrimeXAR 또는 PrimeERP 설치 폴더 선택",ShowNewFolderButton=false,SelectedPath=folder}){
            if(dlg.ShowDialog(this)!=DialogResult.OK)return;
            folder=dlg.SelectedPath;Changed();
            try{Directory.CreateDirectory(Path.GetDirectoryName(config));File.WriteAllText(config,folder);status.Text="ERP 폴더를 저장했습니다. ERP 조회를 눌러 주세요.";}
            catch{status.Text="폴더를 선택했지만 다음 실행을 위해 저장하지 못했습니다.";}
        }
    }
    void Changed(){
        current=null;selected=null;rank.RowCount=0;parts.Clear();detail.RowCount=month.RowCount=0;
        summary.Text="";chart.Invalidate();save.Enabled=false;caption.Text="조회 대기";scope.Text="품목 순위";status.Text="조건이 변경됐습니다. 다시 조회하세요.";
    }
    void Lock(bool value){
        busy=value;UseWaitCursor=value;filters.Enabled=pick.Enabled=example.Enabled=!value;save.Enabled=!value&&selected!=null;
    }
    internal async Task LoadData(bool demo){
        if(busy)return;
        Changed();
        var f=new Filter{Start=start.Value.Date,End=end.Value.Date,Code=code.Text.Trim(),Name=name.Text.Trim(),Exact=exact.Checked,Demo=demo};
        if(f.Start>f.End||f.End>=f.Start.AddYears(3)){status.Text="시작일과 종료일을 확인하세요. 한 번에 최대 3년까지 조회합니다.";return;}
        Lock(true);source.Text=demo?"예시 데이터   ·   ERP 연결 안 함":"사업장 100   ·   ERP 읽기 전용";
        status.Text="청구현황과 전년 동기 자료를 조회하고 있습니다…";
        try{
            var result=await Task.Run(()=>Part.Summarize(f,demo?Source.Sample(f):Source.Read(f,folder)));
            parts=result;current=f;scope.Text="품목 순위   "+parts.Count.ToString("N0")+"개  ·  "+f.Caption;
            rank.RowCount=parts.Count;
            if(parts.Count>0){rank.CurrentCell=rank[0,0];rank.Rows[0].Selected=true;SelectPart(0);}
            else caption.Text="조회 내역 없음";
            status.Text=(demo?"[예시] ":"")+(parts.Count==0?"조건에 맞는 청구 내역이 없습니다.":"전년 동기  "+f.PriorStart.ToString("yyyy.MM.dd")+" ~ "+f.PriorEnd.ToString("yyyy.MM.dd")+"   ·   전년에만 청구된 품번도 포함합니다.   ·   단위와 부품 구분별로 집계합니다.");
        }catch(InvalidDataException ex){status.Text=ex.Message;}
        catch(SqlException ex){status.Text="ERP 조회 실패 ("+ex.Number+")  ·  사내망과 ERP 연결 권한, 조회 기간을 확인하세요.";}
        catch{status.Text="ERP 설정 또는 자료 형식을 확인하세요. 예시 데이터로 대체하지 않았습니다.";}
        finally{Lock(false);}
    }
    void SelectPart(int i){
        if(i<0||i>=parts.Count)return;
        var p=selected=parts[i];
        caption.Text=p.Info.Code+"   ·   "+p.Info.Name+"   /   "+p.Info.Type;
        summary.Text="   총 "+N(p.Total)+" "+p.Info.Unit+"     월평균("+p.Divisor+"개월) "+N(Math.Round(p.Average,2))+"     전년 "+N(p.Prior)+"     "+p.Change;
        month.RowCount=p.Months.Count;detail.RowCount=p.Lines.Length;
        foreach(var g in new[]{month,detail}){if(g.RowCount>0)g.FirstDisplayedScrollingRowIndex=0;g.Invalidate();}
        chart.Invalidate();tabs.TabPages[1].Text="수주별 청구 상세 ("+p.Lines.Length+")";
    }
    void PaintChart(object sender,PaintEventArgs e){
        if(selected==null)return;
        var ms=selected.Months;var g=e.Graphics;
        decimal high=Math.Max(1,ms.Max(m=>Math.Max(m.Qty,m.Prior))),low=Math.Min(0,ms.Min(m=>Math.Min(m.Qty,m.Prior)));
        float step=(chart.Width-30f)/ms.Count,scale=100f/(float)(high-low),zero=32+(float)high*scale;
        using(var blue=new SolidBrush(Blue))using(var faint=new SolidBrush(Color.FromArgb(157,180,208)))using(var font=new Font(Font.FontFamily,9)){
            g.DrawString("■ 조회 기간",font,blue,16,4);g.DrawString("■ 전년 동기",font,Brushes.SlateGray,120,4);
            g.DrawLine(Pens.LightSteelBlue,12,zero,chart.Width-12,zero);
            for(int i=0;i<ms.Count;i++){
                var m=ms[i];float x=15+step*(i+.5f),w=Math.Min(32,step*.36f);
                void Bar(decimal v,float left,Brush b){float h=(float)v*scale;g.FillRectangle(b,left,zero-Math.Max(h,0),w,Math.Abs(h));}
                Bar(m.Prior,x-w,faint);Bar(m.Qty,x,blue);
                if(i%Math.Max(1,(int)Math.Ceiling(35/step))==0)g.DrawString(m.Label.Substring(5)+"월",font,Brushes.SlateGray,x-14,137);
            }
        }
    }
    async void Export(){
        if(busy||selected==null)return;
        using(var dlg=new SaveFileDialog{Filter="Excel 통합 문서|*.xlsx",DefaultExt="xlsx",FileName=(current.Demo?"예시_":"")+"청구통계_"+current.Start.ToString("yyyyMMdd")+"_"+current.End.ToString("yyyyMMdd")+".xlsx"}){
            if(dlg.ShowDialog(this)!=DialogResult.OK)return;
            var p=selected;var path=dlg.FileName;
            if(!path.EndsWith(".xlsx",StringComparison.OrdinalIgnoreCase)){status.Text="파일 이름 끝에 .xlsx를 붙여 주세요.";return;}
            Lock(true);status.Text="엑셀 저장 중…";
            try{await Task.Run(()=>Workbook.Save(path,current,parts,p));status.Text="엑셀 저장 완료   ·   전체 순위 / "+p.Info.Code+" 월별 / 전체 청구 상세";}
            catch{status.Text="저장 실패 · 파일이 열려 있는지 또는 폴더에 쓰기 권한이 있는지 확인하세요.";}
            finally{Lock(false);}
        }
    }
}}
