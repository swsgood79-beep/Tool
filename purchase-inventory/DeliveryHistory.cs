using System;
using System.Collections.Generic;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Threading.Tasks;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        internal static string DispatchDay(string raw)
        {
            // Earlier releases saved SQL date values using the local Windows format.
            var day=ReceiptReport.Day(raw);
            DateTime value;
            if(DateTime.TryParse(day,CultureInfo.CurrentCulture,DateTimeStyles.AllowWhiteSpaces,out value))
                return ReceiptReport.Day(value);
            return day;
        }

        internal Func<IWin32Window,string,bool> ConfirmDeliveryChange=(owner,message)=>
            MessageBox.Show(owner,message,"납품 차감 내역",MessageBoxButtons.YesNo,
                MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)==DialogResult.Yes;

        private Action OrderLookup(DetailPage window,DataGridView grid,Label lookup,int orderColumn,Dictionary<string,OrderDetails> orders){
            string source=shownSource,erpFolder=folder;
            bool isSample=sampleMode,loading=false;
            // Only request missing names while this dialog is open. A missing
            // order or a failed lookup must not alter stock or hide history.
            async void FetchNames()
            {
                if(loading || window.IsDisposed)return;
                loading=true;
                try{
                    while(!window.IsDisposed && window.Visible){
                        var pending=grid.Rows.Cast<DataGridViewRow>()
                            .Select(row=>(string)row.Cells[orderColumn].Value)
                            .Where(order=>!String.IsNullOrEmpty(order) && !orders.ContainsKey(order))
                            .Distinct(StringComparer.OrdinalIgnoreCase).ToArray();
                        if(pending.Length==0)break;
                        lookup.Text="ERP에서 최종고객과 프로젝트명을 확인하는 중…";
                        var names=await Task.Run(()=>{
                            using(var db=Open(isSample,erpFolder)){
                                if(db.SourceKey!=source)throw new InvalidDataException("ERP 연결이 변경되었습니다.");
                                return db.OrderNames(shownSite.Code,pending);
                            }
                        });
                        if(window.IsDisposed || !window.Visible)return;
                        foreach(var order in pending){
                            orders[order]=names.TryGetValue(order,out var details)?details:OrderDetails.Missing;
                        }
                        foreach(DataGridViewRow row in grid.Rows){
                            if(row.Cells[orderColumn].Value is string id && orders.TryGetValue(id,out var details)){
                                row.Cells[orderColumn+1].Value=details.EndCustomer;
                                row.Cells[orderColumn+2].Value=details.Project;
                            }
                        }
                        lookup.Text=orders.Values.Any(x=>x.EndCustomer=="—" || x.Project=="—")?"확인할 수 없는 최종고객이나 프로젝트명은 —로 표시했습니다.":"";
                    }
                }catch(Exception){
                    if(!window.IsDisposed)lookup.Text="ERP에서 최종고객과 프로젝트명을 조회하지 못했습니다. 창을 다시 열면 재조회합니다.";
                }finally{loading=false;}
            }

            return FetchNames;
        }

        private DetailPage DeliveryPage(Item item,Dictionary<string,OrderDetails> orders)
        {
            var window=new DetailPage(1060,460);
            string source=shownSource;
            Label(window,item.Code+"  ·  "+item.Name,16,8,510,34,11,true,Ink)
                .Anchor=AnchorStyles.Top|AnchorStyles.Left|AnchorStyles.Right;
            var grid=HistoryGrid(window,new Rectangle(16,52,1028,276),
                new[]{"출고일자","수주번호","최종고객","프로젝트","출고수량","실재고","ERP 재고"},
                new[]{116,144,192,238,122,108,108},new[]{98,110,115,125,110,82,86},4,5);
            grid.Columns.Insert(0,new DataGridViewCheckBoxColumn {
                HeaderText="선택",Width=50,MinimumWidth=46,ReadOnly=true,
                AutoSizeMode=DataGridViewAutoSizeColumnMode.None,SortMode=DataGridViewColumnSortMode.NotSortable
            });
            grid.Columns[0].DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleCenter;
            var markedRows=new HashSet<int>();
            var rowByPosition=new Dictionary<int,int>();
            var addedRange=new HashSet<int>();
            bool deleted=false, deferred=false, saving=false;
            int? anchor=null;
            int pressed=-1, end=-1;
            CountRecord displayed=null;
            Button select=null,clear=null,change=null;
            select=Btn(window,"전체 선택",536,8,100,()=>SelectRows(true));
            clear=Btn(window,"선택 해제",642,8,100,()=>SelectRows(false));
            change=Btn(window,"선택 삭제",748,8,144,ChangeRows);
            var toggle=Btn(window,"삭제 목록",898,8,146,()=>{
                if(saving)return;
                deleted=!deleted;
                ResetMarks();
                window.Render();
            });
            foreach(var button in new[]{select,clear,change,toggle})
                button.Anchor=AnchorStyles.Top|AnchorStyles.Right;
            var total=Label(window,"",16,336,1028,32,11,true,Teal);
            window.Status=total;
            var note=Label(window,"",16,371,1028,28,9,false,Muted);
            var lookup=Label(window,"",16,408,1028,34,9,false,Muted);
            foreach(var label in new[]{total,note,lookup})
                label.Anchor=AnchorStyles.Bottom|AnchorStyles.Left|AnchorStyles.Right;

            int Position(int row)=>(int)grid.Rows[row].Tag;
            void ResetMarks(){
                markedRows.Clear();
                addedRange.Clear();
                anchor=null;
                pressed=end=-1;
            }
            void RefreshButtons(){
                change.Text=(deleted?"선택 복원":"선택 삭제")+" ("+Q(markedRows.Count)+")";
                change.Enabled=clear.Enabled=!saving && markedRows.Count!=0;
                select.Enabled=!saving && grid.RowCount>0;
                change.ForeColor=deleted?Teal:Color.Firebrick;
                change.BackColor=deleted?Color.FromArgb(219,244,237):Color.FromArgb(255,233,231);
            }
            void SelectRows(bool all){
                if(saving)return;
                ResetMarks();
                foreach(DataGridViewRow row in grid.Rows){
                    if(all)markedRows.Add((int)row.Tag);
                    row.Cells[0].Value=all;
                }
                RefreshButtons();
            }
            void MarkRange(int from,int to){
                // Only remove marks added by this gesture when the range shrinks.
                var previous=addedRange;
                addedRange=new HashSet<int>();
                for(int i=Math.Min(from,to);i<=Math.Max(from,to);i++){
                    int pos=Position(i);
                    if(previous.Remove(pos))addedRange.Add(pos);
                    else if(markedRows.Add(pos)){
                        addedRange.Add(pos);
                        grid.Rows[i].Cells[0].Value=true;
                    }
                }
                foreach(int pos in previous){
                    markedRows.Remove(pos);
                    grid.Rows[rowByPosition[pos]].Cells[0].Value=false;
                }
                RefreshButtons();
            }
            void BeginMark(int row,bool shift){
                if(saving || row<0)return;
                if(shift && anchor.HasValue && rowByPosition.TryGetValue(anchor.Value,out int start)){
                    MarkRange(start,row);
                }else{
                    anchor=Position(row);
                    addedRange.Clear();
                    if(shift)MarkRange(row,row);
                    else{
                        int pos=Position(row);
                        if(!markedRows.Add(pos))markedRows.Remove(pos);
                        grid.Rows[row].Cells[0].Value=markedRows.Contains(pos);
                        RefreshButtons();
                    }
                }
            }
            // Continue a drag past the visible rows, even with a stationary pointer.
            var scroll=new Timer { Interval=75 };
            grid.Disposed+=(s,e)=>scroll.Dispose();
            grid.CellMouseDown+=(s,e)=>{
                if(saving || e.Button!=MouseButtons.Left || e.RowIndex<0 || e.ColumnIndex<0)return;
                pressed=end=e.RowIndex;
                scroll.Start();
                BeginMark(pressed,(ModifierKeys & Keys.Shift)!=0);
            };
            void DragTo(int row){
                if(pressed<0 || row<0 || row>=grid.RowCount || row==end)return;
                anchor=Position(pressed);
                end=row;
                MarkRange(pressed,end);
            }
            grid.MouseMove+=(s,e)=>{
                if(pressed>=0 && e.Button==MouseButtons.Left)DragTo(grid.HitTest(e.X,e.Y).RowIndex);
            };
            grid.CellMouseEnter+=(s,e)=>{
                if(pressed>=0 && (Control.MouseButtons & MouseButtons.Left)!=0)DragTo(e.RowIndex);
            };
            scroll.Tick+=(s,e)=>{
                if(pressed<0 || grid.RowCount==0 || !grid.Visible || (Control.MouseButtons & MouseButtons.Left)==0){
                    FinishDrag();
                    return;
                }
                var pt=grid.PointToClient(Cursor.Position);
                int first=grid.FirstDisplayedScrollingRowIndex;
                if(first<0)return;
                int visible=Math.Max(1,grid.DisplayedRowCount(false));
                if(pt.Y<grid.ColumnHeadersHeight){
                    if(first>0)grid.FirstDisplayedScrollingRowIndex=first-1;
                    DragTo(Math.Max(0,first-1));
                }else if(pt.Y>=grid.ClientSize.Height-2){
                    if(first+visible<grid.RowCount)grid.FirstDisplayedScrollingRowIndex=first+1;
                    DragTo(Math.Min(grid.RowCount-1,first+visible));
                }else if(grid.HitTest(pt.X,pt.Y).RowIndex<0 && pt.Y>grid.GetRowDisplayRectangle(grid.RowCount-1,false).Bottom &&
                         grid.Rows[grid.RowCount-1].Displayed){
                    DragTo(grid.RowCount-1);
                }
            };
            void FinishDrag(){
                scroll.Stop();
                pressed=end=-1;
                if(deferred && !window.IsDisposed)window.Render();
            }
            grid.MouseUp+=(s,e)=>FinishDrag();
            grid.MouseCaptureChanged+=(s,e)=>{if(!grid.Capture)FinishDrag();};
            grid.KeyDown+=(s,e)=>{
                if(e.KeyCode==Keys.Space && grid.CurrentCell!=null)BeginMark(grid.CurrentCell.RowIndex,e.Shift);
                else if(e.Control && e.KeyCode==Keys.A)SelectRows(true);
                else if(e.KeyCode==Keys.Delete && !deleted)ChangeRows();
                else return;
                e.SuppressKeyPress=true;
            };

            async void ChangeRows(){
                if(saving || pressed>=0 || markedRows.Count==0 || displayed==null)return;
                var snapshot=displayed;
                var target=markedRows.ToArray();
                bool hide=!deleted;
                string message=item.Code+"  ·  "+target.Length+"건을 "+(hide?"납품 차감 목록에서 삭제":"납품 차감 목록으로 복원")+"할까요?\n\n"+
                    "이 PC의 목록에만 적용됩니다. 실재고와 ERP 기록은 그대로 유지됩니다."+
                    (hide?"\n삭제 목록에서 다시 복원할 수 있습니다.":"");
                saving=true;
                RefreshButtons();
                try{
                    if(!ConfirmDeliveryChange(window.FindForm(),message))return;
                    while(busy && !window.IsDisposed)await Task.Delay(50);
                    if(window.IsDisposed || source!=shownSource)return;
                    var store=Store(source);
                    counts=store.SetDeliveryHidden(snapshot,target,hide);
                    minimums=store.Minimums; RefreshView(null);
                    ResetMarks();
                    if(deleted && !Record(item).History.Any(m=>m.Hidden))deleted=false;
                    window.Render();
                }catch(Exception ex){
                    if(!window.IsDisposed)MessageBox.Show(window.FindForm(),ErrorSummary(ex),"납품 내역 저장 실패",
                        MessageBoxButtons.OK,MessageBoxIcon.Warning);
                }finally{
                    saving=false;
                    if(!window.IsDisposed)RefreshButtons();
                }
            }
            var FetchNames=OrderLookup(window,grid,lookup,2,orders);
            window.Render=()=>{
                deferred=pressed>=0 && (Control.MouseButtons & MouseButtons.Left)!=0;
                if(deferred)return;
                pressed=end=-1;
                var saved=Record(item);
                if(displayed?.Baseline.ReadAt!=saved?.Baseline.ReadAt)ResetMarks();
                displayed=saved;
                var lines=saved==null?new List<Movement>():saved.History;
                int removed=lines.Count(m=>m.Hidden);
                if(removed==0)deleted=false;
                toggle.Text=deleted?"내역으로 돌아가기":"삭제 목록 ("+Q(removed)+")";
                toggle.Enabled=removed!=0;
                note.Text=deleted?"삭제한 내역입니다. 복원할 행을 체크하고 ‘선택 복원’을 누르세요. 재고 수량은 변하지 않습니다.":
                    "행 클릭으로 선택  ·  Shift + 드래그 또는 Shift + 마지막 행 클릭으로 범위 선택  ·  목록에서 삭제해도 재고는 유지됩니다.";
                rowByPosition.Clear();
                int top=grid.FirstDisplayedScrollingRowIndex;
                grid.SuspendLayout();
                try{
                    grid.Rows.Clear();
                    HighlightActual(grid.Columns[6].DefaultCellStyle,saved);
                    if(saved!=null){
                        var actual=Q(saved.Managed);
                        var erp=Qty(saved.Last);
                        foreach(int pos in Enumerable.Range(0,lines.Count).Where(i=>lines[i].Hidden==deleted)
                            .OrderByDescending(i=>DispatchDay(lines[i].DeliveryDate),StringComparer.Ordinal)
                            .ThenByDescending(i=>lines[i].At)){
                            var m=lines[pos];
                            if(!orders.TryGetValue(m.Order,out var details))details=OrderDetails.Missing;
                            string quantity=Q(m.Qty)+(m.Qty<0?" (취소)":"");
                            int index=grid.Rows.Add(markedRows.Contains(pos),DispatchDay(m.DeliveryDate),m.Order,
                                details.EndCustomer,details.Project,quantity,actual,erp);
                            grid.Rows[index].Tag=pos;
                            rowByPosition.Add(pos,index);
                            if(m.Qty<0)grid.Rows[index].Cells[5].Style.ForeColor=Color.Firebrick;
                        }
                    }
                    grid.ClearSelection();
                    if(top>0 && top<grid.RowCount)grid.FirstDisplayedScrollingRowIndex=top;
                }finally{grid.ResumeLayout();}
                markedRows.RemoveWhere(pos=>!rowByPosition.ContainsKey(pos));
                addedRange.IntersectWith(markedRows);
                RefreshButtons();
                total.ForeColor=Teal;
                total.Text=saved==null?"실사 미등록  ·  실사를 등록한 뒤부터 납품 차감 내역이 기록됩니다.":lines.Count==0?"최근 실사 이후 이 품번에 반영한 납품등록이 없습니다.":
                    (removed==0?"출고수량 합계  ":(deleted?"삭제 목록  ":"표시 내역  ")+Q(grid.RowCount)+"건    ·    전체 출고수량 (삭제 포함)  ")+Q(saved.IssuedAfter)+" "+item.Unit+
                    "    ·    실재고  "+Q(saved.Managed)+" "+item.Unit;
                if(window.Visible)FetchNames();
            };
            return window;
        }
    }
}
