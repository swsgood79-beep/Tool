using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.IO.Compression;
using System.Linq;
using System.Text;
using System.Text.RegularExpressions;
using System.Windows.Forms;
using System.Xml;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        private readonly Button excelButton;

        // Copy the filtered, sorted virtual grid before entering the native dialog.
        internal ExcelExport.Row[] SnapshotForExcel()
        {
            return items.Select(r => new ExcelExport.Row(r.Item.Code, r.Item.Name,
                Record(r.Item)?.ManualCount, r.Item.Unit)).ToArray();
        }

        private void ExportList()
        {
            if (!CanSync || items.Count == 0) return;
            var data = SnapshotForExcel();
            var stamp = DateTime.Now;
            string view = (sampleMode ? "예시 · " : "") +
                (lowOnly ? "미입력만" : showingFavorites ? "사용 품목" : "ERP 전체목록");
            using (var picker = new SaveFileDialog {
                Title = "현재 목록 " + Q(data.Length) + "개 저장",
                Filter = "Excel 통합 문서 (*.xlsx)|*.xlsx", DefaultExt = "xlsx",
                AddExtension = true, OverwritePrompt = true, RestoreDirectory = true,
                FileName = (sampleMode ? "예시_" : "") + "재고실사_" + stamp.ToString("yyyyMMdd_HHmmss") + ".xlsx"
            })
            {
                dialogOpen = true;
                try { if (picker.ShowDialog(this) != DialogResult.OK) return; }
                finally { dialogOpen = false; }
                string path = picker.FileName;
                if (!String.Equals(Path.GetExtension(path), ".xlsx", StringComparison.OrdinalIgnoreCase)) {
                    Inform("파일 이름 끝에 .xlsx를 붙여 다시 저장하세요.");
                    return;
                }
                Run("현재 목록을 엑셀로 저장하는 중…", () => {
                    try { ExcelExport.Save(path, view, stamp, data); }
                    catch (Exception ex) when (ex is IOException || ex is UnauthorizedAccessException) {
                        throw new InvalidDataException("엑셀 저장 실패 · 열려 있는 파일을 닫거나 다른 저장 위치를 선택하세요.",ex);
                    }
                    return data.Length;
                }, n => Inform("엑셀 저장 완료 · " + Q(n) + "개 · " + path));
            }
        }
    }

    internal static class ExcelExport
    {
        internal sealed class Row
        {
            internal readonly string Code, Name, Unit;
            internal readonly decimal? Count;
            internal Row(string code, string name, decimal? count, string unit)
            { Code=code; Name=name; Count=count; Unit=unit; }
        }

        const string SheetNS = "http://schemas.openxmlformats.org/spreadsheetml/2006/main";
        const string RelNS = "http://schemas.openxmlformats.org/officeDocument/2006/relationships";
        const string PackageNS = "http://schemas.openxmlformats.org/package/2006/relationships";
        static readonly Encoding Utf8 = new UTF8Encoding(false);
        static readonly Regex Escape = new Regex("_[xX][0-9a-fA-F]{4}_", RegexOptions.Compiled);
        static string Number(int i) { return i.ToString(CultureInfo.InvariantCulture); }

        internal static void Save(string path, string view, DateTime stamp, Row[] rows)
        {
            if (rows.Length>1048573) throw new InvalidDataException("엑셀 행 제한을 초과합니다. 검색 범위를 줄여 주세요.");
            string temp=Path.Combine(Path.GetDirectoryName(Path.GetFullPath(path)),Guid.NewGuid().ToString("N")+".tmp");
            try {
                using(var file=new FileStream(temp,FileMode.CreateNew,FileAccess.Write,FileShare.None))
                using(var zip=new ZipArchive(file,ZipArchiveMode.Create)) {
                    Part(zip,"[Content_Types].xml",
                        "<Types xmlns='http://schemas.openxmlformats.org/package/2006/content-types'>"+
                        "<Default Extension='rels' ContentType='application/vnd.openxmlformats-package.relationships+xml'/>"+
                        "<Default Extension='xml' ContentType='application/xml'/>"+
                        "<Override PartName='/xl/workbook.xml' ContentType='application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml'/>"+
                        "<Override PartName='/xl/styles.xml' ContentType='application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml'/>"+
                        "<Override PartName='/xl/worksheets/sheet1.xml' ContentType='application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml'/></Types>");
                    Part(zip,"_rels/.rels","<Relationships xmlns='"+PackageNS+"'><Relationship Id='rId1' Type='"+RelNS+"/officeDocument' Target='xl/workbook.xml'/></Relationships>");
                    Part(zip,"xl/_rels/workbook.xml.rels","<Relationships xmlns='"+PackageNS+"'><Relationship Id='rId1' Type='"+RelNS+"/worksheet' Target='worksheets/sheet1.xml'/>"+
                        "<Relationship Id='rId2' Type='"+RelNS+"/styles' Target='styles.xml'/></Relationships>");
                    Part(zip,"xl/workbook.xml","<workbook xmlns='"+SheetNS+"' xmlns:r='"+RelNS+"'><sheets><sheet name='재고 실사' sheetId='1' r:id='rId1'/></sheets></workbook>");
                    Part(zip,"xl/styles.xml",Styles());
                    using(var stream=zip.CreateEntry("xl/worksheets/sheet1.xml").Open())
                    using(var w=XmlWriter.Create(stream,new XmlWriterSettings{Encoding=Utf8})) Sheet(w,view,stamp,rows);
                }
                if (File.Exists(path)) File.Replace(temp,path,null);
                else File.Move(temp,path);
            } finally { if (File.Exists(temp)) File.Delete(temp); }
        }

        static void Part(ZipArchive zip,string name,string content)
        {
            using(var w=new StreamWriter(zip.CreateEntry(name).Open(),Utf8)) w.Write(content);
        }

        static string Styles()
        {
            string Font(string color,int size,bool bold=false) =>
                "<font>"+(bold?"<b/>":"")+"<sz val='"+size+"'/><color rgb='FF"+color+"'/><name val='맑은 고딕'/></font>";
            string Fill(string color) => "<fill><patternFill patternType='solid'><fgColor rgb='FF"+color+"'/><bgColor indexed='64'/></patternFill></fill>";
            string Border(string vertical,string horizontal) {
                string Edge(string side,string color) => $"<{side} style='thin'><color rgb='FF{color}'/></{side}>";
                return "<border>"+Edge("left",vertical)+Edge("right",vertical)+Edge("top",horizontal)+Edge("bottom",horizontal)+"<diagonal/></border>";
            }
            string Style(int font,int fill,string align,int format=0,int border=1) =>
                $"<xf numFmtId='{format}' fontId='{font}' fillId='{fill}' borderId='{border}' xfId='0' applyBorder='1' applyAlignment='1' applyNumberFormat='1' applyFont='1' applyFill='1'>"+
                $"<alignment horizontal='{align}' vertical='center' {(align=="center"?"":"indent='1'")} wrapText='1'/></xf>";
            return "<styleSheet xmlns='"+SheetNS+"'><numFmts count='1'><numFmt numFmtId='164' formatCode='#,##0.######'/></numFmts>"+
                "<fonts count='6'>"+Font("1C3753",10)+Font("FFFFFF",15,true)+Font("FFFFFF",10,true)+Font("40617A",10)+Font("00675B",11,true)+Font("9A5300",10,true)+"</fonts>"+
                "<fills count='9'><fill><patternFill patternType='none'/></fill><fill><patternFill patternType='gray125'/></fill>"+
                Fill("142E4B")+Fill("EBF3FB")+Fill("146998")+Fill("F2F7FA")+Fill("FFF0C6")+Fill("E9F8F4")+Fill("DCF2ED")+"</fills>"+
                "<borders count='3'><border><left/><right/><top/><bottom/><diagonal/></border>"+
                Border("A5BBCE","B9CBDB")+Border("80B7D3","105678")+"</borders>"+
                "<cellStyleXfs count='1'><xf numFmtId='0' fontId='0' fillId='0' borderId='0'/></cellStyleXfs>"+
                "<cellXfs count='13'><xf numFmtId='0' fontId='0' fillId='0' borderId='0' xfId='0'/>"+
                Style(1,2,"left",0,0)+Style(3,3,"left",0,0)+Style(2,4,"center",0,2)+
                Style(0,0,"left",49)+Style(0,5,"left",49)+Style(4,7,"right",3)+Style(4,8,"right",3)+
                Style(5,6,"center")+Style(3,0,"center")+Style(3,5,"center")+Style(4,7,"right",164)+Style(4,8,"right",164)+
                "</cellXfs><cellStyles count='1'><cellStyle name='Normal' xfId='0' builtinId='0'/></cellStyles></styleSheet>";
        }

        static void Sheet(XmlWriter w,string view,DateTime stamp,Row[] rows)
        {
            void Begin(int row,int height) {
                w.WriteStartElement("row",SheetNS);
                w.WriteAttributeString("r",Number(row));
                if(height>0){w.WriteAttributeString("ht",Number(height));w.WriteAttributeString("customHeight","1");}
            }
            void Cell(string address,int style,string contents,bool numeric=false) {
                w.WriteStartElement("c",SheetNS);
                w.WriteAttributeString("r",address);w.WriteAttributeString("s",Number(style));
                if(numeric) w.WriteElementString("v",SheetNS,contents);
                else {
                    // Store all ERP labels as literal text, including leading zeros and formula-like names.
                    w.WriteAttributeString("t","inlineStr");
                    w.WriteStartElement("is",SheetNS);w.WriteStartElement("t",SheetNS);
                    w.WriteAttributeString("xml","space",null,"preserve");
                    w.WriteString(Escape.Replace(contents??"",m=>"_x005F_"+m.Value.Substring(1)));
                    w.WriteEndElement();w.WriteEndElement();
                }
                w.WriteEndElement();
            }
            w.WriteStartElement("worksheet",SheetNS);
            w.WriteRaw("<sheetPr><pageSetUpPr fitToPage='1'/></sheetPr><sheetViews><sheetView workbookViewId='0' showGridLines='0'><pane ySplit='3' topLeftCell='A4' activePane='bottomLeft' state='frozen'/></sheetView></sheetViews>"+
                "<sheetFormatPr defaultRowHeight='24'/><cols><col min='1' max='1' width='34' customWidth='1'/><col min='2' max='2' width='38' customWidth='1'/><col min='3' max='3' width='21' customWidth='1'/><col min='4' max='4' width='11' customWidth='1'/></cols>");
            w.WriteStartElement("sheetData",SheetNS);
            Begin(1,34);Cell("A1",1,"재고 실사 목록");w.WriteEndElement();
            int saved=rows.Count(r=>r.Count.HasValue);
            Begin(2,25);Cell("A2",2,$"{view}    |    총 {rows.Length:N0}개    ·    입력 {saved:N0}개    ·    미입력 {rows.Length-saved:N0}개    |    {stamp:yyyy-MM-dd HH:mm}");w.WriteEndElement();
            Begin(3,25);Cell("A3",3,"품번");Cell("B3",3,"품명");Cell("C3",3,"실사수량");Cell("D3",3,"단위");w.WriteEndElement();
            for(int i=0;i<rows.Length;i++) {
                var r=rows[i];int band=i%2;string n=Number(i+4);
                Begin(i+4,0);Cell("A"+n,4+band,r.Code);Cell("B"+n,4+band,r.Name);
                if(r.Count.HasValue) {
                    decimal q=r.Count.Value;
                    string digits=q.ToString("0.######",CultureInfo.InvariantCulture);
                    // Excel rounds after 15 significant digits. Preserve longer counts as text.
                    bool numeric=digits.Replace(".","").TrimStart('0').Length<=15;
                    Cell("C"+n,(q==decimal.Truncate(q)?6:11)+band,digits,numeric);
                } else Cell("C"+n,8,"미입력");
                Cell("D"+n,9+band,r.Unit);w.WriteEndElement();
            }
            w.WriteEndElement();
            w.WriteRaw("<autoFilter ref='A3:D"+Number(rows.Length+3)+"'/><mergeCells count='2'><mergeCell ref='A1:D1'/><mergeCell ref='A2:D2'/></mergeCells>"+
                "<pageSetup paperSize='9' orientation='portrait' fitToWidth='1' fitToHeight='0'/>");
            w.WriteEndElement();
        }
    }
}
