using System;
using System.Drawing;
using System.Linq;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        private Button qualityButton;
        private string qualityWarning="";
        private DetailPage QualityPage(Item item)
        {
            var window=new DetailPage(1100,548);
            var title=Label(window,"",16,8,1068,34,11,true,Ink);
            title.Anchor=AnchorStyles.Top|AnchorStyles.Left|AnchorStyles.Right;
            var list=HistoryGrid(window,new Rectangle(16,52,1068,290),
                new[]{"확인 시각","품번","입고번호 / 순번","거래처","판정","변경 내용","불량수량","증감","보류 잔량"},
                new[]{145,207,142,126,85,124,84,66,89},new[]{126,120,111,76,64,94,72,58,76},6,-1);
            list.Columns[8].DefaultCellStyle.ForeColor=Color.Firebrick;
            var info=new TextBox{Location=new Point(16,353),Size=new Size(1068,110),Font=Font,ForeColor=Ink,
                BackColor=Color.White,ReadOnly=true,Multiline=true,ScrollBars=ScrollBars.Vertical,
                Anchor=AnchorStyles.Left|AnchorStyles.Bottom|AnchorStyles.Right};
            window.Controls.Add(info);
            var statusLine=Label(window,"",16,470,898,29,10,true,Teal);
            window.Status=statusLine;
            var note=Label(window,"확인 시각은 이 PC에서 변경을 확인한 시각입니다. 보류 잔량은 해당 입고 순번 기준입니다.",
                16,501,925,30,9,false,Muted);
            foreach(var label in new[]{statusLine,note})label.Anchor=AnchorStyles.Bottom|AnchorStyles.Left|AnchorStyles.Right;
            list.SelectionChanged+=(s,e)=>{
                var ev=list.CurrentRow?.Tag as QualityEvent;
                if(ev==null){info.Text="";return;}
                var r=ev.Row;
                info.Text="입고일  "+r.Day+"     입고수량  "+Q(r.Received)+"     수입검사일  "+r.Date+
                    "     담당자  "+r.Inspector+"\r\n불량유형  "+r.Type+"     불량원인  "+r.Reason+"\r\n조치내용  "+r.Action;
            };
            window.Render=()=>{
                var previous=list.CurrentRow?.Tag as QualityEvent;
                var current=item==null?null:Record(item);
                title.Text=item==null?"수입검사 변경 이력    ·    전체 실사 등록 품번":item.Code+"   "+item.Name+
                    (current==null?"    ·    실사 미등록":"     |     불량 "+Q(current.Quality.Held)+"     실재고 "+Q(current.Managed));
                var events=counts.Values.Where(x=>x.Site.Code==shownSite.Code && (item==null || x==current))
                    .SelectMany(x=>x.Quality.Events.AsEnumerable().Reverse().Select(ev=>new {ev, x.Item.Name})).OrderByDescending(x=>x.ev.Seen);
                int selected=0;
                list.SuspendLayout();
                try{
                    list.Rows.Clear();
                    foreach(var entry in events){
                        var ev=entry.ev;
                        var r=ev.Row;
                        int index=list.Rows.Add(ev.Seen.ToLocalTime().ToString("yy-MM-dd HH:mm:ss"),r.Code,
                            r.Number+" / "+r.Seq,r.Supplier,r.Decision,ev.Label,Q(r.Bad),(ev.Delta>0?"+":"")+Q(ev.Delta),Q(ev.Held));
                        var line=list.Rows[index];
                        line.Cells[1].ToolTipText=r.Code+" · "+entry.Name;
                        line.Tag=ev;
                        line.Cells[7].Style.ForeColor=ev.Delta<0?Color.Firebrick:Teal;
                        if(previous!=null && previous.Seen==ev.Seen && previous.Row.Key==r.Key && previous.Row.Code==r.Code)selected=index;
                    }
                    if(list.Rows.Count>0){
                        list.CurrentCell=null;
                        list.CurrentCell=list.Rows[selected].Cells[0];
                    }else info.Text="저장된 불량 이력이 없습니다.";
                    statusLine.Text=qualityWarning!=""?qualityWarning:"이 PC에 저장된 이력 "+Q(list.Rows.Count)+"건   ·   행을 선택하면 불량원인과 조치내용을 볼 수 있습니다.";
                    statusLine.ForeColor=qualityWarning!=""?Color.Firebrick:Teal;
                }finally{list.ResumeLayout();}
            };
            return window;
        }
    }
}
