using System;using System.IO;using System.Text;using System.Xml;using System.IO.Compression;using System.Globalization;using System.Text.RegularExpressions;using System.Linq;using System.Collections.Generic;
namespace AlphaClaims {static class Workbook {
        const string SheetNS = "http://schemas.openxmlformats.org/spreadsheetml/2006/main";
        const string RelNS = "http://schemas.openxmlformats.org/officeDocument/2006/relationships";
        const string PackageNS = "http://schemas.openxmlformats.org/package/2006/relationships";
        static readonly Encoding Utf8 = new UTF8Encoding(false);
        static readonly Regex Escape = new Regex("_[xX][0-9a-fA-F]{4}_", RegexOptions.Compiled);
        static string Number(int i) { return i.ToString(CultureInfo.InvariantCulture); }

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

 static IEnumerable<object[]> Ranking(IEnumerable<Part> parts){
    yield return new object[]{"순위","품번","품명","단위","청구수량","월평균","전년 동기","증감률","청구 행","부품 구분"};
    foreach(var p in parts)yield return new object[]{p.Rank,p.Info.Code,p.Info.Name,p.Info.Unit,p.Total,Math.Round(p.Average,6),p.Prior,p.Change,p.Lines.Length,p.Info.Type};
 }
 static IEnumerable<object[]> Months(Part part){
    yield return new object[]{"월","품번","품명","단위","청구수량","전년 동기","차이"};
    foreach(var m in part.Months)yield return new object[]{m.Label,part.Info.Code,part.Info.Name,part.Info.Unit,m.Qty,m.Prior,m.Qty-m.Prior};
    yield return new object[]{"합계",part.Info.Code,part.Info.Name,part.Info.Unit,part.Total,part.Prior,part.Total-part.Prior};
 }
 static IEnumerable<object[]> Details(IEnumerable<Part> parts){
    yield return new object[]{"청구일","품번","품명","단위","청구수량","수주번호","수주 순번","로봇 품번","청구번호","청구 순번","부품 구분"};
    foreach(var p in parts)foreach(var r in p.Lines)yield return new object[]{r.Day.ToString("yyyy-MM-dd"),r.Code,r.Name,r.Unit,r.Qty,r.Order,r.OrderLine,r.Robot,r.Request,r.Seq,r.Type};
 }
 internal static void Save(string path,Filter f,List<Part> parts,Part selected){
    var tmp=path+"."+Guid.NewGuid().ToString("N")+".tmp";
    try{
    using(var file=new FileStream(tmp,FileMode.CreateNew,FileAccess.Write))
    using(var zip=new ZipArchive(file,ZipArchiveMode.Create)){
        string types="",rels="",tabs="";
        var names=new[]{"품목 순위","선택 품번 월별","청구 상세"};
        var tables=new[]{Ranking(parts),Months(selected),Details(parts)};
        for(int i=1;i<=3;i++){
            string sheet="worksheets/sheet"+i+".xml";
            types+="<Override PartName='/xl/"+sheet+"' ContentType='application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml'/>";
            rels+="<Relationship Id='rId"+i+"' Type='"+RelNS+"/worksheet' Target='"+sheet+"'/>";
            tabs+="<sheet name='"+names[i-1]+"' sheetId='"+i+"' r:id='rId"+i+"'/>";
            using(var stream=zip.CreateEntry("xl/"+sheet).Open())
            using(var w=XmlWriter.Create(stream,new XmlWriterSettings{Encoding=Utf8})){
                void Start(string name)=>w.WriteStartElement(name,SheetNS);
                void Attr(string name,string value)=>w.WriteAttributeString(name,value);
                Start("worksheet");Start("sheetViews");Start("sheetView");Attr("workbookViewId","0");
                Start("pane");Attr("ySplit","2");Attr("topLeftCell","A3");Attr("state","frozen");Attr("activePane","bottomLeft");
                w.WriteEndElement();w.WriteEndElement();w.WriteEndElement();
                Start("cols");
                var widths=new[]{16,32,34,12,17,20,16,30,20,15,15};
                for(int c=0;c<widths.Length;c++){Start("col");Attr("min",Number(c+1));Attr("max",Number(c+1));Attr("width",Number(widths[c]));Attr("customWidth","1");w.WriteEndElement();}
                w.WriteEndElement();Start("sheetData");
                int n=0;char last='A';
                void Row(object[] cells){
                    Start("row");Attr("r",Number(++n));Attr("ht",n<3?"30":"23");Attr("customHeight","1");
                    last=(char)('A'+cells.Length-1);
                    for(int c=0;c<cells.Length;c++){
                        object obj=cells[c];bool numeric=obj is decimal||obj is int;
                        Start("c");Attr("r",((char)('A'+c))+Number(n));Attr("s",Number(n==1?1:n==2?3:(numeric?11:4)+n%2));
                        if(numeric)w.WriteElementString("v",SheetNS,Convert.ToString(obj,CultureInfo.InvariantCulture));
                        else{Attr("t","inlineStr");Start("is");
                        var safe=Regex.Replace(Convert.ToString(obj),@"[\x00-\x08\x0B\x0C\x0E-\x1F]"," ");
                        w.WriteElementString("t",SheetNS,Escape.Replace(safe,m=>"_x005F_"+m.Value.Substring(1)));w.WriteEndElement();}
                        w.WriteEndElement();
                    }
                    w.WriteEndElement();
                }
                Row(new object[]{(f.Demo?"[예시] ":"")+"청구 통계  ·  "+names[i-1]+"    "+f.Caption+"    사업장 100  /  청구일 기준  /  취소 별도 제외 안 함"});
                foreach(var row in tables[i-1])Row(row);
                w.WriteEndElement();
                Start("autoFilter");Attr("ref","A2:"+last+Number(i==2?n-1:n));w.WriteEndElement();
                Start("mergeCells");Start("mergeCell");Attr("ref","A1:"+last+"1");w.WriteEndElement();w.WriteEndElement();w.WriteEndElement();
            }
        }
        Part(zip,"[Content_Types].xml","<Types xmlns='http://schemas.openxmlformats.org/package/2006/content-types'><Default Extension='rels' ContentType='application/vnd.openxmlformats-package.relationships+xml'/><Default Extension='xml' ContentType='application/xml'/><Override PartName='/xl/workbook.xml' ContentType='application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml'/><Override PartName='/xl/styles.xml' ContentType='application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml'/>"+types+"</Types>");
        Part(zip,"_rels/.rels","<Relationships xmlns='"+PackageNS+"'><Relationship Id='rId1' Type='"+RelNS+"/officeDocument' Target='xl/workbook.xml'/></Relationships>");
        Part(zip,"xl/_rels/workbook.xml.rels","<Relationships xmlns='"+PackageNS+"'>"+rels+"<Relationship Id='rId4' Type='"+RelNS+"/styles' Target='styles.xml'/></Relationships>");
        Part(zip,"xl/workbook.xml","<workbook xmlns='"+SheetNS+"' xmlns:r='"+RelNS+"'><sheets>"+tabs+"</sheets></workbook>");
        Part(zip,"xl/styles.xml",Styles());
    }
    if(File.Exists(path))File.Replace(tmp,path,null);else File.Move(tmp,path);
    }finally{if(File.Exists(tmp))File.Delete(tmp);}
 }
}}
