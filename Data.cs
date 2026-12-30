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

using System.Globalization;
namespace AlphaClaims {
internal static class Source {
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
            settings.ApplicationName = "Alpha Claims";
            settings.ConnectTimeout = 8;
            return settings;
        }

        private static string Text(SqlDataReader reader, int col)
        {
            return reader.IsDBNull(col) ? "" : Convert.ToString(reader.GetValue(col)).Trim();
        }

    // EXISTS keeps header duplicates from multiplying requested quantities.
    internal const string Query=@"SELECT TOP (350001)
 X.ClaimDay,D.DEMREQ_NO,D.DEMREQ_SEQ,D.RCVORD_NO,D.RCVORD_SEQ,D.MITM_CD,
 D.TITM_CD,D.PARTS_TYPE,D.REQ_QTY,I.ITM_NM,I.STD_UNIT1
 FROM dbo.DEMREQ_HIS D
 CROSS APPLY (VALUES(LEFT(REPLACE(REPLACE(REPLACE(CONVERT(varchar(30),D.DEMREQ_DATE,112),'-',''),'/',''),'.',''),8))) X(ClaimDay)
 OUTER APPLY (SELECT TOP (1) ITM_NM,STD_UNIT1 FROM dbo.ITMMST_INFO
 WHERE ITM_CD=D.TITM_CD AND PARTS_TYPE=D.PARTS_TYPE ORDER BY ITM_NM,STD_UNIT1) I
 WHERE D.UNT_CD=@site AND D.TITM_CD<>'' AND
 (X.ClaimDay BETWEEN @a AND @b OR X.ClaimDay BETWEEN @c AND @d)
 AND EXISTS(SELECT 1 FROM dbo.DEMREQ_MST M WHERE M.UNT_CD=D.UNT_CD
 AND M.DEMREQ_DATE=D.DEMREQ_DATE AND M.DEMREQ_NO=D.DEMREQ_NO AND M.RCVORD_NO=D.RCVORD_NO)
 AND (@code=N'' OR (@exact=1 AND D.TITM_CD=@code) OR (@exact=0 AND CHARINDEX(@code,D.TITM_CD)>0))
 AND (@name=N'' OR CHARINDEX(@name,I.ITM_NM)>0) OPTION (RECOMPILE)";
    internal static List<Line> Read(Filter f,string folder){
        var found=new List<Line>();
        using(var db=new SqlConnection(ConnectionSettings(Locate(folder)).ConnectionString))
        using(var cmd=new SqlCommand(Query,db){CommandTimeout=75}){
            cmd.Parameters.Add("@site",SqlDbType.VarChar,32).Value="100";
            var dates=new[]{f.Start,f.End,f.PriorStart,f.PriorEnd};
            for(int i=0;i<4;i++)cmd.Parameters.Add("@"+"abcd"[i],SqlDbType.VarChar,8).Value=dates[i].ToString("yyyyMMdd",CultureInfo.InvariantCulture);
            cmd.Parameters.Add("@code",SqlDbType.NVarChar,200).Value=f.Code;
            cmd.Parameters.Add("@name",SqlDbType.NVarChar,200).Value=f.Name;
            cmd.Parameters.Add("@exact",SqlDbType.Bit).Value=f.Exact;
            db.Open();
            using(var r=cmd.ExecuteReader()){
                while(r.Read()){
                    if(found.Count>=350000)throw new InvalidDataException("비교 기간 포함 35만 행을 초과했습니다. 품번이나 기간을 좁혀 주세요.");
                    DateTime day;
                    if(!DateTime.TryParseExact(Text(r,0),"yyyyMMdd",CultureInfo.InvariantCulture,DateTimeStyles.None,out day)||r.IsDBNull(8))
                        throw new InvalidDataException("청구일 또는 청구수량이 비어 있거나 형식이 다릅니다. ERP 원본을 확인하세요.");
                    found.Add(new Line{Day=day,Request=Text(r,1),Seq=Text(r,2),Order=Text(r,3),OrderLine=Text(r,4),Robot=Text(r,5),
                        Code=Text(r,6),Type=Text(r,7),Qty=Convert.ToDecimal(r.GetValue(8)),Name=Text(r,9),Unit=Text(r,10)});
                }
            }
        }
        return found;
    }
    internal static List<Line> Sample(Filter f){
        var data=new List<Line>();
        string[] codes={"SGM7J-01A7A21","SGM7J-08AFA2C","BRK-SENSOR-01","LM-15-400","CABLE-3M","BOLT-M6","AR-BASE-60"};
        string[] names={"서보모터 100W","서보모터 750W","센서 브라켓","LM 가이드","신호 케이블","육각 볼트","베이스"};
        int id=0;
        for(var day=f.PriorStart;day<=f.End;day=day.AddDays(1)){
            for(int i=0;i<codes.Length;i++){
                if((day.DayOfYear+i*3)%(6+i)!=0||!f.Matches(codes[i],names[i]))continue;
                id++;data.Add(new Line{Day=day,Request="DEMO-"+id,Seq="1",Order="A"+day.ToString("yyMMdd")+"-001",OrderLine="1",
                    Robot="AR060-S1",Code=codes[i],Type="1",Name=names[i],Qty=(1+(day.Month*5+i+day.Year+day.Day)%12)*(i==5?10:1),Unit="EA"});
            }
        }
        return data;
    }
}
internal sealed class Filter {
    public DateTime Start,End;
    public bool Exact,Demo;
    public string Code="",Name="";
    public DateTime PriorStart=>Start.AddYears(-1);
    public DateTime PriorEnd=>End.AddYears(-1);
    public string Caption=>Start.ToString("yyyy.MM.dd")+" ~ "+End.ToString("yyyy.MM.dd");
    public bool Matches(string code,string name){
        return (Code==""||(Exact?String.Equals(code,Code,StringComparison.OrdinalIgnoreCase):code.IndexOf(Code,StringComparison.OrdinalIgnoreCase)>=0))
            && name.IndexOf(Name,StringComparison.OrdinalIgnoreCase)>=0;
    }
}
internal sealed class Line {
    public DateTime Day;
    public string Request,Seq,Order,OrderLine,Robot,Code,Type,Name,Unit;
    public decimal Qty;
}
internal sealed class Part {
    public Line Info;
    public Line[] Lines;
    public decimal Total,Prior;
    public int Rank;
    public string Change=>Prior>0?((Total-Prior)/Prior).ToString("+0.0%;-0.0%;0.0%"):Prior<0?"비교 제외":Total>0?"신규":"—";
    public List<Month> Months=new List<Month>();
    public int Divisor;
    public decimal Average=>Total/Divisor;
    public static List<Part> Summarize(Filter f,List<Line> data){
        var ids=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        foreach(var l in data){
            var key=String.Join("\t",l.Day.ToString("yyyyMMdd"),l.Request,l.Seq,l.Order,l.OrderLine,l.Robot,l.Code,l.Type);
            if(String.IsNullOrEmpty(l.Request)||String.IsNullOrEmpty(l.Seq)||String.IsNullOrEmpty(l.Code)||!ids.Add(key))
                throw new InvalidDataException("청구 순번이 중복되거나 누락돼 합산을 중단했습니다. ERP 청구현황을 확인하세요.");
        }
        var result=new List<Part>();
        foreach(var group in data.GroupBy(l=>new {l.Code,l.Type,l.Unit})){
            var rows=group.Where(l=>l.Day>=f.Start&&l.Day<=f.End).OrderByDescending(l=>l.Day).ThenBy(l=>l.Request).ToArray();
            var old=group.Where(l=>l.Day>=f.PriorStart&&l.Day<=f.PriorEnd).ToArray();
            if(rows.Length+old.Length==0)continue;
            var p=new Part{Info=rows.FirstOrDefault()??old[0],Lines=rows,Total=rows.Sum(l=>l.Qty),Prior=old.Sum(l=>l.Qty)};
            var sums=rows.ToLookup(l=>l.Day.ToString("yyyy-MM"));
            var past=old.ToLookup(l=>l.Day.ToString("yyyy-MM"));
            for(var m=new DateTime(f.Start.Year,f.Start.Month,1);m<=f.End;m=m.AddMonths(1)){
                string label=m.ToString("yyyy-MM");
                p.Months.Add(new Month{Label=label,Qty=sums[label].Sum(l=>l.Qty),Prior=past[m.AddYears(-1).ToString("yyyy-MM")].Sum(l=>l.Qty)});
            }
            int span=(f.End.Year-f.Start.Year)*12+f.End.Month-f.Start.Month;
            p.Divisor=f.Start==f.End.AddDays(1).AddYears(-1)?12:span>0&&f.Start.AddMonths(span)==f.End.AddDays(1)?span:p.Months.Count;
            result.Add(p);
        }
        result=result.OrderByDescending(p=>p.Total).ThenBy(p=>p.Info.Code).ToList();
        for(int i=0;i<result.Count;i++)result[i].Rank=i+1;
        return result;
    }
}
internal sealed class Month {public string Label;public decimal Qty,Prior;}
}
