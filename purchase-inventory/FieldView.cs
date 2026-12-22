using System;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Collections.Generic;
using System.Windows.Forms;
using System.Threading.Tasks;
using System.Globalization;

namespace PurchaseInventory {
 internal sealed partial class MainForm {
    readonly Button fieldButton;
    void ShowField(){
        if(busy||dialogOpen)return;
        if(shownSource=="" || sampleMode!=(shownSource==SampleCatalog.DemoSource)){
            MessageBox.Show(this,"먼저 ERP 폴더에서 설치 위치를 선택하고 동기화하세요.","청구현황");return;
        }
        dialogOpen=true;
        try{using(var w=new FieldWindow(this))w.ShowDialog(this);}
        finally{dialogOpen=false;UpdateControls();if(!sampleMode)Synchronize(false);}
    }
    internal sealed class FieldWindow:Form {
        readonly MainForm app;
        readonly string source,folder;
        readonly bool sample;
        readonly TextBox search,worker;
        readonly ComboBox orders;
        readonly Label message,title;
        readonly Button issue,back,commit,history,find,close;
        readonly DataGridView grid;
        readonly CheckBox opening;
        bool writing,returning,updating;
        List<Claim> claims=new List<Claim>();
        string order="",project="";
        Dictionary<string,CountRecord> rows=EmptyCounts();
        internal FieldWindow(MainForm owner){
            app=owner;sample=app.sampleMode;source=app.shownSource;folder=app.folder;
            Text="수주별 불출·반납"+(sample?" · 예시 모드":"");
            StartPosition=FormStartPosition.CenterParent;Font=app.Font;BackColor=Canvas;
            ClientSize=new Size(1020,612);MinimumSize=new Size(930,510);AutoScaleMode=AutoScaleMode.Dpi;
            var top=new Panel{Dock=DockStyle.Top,Height=56,BackColor=Navy};Controls.Add(top);
            app.Label(top,"수주별 불출·반납",16,6,275,43,15,true,Color.White);
            app.Label(top,sample?"예시 모드  ·  ERP 연결 안 함":"설계관리  ›  청구현황    ·    사업장 100    ·    ERP 읽기 전용",288,10,580,34,10,false,Color.FromArgb(185,233,232));
            close=app.Btn(top,"닫기",910,10,94,Close);close.Anchor=AnchorStyles.Top|AnchorStyles.Right;CancelButton=close;
            app.Label(this,"수주번호 · 프로젝트명 · 청구번호",16,61,312,26,9,true,Ink);
            search=new TextBox{Location=new Point(16,90),Width=260,MaxLength=120,AccessibleName="수주 검색"};
            Controls.Add(search);find=app.Btn(this,"조회",283,85,68,()=>Fetch(true),true);
            search.KeyDown+=(s,e)=>{if(e.KeyCode==Keys.Enter){e.SuppressKeyPress=true;Fetch(true);}};
            app.Label(this,"수주 선택    ·    최근 청구순 최대 100건",367,61,505,26,9,true,Ink);
            orders=new ComboBox{Location=new Point(367,89),Width=637,DropDownStyle=ComboBoxStyle.DropDownList,
                AccessibleName="수주 선택",Anchor=AnchorStyles.Left|AnchorStyles.Top|AnchorStyles.Right};
            Controls.Add(orders);orders.SelectionChangeCommitted+=(s,e)=>Fetch(false);
            issue=app.Btn(this,"현장 불출",16,131,125,()=>Switch(false));
            back=app.Btn(this,"창고 반납",146,131,125,()=>Switch(true));
            opening=new CheckBox{Text="이미 불출한 수량 등록",Location=new Point(285,132),Size=new Size(195,33),ForeColor=Ink};
            Controls.Add(opening);opening.CheckedChanged+=(s,e)=>{if(!updating)Fill();};
            title=app.Label(this,"",486,131,365,34,9,true,Ink);title.Anchor=AnchorStyles.Left|AnchorStyles.Right|AnchorStyles.Top;
            history=app.Btn(this,"이동 내역",872,131,132,ShowLog);history.Anchor=AnchorStyles.Right|AnchorStyles.Top;
            grid=Table(16,176,988,302);Controls.Add(grid);
            grid.Columns.Add(new DataGridViewCheckBoxColumn{Name="choose",HeaderText="선택",Width=50,SortMode=DataGridViewColumnSortMode.NotSortable});
            foreach(var s in new[]{"청구번호","수주행 / 로봇","품번","품명","청구","미불출","창고","현장","처리 수량","확인 사항"})
                grid.Columns.Add(new DataGridViewTextBoxColumn{HeaderText=s,ReadOnly=s!="처리 수량",SortMode=DataGridViewColumnSortMode.NotSortable});
            int[] width={49,90,113,140,117,63,66,63,63,89,126};
            for(int i=0;i<width.Length;i++){
                var c=grid.Columns[i];c.Width=width[i];c.MinimumWidth=Math.Min(width[i],i==3?105:i==4?84:i==2?86:60);
                c.FillWeight=width[i];c.AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill;
                if(i>=5 && i<=9)c.DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleRight;
            }
            grid.Columns[8].DefaultCellStyle.BackColor=Color.FromArgb(221,246,240);
            grid.Columns[9].DefaultCellStyle.BackColor=Color.FromArgb(255,244,192);
            grid.Columns[10].DefaultCellStyle.ForeColor=Color.Firebrick;
            grid.CurrentCellDirtyStateChanged+=(s,e)=>{if(grid.IsCurrentCellDirty && grid.CurrentCell is DataGridViewCheckBoxCell)grid.CommitEdit(DataGridViewDataErrorContexts.Commit);};
            grid.CellValueChanged+=(s,e)=>{if(!updating && e.RowIndex>=0){
                if(e.ColumnIndex==9&&!grid.Rows[e.RowIndex].ReadOnly)grid[0,e.RowIndex].Value=true;
                Preview();
            }};
            grid.CellDoubleClick+=(s,e)=>{if(e.RowIndex>=0 && e.ColumnIndex>0 && e.ColumnIndex!=9 && !grid.Rows[e.RowIndex].ReadOnly)
                grid[0,e.RowIndex].Value=!Equals(grid[0,e.RowIndex].Value,true);};
            var bottom=AnchorStyles.Bottom|AnchorStyles.Left;
            var workerLabel=app.Label(this,"작업자",16,489,63,32,10,true,Ink);workerLabel.Anchor=bottom;
            worker=new TextBox{Location=new Point(83,493),Width=165,MaxLength=64,Anchor=bottom,AccessibleName="수령 또는 반납 작업자"};Controls.Add(worker);
            var hint=app.Label(this,"창고와 현장 간 이동은 실재고를 변경하지 않습니다.",262,486,545,41,9,false,Muted);
            hint.Anchor=bottom|AnchorStyles.Right;
            commit=app.Btn(this,"불출 확인",823,488,181,Confirm,true);commit.Anchor=AnchorStyles.Right|AnchorStyles.Bottom;
            message=app.Label(this,"",16,529,988,68,10,true,Teal);message.Anchor=bottom|AnchorStyles.Right;
            FormClosing+=(s,e)=>{if(writing)e.Cancel=true;};
            Shown+=(s,e)=>Fetch(true);
        }
        DataGridView Table(int x,int y,int width,int height){
            var t=new DataGridView{Location=new Point(x,y),Size=new Size(width,height),BackgroundColor=Color.White,RowHeadersVisible=false,
                AllowUserToAddRows=false,AllowUserToDeleteRows=false,AllowUserToResizeRows=false,MultiSelect=false,
                Anchor=AnchorStyles.Top|AnchorStyles.Left|AnchorStyles.Right|AnchorStyles.Bottom,EnableHeadersVisualStyles=false,
                SelectionMode=DataGridViewSelectionMode.FullRowSelect,ColumnHeadersHeight=37,GridColor=Color.FromArgb(215,226,238)};
            t.RowTemplate.Height=36;t.ColumnHeadersDefaultCellStyle.BackColor=Pale;t.ColumnHeadersDefaultCellStyle.ForeColor=Navy;
            t.DefaultCellStyle.ForeColor=Ink;t.DefaultCellStyle.SelectionBackColor=Color.FromArgb(201,227,250);t.DefaultCellStyle.SelectionForeColor=Navy;
            return t;
        }
        void Say(string s,bool bad=false){message.ForeColor=bad?Color.Firebrick:Teal;message.Text=s;}
        void Lock(bool v){writing=v;grid.Enabled=search.Enabled=find.Enabled=close.Enabled=worker.Enabled=opening.Enabled=issue.Enabled=back.Enabled=!v;
            orders.Enabled=!v&&orders.Items.Count>0;history.Enabled=!v&&order!="";commit.Enabled=false;}
        ICatalog OpenChecked(){
            var db=app.Open(sample,folder);
            if(db.SourceKey!=source){db.Dispose();throw new InvalidDataException("연결 ERP가 변경됐습니다. 메인에서 다시 조회하세요.");}
            return db;
        }
        string[][] choices=new string[0][];
        async void Fetch(bool searchOrders,string notice=""){
            if(writing)return;
            Lock(true);Say("ERP 청구현황 조회 중…");title.Text="";
            int index=orders.SelectedIndex;string term=search.Text.Trim(),prior=order;
            order="";claims.Clear();updating=true;grid.Rows.Clear();updating=false;
            if(searchOrders){choices=new string[0][];orders.Items.Clear();}
            try{
                if(searchOrders){
                    choices=await Task.Run(()=>{using(var db=OpenChecked())return ((IClaims)db).Orders(term).Take(100).ToArray();});
                    foreach(var c in choices)orders.Items.Add(c[0]+"    ·    "+c[1]+"    ·    "+c[2]);
                    index=Math.Max(0,Array.FindIndex(choices,c=>c[0]==prior));
                    if(choices.Length==0){Say("검색한 청구현황이 없습니다. 수주번호나 프로젝트명을 확인하세요.");return;}
                    orders.SelectedIndex=index;
                }
                if(index<0 || index>=choices.Length)return;
                string target=choices[index][0];project=choices[index][1];
                var store=app.Store(source);
                var lines=await Task.Run(()=>{
                    using(var db=OpenChecked()){
                        rows=store.Refresh(db);
                        var list=((IClaims)db).ClaimsFor(target);
                        return list;
                    }
                });
                order=target;claims=lines;foreach(var c in claims)c.Project=project;
                app.counts=rows;app.waiting=store.PendingOrders();app.minimums=store.Minimums;app.RecountFavorites();app.RefreshView(null);
                Lock(false);Fill();
                if(notice!="")Say(notice);
                else if(app.waiting.Any(v=>v.StartsWith(order+" · "))) Say("납품 확인 필요 · 메인에서 ‘납품 확인 필요’를 눌러 세부 내역을 확인하세요.",true);
            }catch(Exception e){Say((notice!=""?notice+" · ":"")+"조회 실패 · "+ErrorSummary(e),true);}
            finally{if(writing)Lock(false);}
        }
        CountRecord Row(Claim c)=>rows.TryGetValue(InventoryStore.Key(shownSite.Code,c.Code),out var row)?row:null;
        void Switch(bool backMode){
            if(writing)return;
            returning=backMode;updating=true;opening.Checked=false;updating=false;Fill();
        }
        void Fill(){
            updating=true;
            try{
                issue.BackColor=returning?Pale:Teal;issue.ForeColor=returning?Ink:Color.White;
                back.BackColor=returning?Teal:Pale;back.ForeColor=returning?Color.White:Ink;
                opening.Visible=!returning;
                commit.Text=returning?"반납 확인":opening.Checked?"기존 불출 등록":"불출 확인";
                grid.Columns[9].HeaderText=returning?"반납 수량":"불출 수량";
                grid.Rows.Clear();
                grid.SuspendLayout();
                foreach(var c in claims){
                    var r=Row(c);decimal here=r?.Here(c.Id)??0;
                    if(returning && here==0)continue;
                    var max=InventoryStore.Room(c,r,returning);
                    var left=c.PartsSent.HasValue?Math.Max(0,c.Qty-c.PartsSent.Value-here):0;
                    var prior=r?.FieldLog.LastOrDefault(f=>f.Id==c.Id);
                    bool old=r!=null&&prior==null&&r.History.Where(h=>h.Order==order).Sum(h=>h.Qty)>0;
                    string reason=r==null?"실사 미등록":old?"기존 납품 차감":!c.PartsSent.HasValue?"소요량 확인":
                        prior!=null&&(prior.Requirement!=c.Qty||prior.Ordered!=c.Ordered||prior.InitialSent+prior.Used!=c.PartsSent.Value)?"납품 확인":
                        opening.Checked&&prior!=null?"이미 등록":!returning&&!String.Equals(c.Unit,r.Item.Unit,StringComparison.OrdinalIgnoreCase)?"단위 확인":
                        max<=0?(left==0?"불출 완료":"창고 부족"):"";
                    int i=grid.Rows.Add(false,c.Request+" / "+c.Seq,c.Line+" · "+c.Product,c.Code,c.Name,Q(c.Qty),c.PartsSent.HasValue?Q(left):"확인",r==null?"—":Q(r.InWarehouse),Q(here),
                        reason==""?Q(max):"",reason);
                    var gr=grid.Rows[i];gr.Tag=c;
                    gr.Cells[1].ToolTipText="청구일 "+c.Date+" · "+c.Request+" / "+c.Seq;
                    gr.Cells[8].ToolTipText="이 수주 청구행의 현장 잔량";
                    if(reason!=""){gr.ReadOnly=true;gr.DefaultCellStyle.ForeColor=Muted;}
                }
                title.Text=order+" · "+grid.Rows.Count+"행  /  처리 가능 "+grid.Rows.Cast<DataGridViewRow>().Count(r=>!r.ReadOnly)+"행";
                grid.ClearSelection();
            }finally{grid.ResumeLayout();updating=false;}
            Preview();
        }
        List<FieldEdit> Plan(){
            var edits=new List<FieldEdit>();
            foreach(DataGridViewRow gr in grid.Rows){
                if(!Equals(gr.Cells[0].Value,true))continue;
                var c=(Claim)gr.Tag;var row=Row(c);
                string raw=Convert.ToString(gr.Cells[9].Value).Trim();
                if(gr.ReadOnly || !System.Text.RegularExpressions.Regex.IsMatch(raw,@"^(?:[0-9]+|[0-9]{1,3}(?:,[0-9]{3})+)(?:\.[0-9]{1,6})?$") ||
                   !Decimal.TryParse(raw,NumberStyles.Number,CultureInfo.InvariantCulture,out var q)||q<=0||q>InventoryStore.Room(c,row,returning)
                   ||(c.Unit.Equals("EA",StringComparison.OrdinalIgnoreCase)&&q!=Decimal.Truncate(q)))
                    throw new InvalidDataException(c.Code+" · 수량을 확인하세요. 최대 "+Q(InventoryStore.Room(c,row,returning)));
                edits.Add(new FieldEdit{Claim=c,Qty=q,Version=Warehouse.Version(row)});
            }
            if(!returning)foreach(var g in edits.GroupBy(e=>Row(e.Claim)))
                if(g.Sum(e=>e.Qty)>g.Key.InWarehouse)throw new InvalidDataException(g.Key.Item.Code+" · 선택한 수량 합계가 창고재고보다 많습니다.");
            return edits;
        }
        void Preview(){
            if(updating || writing)return;
            commit.Enabled=false;
            try{
                var edits=Plan();if(edits.Count==0){
                    Say(grid.Rows.Count==0?(returning?"이 수주에 반납 가능한 현장재고가 없습니다.":"청구 부품이 없습니다."):
                        opening.Checked?"실재고에 이미 포함된 수량만 현장으로 구분합니다. 이전 수기 차감분은 중복 등록하지 마세요.":
                        "처리할 부품을 체크하고 수량을 입력하세요.  ·  현장은 선택한 수주의 잔량입니다.");return;
                }
                var e=edits.First();var r=Row(e.Claim);var qty=edits.Where(x=>Row(x.Claim)==r).Sum(x=>x.Qty)*(returning?-1:1);
                Say(edits.Count+"행 선택   ·   "+e.Claim.Code+"   창고 "+Q(r.InWarehouse)+" → "+Q(r.InWarehouse-qty)+"   /   현장 전체 "+Q(r.FieldQty)+" → "+Q(r.FieldQty+qty)+"   /   실재고 "+Q(r.Managed)+" 유지");
                commit.Enabled=true;
            }catch(InvalidDataException e){Say(e.Message,true);}
        }
        void Confirm(){
            if(writing||!grid.EndEdit())return;
            List<FieldEdit> edits;
            try{edits=Plan();}catch(Exception e){Say(ErrorSummary(e),true);return;}
            if(edits.Count==0)return;
            string person=worker.Text.Trim();
            if(person==""){Say("수령 또는 반납 작업자를 입력하세요.",true);worker.Focus();return;}
            var admin=app.Admin;
            if(!admin.Configured){Say("먼저 메인 ‘비밀번호 설정’에서 관리자 비밀번호를 설정하세요.",true);return;}
            string label=returning?"반납":opening.Checked?"기존 불출 등록":"불출";
            bool done=false,initial=opening.Checked;
            app.StockDialog("수주별 "+label,388,w=>{
                app.Label(w,order+"  ·  "+person+"  ·  "+edits.Count+"행",20,10,466,35,11,true,Navy);
                w.Controls.Add(new TextBox{ReadOnly=true,Multiline=true,ScrollBars=ScrollBars.Vertical,Location=new Point(20,52),Size=new Size(464,116),
                    Lines=edits.Select(x=>x.Claim.Request+" / "+x.Claim.Seq+"   "+x.Claim.Code+"   "+Q(x.Qty)+" "+x.Claim.Unit).ToArray()});
                app.Label(w,returning?"현장 → 창고  ·  실재고 유지":"창고 → 현장  ·  실재고 유지",20,172,462,34,10,true,Teal);
                var pw=app.Field(w,"관리자 비밀번호",220,true);
                app.Submit(w,label+" 확정",()=>{
                    var secret=pw.Text;
                    return ()=>{
                        using(var db=OpenChecked()){
                            var fresh=app.Store(source).MoveField(db,order,edits,returning,person,admin,secret,initial);
                            return ()=>{done=true;rows=fresh;app.counts=fresh;};
                        }
                    };
                });
            },this);
            if(done){
                updating=true;opening.Checked=false;updating=false;
                app.RefreshView(null);
                Fetch(false,order+"  ·  "+edits.Count+"행 "+label+" 완료");
            }
        }
        void ShowLog(){
            using(var w=new Form{Text="수주별 이동 내역 · "+order,Font=Font,ClientSize=new Size(905,420),StartPosition=FormStartPosition.CenterParent}){
                var t=Table(10,10,885,349);w.Controls.Add(t);t.ReadOnly=true;
                foreach(var name in new[]{"처리 일시","구분","작업자","청구번호","품번","수량","현장 증감","프로젝트"})t.Columns.Add(name,name);
                t.Columns[0].Width=148;t.Columns[4].Width=153;
                foreach(var pair in rows.Values.SelectMany(r=>r.FieldLog.Where(f=>f.Order==order).Select(f=>new{r,f})).OrderByDescending(p=>p.f.At)){
                    var f=pair.f;t.Rows.Add(f.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss"),f.Kind,f.Worker,f.Request,pair.r.Item.Code,Q(Math.Abs(f.Change)),Q(f.Change),f.Project);
                }
                w.CancelButton=app.Btn(w,"닫기",788,371,106,w.Close);((Button)w.CancelButton).Anchor=AnchorStyles.Right|AnchorStyles.Bottom;
                w.ShowDialog(this);
            }
        }
    }
 }
}
