using System;
using System.Collections.Generic;
using System.Data;
using System.Data.SqlClient;
using System.Diagnostics;
using System.IO;
using System.Linq;
using System.Security.Cryptography;
using System.Text;
using System.Text.RegularExpressions;

namespace PurchaseInventory
{
    internal sealed class ItemResult
    {
        internal readonly Item Item;
        internal readonly Totals Erp;
        internal ItemResult(Item item, Totals erp) { Item = item; Erp = erp; }
    }

    internal sealed class OrderDetails
    {
        internal static readonly OrderDetails Missing = new OrderDetails(null, null);
        internal readonly string EndCustomer, Project;

        internal OrderDetails(string endCustomer, string project)
        {
            EndCustomer = Display(endCustomer);
            Project = Display(project);
        }

        private static string Display(string name)
        {
            return String.IsNullOrWhiteSpace(name) ? "—" : name.Replace('\r',' ').Replace('\n',' ').Trim();
        }
    }

    internal interface ICatalog : IDisposable
    {
        string SourceKey { get; }
        List<Site> Sites();
        string MovementStamp();
        string QualityDiagnostic {get;}
        List<Inspection> Inspections(CountRecord[] tracked);
        ReceiptReport Receipts(string site,string code);
        Dictionary<string,string> Deliveries(string site);
        Dictionary<string,OrderDetails> OrderNames(string site,string[] orders);
        List<PartUse> Parts(string site, string[] orders);
        List<ItemResult> Find(ItemSearch term, string site);
        Dictionary<string, Totals> Snapshots(IEnumerable<CountRecord> records);
        Dictionary<string, Totals> Snapshots(string site, string[] codes);
    }

    internal sealed partial class ErpDatabase : ICatalog
    {
        internal const int BatchSize = 200;
        internal const string ItemFilter = @"(@term = N'' OR CHARINDEX(@term,I.ITM_CD) > 0
            OR CHARINDEX(@term,I.ITM_NM) > 0 OR CHARINDEX(@term,I.ITM_SIZE) > 0
            OR CHARINDEX(@term,I.PART_NO) > 0)
        AND (@code=N'' OR (@family=0 AND CHARINDEX(UPPER(@code),UPPER(I.ITM_CD))>0)
             OR (@family=1 AND (UPPER(I.ITM_CD)=UPPER(@code) OR CHARINDEX(UPPER(@prefix),UPPER(I.ITM_CD))=1)))
        AND (@itemName=N'' OR (@exact=0 AND CHARINDEX(UPPER(@itemName),UPPER(I.ITM_NM))>0)
             OR (@exact=1 AND UPPER(LTRIM(RTRIM(I.ITM_NM)))=UPPER(@itemName)))";
        internal const string SummarySql = @"WITH Ranked AS (
    SELECT I.ITM_CD,I.ITM_NM,I.ITM_SIZE,I.PART_NO,I.STD_UNIT1,
        ROW_NUMBER() OVER(PARTITION BY I.ITM_CD,UPPER(LTRIM(RTRIM(I.ITM_NM)))
            ORDER BY I.PARTS_TYPE,I.ITM_NM,I.ITM_SIZE,I.PART_NO,I.STD_UNIT1) AS row_no
    FROM dbo.ITMMST_INFO I
    WHERE I.ITM_CD <> '' AND " + ItemFilter + @"
), SingleName AS (
    SELECT ITM_CD FROM dbo.ITMMST_INFO
    GROUP BY ITM_CD
    HAVING MIN(COALESCE(UPPER(LTRIM(RTRIM(ITM_NM))),''))=MAX(COALESCE(UPPER(LTRIM(RTRIM(ITM_NM))),''))
), Inventory AS (
    SELECT W.ITM_CD,SUM(COALESCE(W.WHO_QTY,0)) AS Received,SUM(COALESCE(W.DEV_QTY,0)) AS Issued
    FROM dbo.INVENT_WRK W
    WHERE W.UNT_CD = @site
    GROUP BY W.ITM_CD
)
SELECT R.ITM_CD,R.ITM_NM,R.ITM_SIZE,R.PART_NO,R.STD_UNIT1,I.Received,I.Issued
FROM Ranked R LEFT JOIN SingleName S ON S.ITM_CD=R.ITM_CD
LEFT JOIN Inventory I ON I.ITM_CD=S.ITM_CD
WHERE R.row_no=1
ORDER BY R.ITM_CD,R.ITM_NM";
        internal const string SitesSql = @"SELECT DISTINCT UNT_CD,UNT_NM FROM dbo.UNTMST_INFO
WHERE UNT_CD = '100' ORDER BY UNT_CD,UNT_NM";
        internal const string SnapshotSql = @"SELECT ITM_CD,SUM(COALESCE(WHO_QTY,0)),SUM(COALESCE(DEV_QTY,0))
FROM dbo.INVENT_WRK WHERE UNT_CD=@site AND ITM_CD IN ({0}) GROUP BY ITM_CD";

        // Document rows and stock movements have different granularity. Never join them on date.
        // Match the vendor on the receipt and the project on the original purchase order.
        // Return one row per receipt line even if reference data is missing or duplicated.
        internal const string ReceiptSql = @"WITH Headers AS (
    SELECT UNT_CD,PDTWHS_DATE,PDTWHS_NO,
        CASE WHEN MIN(CST_CD)=MAX(CST_CD) THEN MIN(CST_CD) END AS CST_CD
    FROM dbo.PDTWHS_MST WHERE UNT_CD=@site
    GROUP BY UNT_CD,PDTWHS_DATE,PDTWHS_NO
)
SELECT H.PDTWHS_DATE,H.WHS_QTY,
    (SELECT CASE WHEN MIN(C.CST_NM)=MAX(C.CST_NM) THEN MIN(C.CST_NM) END
     FROM dbo.CSTMST_INFO C WHERE C.CST_CD=M.CST_CD AND M.CST_CD<>'') AS Supplier,
    (SELECT CASE WHEN MIN(P.PROJECT)=MAX(P.PROJECT) THEN MIN(P.PROJECT) END
     FROM dbo.PURORD_MST P WHERE P.UNT_CD=H.UNT_CD AND P.CST_CD=M.CST_CD
        AND P.PURORD_DATE=H.PURORD_DATE AND P.PURORD_NO=H.PURORD_NO
        AND H.PURORD_NO<>'' AND M.CST_CD<>'') AS ProjectName,H.PURORD_NO,I.ITM_NM
FROM dbo.PDTWHS_HIS H
LEFT JOIN dbo.ITMMST_INFO I ON I.ITM_CD=H.ITM_CD AND I.PARTS_TYPE=H.PARTS_TYPE
JOIN Headers M ON M.UNT_CD=H.UNT_CD AND M.PDTWHS_DATE=H.PDTWHS_DATE AND M.PDTWHS_NO=H.PDTWHS_NO
WHERE H.UNT_CD=@site AND H.ITM_CD=@code
ORDER BY H.PDTWHS_DATE DESC,H.PDTWHS_NO DESC,H.PDTWHS_SEQ";
        internal const string ReceiptStockSql = @"SELECT TRD_DATE,SUM(COALESCE(WHO_QTY,0)),SUM(COALESCE(DEV_QTY,0))
FROM dbo.INVENT_WRK WHERE UNT_CD=@site AND ITM_CD=@code GROUP BY TRD_DATE";

        public ReceiptReport Receipts(string site,string code)
        {
            if (site!=Site.Alpha.Code || String.IsNullOrWhiteSpace(code) || Item.Number(code).Length>256)
                throw new InvalidDataException("입고 내역의 사업장과 품번을 확인하세요.");
            var report=new ReceiptReport();
            var number=Item.Number(code);
            var basis=Snapshots(site,new[]{code})[InventoryStore.Key(site,code)].Basis;
            report.ByName=basis!="";
            using (var cmd=Command(ReceiptSql+";"+ReceiptStockSql))
            {
                cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=site;
                cmd.Parameters.Add("@code",SqlDbType.VarChar,256).Value=number;
                using (var reader=cmd.ExecuteReader())
                {
                    while (reader.Read())
                        if(String.Equals(Item.Identity(number,Text(reader,5)),code,StringComparison.OrdinalIgnoreCase))
                            report.Lines.Add(new ReceiptLine(ReceiptReport.Day(reader.GetValue(0)),Quantity(reader,1),
                            Text(reader,2),Text(reader,3),Text(reader,4)));
                    if (!reader.NextResult()) throw new InvalidDataException("ERP 재고 입고 집계를 읽지 못했습니다.");
                    if(!report.ByName)while (reader.Read()) report.AddStock(ReceiptReport.Day(reader.GetValue(0)),Quantity(reader,1),Quantity(reader,2));
                }
            }
            return report;
        }

        // Keep one row per receipt even with ambiguous customer and order data.
        // The project key includes site, supplier and original purchase date.
        internal const string PhoneReceiptSql=@"WITH Headers AS (
    SELECT UNT_CD,PDTWHS_DATE,PDTWHS_NO,
        CASE WHEN MIN(CST_CD)=MAX(CST_CD) THEN MIN(CST_CD) END AS CST_CD
    FROM dbo.PDTWHS_MST
    WHERE UNT_CD=@site AND REPLACE(PDTWHS_DATE,'-','') BETWEEN @start AND @stop
    GROUP BY UNT_CD,PDTWHS_DATE,PDTWHS_NO
), Suppliers AS (
    SELECT CST_CD,CASE WHEN MIN(CST_NM)=MAX(CST_NM) THEN MIN(CST_NM) END AS Supplier
    FROM dbo.CSTMST_INFO WHERE CST_CD<>'' GROUP BY CST_CD
), Purchases AS (
    SELECT UNT_CD,CST_CD,PURORD_DATE,PURORD_NO,
        CASE WHEN MIN(PROJECT)=MAX(PROJECT) THEN MIN(PROJECT) END AS ProjectName
    FROM dbo.PURORD_MST WHERE UNT_CD=@site AND CST_CD<>'' AND PURORD_NO<>''
    GROUP BY UNT_CD,CST_CD,PURORD_DATE,PURORD_NO
)
SELECT H.PDTWHS_DATE,H.ITM_CD,I.ITM_NM,H.WHS_QTY,H.PURORD_NO,C.Supplier,P.ProjectName
FROM dbo.PDTWHS_HIS H
JOIN Headers M ON M.UNT_CD=H.UNT_CD AND M.PDTWHS_DATE=H.PDTWHS_DATE AND M.PDTWHS_NO=H.PDTWHS_NO
JOIN dbo.ITMMST_INFO I ON I.ITM_CD=H.ITM_CD AND I.PARTS_TYPE=H.PARTS_TYPE
LEFT JOIN Suppliers C ON C.CST_CD=M.CST_CD
LEFT JOIN Purchases P ON P.UNT_CD=H.UNT_CD AND P.CST_CD=M.CST_CD
    AND P.PURORD_DATE=H.PURORD_DATE AND P.PURORD_NO=H.PURORD_NO
WHERE H.UNT_CD=@site AND REPLACE(H.PDTWHS_DATE,'-','') BETWEEN @start AND @stop
ORDER BY H.PDTWHS_DATE DESC,H.PDTWHS_NO DESC,H.PDTWHS_SEQ";
        internal IEnumerable<string[]> PhoneReceipts(string start,string stop){
            using(var cmd=Command(PhoneReceiptSql)){
                cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
                cmd.Parameters.Add("@start",SqlDbType.VarChar,8).Value=start.Replace("-","");
                cmd.Parameters.Add("@stop",SqlDbType.VarChar,8).Value=stop.Replace("-","");
                using(var reader=cmd.ExecuteReader())
                    while(reader.Read())yield return new[]{ReceiptReport.Day(reader[0]),Item.Identity(Text(reader,1),Text(reader,2)),Warehouse.Number(Quantity(reader,3)),Text(reader,4),Text(reader,5),Text(reader,6)};
            }
        }
        // Detect committed changes by part and order. The watch query is only a wake-up
        // signal. Never post its totals directly or count a shipment more than once.
        internal const string MovementSql = @"SELECT ITM_CD,SUM(COALESCE(WHO_QTY,0)),SUM(COALESCE(DEV_QTY,0))
FROM dbo.INVENT_WRK
WHERE UNT_CD=@site AND (TRD_DATE>=@since OR TRD_DATE IN (@todayISO,@priorISO))
GROUP BY ITM_CD ORDER BY ITM_CD;
SELECT RCVORD_NO,SUM(CAST(DEV_QTY AS bigint))
FROM dbo.PDTDEV_HIS
WHERE UNT_CD=@site AND RCVORD_NO<>'' AND (PDTDEV_DATE>=@since OR PDTDEV_DATE IN (@todayISO,@priorISO))
GROUP BY RCVORD_NO ORDER BY RCVORD_NO";

        public string MovementStamp()
        {
            // Include yesterday at midnight. Keep indexed date columns unwrapped.
            var today=DateTime.Today;
            var prior=today.AddDays(-1);
            using(var cmd=Command(MovementSql))
            {
                cmd.CommandTimeout=4;
                cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=Site.Alpha.Code;
                cmd.Parameters.Add("@since",SqlDbType.VarChar,8).Value=prior.ToString("yyyyMMdd",System.Globalization.CultureInfo.InvariantCulture);
                cmd.Parameters.Add("@priorISO",SqlDbType.VarChar,10).Value=prior.ToString("yyyy-MM-dd",System.Globalization.CultureInfo.InvariantCulture);
                cmd.Parameters.Add("@todayISO",SqlDbType.VarChar,10).Value=today.ToString("yyyy-MM-dd",System.Globalization.CultureInfo.InvariantCulture);
                using(var reader=cmd.ExecuteReader())
                using(var data=new MemoryStream())
                using(var writer=new BinaryWriter(data))
                using(var sha=SHA256.Create()){
                    for(int i=0;i<2;i++){
                        if(i>0 && !reader.NextResult())throw new InvalidDataException("납품 변동을 확인하지 못했습니다.");
                        while(reader.Read()){
                            writer.Write((byte)i);
                            writer.Write(Text(reader,0));
                            writer.Write(Quantity(reader,1));
                            if(i==0)writer.Write(Quantity(reader,2));
                        }
                    }
                    writer.Flush();
                    data.Position=0;
                    return Convert.ToBase64String(sha.ComputeHash(data));
                }
            }
        }

        // One live order per business site even if delivery has multiple lines or slips.
        internal const string DeliverySql = @"SELECT H.RCVORD_NO,MIN(H.PDTDEV_DATE)
FROM dbo.PDTDEV_HIS H
WHERE H.UNT_CD=@site AND H.RCVORD_NO <> ''
GROUP BY H.RCVORD_NO
HAVING SUM(CAST(H.DEV_QTY AS bigint)) > 0";
        internal const string PartsSql = @"SELECT D.RCVORD_NO,D.TITM_CD,SUM(CAST(D.REQ_QTY AS bigint)),I.ITM_NM
FROM dbo.DEMREQ_HIS D
LEFT JOIN dbo.ITMMST_INFO I ON I.ITM_CD=D.TITM_CD AND I.PARTS_TYPE=D.PARTS_TYPE
WHERE D.UNT_CD=@site AND D.RCVORD_NO IN ({0}) AND D.TITM_CD <> ''
GROUP BY D.RCVORD_NO,D.TITM_CD,I.ITM_NM
HAVING SUM(CAST(D.REQ_QTY AS bigint)) > 0";

        public Dictionary<string,string> Deliveries(string site)
        {
            var active = new Dictionary<string,string>(StringComparer.OrdinalIgnoreCase);
            using (var cmd = Command(DeliverySql))
            {
                cmd.Parameters.Add("@site", SqlDbType.VarChar, 32).Value = site;
                using (var reader = cmd.ExecuteReader())
                    while (reader.Read())
                    {
                        string order = Text(reader, 0);
                        if (order.Length > 0) active[order] = ReceiptReport.Day(reader.GetValue(1));
                    }
            }
            return active;
        }

        // Keep customer and project display independent from the orders that drive deductions.
        // Duplicated or ambiguous headers must never create extra movements.
        internal const string OrderNamesSql = @"SELECT RCVORD_NO,
 CASE WHEN MIN(EndCustomer)=MAX(EndCustomer) THEN MIN(EndCustomer) END,
 CASE WHEN MIN(ProjectName)=MAX(ProjectName) THEN MIN(ProjectName) END
FROM (
 SELECT R.RCVORD_NO, NULLIF(LTRIM(RTRIM(R.CLIENT)),'') AS EndCustomer,
        NULLIF(LTRIM(RTRIM(R.PROJECT)),'') AS ProjectName
 FROM dbo.RCVORD_MST R
 WHERE R.UNT_CD=@site AND R.RCVORD_NO IN ({0})
) AS names
GROUP BY RCVORD_NO";

        public Dictionary<string,OrderDetails> OrderNames(string site,string[] orders)
        {
            var result=new Dictionary<string,OrderDetails>(StringComparer.OrdinalIgnoreCase);
            for(int offset=0;offset<orders.Length;offset+=BatchSize){
                var batch=orders.Skip(offset).Take(BatchSize).ToArray();
                var names=batch.Select((_,i)=>"@order"+i).ToArray();
                using(var cmd=Command(String.Format(OrderNamesSql,String.Join(",",names)))){
                    cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=site;
                    for(int i=0;i<batch.Length;i++)cmd.Parameters.Add(names[i],SqlDbType.VarChar,256).Value=batch[i];
                    using(var reader=cmd.ExecuteReader())
                        while(reader.Read())result[Text(reader,0)]=new OrderDetails(Text(reader,1),Text(reader,2));
                }
            }
            return result;
        }

        public List<PartUse> Parts(string site, string[] orders)
        {
            var parts = new List<PartUse>();
            for (int offset = 0; offset < orders.Length; offset += BatchSize)
            {
                var batch = orders.Skip(offset).Take(BatchSize).ToArray();
                var names = batch.Select((_,i) => "@ord" + i).ToArray();
                using (var cmd = Command(String.Format(PartsSql, String.Join(",", names))))
                {
                    cmd.Parameters.Add("@site", SqlDbType.VarChar, 32).Value = site;
                    for (int i = 0; i < batch.Length; i++)
                        cmd.Parameters.Add(names[i], SqlDbType.VarChar, 256).Value = batch[i];
                    using (var reader = cmd.ExecuteReader())
                        while (reader.Read())
                            parts.Add(new PartUse(Text(reader, 0), Item.Identity(Text(reader, 1),Text(reader,3)), Quantity(reader, 2)));
                }
            }
            return parts;
        }

        private readonly SqlConnection connection;
        public string SourceKey { get; private set; }

        internal ErpDatabase(string folder)
        {
            var settings = ConnectionSettings(Locate(folder));
            using (var hash = SHA256.Create())
            {
                var location = settings.DataSource.Trim().ToUpperInvariant() + "\n" + settings.InitialCatalog.Trim().ToUpperInvariant();
                SourceKey = BitConverter.ToString(hash.ComputeHash(Encoding.UTF8.GetBytes(location))).Replace("-", "");
            }
            connection = new SqlConnection(settings.ConnectionString);
            try
            {
                connection.Open();
            }
            catch
            {
                connection.Dispose();
                throw;
            }
        }

        private static string Locate(string folder)
        {
            if (String.IsNullOrWhiteSpace(folder))
            {
                var folders = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
                foreach (var name in new[] { "PrimeXAR", "PrimeERP" })
                foreach (var process in Process.GetProcessesByName(name))
                {
                    using (process)
                    {
                        try { folders.Add(Path.GetDirectoryName(process.MainModule.FileName)); }
                        catch (System.ComponentModel.Win32Exception) { }
                        catch (InvalidOperationException) { }
                    }
                }
                if (folders.Count != 1)
                    throw new InvalidDataException("ERP 폴더에서 PrimeERP 또는 PrimeXAR 설치 폴더를 선택하세요.");
                folder = folders.Single();
            }
            if (!Regex.IsMatch(folder, @"^[A-Za-z]:[\\/]"))
                throw new InvalidDataException("이 PC에 있는 ERP 설치 폴더를 선택하세요.");
            string trimmed = folder.TrimEnd('\\', '/');
            string ini = Path.GetFileName(trimmed).Equals("ini", StringComparison.OrdinalIgnoreCase) ? trimmed : Path.Combine(folder, "ini");
            var candidates = new[] { "DB_Information.ini", "DB_Information" }
                .Select(name => Path.Combine(ini, name)).Where(File.Exists).ToArray();
            if (candidates.Length != 1 || new FileInfo(candidates[0]).Length > 65536)
                throw new InvalidDataException("선택한 폴더의 ERP 연결 설정 파일을 확인하세요.");
            return candidates[0];
        }

        private static SqlConnectionStringBuilder ConnectionSettings(string ini)
        {
            string section = "";
            string value = null;
            foreach (string line in File.ReadLines(ini, Encoding.Default))
            {
                string text = line.Trim();
                if (text.StartsWith("[", StringComparison.Ordinal))
                    section = text;
                else if (section.Equals("[DB_Information]", StringComparison.OrdinalIgnoreCase))
                {
                    Match match = Regex.Match(text, @"^DatabasePath\s*=(.+)$", RegexOptions.IgnoreCase);
                    if (!match.Success)
                        continue;
                    if (value != null)
                        throw new InvalidDataException("ERP 연결 설정이 여러 개입니다.");
                    value = match.Groups[1].Value.Trim();
                }
            }
            var settings = new SqlConnectionStringBuilder(value ?? "");
            if (settings.DataSource == "" || settings.InitialCatalog == "" || settings.AttachDBFilename != "" || settings.UserInstance || settings.ContextConnection)
                throw new InvalidDataException("ERP 연결 설정의 서버와 데이터베이스 항목을 확인하세요.");
            return ApplyErpSettings(settings);
        }

        internal static SqlConnectionStringBuilder ApplyErpSettings(SqlConnectionStringBuilder settings)
        {
            settings.ApplicationIntent = ApplicationIntent.ReadOnly;
            settings.PersistSecurityInfo = false;
            settings.Encrypt = true;
            // The internal ERP uses a private certificate. Scope compatibility to this SQL connection.
            settings.TrustServerCertificate = true;
            settings.ApplicationName = "Purchase Inventory";
            settings.ConnectTimeout = 8;
            return settings;
        }

        private SqlCommand Command(string sql)
        {
            return new SqlCommand(sql, connection) { CommandTimeout = 18 };
        }

        private static string Text(SqlDataReader reader, int col)
        {
            return reader.IsDBNull(col) ? "" : Convert.ToString(reader.GetValue(col)).Trim();
        }

        private static decimal Quantity(SqlDataReader reader, int col)
        {
            return reader.IsDBNull(col) ? 0 : Math.Round(Convert.ToDecimal(reader.GetValue(col)), 6);
        }

        public List<Site> Sites()
        {
            var sites = new List<Site>();
            using (var command = Command(SitesSql))
            using (var reader = command.ExecuteReader())
            {
                while (reader.Read())
                    sites.Add(new Site(Text(reader, 0), Text(reader, 1)));
            }
            return sites.Where(site => site.Code != "").GroupBy(site => site.Code, StringComparer.OrdinalIgnoreCase)
                .Select(group => group.First()).ToList();
        }

        public List<ItemResult> Find(ItemSearch term, string site)
        {
            var at = DateTime.UtcNow;
            var rows = new List<ItemResult>();
            using (var command = Command(SummarySql))
            {
                command.Parameters.Add("@term", SqlDbType.NVarChar, 120).Value = term.Term;
                command.Parameters.Add("@code",SqlDbType.NVarChar,120).Value=term.Code;
                command.Parameters.Add("@prefix",SqlDbType.NVarChar,121).Value=term.Code+"-";
                command.Parameters.Add("@family",SqlDbType.Bit).Value=term.FamilyOnly;
                command.Parameters.Add("@itemName",SqlDbType.NVarChar,120).Value=term.Name;
                command.Parameters.Add("@exact",SqlDbType.Bit).Value=term.ExactName;
                command.CommandTimeout = 60;
                command.Parameters.Add("@site", SqlDbType.VarChar, 32).Value = site;
                using (var reader = command.ExecuteReader())
                {
                    while (reader.Read())
                    {
                        var item = new Item(Text(reader, 0), Text(reader, 1), Text(reader, 2), Text(reader, 3), Text(reader, 4));
                        rows.Add(new ItemResult(item, new Totals(Quantity(reader, 5), Quantity(reader, 6), at, !reader.IsDBNull(5))));
                    }
                }
            }
            return rows.GroupBy(x=>x.Item.Id,StringComparer.OrdinalIgnoreCase).Select(g=>g.First()).ToList();
        }

        public Dictionary<string, Totals> Snapshots(IEnumerable<CountRecord> records)
        {
            var values = new Dictionary<string, Totals>(StringComparer.OrdinalIgnoreCase);
            foreach (var group in records.GroupBy(row => row.Site.Code))
            {
                var codes = group.Select(row => row.Item.Id).ToArray();
                for (int offset = 0; offset < codes.Length; offset += BatchSize)
                {
                    foreach (var pair in Snapshots(group.Key, codes.Skip(offset).Take(BatchSize).ToArray()))
                        values[pair.Key] = pair.Value;
                }
            }
            return values;
        }

        public Dictionary<string, Totals> Snapshots(string site, string[] codes)
        {
            var at = DateTime.UtcNow;
            var result = codes.ToDictionary(code => InventoryStore.Key(site, code),
                code => new Totals(0, 0, at, false), StringComparer.OrdinalIgnoreCase);
            if (codes.Length == 0)
                return result;
            if (site == "" || codes.Length > BatchSize)
                throw new InvalidDataException("동기화할 사업장과 품번을 확인하세요.");
            var numbers=codes.Select(Item.Number).Distinct(StringComparer.OrdinalIgnoreCase).ToArray();
            var names=numbers.Select((_,i)=>"@item"+i).ToArray();
            var master=new Dictionary<string,HashSet<string>>(StringComparer.OrdinalIgnoreCase);
            var stock=new Dictionary<string,Totals>(StringComparer.OrdinalIgnoreCase);
            using(var cmd=Command(String.Format(SnapshotSql+";"+MasterSql,String.Join(",",names)))){
                BindNumbers(cmd,site,numbers);
                using(var rd=cmd.ExecuteReader()){
                    while(rd.Read())stock[Text(rd,0)]=new Totals(Quantity(rd,1),Quantity(rd,2),at);
                    if(!rd.NextResult())throw new InvalidDataException("ERP 품목정보 확인 실패");
                    while(rd.Read()){
                        string part=Text(rd,0);
                        if(!master.TryGetValue(part,out var labels))master[part]=labels=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
                        labels.Add(Item.Identity(part,Text(rd,1)));
                    }
                }
            }
            var split=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
            foreach(string id in codes){
                var part=Item.Number(id);var key=InventoryStore.Key(site,id);
                if(!master.TryGetValue(part,out var labels) || !labels.Contains(id) || Item.Label(id)==""){
                    result[key]=new Totals(0,0,at,false,"missing");
                }else if(labels.Count>1){
                    split.Add(part);
                    result[key]=new Totals(0,0,at,false,"named");
                }else if(stock.TryGetValue(part,out var total))result[key]=total;
            }
            if(split.Count!=0){
                var parts=split.ToArray();
                using(var cmd=Command(String.Format(NamedReceiptSql,String.Join(",",names.Take(parts.Length))))){
                    BindNumbers(cmd,site,parts);
                    using(var rd=cmd.ExecuteReader()){
                        while(rd.Read()){
                            var key=InventoryStore.Key(site,Item.Identity(Text(rd,0),Text(rd,1)));
                            if(result.TryGetValue(key,out var value) && value.Basis=="named")
                                result[key]=new Totals(value.Received+Quantity(rd,2),0,at,true,"named");
                        }
                    }
                }
            }
            return result;
        }
        static void BindNumbers(SqlCommand cmd,string site,string[] codes){
            cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value=site;
            for(int i=0;i<codes.Length;i++)cmd.Parameters.Add("@item"+i,SqlDbType.VarChar,256).Value=codes[i];
        }
        internal const string MasterSql = @"SELECT ITM_CD,ITM_NM FROM dbo.ITMMST_INFO WHERE ITM_CD IN ({0})";
        // INVENT_WRK has no part type. Only a receipt with the exact master key can
        // change named stock. Never fan a code-wide total out to multiple items.
        internal const string NamedReceiptSql = @"SELECT H.ITM_CD,I.ITM_NM,SUM(COALESCE(H.WHS_QTY,0))
FROM dbo.PDTWHS_HIS H JOIN dbo.ITMMST_INFO I ON I.ITM_CD=H.ITM_CD AND I.PARTS_TYPE=H.PARTS_TYPE
WHERE H.UNT_CD=@site AND H.ITM_CD IN ({0})
 AND EXISTS(SELECT 1 FROM dbo.PDTWHS_MST M WHERE M.UNT_CD=H.UNT_CD AND M.PDTWHS_DATE=H.PDTWHS_DATE AND M.PDTWHS_NO=H.PDTWHS_NO)
GROUP BY H.ITM_CD,I.ITM_NM";

        public void Dispose() { connection.Dispose(); }
    }
    internal sealed partial class ErpDatabase
    {
        // Query the master directly. The inventory view intentionally selects a single row per code.
        internal const string DuplicateSql=@"SELECT ITM_CD,ITM_NM,PARTS_TYPE,USE_TYPE,ITM_SIZE,STD_UNIT1
FROM (
    SELECT ITM_CD,ITM_NM,PARTS_TYPE,USE_TYPE,ITM_SIZE,STD_UNIT1,
        COUNT(*) OVER (PARTITION BY UPPER(LTRIM(RTRIM(ITM_CD)))) AS Registrations
    FROM dbo.ITMMST_INFO
    WHERE LTRIM(RTRIM(ITM_CD))<>''
) AS Items
WHERE Registrations>1
ORDER BY ITM_CD,PARTS_TYPE";
        internal List<string[]> DuplicateItems(){
            var rows=new List<string[]>();
            using(var cmd=Command(DuplicateSql)){
                cmd.CommandTimeout=60;
                using(var reader=cmd.ExecuteReader())
                    while(reader.Read())rows.Add(Enumerable.Range(0,6).Select(i=>Text(reader,i)).ToArray());
            }
            return rows;
        }
    }
    internal sealed class DuplicateGroup
    {
        internal readonly string Code,Status;
        internal readonly string[][] Rows;
        internal DuplicateGroup(IGrouping<string,string[]> group){
            Code=group.Key;Rows=group.ToArray();
            var names=Rows.Select(row=>InventoryStore.CleanPartName(row[1])).Distinct(StringComparer.OrdinalIgnoreCase).ToArray();
            Status=names.Count(n=>n!="")>1?"품명 다름":names.Contains("")?"품명 누락":"품명 같음";
        }
        internal static List<DuplicateGroup> Collect(IEnumerable<string[]> rows){
            return rows.Where(r=>!String.IsNullOrWhiteSpace(r[0])).GroupBy(r=>r[0].Trim(),StringComparer.OrdinalIgnoreCase)
                .Where(g=>g.Count()>1).Select(g=>new DuplicateGroup(g))
                .OrderBy(g=>g.Status=="품명 다름"?0:g.Status=="품명 누락"?1:2)
                .ThenBy(g=>g.Code,StringComparer.OrdinalIgnoreCase).ToList();
        }
        internal static readonly string[] Headers={"구분","품번","품명","부품구분","사용코드","규격","단위"};
        internal IEnumerable<string[]> Values(){
            foreach(var row in Rows)yield return new[]{Status}.Concat(row).ToArray();
        }
        internal static void WriteReport(Stream output,IEnumerable<DuplicateGroup> groups){
            using(var text=new StreamWriter(output,new UTF8Encoding(true),8192,true)){
                string Cell(string value){
                    var s=value.Replace('\r',' ').Replace('\n',' ').Replace('\t',' ').Trim();
                    if(s.Length>0 && "=+-@".Contains(s[0]))s="'"+s;
                    return "\""+s.Replace("\"","\"\"")+"\"";
                }
                text.WriteLine(String.Join(",",Headers.Select(Cell)));
                foreach(var group in groups)
                    foreach(var row in group.Values())text.WriteLine(String.Join(",",row.Select(Cell)));
            }
        }
    }
}
