using System;
using System.Collections.Generic;
using System.Linq;
using System.IO;
using System.Data;
using System.Data.SqlClient;
namespace PurchaseInventory {
 internal sealed class ShipmentWindow {
    internal readonly DateTime From,To;
    internal readonly bool Unshipped;
    internal ShipmentWindow(DateTime from,DateTime to,bool unshipped=false){
        Unshipped=unshipped;
        if(from.Date>to.Date)throw new InvalidDataException("시작일과 종료일을 확인하세요.");
        From=from.Date;To=to.Date;
    }
    internal string Caption=>From.ToString("yyyy-MM-dd")+" ~ "+To.ToString("yyyy-MM-dd");
    internal void Bind(SqlCommand cmd){
        cmd.Parameters.Add("@fromDay",SqlDbType.VarChar,8).Value=From.ToString("yyyyMMdd",System.Globalization.CultureInfo.InvariantCulture);
        cmd.Parameters.Add("@toDay",SqlDbType.VarChar,8).Value=To.ToString("yyyyMMdd",System.Globalization.CultureInfo.InvariantCulture);
    }
    internal List<Claim> Read(ICatalog db,string order=null,string[] tracked=null){
        if(Unshipped){
            // Older claims can still be in progress. The start date only constrains the shipped tab.
            var lines=order!=null?((IClaims)db).ClaimsFor(order):
                db is ErpDatabase erp?erp.OpenClaims(this,tracked):((SampleCatalog)db).TestClaims;
            var result=new List<Claim>();
            foreach(var c in lines){
                if(c.Ordered<=0 || c.Delivered<0 || c.Delivered>=c.Ordered ||
                   !DateTime.TryParseExact(ReceiptReport.Day(c.Date),"yyyy-MM-dd",System.Globalization.CultureInfo.InvariantCulture,
                      System.Globalization.DateTimeStyles.None,out var day) || day.Date>To)continue;
                var open=c.Copy();open.Window=this;open.RangeDay=c.Date;
                result.Add(open);
            }
            return result;
        }
        if(db is ErpDatabase sql)
            return sql.ManyClaims(order==null?sql.ShippedOrders(this):new[]{order},this);
        var sample=(SampleCatalog)db;
        var list=new List<Claim>();
        foreach(var c in sample.TestClaims.Where(x=>order==null||x.Order==order)){
            if(c.Delivered<=0 || !DateTime.TryParse(ReceiptReport.Day(c.DeliveredOn),out var day) ||
                day.Date<From || day.Date>To)continue;
            var copy=c.Copy();copy.Window=this;copy.InRange=c.Delivered;copy.RangeDay=c.DeliveredOn;
            list.Add(copy);
        }
        return list;
    }
 }
 internal sealed class Claim {
    internal ShipmentWindow Window;
    internal decimal BeforeRange,InRange;
    internal string RangeDay;
    internal decimal? AtDelivered(decimal units){
        var copy=Copy();copy.Delivered=units;return copy.PartsSent;
    }
    internal string Order, Line, Product, Project, Request, Date, Seq, Code, Name, Unit, DeliveredOn;
    internal decimal Qty, Ordered, Delivered;
    internal Claim Copy() => (Claim)MemberwiseClone();
    internal string ItemId => Item.Identity(Code,Name);
    internal string Id => String.Join("\t",Order,Line,Product,Date,Request,Seq,Code);
    internal string Caption => Order+" · "+Project;
    internal bool Same(Claim b) => b!=null && b.Id==Id && String.Equals(b.ItemId,ItemId,StringComparison.OrdinalIgnoreCase) && b.Qty==Qty && b.Ordered==Ordered && b.Delivered==Delivered && b.Unit==Unit;
    internal decimal? PartsSent {
        get {
            if(Ordered<=0 || Delivered<0 || Delivered>Ordered || Qty<=0)return null;
            if(Delivered==0)return 0;
            if(Delivered==Ordered)return Qty;
            if(Qty%Ordered!=0 || Delivered!=Decimal.Truncate(Delivered))return null;
            return Qty/Ordered*Delivered;
        }
    }
 }
 internal interface IClaims {
    List<string[]> Orders(string text);
    List<Claim> ClaimsFor(string order);
 }
 internal sealed partial class ErpDatabase : IClaims {
    // ERP design / claim status. Search the headers first so a result never truncates a parts list.
    internal const string ExactOrderSql=@"SELECT M.RCVORD_NO,MAX(R.PROJECT),
 CASE WHEN MIN(NULLIF(LTRIM(RTRIM(R.CLIENT)),''))=MAX(NULLIF(LTRIM(RTRIM(R.CLIENT)),'')) THEN MAX(NULLIF(LTRIM(RTRIM(R.CLIENT)),'')) END
FROM dbo.DEMREQ_MST M
LEFT JOIN dbo.RCVORD_MST R ON R.UNT_CD=M.UNT_CD AND R.RCVORD_NO=M.RCVORD_NO
WHERE M.UNT_CD=@site AND M.RCVORD_NO<>'' AND M.RCVORD_NO=@term
GROUP BY M.RCVORD_NO";
    internal const string OrderSql=@"SELECT TOP (2) M.RCVORD_NO,MAX(R.PROJECT),
 CASE WHEN MIN(NULLIF(LTRIM(RTRIM(R.CLIENT)),''))=MAX(NULLIF(LTRIM(RTRIM(R.CLIENT)),'')) THEN MAX(NULLIF(LTRIM(RTRIM(R.CLIENT)),'')) END
FROM dbo.DEMREQ_MST M
LEFT JOIN dbo.RCVORD_MST R ON R.UNT_CD=M.UNT_CD AND R.RCVORD_NO=M.RCVORD_NO
WHERE M.UNT_CD=@site AND M.RCVORD_NO<>'' AND @term<>N'' AND (CHARINDEX(@term,M.RCVORD_NO)>0
 OR CHARINDEX(@term,R.PROJECT)>0 OR CHARINDEX(@term,M.DEMREQ_NO)>0)
GROUP BY M.RCVORD_NO ORDER BY CASE WHEN M.RCVORD_NO=@term THEN 0 ELSE 1 END,M.RCVORD_NO";
    internal const string ClaimSql=@"SELECT TOP (50001) D.RCVORD_NO,D.RCVORD_SEQ,D.MITM_CD,D.DEMREQ_DATE,D.DEMREQ_NO,D.DEMREQ_SEQ,
 D.TITM_CD,D.REQ_QTY,I.ITM_NM,I.STD_UNIT1,R.RCV_QTY,S.SENT,S.LASTDAY
FROM dbo.DEMREQ_HIS D
INNER JOIN dbo.DEMREQ_MST M ON M.UNT_CD=D.UNT_CD AND M.DEMREQ_DATE=D.DEMREQ_DATE
 AND M.DEMREQ_NO=D.DEMREQ_NO AND M.RCVORD_NO=D.RCVORD_NO
LEFT JOIN dbo.ITMMST_INFO I ON I.ITM_CD=D.TITM_CD AND I.PARTS_TYPE=D.PARTS_TYPE
LEFT JOIN dbo.RCVORD_HIS R ON R.UNT_CD=D.UNT_CD AND R.RCVORD_NO=D.RCVORD_NO
 AND R.RCVORD_SEQ=D.RCVORD_SEQ AND R.ITM_CD=D.MITM_CD
LEFT JOIN (SELECT H.RCVORD_NO,H.RCVORD_SEQ,H.ITM_CD,SUM(H.DEV_QTY) AS SENT,MAX(H.PDTDEV_DATE) AS LASTDAY
 FROM dbo.PDTDEV_HIS H WHERE H.UNT_CD=@site AND H.RCVORD_NO=@ord
 GROUP BY H.RCVORD_NO,H.RCVORD_SEQ,H.ITM_CD) S ON S.RCVORD_NO=D.RCVORD_NO AND S.RCVORD_SEQ=D.RCVORD_SEQ AND S.ITM_CD=D.MITM_CD
WHERE D.UNT_CD=@site AND D.RCVORD_NO=@ord AND D.TITM_CD<>''
ORDER BY D.RCVORD_SEQ,D.DEMREQ_DATE,D.DEMREQ_NO,D.DEMREQ_SEQ";
    public List<string[]> Orders(string text){
        string term=text.Trim();
        if(term.Length==0)return new List<string[]>();
        if(term.Length<=120 && term.All(c=>c<128)){
            var exact=FindOrders(ExactOrderSql,term,SqlDbType.VarChar);
            if(exact.Count>0)return exact;
        }
        return FindOrders(OrderSql,term,SqlDbType.NVarChar);
    }
    List<string[]> FindOrders(string sql,string term,SqlDbType type){
        var list=new List<string[]>();
        using(var cmd=Command(sql)){
            cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
            cmd.Parameters.Add("@term",type,120).Value=term;
            using(var r=cmd.ExecuteReader())while(r.Read())list.Add(new[]{Text(r,0),Text(r,1),Text(r,2)});
        }
        return list;
    }
    // One round trip for the common exact order lookup. Reuse the same
    // claim validation as stock reconciliation and fall back for partial terms.
    internal List<string[]> OrderAndClaims(string term,out List<Claim> lines){
        lines=null;
        if(term.Length==0||term.Length>120||!term.All(c=>c<128))return Orders(term);
        var found=new List<string[]>();
        using(var cmd=Command(ExactOrderSql+";"+ClaimSql.Replace("@ord","@term"))){
            cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
            cmd.Parameters.Add("@term",SqlDbType.VarChar,120).Value=term;
            using(var r=cmd.ExecuteReader()){
                while(r.Read())found.Add(new[]{Text(r,0),Text(r,1),Text(r,2)});
                if(found.Count==1 && String.Equals(found[0][0],term,StringComparison.OrdinalIgnoreCase)){
                    if(!r.NextResult())throw new InvalidDataException("청구 목록을 다시 조회하세요.");
                    lines=new List<Claim>();
                    ReadClaims(r,new[]{found[0][0]},lines,new HashSet<string>(StringComparer.OrdinalIgnoreCase));
                }
            }
        }
        return found.Count!=0?found:FindOrders(OrderSql,term,SqlDbType.NVarChar);
    }
    static void ReadClaims(SqlDataReader r,string[] batch,List<Claim> list,HashSet<string> ids,ShipmentWindow window=null){
            int n=0;
            while(r.Read()){
                var c=new Claim{Order=Text(r,0),Line=Text(r,1),Product=Text(r,2),Date=Text(r,3),Request=Text(r,4),Seq=Text(r,5),
                    Code=Text(r,6),Qty=Quantity(r,7),Name=Text(r,8),Unit=Text(r,9),Ordered=Quantity(r,10),Delivered=Quantity(r,11),DeliveredOn=Text(r,12)};
                if(window!=null){
                    c.Window=window;c.BeforeRange=Quantity(r,13);c.InRange=Quantity(r,14);c.RangeDay=Text(r,15);
                }
                if(++n>50000 || !ids.Add(c.Id) || (batch!=null && !batch.Contains(c.Order,StringComparer.OrdinalIgnoreCase)) || c.Request=="" || c.Seq=="" || c.Code=="")
                    throw new InvalidDataException("청구 순번이 중복되거나 조회 범위를 초과했습니다. ERP 청구현황을 확인하세요.");
                list.Add(c);
            }
    }
    // Limit the all-history lookup to parts counted at this site. Keep net shipment
    // totals separated by order line and robot, including shipments after the holiday.
    internal List<Claim> OpenClaims(ShipmentWindow window,string[] tracked){
        var list=new List<Claim>();
        var seen=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        var codes=(tracked??new string[0]).Where(v=>!String.IsNullOrWhiteSpace(v)).Distinct(StringComparer.OrdinalIgnoreCase).ToArray();
        for(int offset=0;offset<codes.Length;offset+=400){
            var batch=codes.Skip(offset).Take(400).ToArray();
            var names=batch.Select((_,i)=>"@part"+i).ToArray();
            var query=ClaimSql.Replace(" AND H.RCVORD_NO=@ord","")
                .Replace("D.RCVORD_NO=@ord",@"D.RCVORD_NO<>'' AND D.TITM_CD IN ("+String.Join(",",names)+@")
 AND REPLACE(D.DEMREQ_DATE,'-','')<=@toDay AND R.RCV_QTY>COALESCE(S.SENT,0) AND COALESCE(S.SENT,0)>=0");
            using(var cmd=Command(query)){
                cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
                cmd.Parameters.Add("@toDay",SqlDbType.VarChar,8).Value=window.To.ToString("yyyyMMdd",System.Globalization.CultureInfo.InvariantCulture);
                for(int i=0;i<batch.Length;i++)cmd.Parameters.Add(names[i],SqlDbType.VarChar,256).Value=batch[i];
                using(var r=cmd.ExecuteReader())ReadClaims(r,null,list,seen);
            }
        }
        return list;
    }
    internal string[] ShippedOrders(ShipmentWindow window){
        const string query=@"SELECT DISTINCT H.RCVORD_NO FROM dbo.PDTDEV_HIS H
WHERE H.UNT_CD=@site AND H.RCVORD_NO<>'' AND H.DEV_QTY>0
 AND REPLACE(H.PDTDEV_DATE,'-','') BETWEEN @fromDay AND @toDay";
        var orders=new List<string>();
        using(var cmd=Command(query)){
            window.Bind(cmd);cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
            using(var reader=cmd.ExecuteReader())while(reader.Read())orders.Add(Text(reader,0));
        }
        return orders.ToArray();
    }
    public List<Claim> ClaimsFor(string order){return ManyClaims(new[]{order});}
    internal List<Claim> ManyClaims(string[] orders,ShipmentWindow window=null){
        var list=new List<Claim>();
        var ids=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        // Each set is parameterized; keep the delivery aggregate isolated by order and robot.
        for(int offset=0;offset<orders.Length;offset+=40){
          var batch=orders.Skip(offset).Take(40).ToArray();
          var names=batch.Select((_,i)=>"@ord"+i).ToArray();
          var sql=ClaimSql.Replace("=@ord"," IN ("+String.Join(",",names)+")");
          if(window!=null){
              sql=sql.Replace("S.SENT,S.LASTDAY","S.SENT,S.LASTDAY,S.BEFOREQ,S.WINDOWQ,S.WINDOWDAY")
                  .Replace("AS LASTDAY", @"AS LASTDAY,
 SUM(CASE WHEN REPLACE(H.PDTDEV_DATE,'-','') < @fromDay THEN H.DEV_QTY ELSE 0 END) AS BEFOREQ,
 SUM(CASE WHEN REPLACE(H.PDTDEV_DATE,'-','') BETWEEN @fromDay AND @toDay THEN H.DEV_QTY ELSE 0 END) AS WINDOWQ,
 MAX(CASE WHEN REPLACE(H.PDTDEV_DATE,'-','') BETWEEN @fromDay AND @toDay THEN H.PDTDEV_DATE END) AS WINDOWDAY")
                  .Replace("AND D.TITM_CD<>''","AND D.TITM_CD<>'' AND S.WINDOWQ>0 AND S.SENT>0");
          }
          using(var cmd=Command(sql)){
            if(window!=null)window.Bind(cmd);
            cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
            for(int i=0;i<batch.Length;i++)cmd.Parameters.Add(names[i],SqlDbType.VarChar,256).Value=batch[i];
            using(var r=cmd.ExecuteReader())ReadClaims(r,batch,list,ids,window);
          }
        }
        return list;
    }
 }
 internal sealed partial class SampleCatalog : IClaims {
    internal readonly List<Claim> TestClaims=new List<Claim>();
    public List<string[]> Orders(string text){
        if(TestClaims.Count==0)for(int j=1;j<=2;j++)for(int i=0;i<3;i++){
            var a=items[i+5];
            TestClaims.Add(new Claim{Order="TEST-00"+j,Line="1",Product="ROBOT-"+j,Project=j==1?"조립라인 1호기":"이송장치 2호기",Date="20261201",Request="RQ-00"+j,Seq=(i+1).ToString(),Code=a.Code,Name=a.Name,Unit=a.Unit,Qty=j==1?10:5,Ordered=j==1?10:5,DeliveredOn="20261222"});
        }
        return TestClaims.Where(c=>c.Caption.IndexOf(text,StringComparison.OrdinalIgnoreCase)>=0 || c.Request.IndexOf(text,StringComparison.OrdinalIgnoreCase)>=0)
            .GroupBy(c=>c.Order).Select(g=>new[]{g.Key,g.First().Project,g.Key=="TEST-001"?"예시모션":""}).ToList();
    }
    public List<Claim> ClaimsFor(string order){return TestClaims.Where(c=>c.Order==order).Select(c=>c.Copy()).ToList();}
 }
}
