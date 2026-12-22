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
    readonly System.Diagnostics.Stopwatch fieldReturn=new System.Diagnostics.Stopwatch();
    void ShowField(){
        if(busy||dialogOpen)return;
        if(shownSource=="" || sampleMode!=(shownSource==SampleCatalog.DemoSource)){
            MessageBox.Show(this,"먼저 ERP 폴더에서 설치 위치를 선택하고 동기화하세요.","청구현황");return;
        }
        dialogOpen=true;
        try{using(var w=new FieldWindow(this))w.ShowDialog(this);}
        // The normal movement timer resumes when the dialog closes.
        finally{fieldReturn.Restart();dialogOpen=false;UpdateControls();}
    }
    internal sealed class FieldWindow:Form {
        readonly MainForm app;
        readonly string source,folder;
        readonly bool sample;
        readonly TextBox search;
        readonly Label orderNumber,projectName;
        readonly Label message,title,hint;
        readonly Button candidates,issue,back,after,commit,history,find,close,manage;
        readonly DataGridView grid;
        readonly CheckBox opening;
        bool writing,returning,updating,late;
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
            app.Label(top,sample?"예시 모드  ·  ERP 연결 안 함":"청구현황  ·  ERP 읽기 전용",260,10,254,34,10,false,Color.FromArgb(185,233,232));
            candidates=app.Btn(top,"사후 불출 후보",610,10,146,ShowCandidates,true);
            candidates.Anchor=AnchorStyles.Top|AnchorStyles.Right;
            manage=app.Btn(top,"제외 품명 관리",764,10,138,EditExclusions);
            manage.Anchor=AnchorStyles.Top|AnchorStyles.Right;
            close=app.Btn(top,"닫기",910,10,94,Close);close.Anchor=AnchorStyles.Top|AnchorStyles.Right;CancelButton=close;
            app.Label(this,"수주번호 · 프로젝트명 · 청구번호",16,61,260,26,9,true,Ink);
            search=new TextBox{Location=new Point(16,90),Width=260,MaxLength=120,AccessibleName="수주 검색"};
            Controls.Add(search);find=app.Btn(this,"조회",283,85,68,()=>Fetch(),true);
            search.KeyDown+=(s,e)=>{if(e.KeyCode==Keys.Enter){e.SuppressKeyPress=true;Fetch();}};
            app.Label(this,"수주번호",367,61,172,25,9,true,Ink);
            app.Label(this,"프로젝트명",549,61,250,25,9,true,Ink);
            orderNumber=app.Label(this,"",367,87,172,32,11,true,Blue);
            projectName=app.Label(this,"",549,87,455,32,11,true,Navy);
            orderNumber.AccessibleName="조회한 수주번호";
            projectName.AccessibleName="조회한 프로젝트명";
            orderNumber.BackColor=Pale;projectName.BackColor=Color.White;
            orderNumber.Padding=projectName.Padding=new Padding(8,0,6,0);
            orderNumber.UseMnemonic=projectName.UseMnemonic=false;
            projectName.Anchor=AnchorStyles.Left|AnchorStyles.Top|AnchorStyles.Right;
            issue=app.Btn(this,"현장 불출",16,131,125,()=>Switch(false));
            back=app.Btn(this,"창고 반납",146,131,125,()=>Switch(true));
            after=app.Btn(this,"사후 불출 등록",276,131,142,()=>Switch(false,true));
            opening=new CheckBox{Text="이미 불출한 수량 등록",Location=new Point(430,132),Size=new Size(176,33),ForeColor=Ink};
            Controls.Add(opening);opening.CheckedChanged+=(s,e)=>{if(!updating)Fill();};
            title=app.Label(this,"",610,131,253,34,9,true,Ink);title.Anchor=AnchorStyles.Left|AnchorStyles.Right|AnchorStyles.Top;
            history=app.Btn(this,"이동 내역",872,131,132,ShowLog);history.Anchor=AnchorStyles.Right|AnchorStyles.Top;
            grid=Table(16,176,988,302);Controls.Add(grid);
            var check=new DataGridViewCheckBoxColumn{Name="issue",ReadOnly=true,HeaderCell=issueHeader,HeaderText="선택",
                AutoSizeMode=DataGridViewAutoSizeColumnMode.None,Width=44,MinimumWidth=38,
                Resizable=DataGridViewTriState.False,SortMode=DataGridViewColumnSortMode.NotSortable};
            check.DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleCenter;
            grid.Columns.Add(check);
            // Use the entire checkbox cell as a hit target, as in the main inventory list.
            grid.MouseDown+=(s,e)=>{
                if(e.Button!=MouseButtons.Left)return;
                var hit=grid.HitTest(e.X,e.Y);
                // Count rapid repeated presses too, but leave the resize handles alone.
                if(hit.Type==DataGridViewHitTestType.ColumnHeader && hit.ColumnIndex>CheckColumn){
                    var bounds=grid.GetCellDisplayRectangle(hit.ColumnIndex,-1,false);
                    if(e.X>bounds.Left+3 && e.X<bounds.Right-4)SortFieldRows(hit.ColumnIndex);
                    return;
                }
                if(returning || hit.ColumnIndex!=CheckColumn)return;
                if(hit.Type==DataGridViewHitTestType.ColumnHeader)ToggleEligible();
                else if(hit.RowIndex>=0)ToggleRow(grid.Rows[hit.RowIndex]);
            };
            grid.KeyDown+=(s,e)=>{
                if(e.KeyCode!=Keys.Space || grid.CurrentCell?.ColumnIndex!=CheckColumn)return;
                e.SuppressKeyPress=true;
                ToggleRow(grid.CurrentRow);
            };
            string[] headers={"품번","품명","청구수량","불출수량","창고","현장","실재고"};
            int[] weights={240,227,105,115,95,95,103};
            grid.ColumnHeadersDefaultCellStyle.WrapMode=DataGridViewTriState.False;
            for(int i=0;i<headers.Length;i++){
                var c=new DataGridViewTextBoxColumn{HeaderText=headers[i],ReadOnly=i+1!=QuantityColumn,
                    MinimumWidth=i==0?161:i==1?125:i==2||i==3?91:73,FillWeight=weights[i],
                    AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill,SortMode=DataGridViewColumnSortMode.Programmatic};
                if(i>=2){
                    c.DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleRight;
                    c.HeaderCell.Style.Alignment=DataGridViewContentAlignment.MiddleCenter;
                    c.DefaultCellStyle.Padding=new Padding(0,0,5,0);
                }
                grid.Columns.Add(c);
            }
            grid.Columns[6].DefaultCellStyle.BackColor=Color.FromArgb(221,246,240);
            grid.Columns[7].DefaultCellStyle.ForeColor=Teal;
            grid.Columns[QuantityColumn].DefaultCellStyle.BackColor=Color.FromArgb(255,244,192);
            grid.Columns[QuantityColumn].DefaultCellStyle.SelectionBackColor=Color.FromArgb(255,229,137);
            grid.EditMode=DataGridViewEditMode.EditOnEnter;
            // A user can click Confirm straight from the first typed quantity.
            // Confirm ends the edit and reruns the same validation before showing totals.
            grid.CurrentCellDirtyStateChanged+=(s,e)=>{
                if(late && !updating && !writing && grid.IsCurrentCellDirty && grid.CurrentCell?.ColumnIndex==QuantityColumn)
                    commit.Enabled=true;
            };
            grid.CellValueChanged+=(s,e)=>{
                if(updating||e.RowIndex<0)return;
                if(late && e.ColumnIndex==QuantityColumn && !grid.Rows[e.RowIndex].ReadOnly)
                    grid.Rows[e.RowIndex].Cells[CheckColumn].Value=!String.IsNullOrWhiteSpace(Convert.ToString(grid.Rows[e.RowIndex].Cells[QuantityColumn].Value));
                if(e.ColumnIndex==CheckColumn)UpdateChecks();
                if(e.ColumnIndex==CheckColumn||e.ColumnIndex==QuantityColumn)Preview();
            };
            grid.CellEnter+=(s,e)=>{if(!updating && e.RowIndex>=0)Preview(grid.Rows[e.RowIndex]);};
            grid.CellDoubleClick+=(s,e)=>{
                if(e.RowIndex<0 || e.ColumnIndex<1 || e.ColumnIndex>2)return;
                var gr=grid.Rows[e.RowIndex];
                if(gr.ReadOnly)return;
                var cell=gr.Cells[QuantityColumn];
                cell.Value=returning && !String.IsNullOrWhiteSpace(Convert.ToString(cell.Value))?"":Q(((PartGroup)gr.Tag).Maximum);
            };
            var bottom=AnchorStyles.Bottom|AnchorStyles.Left;
            hint=app.Label(this,"V1 · V2 · V3 품번만 표시  /  체크한 품목만 불출합니다.",16,486,785,41,9,false,Muted);
            hint.Anchor=bottom|AnchorStyles.Right;
            commit=app.Btn(this,"불출 확인",823,488,181,Confirm,true);commit.Anchor=AnchorStyles.Right|AnchorStyles.Bottom;
            message=app.Label(this,"",16,529,988,68,10,true,Teal);message.Anchor=bottom|AnchorStyles.Right;
            FormClosed+=(s,e)=>closed=true;
            search.TextChanged+=(s,e)=>{if(!writing){if(selectedWindow!=null)late=false;ClearResult();}};
            ClearResult();
            Shown+=(s,e)=>search.Focus();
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
        void Lock(bool v){
            writing=v;
            search.Enabled=find.Enabled=manage.Enabled=candidates.Enabled=!v;
            grid.Enabled=opening.Enabled=after.Enabled=issue.Enabled=back.Enabled=history.Enabled=!v && order!="";
            commit.Enabled=false;
        }
        void ClearResult(){
            order=project=orderNumber.Text=projectName.Text=title.Text="";
            claims.Clear();selectedWindow=null;
            updating=true;
            try{
                grid.Rows.Clear();
                opening.Checked=false;
                commit.Text=returning?"반납 확인":late?"사후 불출 확인":"불출 확인";
                issueHeader.UpdateState(false,0,0);
            }finally{updating=false;}
            Lock(false);
            Say("수주번호, 프로젝트명 또는 청구번호를 입력하고 조회하세요.");
        }
        ICatalog OpenChecked(){
            var db=app.Open(sample,folder);
            if(db.SourceKey!=source){db.Dispose();throw new InvalidDataException("연결 ERP가 변경됐습니다. 메인에서 다시 조회하세요.");}
            return db;
        }
        internal static string ProjectCaption(string client,string name){
            client=(client??"").Trim();
            name=(name??"").Trim();
            if(client=="" || name.StartsWith(client,StringComparison.OrdinalIgnoreCase))return name;
            return name==""?client:client+" "+name;
        }
        internal sealed class Candidate {
            internal string Order,Day,Project;
            internal int Parts,Review;
            internal bool FirstShip;
        }
        internal static List<Candidate> Candidates(ICatalog db,InventoryStore store,ShipmentWindow range){
            // Both catalog and stock access are read-only until the operator opens an order.
            var rows=store.Load();
            var hidden=store.ReadFieldExclusions();
            var result=new List<Candidate>();
            var codes=rows.Values.Where(r=>r.Site.Code==PurchaseInventory.Site.Alpha.Code &&
                ListedPart(new Claim{Code=r.Item.Code}) && !hidden.Contains(InventoryStore.CleanPartName(r.Item.Name)))
                .Select(r=>r.Item.Code).ToArray();
            foreach(var orderGroup in range.Read(db,tracked:codes).Where(ListedPart).GroupBy(c=>c.Order,StringComparer.OrdinalIgnoreCase)){
                var hit=new Candidate{Order=orderGroup.Key,Day=""};
                foreach(var part in orderGroup.GroupBy(c=>c.ItemId,StringComparer.OrdinalIgnoreCase)){
                    var first=part.First();
                    if(hidden.Contains(InventoryStore.CleanPartName(first.Name)) ||
                       !rows.TryGetValue(InventoryStore.Key(PurchaseInventory.Site.Alpha.Code,part.Key),out var row) ||
                       InventoryStore.LegacyDebit(row,first.Order))continue;
                    bool pending=false,review=false;
                    foreach(var c in part){
                        var reason=InventoryStore.LateLimit(c,row,out var capacity,out var due);
                        if(range.Unshipped){
                            if(reason==null && capacity<=0)continue;
                            if(reason=="동기화 필요" && due>=0 && due<=row.Here(c.Id)){
                                if(c.Qty<=c.PartsSent.Value+row.Here(c.Id)-due)continue;
                                reason=null;
                            }
                            if(reason=="납품분 우선")hit.FirstShip=true;
                        }else{
                            if(reason=="동기화 필요" && due>=0 && due<=row.Here(c.Id))continue;
                            if(reason==null && due==0)continue;
                        }
                        if(reason!=null || row.InWarehouse<=0)review=true;
                        pending=true;
                        string date=ReceiptReport.Day(c.RangeDay);
                        if(String.CompareOrdinal(date,hit.Day)>0)hit.Day=date;
                    }
                    if(pending){hit.Parts++;if(review)hit.Review++;}
                }
                if(hit.Parts>0)result.Add(hit);
            }
            var names=db.OrderNames(PurchaseInventory.Site.Alpha.Code,result.Select(r=>r.Order).ToArray());
            foreach(var row in result){
                if(names.TryGetValue(row.Order,out var detail))
                    row.Project=ProjectCaption(detail.EndCustomer=="—"?"":detail.EndCustomer,detail.Project=="—"?"":detail.Project);
                if(String.IsNullOrEmpty(row.Project))row.Project="—";
            }
            return result.OrderByDescending(r=>r.Day).ThenBy(r=>r.Order).ToList();
        }
        ShipmentWindow selectedWindow,lastWindow;
        bool IsOpenClaim=>selectedWindow!=null && selectedWindow.Unshipped;
        void ShowCandidates(){
            if(writing)return;
            string selected=null;
            using(var w=new Form{Text="사후 불출 후보 조회",Font=Font,BackColor=Canvas,ClientSize=new Size(852,552),
                MinimumSize=new Size(790,458),StartPosition=FormStartPosition.CenterParent,AutoScaleMode=AutoScaleMode.Dpi}){
                var top=new Panel{Dock=DockStyle.Top,Height=52,BackColor=Navy};
                w.Controls.Add(top);
                app.Label(top,"사후 불출 후보",16,6,220,40,14,true,Color.White);
                var basis=app.Label(top,"",215,6,533,40,10,false,Color.White);
                bool unshipped=lastWindow?.Unshipped??false;
                var shippedTab=app.Btn(w,"납품완료",16,64,137,()=>{});
                var openTab=app.Btn(w,"미납품",160,64,137,()=>{});
                var description=app.Label(w,"",312,63,515,37,9,true,Navy);
                description.Anchor=AnchorStyles.Left|AnchorStyles.Right|AnchorStyles.Top;
                DateTimePicker date(int left,DateTime value,string label){
                    var d=new DateTimePicker{Location=new Point(left,117),Width=143,Format=DateTimePickerFormat.Custom,
                        CustomFormat="yyyy-MM-dd",Value=value,AccessibleName=label};
                    w.Controls.Add(d);return d;
                }
                app.Label(w,"시작일",16,113,62,32,10,true,Ink);
                var from=date(80,lastWindow?.From??DateTime.Today,"시작일");
                app.Label(w,"종료일",240,113,62,32,10,true,Ink);
                var until=date(302,lastWindow?.To??DateTime.Today,"종료일");
                var status=app.Label(w,"휴가 기간을 선택한 뒤 조회하세요. 조회만으로 재고가 바뀌지 않습니다.",16,154,816,34,10,false,Teal);
                status.Anchor=AnchorStyles.Left|AnchorStyles.Right|AnchorStyles.Top;
                var table=Table(16,195,820,282);table.ReadOnly=true;table.AccessibleName="사후 불출 후보";
                w.Controls.Add(table);
                foreach(var name in new[]{"최근 납품일","수주번호","고객 · 프로젝트","후보 품목","상태"}){
                    int i=table.Columns.Add(name,name);
                    table.Columns[i].Width=new[]{116,139,252,94,124}[i];
                    table.Columns[i].SortMode=DataGridViewColumnSortMode.NotSortable;
                }
                table.Columns[2].AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill;
                table.Columns[3].DefaultCellStyle.ForeColor=Blue;
                var bottom=AnchorStyles.Bottom|AnchorStyles.Right;
                var closeList=app.Btn(w,"닫기",731,497,105,w.Close);
                closeList.Anchor=bottom;w.CancelButton=closeList;
                var open=app.Btn(w,"선택 수주 열기",564,497,159,()=>{
                    if(table.CurrentRow?.Tag is Candidate hit){selected=hit.Order;w.Close();}
                },true);
                open.Enabled=false;open.Anchor=bottom;
                var note=app.Label(w,"실제 불출 여부는 현장 기록과 대조하세요.",16,496,485,36,9,false,Muted);
                note.Anchor=AnchorStyles.Left|AnchorStyles.Bottom;
                table.CellDoubleClick+=(s,e)=>{if(e.RowIndex>=0)open.PerformClick();};
                Button run=null;
                var filter=new TextBox{Location=new Point(601,117),Width=235,AccessibleName="수주번호 또는 프로젝트 검색",
                    Anchor=AnchorStyles.Top|AnchorStyles.Right};
                w.Controls.Add(filter);
                var filterLabel=app.Label(w,"검색",555,113,44,32,9,true,Ink);
                filterLabel.Anchor=AnchorStyles.Top|AnchorStyles.Right;
                List<Candidate> found=null;
                void PaintTabs(){
                    basis.Text=unshipped?"청구일 기준  ·  종료일 이전 청구 포함":"ERP 납품일 기준  ·  시작일과 종료일 포함";
                    description.Text=unshipped?"종료일까지 청구된 수주 중 현재 납품과 불출이 남은 품목":"기간에 납품된 수주 중 아직 차감되지 않은 품목";
                    table.Columns[0].HeaderText=unshipped?"최근 청구일":"최근 납품일";
                    shippedTab.BackColor=unshipped?Pale:Blue;
                    shippedTab.ForeColor=unshipped?Ink:Color.White;
                    openTab.BackColor=unshipped?Teal:Pale;
                    openTab.ForeColor=unshipped?Color.White:Ink;
                    from.Enabled=!unshipped;
                }
                void Choose(bool mode){
                    if(unshipped==mode || !run.Enabled)return;
                    bool reload=found!=null;
                    unshipped=mode;PaintTabs();Reset(null,EventArgs.Empty);
                    if(reload)Query();
                }
                void Render(){
                    if(found==null)return;
                    var term=filter.Text.Trim();
                    table.Rows.Clear();
                    foreach(var hit in found.Where(h=>term=="" || h.Order.IndexOf(term,StringComparison.OrdinalIgnoreCase)>=0 ||
                        h.Project.IndexOf(term,StringComparison.OrdinalIgnoreCase)>=0)){
                        string label=hit.FirstShip?"납품분 우선":hit.Review>0?"확인 필요":unshipped?"불출 확인":"수량 입력";
                        var row=table.Rows[table.Rows.Add(hit.Day,hit.Order,hit.Project,Q(hit.Parts)+"개",label)];
                        row.Tag=hit;
                        if(hit.Review>0)row.Cells[4].Style.ForeColor=Color.Firebrick;
                    }
                    open.Enabled=table.Rows.Count>0;
                    status.Text=(unshipped?"미납품":"납품완료")+"   "+table.Rows.Count+"개 수주  ·  "+
                        (found.Count==0?"해당하는 후보가 없습니다.":table.Rows.Count==0?"검색어와 일치하는 수주가 없습니다.":
                        unshipped?"실제 가져간 품목만 등록하세요. ‘납품분 우선’은 기존 납품을 먼저 확인하세요.":"불출 기록이 없거나 수량이 부족한 관리 품목입니다.");
                }
                filter.TextChanged+=(s,e)=>Render();
                PaintTabs();
                void Reset(object sender,EventArgs args){
                    found=null;table.Rows.Clear();open.Enabled=false;
                    status.Text="기간을 변경했습니다. 다시 조회하세요.";
                }
                from.ValueChanged+=Reset;until.ValueChanged+=Reset;
                async void Query(){
                    if(!run.Enabled)return;
                    found=null;run.Enabled=shippedTab.Enabled=openTab.Enabled=from.Enabled=until.Enabled=open.Enabled=false;
                    table.Rows.Clear();status.Text="ERP 납품과 불출 기록을 확인하고 있습니다…";
                    try{
                        var range=new ShipmentWindow(unshipped && from.Value.Date>until.Value.Date?until.Value:from.Value,until.Value,unshipped);
                        var hits=await Task.Run(()=>{using(var db=OpenChecked())return Candidates(db,app.Store(source),range);});
                        if(w.IsDisposed || !w.Visible)return;
                        lastWindow=range;found=hits;Render();
                    }catch(Exception ex){if(!w.IsDisposed)status.Text=ErrorSummary(ex);}
                    finally{if(!w.IsDisposed){run.Enabled=until.Enabled=shippedTab.Enabled=openTab.Enabled=true;PaintTabs();}}
                }
                run=app.Btn(w,"기간 조회",457,112,91,Query,true);
                w.AcceptButton=run;
                shippedTab.Click+=(s,e)=>Choose(false);openTab.Click+=(s,e)=>Choose(true);
                w.ShowDialog(this);
            }
            if(selected!=null){search.Text=selected;Fetch(lastWindow);}
        }
        volatile bool closed;
        string checkedStamp;
        readonly System.Diagnostics.Stopwatch checkedStock=new System.Diagnostics.Stopwatch();
        async void Fetch(ShipmentWindow range=null){
            if(writing||closed)return;
            if(range==null && late && selectedWindow!=null)range=selectedWindow;
            string term=search.Text.Trim();
            ClearResult();
            if(term==""){search.Focus();return;}
            Lock(true);Say("ERP 청구현황 조회 중…");
            await Task.Yield();if(closed)return;
            try{
                var store=app.Store(source);
                using(var db=await Task.Run(()=>OpenChecked())){
                    if(closed)return;
                    var lookup=(IClaims)db;
                    string[] match=null;
                    List<Claim> lines=null;
                    Dictionary<string,CountRecord> saved=null;
                    HashSet<string> hidden=null;
                    await Task.Run(()=>{
                        var found=db is ErpDatabase erp ? erp.OrderAndClaims(term,out lines) : lookup.Orders(term);
                        if(closed || found.Count==0)return;
                        match=found.FirstOrDefault(x=>String.Equals(x[0],term,StringComparison.OrdinalIgnoreCase));
                        if(match==null && found.Count>1)throw new InvalidDataException("여러 수주가 검색되었습니다. 수주번호를 정확히 입력해 주세요.");
                        match=match??found[0];
                        if(range!=null)lines=range.Read(db,match[0]);
                        else if(lines==null)lines=lookup.ClaimsFor(match[0]);
                        if(closed)return;
                        hidden=store.ReadFieldExclusions();
                        saved=store.Load();
                    });
                    if(closed)return;
                    if(match==null){Say("일치하는 수주가 없습니다. 검색어를 확인하세요.");return;}
                    orderNumber.Text=order=match[0];project=match[1];
                    projectName.Text=ProjectCaption(match[2],project);
                    if(range!=null){selectedWindow=range;late=true;returning=false;}
                    claims=lines;foreach(var c in claims)c.Project=project;
                    exclusions=hidden;rows=saved;
                    // Show the order immediately. The provisional quantities cannot be submitted.
                    Fill();
                    Say("청구 목록 조회 완료 · 저장된 수량을 ERP와 확인 중입니다.");
                    string previous=checkedStamp??app.appliedStamp,stamp=null,warning=app.qualityWarning;
                    var clock=checkedStamp==null?app.fullClock:checkedStock;
                    bool full=range!=null || app.watchDelayed || previous==null || !clock.IsRunning || clock.ElapsedMilliseconds>=60000;
                    bool quality=saved.Count>0 && (!app.qualityClock.IsRunning || app.qualityClock.ElapsedMilliseconds>=5000);
                    var fresh=await Task.Run(()=>{
                        try{stamp=db.MovementStamp();}
                        catch(System.Data.SqlClient.SqlException){full=true;}
                        catch(InvalidDataException){full=true;}
                        if(closed)return null;
                        if(!full && stamp==previous && (!quality || (!store.PollQuality(db) && store.QualityWarning==warning)))return null;
                        if(closed)return null;
                        return store.Refresh(db);
                    });
                    if(closed)return;
                    if(fresh!=null){
                        checkedStamp=stamp;checkedStock.Restart();
                        rows=fresh;
                        app.counts=rows;app.waiting=store.PendingOrders();app.minimums=store.Minimums;
                        app.qualityWarning=store.QualityWarning;
                        app.RefreshView(null);
                        // Only a fully counted favorites screen is covered by this stock refresh.
                        if(app.showingFavorites && app.favorites.Keys.All(code=>rows.ContainsKey(InventoryStore.Key(shownSite.Code,code))) && stamp!=null){
                            app.appliedStamp=stamp;app.fullClock.Restart();
                            app.watchDelayed=false;app.retryClock.Reset();
                        }
                    }
                    if(quality || fresh!=null)app.qualityClock.Restart();
                    Lock(false);
                    if(fresh!=null)Fill();else Preview();
                    if(app.waiting.Any(v=>v.StartsWith(order+" · ")))Say("납품 확인 필요 · 메인에서 ‘납품 확인 필요’를 눌러 세부 내역을 확인하세요.",true);
                }
            }catch(Exception e){if(!closed){ClearResult();Say("조회 실패 · "+ErrorSummary(e),true);}}
            finally{if(!closed && writing)Lock(false);}
        }
        CountRecord Row(Claim c)=>rows.TryGetValue(InventoryStore.Key(shownSite.Code,c.ItemId),out var row)?row:null;
        void Switch(bool backMode,bool isLate=false){
            if(writing)return;
            returning=backMode;late=isLate;
            if(selectedWindow!=null && !late){Fetch();return;}
            updating=true;opening.Checked=false;updating=false;Fill();
        }
        HashSet<string> exclusions;
        void EditExclusions(){
            if(writing || !grid.EndEdit())return;
            var store=app.Store(source);
            HashSet<string> original;
            try{original=store.ReadFieldExclusions();}
            catch(Exception ex){Say("제외 품명 조회 실패 · "+ErrorSummary(ex),true);return;}
            var names=new HashSet<string>(original,StringComparer.OrdinalIgnoreCase);
            using(var dialog=new Form{Text="제외 품명 관리",Font=app.Font,BackColor=Canvas,ClientSize=new Size(500,463),
                FormBorderStyle=FormBorderStyle.FixedDialog,StartPosition=FormStartPosition.CenterParent,
                MaximizeBox=false,MinimizeBox=false,AutoScaleMode=AutoScaleMode.Dpi}){
                var top=new Panel{Dock=DockStyle.Top,Height=52,BackColor=Navy};
                dialog.Controls.Add(top);
                app.Label(top,"제외 품명 관리",18,6,300,40,14,true,Color.White);
                app.Label(dialog,"현장 불출과 창고 반납에서 품명이 일치하는 부품을 숨깁니다.",18,57,464,30,10,false,Ink);
                var input=new TextBox{AccessibleName="제외할 품명",Location=new Point(18,99),Width=358,MaxLength=512};
                var list=new ListBox{AccessibleName="제외 품명 목록",Location=new Point(18,179),Size=new Size(464,180),
                    IntegralHeight=false,ItemHeight=24,HorizontalScrollbar=true,SelectionMode=SelectionMode.MultiExtended,ForeColor=Navy};
                dialog.Controls.Add(input);dialog.Controls.Add(list);
                var count=app.Label(dialog,"",18,137,215,35,10,true,Ink);
                var note=app.Label(dialog,"",18,361,464,43,9,false,Muted);
                note.UseMnemonic=false;
                void Info(string text,bool error=false){note.Text=text;note.ForeColor=error?Color.Firebrick:Muted;}
                void Render(){
                    list.BeginUpdate();
                    list.Items.Clear();
                    foreach(var n in names.OrderBy(x=>x,StringComparer.OrdinalIgnoreCase))list.Items.Add(n);
                    list.ClearSelected();list.EndUpdate();
                    count.Text="제외 목록  "+names.Count+"개";
                }
                var add=app.Btn(dialog,"추가",385,94,97,()=>{
                    var name=InventoryStore.CleanPartName(input.Text);
                    if(name.Length==0 || name.Any(Char.IsControl)){Info("제외할 품명을 입력하세요.",true);input.Focus();return;}
                    if(!names.Add(name)){Info("이미 제외 목록에 있는 품명입니다.",true);input.SelectAll();input.Focus();return;}
                    Render();list.SelectedItem=name;input.Clear();input.Focus();
                    Info("목록에 추가했습니다. 저장하면 적용됩니다.");
                },true);
                var remove=app.Btn(dialog,"선택 삭제",375,137,107,()=>{
                    foreach(string name in list.SelectedItems.Cast<string>().ToArray())names.Remove(name);
                    Render();Info("저장하면 삭제한 품명이 다시 표시됩니다.");
                });
                remove.Enabled=false;
                list.SelectedIndexChanged+=(s,e)=>remove.Enabled=list.SelectedIndex>=0;
                var selected=Convert.ToString(grid.CurrentRow?.Cells[2].Value);
                var copy=app.Btn(dialog,"선택 행 품명",247,137,120,()=>{input.Text=selected;input.Focus();input.SelectAll();});
                copy.Enabled=!String.IsNullOrWhiteSpace(selected);
                var cancel=app.Btn(dialog,"취소",244,410,108,()=>dialog.DialogResult=DialogResult.Cancel);
                app.Btn(dialog,"저장",360,410,122,()=>{
                    if(!String.IsNullOrWhiteSpace(input.Text)){Info("입력한 품명을 추가하거나 입력 칸을 비워 주세요.",true);input.Focus();return;}
                    try{
                        if(!original.SetEquals(names))store.SaveFieldExclusions(original,names);
                        dialog.DialogResult=DialogResult.OK;
                    }catch(Exception ex){Info("저장 실패 · "+ErrorSummary(ex),true);}
                },true);
                dialog.CancelButton=cancel;dialog.AcceptButton=add;
                Render();Info("대소문자와 여분의 공백은 무시합니다. 저장하면 이 PC에 적용됩니다.");
                dialog.Shown+=(s,e)=>input.Focus();
                if(dialog.ShowDialog(this)!=DialogResult.OK)return;
            }
            if(exclusions!=null && exclusions.SetEquals(names))return;
            exclusions=names;
            if(order==""){Say("제외 품명 "+names.Count+"개 적용 · 수주를 조회하세요.");return;}
            Fill(true);
        }
        int sortedColumn=-1;
        bool reverseSort;
        DataGridViewRow[] OrderedRows(List<DataGridViewRow> batch){
            if(sortedColumn<1)return batch.ToArray();
            string Cell(DataGridViewRow row)=>Convert.ToString(row.Cells[sortedColumn].Value).Trim();
            IOrderedEnumerable<DataGridViewRow> ordered;
            if(sortedColumn<=2){
                ordered=batch.OrderBy(row=>Cell(row).Length==0);
                ordered=reverseSort?ordered.ThenByDescending(Cell,TextOrder):ordered.ThenBy(Cell,TextOrder);
            }else{
                // Keep blank returns, unregistered balances and status messages below numeric values.
                decimal? Quantity(DataGridViewRow row)=>decimal.TryParse(Cell(row),NumberStyles.Number,
                    CultureInfo.InvariantCulture,out var n)?n:(decimal?)null;
                ordered=batch.OrderBy(row=>!Quantity(row).HasValue);
                ordered=reverseSort?ordered.ThenByDescending(Quantity):ordered.ThenBy(Quantity);
            }
            return ordered.ThenBy(row=>((PartGroup)row.Tag).Code,StringComparer.OrdinalIgnoreCase).ToArray();
        }
        void SortFieldRows(int column){
            if(writing || updating || !grid.EndEdit())return;
            reverseSort=sortedColumn==column && !reverseSort;
            sortedColumn=column;
            for(int i=1;i<grid.ColumnCount;i++)
                grid.Columns[i].HeaderCell.SortGlyphDirection=i!=sortedColumn?SortOrder.None:
                    reverseSort?SortOrder.Descending:SortOrder.Ascending;
            if(grid.RowCount>0)Fill(true);
        }
        internal static bool ListedPart(Claim c){
            string code=(c.Code??"").Trim();
            return code.EndsWith("V1",StringComparison.OrdinalIgnoreCase) ||
                   code.EndsWith("V2",StringComparison.OrdinalIgnoreCase) ||
                   code.EndsWith("V3",StringComparison.OrdinalIgnoreCase);
        }
        const int CheckColumn=0,QuantityColumn=4;
        readonly MarkHeaderCell issueHeader=new MarkHeaderCell();
        void UpdateChecks(){
            if(returning)return;
            int eligible=0,selected=0;
            foreach(DataGridViewRow row in grid.Rows){
                if(row.ReadOnly)continue;
                eligible++;
                if(Equals(row.Cells[CheckColumn].Value,true))selected++;
            }
            issueHeader.UpdateState(eligible>0,selected,eligible);
        }
        void ToggleRow(DataGridViewRow row){
            if(writing||updating||returning||row==null||row.ReadOnly||!grid.EndEdit())return;
            var cell=row.Cells[CheckColumn];
            cell.Value=!Equals(cell.Value,true);
        }
        void ToggleEligible(){
            if(writing||updating||returning||!issueHeader.CanToggle||!grid.EndEdit())return;
            bool check=issueHeader.MarkState!=CheckState.Checked;
            updating=true;
            try{
                foreach(DataGridViewRow row in grid.Rows)
                    if(!row.ReadOnly)row.Cells[CheckColumn].Value=check;
            }finally{updating=false;}
            UpdateChecks();Preview();
        }
        internal sealed class PartGroup {
            internal Claim[] Lines;
            internal CountRecord Stock;
            internal decimal Maximum,Here;
            internal string Reason;
            internal string Code=>Lines[0].Code;
            internal string ItemId=>Lines[0].ItemId;
        }
        // One display row per part in this order. Keep the original ERP order of
        // the claims so that the ledger still records each request independently.
        PartGroup GroupPart(Claim[] lines)=>BuildGroup(lines,Row(lines[0]),returning,opening.Checked,late);
        internal static PartGroup BuildGroup(Claim[] lines,CountRecord r,bool returning,bool initial,bool late=false){
            var first=lines[0];
            var order=first.Order;
            var g=new PartGroup{Stock=r,Lines=lines,Here=lines.Sum(c=>r?.Here(c.Id)??0)};
            if(String.IsNullOrWhiteSpace(first.Name) || r?.Last.Basis=="missing"){g.Reason="품명 확인";return g;}
            if(r==null){g.Reason="실사 미등록";return g;}
            if(lines.Any(c=>!String.Equals(c.Unit,r.Item.Unit,StringComparison.OrdinalIgnoreCase))){
                g.Reason="단위 확인";return g;
            }
            if(late){
                if(InventoryStore.LegacyDebit(r,order)){g.Reason="기존 납품 차감";return g;}
                foreach(var c in lines){
                    g.Reason=InventoryStore.LateLimit(c,r,out var limit,out var due);
                    if(g.Reason!=null){g.Maximum=0;return g;}
                    g.Maximum+=limit;
                }
                g.Maximum=Math.Max(0,Math.Min(g.Maximum,r.InWarehouse));
                if(g.Maximum==0)g.Reason=r.InWarehouse<=0?"창고 부족":"불출 완료";
                return g;
            }
            var available=new List<Claim>();
            string blocked=null;
            foreach(var c in lines){
                var prior=r.FieldLog.LastOrDefault(f=>f.Id==c.Id);
                if(returning && r.Here(c.Id)==0)continue;
                string reason=prior==null && InventoryStore.LegacyDebit(r,order)?"기존 납품 차감":
                    !c.PartsSent.HasValue?"소요량 확인":
                    prior!=null&&(prior.Requirement!=c.Qty||prior.Ordered!=c.Ordered||prior.InitialSent+prior.Used!=c.PartsSent.Value)?"납품 확인":
                    initial&&prior!=null?"이미 등록":null;
                if(reason!=null){blocked=blocked??reason;continue;}
                var room=InventoryStore.Room(c,r,returning);
                if(room<=0)continue;
                available.Add(c);g.Maximum+=room;
            }
            if(!returning)g.Maximum=Math.Max(0,Math.Min(g.Maximum,r.InWarehouse));
            if(g.Maximum==0)g.Reason=blocked??(r.InWarehouse<=0?"창고 부족":"불출 완료");
            else g.Lines=available.ToArray();
            return g;
        }
        void Fill(bool keepEdits=false){
            // The code and name pair, never the row index, owns the pending check and quantity.
            var prior=keepEdits?grid.Rows.Cast<DataGridViewRow>().Where(r=>!r.ReadOnly)
                .ToDictionary(r=>((PartGroup)r.Tag).ItemId,r=>new{Mark=r.Cells[CheckColumn].Value,Qty=r.Cells[QuantityColumn].Value},StringComparer.OrdinalIgnoreCase):null;
            var current=keepEdits?(grid.CurrentRow?.Tag as PartGroup)?.ItemId:null;
            updating=true;
            try{
                issue.BackColor=returning||late?Pale:Teal;issue.ForeColor=returning||late?Ink:Color.White;
                after.BackColor=late?Blue:Pale;after.ForeColor=late?Color.White:Ink;
                hint.Text=IsOpenClaim?"미납품  ·  "+selectedWindow.To.ToString("yyyy-MM-dd")+"까지 청구  ·  실제 가져간 수량만 입력하세요.":selectedWindow!=null?"납품일 "+selectedWindow.Caption+"  ·  미차감을 확인하고 실제 누락 수량만 입력하세요.":late?"노란 칸에 누락 수량을 입력하고 Enter를 누르면 자동 선택됩니다. 실사·수기 차감분은 제외하세요.":"V1 · V2 · V3 품번만 표시  /  체크한 품목만 불출합니다.";
                back.BackColor=returning?Teal:Pale;back.ForeColor=returning?Color.White:Ink;
                opening.Visible=!returning && !late;
                commit.Text=returning?"반납 확인":late?"사후 불출 확인":opening.Checked?"기존 불출 등록":"불출 확인";
                grid.Columns[QuantityColumn].HeaderText=returning?"반납수량":late?"누락수량":"불출수량";
                grid.Rows.Clear();
                if(late && grid.Columns.Count==8){
                    var due=new DataGridViewTextBoxColumn{HeaderText="미차감",ReadOnly=true,MinimumWidth=74,FillWeight=86,
                        AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill,SortMode=DataGridViewColumnSortMode.Programmatic};
                    due.DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleRight;
                    due.DefaultCellStyle.ForeColor=Color.Firebrick;due.DefaultCellStyle.BackColor=Color.FromArgb(255,237,230);
                    grid.Columns.Add(due);due.DisplayIndex=4;
                }else if(!late && grid.Columns.Count>8){
                    if(sortedColumn==8)sortedColumn=-1;
                    grid.Columns.RemoveAt(8);
                }
                grid.Columns[CheckColumn].Visible=!returning;
                if(late)grid.Columns[8].HeaderText=IsOpenClaim?"미불출":"미차감";
                grid.SuspendLayout();
                var batch=new List<DataGridViewRow>();
                foreach(var parts in claims.Where(ListedPart).GroupBy(c=>c.ItemId,StringComparer.OrdinalIgnoreCase)){
                    var lines=parts.ToArray();
                    var g=GroupPart(lines);var r=g.Stock;
                    if(IsOpenClaim && r==null)continue;
                    if(returning && g.Here==0)continue;
                    string name=lines.Select(c=>c.Name).FirstOrDefault(n=>!String.IsNullOrWhiteSpace(n))??r?.Item.Name??"";
                    // Only filter the displayed group. Keep all claims for delivery reconciliation and history.
                    if(exclusions.Contains(InventoryStore.CleanPartName(name)))continue;
                    decimal requested=lines.Sum(c=>c.Qty);
                    var gr=(DataGridViewRow)grid.RowTemplate.Clone();
                    gr.CreateCells(grid,false,g.Code,name,Q(requested),g.Reason??(returning||late?"":Q(g.Maximum)),
                        r==null?"—":Q(r.InWarehouse),r==null?"—":Q(r.FieldQty),r==null?"—":Q(r.Managed));
                    if(late){
                        decimal missing=0;
                        foreach(var c in lines){
                            InventoryStore.LateLimit(c,r,out var cap,out var gap);
                            missing+=Math.Max(0,IsOpenClaim?cap:gap);
                        }
                        if(selectedWindow!=null && g.Reason==null && missing==0)continue;
                        if(selectedWindow!=null && g.Reason=="불출 완료")continue;
                        gr.Cells[8].Value=r==null || g.Reason!=null?"—":Q(missing);
                        gr.Cells[8].ToolTipText=IsOpenClaim?"현재 미납품 물량 중 이 청구에 불출하지 않은 수량입니다.":"해당 청구에서 아직 차감되지 않은 납품분입니다.";
                    }
                    if(prior!=null && g.Reason==null && prior.TryGetValue(parts.Key,out var edit)){
                        gr.Cells[CheckColumn].Value=edit.Mark;
                        gr.Cells[QuantityColumn].Value=edit.Qty;
                    }
                    batch.Add(gr);gr.Tag=g;
                    gr.Cells[3].ToolTipText=lines.Length+"개 청구행 합계 · "+lines[0].Unit;
                    gr.Cells[6].ToolTipText="전체 현장재고 중 이 수주 잔량 "+Q(g.Here);
                    var qty=gr.Cells[QuantityColumn];
                    qty.ToolTipText=g.Reason??("처리 가능 "+Q(g.Maximum)+" "+lines[0].Unit);
                    if(g.Reason!=null){
                        gr.ReadOnly=true;qty.Style.ForeColor=Muted;qty.Style.BackColor=Pale;
                        gr.Cells[CheckColumn].ToolTipText=g.Reason;
                        gr.Cells[CheckColumn].Style.BackColor=Pale;
                    }else if(!returning && g.Maximum<requested){
                        qty.Style.ForeColor=Color.Firebrick;
                        qty.ToolTipText="기존 불출·납품과 창고재고를 반영한 최대 수량 "+Q(g.Maximum);
                    }
                }
                if(batch.Count>0){
                    grid.Rows.AddRange(OrderedRows(batch));
                    if(current!=null){
                        var selected=batch.FirstOrDefault(r=>((PartGroup)r.Tag).ItemId==current);
                        if(selected!=null)grid.CurrentCell=selected.Cells[1];
                        grid.FirstDisplayedScrollingRowIndex=0;
                    }
                }
                title.Text=grid.Rows.Count+"품목  /  처리 가능 "+grid.Rows.Cast<DataGridViewRow>().Count(r=>!r.ReadOnly)+"품목";
                grid.ClearSelection();UpdateChecks();
            }finally{grid.ResumeLayout();updating=false;}
            Preview();
        }
        List<FieldEdit> Plan(){
            var edits=new List<FieldEdit>();
            foreach(DataGridViewRow gr in grid.Rows){
                if(gr.ReadOnly || (!returning && !Equals(gr.Cells[CheckColumn].Value,true)))continue;
                string raw=Convert.ToString(gr.Cells[QuantityColumn].Value).Trim();
                if(returning && raw=="")continue;
                var g=(PartGroup)gr.Tag;
                if(!System.Text.RegularExpressions.Regex.IsMatch(raw,@"^(?:[0-9]+|[0-9]{1,3}(?:,[0-9]{3})+)(?:\.[0-9]{1,6})?$") ||
                   !Decimal.TryParse(raw,NumberStyles.Number,CultureInfo.InvariantCulture,out var q)||q<=0||q>g.Maximum
                   ||(g.Lines[0].Unit.Equals("EA",StringComparison.OrdinalIgnoreCase)&&q!=Decimal.Truncate(q)))
                    throw new InvalidDataException(g.Code+" "+g.Lines[0].Name+" · 수량을 확인하세요. 최대 "+Q(g.Maximum));
                if(late){
                    edits.AddRange(InventoryStore.LatePlan(g.Lines,g.Stock,q));
                    continue;
                }
                string version=Warehouse.Version(g.Stock);
                foreach(var line in g.Lines){
                    decimal take=Math.Min(q,InventoryStore.Room(line,g.Stock,returning));
                    if(take<=0)continue;
                    edits.Add(new FieldEdit{Claim=line,Qty=take,Version=version});
                    q-=take;
                    if(q==0)break;
                }
                if(q!=0)throw new InvalidDataException(g.Code+" · 처리 가능 수량을 다시 확인하세요.");
            }
            return edits;
        }
        void Preview(DataGridViewRow selected=null){
            if(updating || writing)return;
            commit.Enabled=false;
            try{
                var edits=Plan();if(edits.Count==0){
                    var g=selected?.Tag as PartGroup;
                    Say(grid.Rows.Count==0?(returning?"이 수주에 표시할 반납 품목이 없습니다.":"이 수주에 표시할 불출 품목이 없습니다."):
                        IsOpenClaim?(g?.Reason=="납품분 우선"?"이미 납품된 수량이 미처리 상태입니다. 납품완료 탭에서 해당 납품일을 먼저 조회하세요.":"창고에서 현장으로만 이동합니다. 납품 시 해당 수주 현장재고에서 차감됩니다."):
                        late?(g?.Reason!=null?g.Code+" · "+g.Reason:"누락된 불출분 중 ERP에서 이미 납품된 수량은 즉시 차감하고, 나머지만 현장에 추가합니다."):
                        opening.Checked?"실재고에 이미 포함된 수량만 현장으로 구분합니다. 이전 수기 차감분은 중복 등록하지 마세요.":
                        !returning?(g!=null && g.Reason!=null?g.Code+" · "+g.Reason:
                        "불출할 품목만 체크하세요. 노란 칸의 수량을 수정할 수 있습니다. 빨간 숫자는 청구수량보다 적은 불출 가능 수량입니다."):
                        g!=null?g.Code+" · 이 수주 현장 잔량 "+Q(g.Here)+" · "+(g.Reason??("최대 "+Q(g.Maximum)+"까지 노란 칸에 입력하세요.")):
                        "노란 칸에 수량을 입력하세요. 품번이나 품명을 두 번 누르면 최대 수량을 입력하거나 지웁니다.");return;
                }
                var e=edits.First();var r=Row(e.Claim);var qty=edits.Where(x=>Row(x.Claim)==r).Sum(x=>x.Qty)*(returning?-1:1);
                int count=edits.Select(x=>x.Claim.ItemId).Distinct(StringComparer.OrdinalIgnoreCase).Count();
                if(late){
                    decimal used=edits.Where(x=>Row(x.Claim)==r).Sum(x=>x.Debit);
                    Say(count+"품목 선택 · "+e.Claim.Code+"  불출 "+Q(qty)+"  /  납품 차감 "+Q(used)+"  /  현장 추가 "+Q(qty-used)+"\r\n창고 "+Q(r.InWarehouse)+" → "+Q(r.InWarehouse-qty)+"     현장 "+Q(r.FieldQty)+" → "+Q(r.FieldQty+qty-used)+"     실재고 "+Q(r.Managed)+" → "+Q(r.Managed-used));
                }else Say(count+"품목 선택   ·   "+e.Claim.Code+" "+e.Claim.Name+"   창고 "+Q(r.InWarehouse)+" → "+Q(r.InWarehouse-qty)+"   /   현장 전체 "+Q(r.FieldQty)+" → "+Q(r.FieldQty+qty)+"   /   실재고 "+Q(r.Managed)+" 유지");
                commit.Enabled=true;
            }catch(InvalidDataException e){Say(e.Message,true);}
        }
        void Confirm(){
            if(writing||!grid.EndEdit())return;
            List<FieldEdit> edits;
            try{edits=Plan();}catch(Exception e){Say(ErrorSummary(e),true);return;}
            if(edits.Count==0)return;
            var admin=app.Admin;
            if(!admin.Configured){Say("먼저 메인 ‘비밀번호 설정’에서 관리자 비밀번호를 설정하세요.",true);return;}
            string label=returning?"반납":late?"사후 불출":opening.Checked?"기존 불출 등록":"불출";
            var summary=edits.GroupBy(x=>x.Claim.ItemId,StringComparer.OrdinalIgnoreCase)
                .Select(g=>{
                    var c=g.First().Claim;var r=Row(c);decimal qty=g.Sum(x=>x.Qty),used=g.Sum(x=>x.Debit);
                    if(!late)return c.Code+"   "+c.Name+"   "+Q(qty)+" "+c.Unit;
                    var lines=g.First().Group;
                    var due=lines.Sum(line=>{
                        InventoryStore.LateLimit(line,r,out var available,out var outstanding);
                        return outstanding;
                    });
                    string pending=due>used?"  ·  미차감 "+Q(due-used):"";
                    return c.Code+"   "+c.Name+"   "+c.Unit+"\r\n"
                        +"불출 "+Q(qty)+"  ·  납품 차감 "+Q(used)+"  ·  현장 추가 "+Q(qty-used)+pending+"\r\n"
                        +"창고 "+Q(r.InWarehouse)+" → "+Q(r.InWarehouse-qty)+"    현장 "+Q(r.FieldQty)+" → "+Q(r.FieldQty+qty-used)
                        +"    실재고 "+Q(r.Managed)+" → "+Q(r.Managed-used)+"\r\n";
                }).ToArray();
            bool done=false,initial=opening.Checked;
            app.StockDialog("수주별 "+label,late?476:388,w=>{
                app.Label(w,order+"  ·  "+summary.Length+"품목"+(selectedWindow==null?"":IsOpenClaim?"  ·  미납품":"  ·  "+selectedWindow.Caption),20,10,466,35,10,true,Navy);
                w.Controls.Add(new TextBox{ReadOnly=true,Multiline=true,ScrollBars=ScrollBars.Vertical,Location=new Point(20,52),Size=new Size(464,late?178:116),
                    Lines=summary});
                CheckBox confirm=null;
                if(late){
                    confirm=new CheckBox{Text="실사·수기 차감에 이미 반영한 수량은 제외했습니다.",ForeColor=Color.Firebrick,
                        Location=new Point(20,238),Size=new Size(464,34)};
                    w.Controls.Add(confirm);
                }else app.Label(w,returning?"현장 → 창고  ·  실재고 유지":"창고 → 현장  ·  실재고 유지",20,172,462,34,10,true,Teal);
                var pw=app.Field(w,"관리자 비밀번호",late?290:220,true);
                app.Submit(w,label+" 확정",()=>{
                    if(late && !confirm.Checked)throw new InvalidDataException("실사와 수기 차감에 반영된 수량이 없는지 확인하고 체크하세요.");
                    var secret=pw.Text;
                    return ()=>{
                        using(var db=OpenChecked()){
                            var fresh=app.Store(source).MoveField(db,order,edits,returning,"관리자",admin,secret,initial,late);
                            return ()=>{done=true;rows=fresh;app.counts=fresh;};
                        }
                    };
                });
            },this);
            if(done){
                updating=true;opening.Checked=false;updating=false;
                app.RefreshView(null);
                // MoveField has already validated the submitted claims and returned the saved balances.
                Fill();
                Say(order+"  ·  "+summary.Length+"품목 "+label+" 완료");
            }
        }
        void ShowLog(){
            using(var w=new Form{Text="수주별 이동 내역 · "+order,Font=Font,ClientSize=new Size(905,420),StartPosition=FormStartPosition.CenterParent}){
                var t=Table(10,10,885,349);w.Controls.Add(t);t.ReadOnly=true;
                foreach(var name in new[]{"처리 일시","구분","처리자","청구번호","품번 · 품명","수량","현장 증감","프로젝트"})t.Columns.Add(name,name);
                t.Columns[0].Width=148;t.Columns[4].Width=260;
                foreach(var pair in rows.Values.SelectMany(r=>r.FieldLog.Where(f=>f.Order==order).Select(f=>new{r,f})).OrderByDescending(p=>p.f.At)){
                    var f=pair.f;t.Rows.Add(f.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss"),f.Kind,f.Worker,f.Request,pair.r.Item.Code+" · "+pair.r.Item.Name,Q(Math.Abs(f.Change)),Q(f.Change),f.Project);
                }
                w.CancelButton=app.Btn(w,"닫기",788,371,106,w.Close);((Button)w.CancelButton).Anchor=AnchorStyles.Right|AnchorStyles.Bottom;
                w.ShowDialog(this);
            }
        }
    }
 }
}
