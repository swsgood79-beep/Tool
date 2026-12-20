using System;
using System.Collections.Generic;
using System.Drawing;
using System.Linq;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        private DetailPage CombinedPage(Item item,Dictionary<string,OrderDetails> orders){
            var page=new DetailPage(1060,536);
            Label(page,item.Code+"  ·  "+item.Name+"  ·  전체 차감 내역",16,8,1028,34,11,true,Ink);
            var grid=HistoryGrid(page,new Rectangle(16,52,1028,300),
                new[]{"기록 시각","구분","출고일자","수주번호","최종고객","프로젝트 / 차감 사유","차감 수량"},
                new[]{180,96,115,125,140,250,102},new[]{160,84,96,106,103,154,85},6,-1);
            var info=new TextBox{ReadOnly=true,Multiline=true,ScrollBars=ScrollBars.Vertical,
                Bounds=new Rectangle(16,361,1028,59),BackColor=Color.White,
                Anchor=AnchorStyles.Bottom|AnchorStyles.Left|AnchorStyles.Right};
            page.Controls.Add(info);
            void Explain(){
                var d=grid.CurrentRow?.Tag as Deduction;
                info.Text=d==null ? grid.CurrentRow==null?"":Convert.ToString(grid.CurrentRow.Cells[5].Value) :
                    "수기 차감   "+Q(d.Before)+" → "+Q(d.After)+" "+item.Unit+"    ·    "+d.Reason;
            }
            grid.SelectionChanged+=(s,e)=>Explain();
            grid.CellValueChanged+=(s,e)=>{if(e.ColumnIndex==5 && e.RowIndex==grid.CurrentRow?.Index)Explain();};
            page.Status=Label(page,"",16,424,1028,34,10,true,Teal);
            var note=Label(page,"",16,458,1028,38,9,false,Muted);
            var lookup=Label(page,"",16,495,1028,29,9,false,Muted);
            foreach(var label in new[]{page.Status,note,lookup})
                label.Anchor=AnchorStyles.Left|AnchorStyles.Bottom|AnchorStyles.Right;
            var fetch=OrderLookup(page,grid,lookup,3,orders);
            page.Render=()=>{
                var row=Record(item);
                var selected=grid.CurrentRow?.Index??0;
                int top=grid.FirstDisplayedScrollingRowIndex;
                grid.SuspendLayout();
                try{
                    grid.Rows.Clear();
                    if(row==null){
                        page.Status.Text="실사 전입니다. 실사를 등록하면 차감 내역이 기록됩니다.";
                        note.Text=lookup.Text=info.Text="";
                        return;
                    }
                    var lines=row.History.Where(m=>!m.Hidden).Select(m=>new{m.At,Delivery=m,Manual=(Deduction)null,Prior=false})
                        .Concat(row.Deductions.Select((d,i)=>new{d.At,Delivery=(Movement)null,Manual=d,Prior=i<row.CountedThrough}))
                        .OrderByDescending(x=>x.At);
                    foreach(var line in lines){
                        string at=line.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss");
                        if(line.Manual!=null){
                            var d=line.Manual;
                            int idx=grid.Rows.Add(at,line.Prior?"수기 (이전)":"수기","","","",d.Reason,Q(d.Qty));
                            grid.Rows[idx].Tag=d;
                            grid.Rows[idx].Cells[1].Style.ForeColor=Teal;
                            grid.Rows[idx].Cells[1].Style.BackColor=Color.FromArgb(221,246,239);
                        }else{
                            var m=line.Delivery;
                            if(!orders.TryGetValue(m.Order,out var detail))detail=OrderDetails.Missing;
                            int idx=grid.Rows.Add(at,m.Qty<0?"납품 취소":"납품",DispatchDay(m.DeliveryDate),
                                m.Order,detail.EndCustomer,detail.Project,Q(m.Qty));
                            grid.Rows[idx].Cells[1].Style.ForeColor=m.Qty<0?Color.Firebrick:Blue;
                            if(m.Qty<0)grid.Rows[idx].Cells[6].Style.ForeColor=Color.Firebrick;
                        }
                    }
                    if(grid.RowCount>0)grid.CurrentCell=grid.Rows[Math.Min(selected,grid.RowCount-1)].Cells[0];
                    if(top>0 && top<grid.RowCount)grid.FirstDisplayedScrollingRowIndex=top;
                    Explain();
                    int hidden=row.History.Count(m=>m.Hidden);
                    page.Status.Text="최근 실사 이후    납품 "+Q(row.IssuedAfter)+"    +    수기 "+Q(row.ManualAfter)+
                        "    =    총 차감 "+Q(row.IssuedAfter+row.ManualAfter)+" "+item.Unit+"       ·       실재고 "+Q(row.Managed)+" "+item.Unit;
                    note.Text=(hidden>0?"목록에서 삭제한 납품 "+Q(hidden)+"건도 합계에 포함됩니다.   ":"")+
                        (row.CountedThrough>0?"‘수기 (이전)’은 합계에서 제외됩니다.   ":"")+
                        (grid.RowCount==0?"표시할 내역이 없습니다.":"기록 시각이 최근인 순서입니다. 아래 탭에서 구분별로 볼 수 있습니다.");
                    if(page.Visible)fetch();
                }finally{grid.ResumeLayout();}
            };
            return page;
        }
    }
}
