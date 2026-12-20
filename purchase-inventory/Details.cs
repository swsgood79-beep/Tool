using System;
using System.Drawing;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        private enum PageKind { Receipts, Combined, Delivery, Manual, Defects }

        private sealed class DetailPage : Panel
        {
            internal Label Status;
            internal Action Render;
            internal Action<ReceiptReport> Receive;
            internal DetailPage(int width,int height)
            {
                Size=new Size(width,height);
                Visible=false;
            }
        }

        private void ShowReceipts()
        {
            if(receipts.Enabled && Selection!=null) ShowDetails(Selection.Item, PageKind.Receipts, false);
        }

        private void ShowHistory()
        {
            if(history.Enabled && Selection!=null) ShowDetails(Selection.Item, PageKind.Combined);
        }

        // Keep the requested item fixed even if synchronization reorders the main list.
        private void ShowDetails(Item item,PageKind first,bool allDates=true)
        {
            if(busy || dialogOpen || (item==null && first!=PageKind.Defects))return;
            bool global=item==null;
            dialogOpen=true;
            try{
                using(var window=new Form{
                    Text=global?"수입검사 이력":"품번 상세 내역  ·  "+item.Code,
                    Font=Font,BackColor=Canvas,StartPosition=FormStartPosition.CenterParent,
                    ClientSize=new Size(1100,608),MinimumSize=new Size(890,530)
                })
                using(var retry=new System.Windows.Forms.Timer{Interval=150}){
                    var footer=new Panel{Dock=DockStyle.Bottom,Height=60,BackColor=Color.White};
                    var content=new Panel{Dock=DockStyle.Fill};
                    window.Controls.Add(content);
                    window.Controls.Add(footer);
                    var close=Btn(footer,"닫기",window.ClientSize.Width-140,12,124,window.Close);
                    close.Anchor=AnchorStyles.Bottom|AnchorStyles.Right;
                    window.CancelButton=close;
                    var names=new[]{"입고 내역","전체 차감 내역","납품 차감 내역","수기 차감 내역","불량 내용"};
                    var pages=new DetailPage[names.Length];
                    var buttons=new Button[names.Length];
                    var orders=new System.Collections.Generic.Dictionary<string,OrderDetails>(StringComparer.OrdinalIgnoreCase);
                    DetailPage current=null;

                    void LoadReceipts(){
                        if(busy){retry.Start();return;}
                        retry.Stop();
                        if(current?.Receive==null || window.IsDisposed)return;
                        if(sampleMode) current.Receive(demo.Receipts(shownSite.Code,item.Code));
                        else Synchronize(true,true);
                    }
                    retry.Tick+=(s,e)=>LoadReceipts();

                    void SelectPage(PageKind kind){
                        int i=(int)kind;
                        retry.Stop();
                        var page=pages[i];
                        if(page==null){
                            page=kind==PageKind.Receipts?ReceiptPage(item,allDates):
                                kind==PageKind.Combined?CombinedPage(item,orders):
                                kind==PageKind.Delivery?DeliveryPage(item,orders):kind==PageKind.Manual?ManualPage(item):QualityPage(item);
                            pages[i]=page;
                            content.Controls.Add(page);
                            page.Dock=DockStyle.Fill;
                        }
                        if(current!=null)current.Visible=false;
                        current=page;
                        page.Visible=true;
                        page.BringToFront();
                        openHistoryStatus=page.Status;
                        updateHistory=page.Render;
                        updateReceipts=page.Receive;
                        receiptCode=page.Receive==null?null:item.Code;
                        for(int n=0;n<buttons.Length;n++){
                            if(buttons[n]==null)continue;
                            buttons[n].BackColor=n==i?Blue:Pale;
                            buttons[n].ForeColor=n==i?Color.White:Ink;
                            buttons[n].AccessibleDescription=n==i?"선택됨":"";
                        }
                        if(page.Receive!=null)LoadReceipts();
                        else page.Render();
                    }
                    if(!global){
                        for(int n=0;n<names.Length;n++){
                            var kind=(PageKind)n;
                            buttons[n]=Btn(footer,names[n],16+n*141,12,134,()=>SelectPage(kind));
                        }
                    }
                    window.Shown+=(s,e)=>SelectPage(first);
                    window.ShowDialog(this);
                }
            }finally{
                openHistoryStatus=null;
                updateReceipts=null;
                updateHistory=null;
                receiptCode=null;
                dialogOpen=false;
            }
        }
    }
}
