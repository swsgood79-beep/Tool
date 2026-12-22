using System;
using System.Collections.Generic;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed class ReceiptLine
    {
        internal readonly string Date, Supplier, Project, Purchase;
        internal readonly decimal Quantity;
        internal ReceiptLine(string date,decimal quantity,string supplier,string project,string purchase="")
        {
            Date=date;
            Purchase=String.IsNullOrWhiteSpace(purchase) ? "—" : purchase;
            Quantity=quantity;
            Supplier=String.IsNullOrWhiteSpace(supplier) ? "—" : supplier;
            Project=String.IsNullOrWhiteSpace(project) ? "—" : project;
        }
    }

    internal sealed class ReceiptReport
    {
        internal bool ByName;
        internal readonly List<ReceiptLine> Lines=new List<ReceiptLine>();
        private readonly Dictionary<string,decimal> stock=new Dictionary<string,decimal>();
        private decimal issued;
        internal decimal? OnHand => stock.Count==0 ? (decimal?)null : Total-issued;
        internal decimal Total => stock.Values.Sum();
        internal static string Day(object value)
        {
            if(value is DateTime) return ((DateTime)value).ToString("yyyy-MM-dd",CultureInfo.InvariantCulture);
            string raw=Convert.ToString(value,CultureInfo.InvariantCulture).Trim();
            DateTime date;
            if(DateTime.TryParseExact(raw,new[]{"yyyyMMdd","yyyy-MM-dd","yyyy/MM/dd","yyyy.MM.dd"},
                CultureInfo.InvariantCulture,DateTimeStyles.None,out date)) return Day(date);
            return raw=="" ? "일자 미상" : raw;
        }
        internal void AddStock(string day,decimal value,decimal outgoing=0)
        {
            stock.TryGetValue(day,out var before);
            stock[day]=before+value;
            issued+=outgoing;
        }
        internal decimal? StockFor(string day)
        {
            if(day==null) return stock.Count==0 ? (decimal?)null : Total;
            return stock.TryGetValue(day,out var qty) ? qty : (decimal?)null;
        }
        internal static string Compare(int rows,decimal slips,decimal? posted)
        {
            if(rows==0) return posted.GetValueOrDefault()==0 ? "입고전표 없음" : "전표 없음 · 재고 기록 확인 필요";
            if(!posted.HasValue) return "재고 기록 없음";
            return posted.Value==slips ? "수량 일치" : "수량 차이 확인 필요";
        }
    }

    internal sealed partial class MainForm
    {
        private DataGridView HistoryGrid(Control window,Rectangle bounds,string[] headers,int[] weights,int[] minima,
            int numberStart,int actualIndex)
        {
            var list=new DataGridView {
                Bounds=bounds,
                Anchor=AnchorStyles.Top|AnchorStyles.Bottom|AnchorStyles.Left|AnchorStyles.Right,
                ReadOnly=true,AllowUserToAddRows=false,AllowUserToDeleteRows=false,AllowUserToResizeRows=false,
                RowHeadersVisible=false,MultiSelect=false,SelectionMode=DataGridViewSelectionMode.FullRowSelect,
                EnableHeadersVisualStyles=false,BackgroundColor=Color.White,GridColor=Grid.GridColor,
                AutoSizeColumnsMode=DataGridViewAutoSizeColumnsMode.Fill,ColumnHeadersHeight=35
            };
            list.RowTemplate.Height=31;
            list.ColumnHeadersDefaultCellStyle=Grid.ColumnHeadersDefaultCellStyle.Clone();
            list.DefaultCellStyle=Grid.DefaultCellStyle.Clone();
            window.Controls.Add(list);
            for(int i=0;i<headers.Length;i++){
                var col=new DataGridViewTextBoxColumn{HeaderText=headers[i],MinimumWidth=minima[i],
                    FillWeight=weights[i],SortMode=DataGridViewColumnSortMode.NotSortable};
                list.Columns.Add(col);
                if(i>=numberStart)col.HeaderCell.Style.Alignment=col.DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleRight;
            }
            if(actualIndex>=0){
                var header=list.Columns[actualIndex].HeaderCell.Style;
                header.BackColor=header.SelectionBackColor=Color.FromArgb(255,221,108);
            }
            return list;
        }

        private DetailPage ReceiptPage(Item item,bool allDates)
        {
            var window=new DetailPage(1060,536);
            ReceiptReport report=null;
            CountRecord saved=null;
            string title=(sampleMode ? "예시  ·  " : "")+item.Code+"  ·  "+item.Name+"  ·  사업장 "+shownSite.Code;
            string unit=" "+item.Unit;
            const string note="실재고는 최근 반영 기준, ERP재고는 조회 시점 기준입니다. 이전 입고일에도 같은 현재 수량을 표시합니다.";
            Label(window,title,16,8,852,32,11,true,Ink);
            var picker=new DateTimePicker { Format=DateTimePickerFormat.Custom,CustomFormat="yyyy-MM-dd",
                Location=new Point(16,54), Width=150, Value=DateTime.Today };
            window.Controls.Add(picker);
            Button all=null;
            var summary=Label(window,"입고 내역 확인 중…",16,90,855,34,11,true,Teal);
            string[] headers={"입고일","발주번호","거래처명","프로젝트","입고수량","실재고","ERP재고"};
            int[] weights={112,125,162,260,101,110,108},minima={94,94,96,112,80,80,84};
            var list=HistoryGrid(window,new Rectangle(16,131,1028,260),headers,weights,minima,4,5);
            var balance=Label(window,"",16,398,855,30,10,true,Ink);
            var applied=Label(window,"",16,429,850,28,10,false,Ink);
            var explanation=Label(window,note,16,459,850,27,9,false,Muted);
            foreach(var control in new[]{balance,applied,explanation}) control.Anchor=AnchorStyles.Bottom|AnchorStyles.Left|AnchorStyles.Right;
            string clipboard="";

            Action<bool> render=showAllDates=>{
                allDates=showAllDates;
                if(report==null)return;
                balance.Text=saved==null ? "실사 미등록  ·  입고전표만 조회됩니다. 실재고는 실사 등록 후부터 계산합니다." :
                    report.ByName ? "품번·품명이 일치하는 입고전표만 표시합니다. ERP 품번 합계는 표시하지 않습니다." :
                    !report.StockFor(null).HasValue ? "ERP 재고 기록이 없어 누계 대조가 불가능합니다." :
                    "입고 누계     ERP "+Q(report.Total)+"    /    프로그램 "+Q(saved.Last.Received)+"     ·     "+
                    (report.Total==saved.Last.Received ? "누계 일치" :
                        "차이 "+Q(report.Total-saved.Last.Received)+unit+"    ·    다음 동기화 후 다시 확인하세요.");
                applied.Text=saved==null ? "이미 입고된 수량은 실사 수량에 포함하세요." :
                    "실사 "+saved.Baseline.ReadAt.ToLocalTime().ToString("yyyy-MM-dd HH:mm")+"  이후 입고 반영 "+Q(saved.ReceivedAfter)+unit+
                    "    ·    최근 반영 "+saved.Last.ReadAt.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss");
                HighlightActual(list.Columns[5].DefaultCellStyle,saved);
                string actual=saved==null?"미등록":Q(saved.Managed);
                var onHand=report.OnHand;
                string current=onHand.HasValue?Q(onHand.Value):"—";

                string day=showAllDates ? null : ReceiptReport.Day(picker.Value);
                var lines=report.Lines.Where(r=>day==null || r.Date==day).ToList();
                decimal qty=lines.Sum(r=>r.Quantity);
                decimal? stock=report.StockFor(day);
                string state=ReceiptReport.Compare(lines.Count,qty,stock);
                summary.Text="입고전표 "+Q(qty)+unit+"  ("+Q(lines.Count)+"행)     ·     재고 입고 "+(stock.HasValue ? Q(stock.Value)+unit : "—")+"     ·     "+state;
                summary.ForeColor=lines.Count>0 && stock==qty ? Teal : lines.Count==0 && stock.GetValueOrDefault()==0 ? Muted : Color.Firebrick;
                all.BackColor=showAllDates ? Teal : Pale;
                all.ForeColor=showAllDates ? Color.White : Ink;
                explanation.Text=note;
                list.SuspendLayout();
                list.Rows.Clear();
                var text=new System.Text.StringBuilder();
                text.AppendLine(String.Join("  |  ",headers));
                foreach(var line in lines)
                {
                    var fields=new[]{line.Date,line.Purchase,line.Supplier,line.Project,Q(line.Quantity),actual,current};
                    list.Rows.Add(fields);
                    text.AppendLine(String.Join("  |  ",fields));
                }
                clipboard=text.ToString();
                list.ClearSelection();
                list.ResumeLayout();
            };
            picker.ValueChanged+=(s,e)=>render(false);
            var byDay=Btn(window,"선택일 조회",176,48,116,()=>render(false));
            var today=Btn(window,"오늘",300,48,80,()=>{ picker.Value=DateTime.Today; render(false); });
            all=Btn(window,"전체 내역",388,48,108,()=>render(true));
            var copyResult=Btn(window,"조회 결과 복사",16,495,152,()=>{
                try { Clipboard.SetText(clipboard); explanation.Text="조회 결과를 복사했습니다."; }
                catch(System.Runtime.InteropServices.ExternalException) { explanation.Text="클립보드를 사용할 수 없습니다."; }
            });
            copyResult.Anchor=AnchorStyles.Left|AnchorStyles.Bottom;
            copyResult.Enabled=byDay.Enabled=today.Enabled=all.Enabled=picker.Enabled=false;
            window.Status=applied;
            window.Receive=latest=>{
                copyResult.Enabled=byDay.Enabled=today.Enabled=all.Enabled=picker.Enabled=true;
                applied.ForeColor=Ink;
                report=latest;
                saved=Record(item);
                int top=list.FirstDisplayedScrollingRowIndex;
                render(allDates);
                if(top>0 && top<list.RowCount)list.FirstDisplayedScrollingRowIndex=top;
            };
            return window;
        }
    }
}
