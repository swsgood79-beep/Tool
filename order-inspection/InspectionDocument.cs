using System;
using System.Collections.Generic;
using System.Linq;
using System.IO;
using System.Drawing;
using System.Drawing.Printing;

namespace AlphaSpecs
{
    internal sealed class InspectionDocument : PrintDocument
    {
        private static readonly string[] Notes = {
            "1. 작업일로 / 공정검사 규정에 따라 검사를 하고 그 결과를 본 용지에 기록",
            "2. 판정결과란의 표시는 OK, NG에 “○”로 체크, 수치가 필요한 항목은 수치로 기록",
            "3. 본 SHEET는 생산담당자가 기록",
            "4. 검사방법 a. 검사대상-LOT별(대수) b. JIG 검사 / TESTER / 관능검사",
            "5. 검사결과의 1차 확인은 주임, 2차 확인은 팀장 승인을 하고 일보를 보관",
            "6. 판정결과 OK이면 합격도장을 날인하고 NG시 부적합 보고서를 작성"
        };
        private const float Width = 186;
        private const float Height = 273;
        private const float LabelWidth = 57;
        private const float ResultWidth = Width - LabelWidth;
        private const float CheckWidth = 29;
        private const float Start = 58;
        private const float InstructionsTop = Height - 31;
        private const float RemarksHeight = 24;
        private const float RemarksTop = InstructionsTop - RemarksHeight;
        private const float End = RemarksTop - 1;
        // Only row layouts are retained. Preview and printing share the same page map.
        private readonly Sheet[] sheets;
        private readonly List<EditEntry> templateEdits;
        private sealed class ReportPage {
            internal int Report, Number, Total;
            internal List<ReportRow> Rows;
            internal float[] Heights;
        }
        private List<ReportPage> pages;
        internal int ReportCount {get{return sheets.Length;}}
        internal int ReportIndex(int index){return pages[index].Report;}
        internal int FirstPage(int report){return pages.FindIndex(p=>p.Report==report);}
        internal string ReportLabel(int index){
            var s=sheets[index];
            return (index+1)+"   ·   "+s.Robot+"   /   "+s.Line+"행   /   사업장 "+s.Unit;
        }
        private int page;
        private readonly Font font = new Font(Environment.OSVersion.Platform==PlatformID.Win32NT?"Malgun Gothic":"Noto Sans CJK KR", 3.00F, FontStyle.Regular, GraphicsUnit.Pixel);
        private readonly Font small = new Font(Environment.OSVersion.Platform==PlatformID.Win32NT?"Malgun Gothic":"Noto Sans CJK KR", 2.65F, FontStyle.Regular, GraphicsUnit.Pixel);
        private readonly Font bold = new Font(Environment.OSVersion.Platform==PlatformID.Win32NT?"Malgun Gothic":"Noto Sans CJK KR", 3.00F, FontStyle.Bold, GraphicsUnit.Pixel);
        private readonly Font title = new Font(Environment.OSVersion.Platform==PlatformID.Win32NT?"Malgun Gothic":"Noto Sans CJK KR", 6.70F, FontStyle.Bold, GraphicsUnit.Pixel);
        private readonly Pen rule = new Pen(Color.Black, .24F);
        private readonly Pen sectionRule = new Pen(Color.Black, .36F);

        internal InspectionDocument(Sheet data):this(new[]{data}){}
        internal InspectionDocument(Sheet[] data,List<EditEntry> edits=null)
        {
            if(data==null||data.Length==0)throw new InvalidDataException("인쇄할 로봇이 없습니다.");
            sheets=data;
            templateEdits=edits;
            DefaultPageSettings.Color=false;
            DocumentName="공정검사성적서 "+(data.Length==1?data[0].Robot:data[0].Order+" ("+data.Length+"건)");
        }

        internal void Prepare(){
            if(pages!=null)return;
            using(var paper=new Bitmap(1191,1684)){
                paper.SetResolution(144,144);
                using(var g=Graphics.FromImage(paper)){SetCanvas(g);PlanPages(g);}
            }
        }
        private void PlanPages(Graphics g){
            var result=new List<ReportPage>();
            for(int r=0;r<sheets.Length;r++){
                var item=sheets[r];
                try{
                    if(item.Parts.Any(p=>p.Selected&&!p.Printable))
                        throw new InvalidDataException("품번과 규격이 모두 비어 있는 부품은 선택에서 제외하세요.");
                    var group=Paginate(g,InspectionPlan.Rows(item,templateEdits));
                    for(int i=0;i<group.Count;i++)
                        result.Add(new ReportPage{Report=r,Number=i+1,Total=group.Count,Rows=group[i],Heights=group[i].Select(row=>RowHeight(g,row)).ToArray()});
                }catch(Exception ex) when(ex is InvalidDataException||ex is InvalidOperationException){
                    throw new InvalidDataException(ReportLabel(r)+"\n"+ex.Message,ex);
                }
            }
            pages=result;
        }
        protected override void OnBeginPrint(PrintEventArgs e)
        {
            base.OnBeginPrint(e);
            page=0;
        }

        protected override void OnQueryPageSettings(QueryPageSettingsEventArgs e)
        {
            base.OnQueryPageSettings(e);
            // A printer switch in the Windows dialog can restore the device color default.
            e.PageSettings.Color=false;
        }

        protected override void OnPrintPage(PrintPageEventArgs e)
        {
            Prepare();
            var g=e.Graphics;
            var state=g.Save();
            try{
                // Send lines and text directly to the printer, including virtual PDF printers.
                SetCanvas(g,true);
                e.HasMorePages=PaintReport(g);
            }finally{g.Restore(state);}
        }

        internal int PageCount {get{return pages==null?0:pages.Count;}}
        internal void ShowPage(Graphics g,int index){page=index;DrawPage(g);}
        private static void SetCanvas(Graphics g,bool printing=false)
        {
            g.PageUnit = GraphicsUnit.Pixel;
            g.TextRenderingHint = printing
                ? System.Drawing.Text.TextRenderingHint.SingleBitPerPixelGridFit
                : System.Drawing.Text.TextRenderingHint.AntiAlias;
            g.SmoothingMode=System.Drawing.Drawing2D.SmoothingMode.None;
            var clip = g.VisibleClipBounds;
            float dx=printing?g.DpiX:1F, dy=printing?g.DpiY:1F;
            if(dx<=0||dy<=0)throw new InvalidOperationException("프린터 해상도를 확인하세요.");
            // A driver may use different horizontal and vertical resolutions.
            float unit=Math.Min(clip.Width/dx/(Width+16),clip.Height/dy/(Height+16));
            if(unit<=0||float.IsNaN(unit)||float.IsInfinity(unit))
                throw new InvalidOperationException("프린터의 인쇄 가능 영역을 확인하세요.");
            float sx=unit*dx, sy=unit*dy;
            g.TranslateTransform(clip.X+(clip.Width-Width*sx)/2,clip.Y+(clip.Height-Height*sy)/2);
            g.ScaleTransform(sx,sy);
        }
        internal bool DrawPage(Graphics g)
        {
            SetCanvas(g);
            if(pages==null)PlanPages(g);
            return PaintReport(g);
        }
        private bool PaintReport(Graphics g)
        {
            var entry=pages[page];
            var sheet=sheets[entry.Report];
            Header(g, sheet, entry.Number, entry.Total);
            float top = Start;
            for(int i=0;i<entry.Rows.Count;i++)
            {
                ReportRow row=entry.Rows[i];
                float height=entry.Heights[i];
                if (row.Heading) {
                    g.DrawLine(sectionRule,0,top,Width,top);
                    Cell(g,0,top,Width,height,row.Label,bold);
                }
                else
                {
                    Cell(g, 0, top, LabelWidth, height, row.Label, font);
                    g.DrawRectangle(rule, LabelWidth, top, ResultWidth, height);
                    if(row.Choices==""){
                        Text(g,LabelWidth,top,ResultWidth,height,row.Value,font,false);
                    }else{
                        g.DrawLine(rule,Width-CheckWidth,top,Width-CheckWidth,top+height);
                        Text(g, LabelWidth, top, ResultWidth - CheckWidth, height, row.Value, bold, false);
                        Text(g, Width - CheckWidth, top, CheckWidth, height, row.Choices, font, true);
                    }
                }
                top += height;
            }
            Footer(g,sheet);
            page++;
            return page < pages.Count;
        }

        private List<List<ReportRow>> Paginate(Graphics g,List<ReportRow> rows)
        {
            var result = new List<List<ReportRow>>();
            List<ReportRow> current = new List<ReportRow>();
            result.Add(current);
            float top = Start;
            ReportRow heading = null;
            for (int i = 0; i < rows.Count; i++)
            {
                ReportRow row = rows[i];
                float height = RowHeight(g, row);
                float next = row.Heading && i + 1 < rows.Count ? RowHeight(g, rows[i + 1]) : 0;
                // Keep the manual motor fields together on the last sheet.
                if (row.Heading && i+2 < rows.Count && rows[i+1].MotorOptions)
                    next += RowHeight(g, rows[i+2]);
                if (height + next + Start + 8 > End)
                    throw new InvalidOperationException("한 부품의 품번 또는 규격이 너무 길어 인쇄할 수 없습니다.");
                if (top + height + next > End)
                {
                    current = new List<ReportRow>();
                    result.Add(current);
                    top = Start;
                    if (!row.Heading && heading != null)
                    {
                        current.Add(heading);
                        top += RowHeight(g, heading);
                    }
                }
                current.Add(row);
                top += height;
                if (row.Heading) heading = row;
            }
            return result;
        }

        private float RowHeight(Graphics g, ReportRow row)
        {
            if (row.Heading) return 4.9F;
            float label = Measure(g, row.Label, font, LabelWidth);
            if(row.Choices=="")return Math.Max(7.5F,Math.Max(label,Measure(g,row.Value,font,ResultWidth))+.55F);
            float value = Measure(g, row.Value, bold, ResultWidth - CheckWidth);
            float checks=Measure(g,row.Choices,font,CheckWidth);
            return Math.Max(5.55F, Math.Max(checks,Math.Max(label, value)) + .55F);
        }

        private static float Measure(Graphics g, string value, Font style, float width)
        {
            if (value.Length == 0) return 0;
            return g.MeasureString(value, style, new SizeF(width - 3, 1000)).Height;
        }

        private void Header(Graphics g, Sheet sheet, int number, int total)
        {
            Cell(g, 0, 0, 130, 20, "공정검사성적서", title, true);
            string[] approvals = { "작 성", "검 토", "승 인" };
            for (int i = 0; i < approvals.Length; i++)
            {
                float x = 130 + i * (56F / 3);
                Cell(g, x, 0, 56F / 3, 5, approvals[i], small, true);
                Cell(g, x, 5, 56F / 3, 15, "", font);
            }
            Cell(g,0,20,25,8,"이동표번호",bold,true);
            Cell(g,25,20,82,8,sheet.Ticket,bold,true);
            Cell(g,107,20,23,8,"수주번호",bold,true);
            Cell(g,130,20,56,8,sheet.Order,bold,true);
            Cell(g,0,28,25,8,"검사일자",bold,true);
            Cell(g,25,28,82,8,sheet.Date,font,true);
            Cell(g,107,28,23,8,"설 계 자",bold,true);
            Cell(g,130,28,56,8,sheet.Designer,font,true);
            Cell(g,0,36,25,9,"로봇 품번",bold,true);
            Cell(g,25,36,82,9,sheet.Robot,bold,true);
            Cell(g,107,36,23,9,"작 업 자",bold,true);
            Cell(g,130,36,56,9,sheet.Worker,font,true);
            Cell(g,0,45,165,7,"사업장  "+sheet.Unit+"     /     수주 순번  "+sheet.Line+"     /     실물과 규격이 일치하고 작업을 확인한 항목에만 표시하세요.",small);
            Cell(g,165,45,21,7,number+" / "+total,small,true);
            Cell(g,0,52,LabelWidth,6,"검사 항목",bold,true);
            Cell(g,LabelWidth,52,ResultWidth-CheckWidth,6,"ERP 부품 품번  /  규격 및 기준",bold,true);
            Cell(g,Width-CheckWidth,52,CheckWidth,6,"작업자 확인",bold,true);
        }

        internal static bool FitsNote(string value){
            if(string.IsNullOrWhiteSpace(value))return true;
            using(var paper=new Bitmap(1191,1684))
            using(var g=Graphics.FromImage(paper))
            using(var style=new Font(Environment.OSVersion.Platform==PlatformID.Win32NT?"Malgun Gothic":"Noto Sans CJK KR",3F,FontStyle.Regular,GraphicsUnit.Pixel)){
                g.PageUnit=GraphicsUnit.Pixel;
                g.TextRenderingHint=System.Drawing.Text.TextRenderingHint.AntiAlias;
                float scale=Math.Min(paper.Width/(Width+16),paper.Height/(Height+16));
                g.ScaleTransform(scale,scale);
                return Measure(g,value,style,Width)<=RemarksHeight-6;
            }
        }
        private void Footer(Graphics g,Sheet sheet)
        {
            g.DrawRectangle(rule, 0, RemarksTop, Width, RemarksHeight);
            Text(g, 0, RemarksTop, Width, 6, "특이사항", small, false);
            Text(g,0,RemarksTop+5,Width,RemarksHeight-6,sheet.Remark,font,false);
            g.DrawRectangle(rule, 0, InstructionsTop, 158, 31);
            for (int i = 0; i < Notes.Length; i++)
                Text(g, 0, Height - 30 + i * 4.7F, 158, 4.7F, Notes[i], small, false);
            Cell(g, 158, InstructionsTop, 28, 8, "판 정", bold, true);
            Cell(g, 158, Height - 23, 28, 23, "□ OK   □ NG", bold, true);
        }

        private void Cell(Graphics g, float x, float y, float w, float h, string value, Font style, bool center = false)
        {
            g.DrawRectangle(rule, x, y, w, h);
            Text(g, x, y, w, h, value, style, center);
        }

        private static void Text(Graphics g, float x, float y, float w, float h, string value, Font style, bool center)
        {
            if (value.Length == 0) return;
            if(Measure(g,value,style,w)>h+.2F&&style.Size>2.1F){
                using(var shrink=new Font(style.FontFamily,style.Size-.15F,style.Style,GraphicsUnit.Pixel))
                    Text(g,x,y,w,h,value,shrink,center);
                return;
            }
            if(Measure(g,value,style,w)>h+.5F)throw new InvalidOperationException("인쇄 칸을 넘는 문구를 확인하세요. "+value);
            using (var format = new StringFormat { Alignment = center ? StringAlignment.Center : StringAlignment.Near, LineAlignment = StringAlignment.Center })
                g.DrawString(value, style, Brushes.Black, new RectangleF(x + 1.5F, y, w - 3, h), format);
        }

        protected override void Dispose(bool disposing)
        {
            if (disposing)
            {
                font.Dispose();
                small.Dispose();
                bold.Dispose();
                title.Dispose();
                rule.Dispose();
                sectionRule.Dispose();
            }
            base.Dispose(disposing);
        }
    }
}
