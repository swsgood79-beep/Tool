using System;
using System.Linq;
using System.Data;
using System.Data.SqlClient;
using System.Collections.Generic;
using System.Text;
using System.Text.RegularExpressions;
using System.IO;
using System.Diagnostics;

namespace AlphaSpecs {
 internal class Sheet {
    public string Unit,Order,Line,Robot,Designer="",Worker="",Date="",Ticket="";
    public Customer EndCustomer;
    public string Project="";
    public string Remark="";
    public bool CustomRemark;
    internal bool Marked;
    public List<string> Requesters=new List<string>();
    public List<string> Tickets=new List<string>();
    public List<Part> Parts=new List<Part>();
    public override string ToString(){return Robot+"    ·    "+Line+"행    ·    사업장 "+Unit+"    ·    인쇄 항목 "+Parts.Count+"종";}
 }
 internal class Part {
    public string Code,Name,Spec;
    public bool FormOnly;
    public bool Printable {get{return Group>0&&(FormOnly||Value!="");}}
    public int Group;
    public bool Selected;
    public Part(string name,string code,string spec){
        Name=name;Code=code;Spec=spec;Group=PartCategory.For(this);Selected=Printable;
    }
    // Keep the ERP specification intact for de-duplication and use one presentation for the list and printout.
    public string DisplaySpec {
        get {
            if(Group!=4 || String.IsNullOrWhiteSpace(Code))return Spec;
            string kind=Code.Trim().StartsWith("RS",StringComparison.OrdinalIgnoreCase)?"내장표준":"외장포토";
            string normalized=Regex.Replace(Spec,@"\s+","").ToUpperInvariant().Replace("PHOTO","포토");
            if(Spec=="" || Spec==Code || normalized==kind)return kind;
            if(normalized.Contains(kind))return Spec;
            if(normalized.Contains("내장") || normalized.Contains("외장"))
                return kind+" (품번)  /  ERP "+Spec+" · 대조 필요";
            return kind+"  /  "+Spec;
        }
    }
    public string Value {
        get {
            var display=DisplaySpec;
            return Code==""?display:Code+(display!=""&&Code!=display?"  /  "+display:"");
        }
    }
 }
 internal partial class Orders {
    internal const string Sql=@"
SELECT TOP (5001) d.UNT_CD,d.RCVORD_NO,d.RCVORD_SEQ,d.MITM_CD,
 d.TITM_CD,i.ITM_NM,d.ITM_SIZE,d.DEMREQ_DATE,d.DEMREQ_NO,d.DEMREQ_SEQ,i.ITM_SIZE,i.PART_NO
FROM dbo.DEMREQ_HIS d LEFT JOIN dbo.ITMMST_INFO i
 ON i.ITM_CD=d.TITM_CD AND i.PARTS_TYPE=d.PARTS_TYPE
WHERE d.RCVORD_NO=@ord
ORDER BY d.UNT_CD,d.RCVORD_SEQ,d.MITM_CD,d.DEMREQ_DATE,d.DEMREQ_NO,d.DEMREQ_SEQ";
    internal const string Jobs=@"
SELECT TOP (5001) m.UNT_CD,m.RCV_ORDNO,m.RCV_ORDSEQ,
 COALESCE(NULLIF(h.ITM_CD,''),m.ITM_CD),h.PDTCMD_NO,h.PDTCMD_SEQ
FROM dbo.PDTCMD_MST m JOIN dbo.PDTCMD_HIS h ON h.UNT_CD=m.UNT_CD
 AND h.PDTCMD_DATE=m.PDTCMD_DATE AND h.PDTCMD_NO=m.PDTCMD_NO
WHERE m.RCV_ORDNO=@ord
ORDER BY m.UNT_CD,m.RCV_ORDSEQ,h.PDTCMD_DATE,h.PDTCMD_NO,h.PDTCMD_SEQ";
    internal const string Designers=@"
SELECT DISTINCT TOP (5001) H.UNT_CD,H.RCVORD_NO,H.RCVORD_SEQ,H.MITM_CD,M.REQ_EMP_CD,E.EMP_NM
FROM dbo.DEMREQ_HIS H JOIN dbo.DEMREQ_MST M
 ON M.UNT_CD=H.UNT_CD AND M.DEMREQ_DATE=H.DEMREQ_DATE AND M.DEMREQ_NO=H.DEMREQ_NO
 AND M.RCVORD_NO=H.RCVORD_NO
LEFT JOIN dbo.EMPMST_INFO E
 ON E.UNT_CD=M.UNT_CD AND E.DPT_CD=M.DPT_CD AND E.EMP_CD=M.REQ_EMP_CD
WHERE H.RCVORD_NO=@ord AND M.REQ_EMP_CD IS NOT NULL";
    internal void AssignDesigners(IEnumerable<string[]> results){
        foreach(var v in results){
            Sheet sheet;
            if(!String.Equals(v[1],order,StringComparison.OrdinalIgnoreCase)||v[4]==""||v[5]==""||
                !rows.TryGetValue(Tuple.Create(v[0],v[2],v[3].ToUpperInvariant()),out sheet))continue;
            if(!sheet.Requesters.Contains(v[5]))sheet.Requesters.Add(v[5]);
        }
        foreach(var sheet in rows.Values)
            sheet.Designer=sheet.Requesters.Count==1?sheet.Requesters[0]:"";
    }
    void ReadDesigners(SqlConnection db){
        var result=new List<string[]>();
        using(var cmd=new SqlCommand(Designers,db)){
            cmd.CommandTimeout=10;
            cmd.Parameters.Add("@ord",SqlDbType.VarChar,64).Value=order;
            using(var reader=cmd.ExecuteReader()){
                while(reader.Read()){
                    if(result.Count>=5000){Warning+=" 설계담당자 조회 한도 초과";return;}
                    result.Add(Enumerable.Range(0,6).Select(i=>Convert.ToString(reader[i]).Trim()).ToArray());
                }
            }
        }
        AssignDesigners(result);
    }
    readonly Dictionary<Tuple<string,string,string>,Sheet> rows=new Dictionary<Tuple<string,string,string>,Sheet>();
    readonly HashSet<Tuple<string,string,string,string>> seen=new HashSet<Tuple<string,string,string,string>>();
    internal string Warning="";
    readonly string order;
    internal Orders(string key){
        if(!Regex.IsMatch(key,@"^[A-Za-z0-9_-]{1,64}\z"))throw new InvalidDataException("영문자까지 포함한 수주번호를 입력하세요.");
        order=key;
    }
    internal void Add(string[] v,bool job){
        if(!String.Equals(v[1],order,StringComparison.OrdinalIgnoreCase)||v[0]==""||v[2]==""||v[3]=="")
            throw new InvalidDataException("사업장, 수주 순번 또는 로봇 품번을 확인하지 못했습니다.");
        var k=Tuple.Create(v[0],v[2],v[3].ToUpperInvariant());
        Sheet s;
        if(!rows.TryGetValue(k,out s))rows.Add(k,s=new Sheet{Unit=v[0],Order=order,Line=v[2],Robot=v[3]});
        if(job){
            if(v[4]!=""&&v[5]!=""){
                string no=v[4]+"-"+v[5];
                if(!s.Tickets.Contains(no))s.Tickets.Add(no);
                s.Ticket=s.Tickets.Count==1?s.Tickets[0]:"";
            }
        }else{
            if(!seen.Add(Tuple.Create(v[0],v[7],v[8],v[9])))throw new InvalidDataException("청구 순번이 중복되어 조회를 중지했습니다.");
            if(v[6]==""&&v.Length>10)v[6]=v[10];
            if(v[6]==""&&v.Length>11&&v[11]!=""&&v[11]!=v[4])v[6]="P/N "+v[11];
            var part=new Part(v[5],v[4],v[6]);
            if(part.Group==0)return;
            if(!s.Parts.Any(p=>p.Code==part.Code&&p.Name==part.Name&&p.Spec==part.Spec))s.Parts.Add(part);
        }
    }
    internal List<Sheet> List(){
        foreach(var sheet in rows.Values)Motor.Prepare(sheet);
        return rows.Values.OrderBy(s=>!s.Parts.Any(p=>!p.FormOnly)).ThenBy(s=>s.Unit).ThenBy(s=>s.Line.PadLeft(15,'0')).ThenBy(s=>s.Robot).ToList();
    }
    static string Locate(string folder){
        if(folder==""){
            var dirs=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
            foreach(var name in new[]{"PrimeXAR","PrimeERP"})foreach(var proc in Process.GetProcessesByName(name))
                using(proc)try{dirs.Add(Path.GetDirectoryName(proc.MainModule.FileName));}catch(Exception){}
            if(dirs.Count>1)throw new InvalidDataException("ERP가 여러 경로에서 실행 중입니다. ERP 폴더를 지정하세요.");
            folder=dirs.FirstOrDefault()??@"C:\PrimeXAR(패치)(품질)";
        }
        if(!Regex.IsMatch(folder,@"^[a-zA-Z]:[\\/]"))throw new InvalidDataException("로컬 ERP 설치 폴더를 선택하세요.");
        var dir=Path.GetFileName(folder.TrimEnd('\\')).Equals("ini",StringComparison.OrdinalIgnoreCase)?folder:Path.Combine(folder,"ini");
        var files=new[]{"DB_Information.ini","DB_Information"}.Select(n=>Path.Combine(dir,n)).Where(File.Exists).ToList();
        if(files.Count!=1||new FileInfo(files[0]).Length>65536)throw new InvalidDataException("ERP 설정을 찾지 못했습니다. ‘ERP 폴더’에서 설치 폴더나 ini 폴더를 고르세요.");
        return files[0];
    }
    static SqlConnectionStringBuilder Settings(string file,bool compat){
        string section="",text=null;
        foreach(string line in File.ReadAllLines(file,Encoding.Default)){
            var t=line.Trim();
            if(t.StartsWith("[")){section=t;continue;}
            var m=Regex.Match(t,@"^DatabasePath\s*=(.+)$",RegexOptions.IgnoreCase);
            if(String.Equals(section,"[DB_Information]",StringComparison.OrdinalIgnoreCase)&&m.Success){
                if(text!=null)throw new InvalidDataException("ERP DB 설정이 여러 개입니다.");text=m.Groups[1].Value.Trim();
            }
        }
        var b=new SqlConnectionStringBuilder(text??"");
        if(b.AttachDBFilename!=""||b.UserInstance||b.ContextConnection||b.DataSource==""||b.InitialCatalog=="")
            throw new InvalidDataException("지원하지 않는 ERP 연결 설정입니다.");
        b.ApplicationIntent=ApplicationIntent.ReadOnly;b.PersistSecurityInfo=false;b.Encrypt=true;b.TrustServerCertificate=compat;
        b.ApplicationName="Alpha Order Inspection";b.Pooling=false;b.ConnectTimeout=8;
        return b;
    }
    void Read(SqlConnection db,bool job){
        using(var cmd=new SqlCommand(job?Jobs:Sql,db)){
            cmd.CommandTimeout=18;cmd.Parameters.Add("@ord",SqlDbType.VarChar,64).Value=order;
            using(var reader=cmd.ExecuteReader()){
                int n=0;
                while(reader.Read()){
                    if(++n>5000)throw new InvalidDataException("수주 조회 한도 5,000행을 초과했습니다.");
                    Add(Enumerable.Range(0,reader.FieldCount).Select(i=>Convert.ToString(reader[i]).Trim()).ToArray(),job);
                }
            }
        }
    }
    internal void Fetch(string folder,bool compat){
        try{
            using(var db=new SqlConnection(Settings(Locate(folder),compat).ConnectionString)){
                db.Open();Read(db,false);
                try{Read(db,true);}catch(SqlException){Warning="생산지시 조회 실패 · 이동표번호 직접 확인";}
                if(db.State==ConnectionState.Open){
                    try{ReadCustomers(db);}catch(SqlException){Warning+=" 최종고객 조회 실패";}
                    try{ReadDesigners(db);}catch(SqlException){Warning+=" 설계담당자 조회 실패";}
                }
            }
        }catch(InvalidDataException){throw;}
        catch(SqlException e){
            if(Regex.IsMatch(e.Message,"인증서|certificate|SSL|TLS",RegexOptions.IgnoreCase))
                throw new InvalidDataException("서버 인증서를 확인할 수 없습니다. 인증서 설정이나 사내망 호환 옵션을 확인하세요.");
            throw new InvalidDataException("ERP 연결 또는 조회 실패 ("+e.Number+"). 사내망, ERP 폴더와 조회 권한을 확인하세요.");
        }catch(Exception){throw new InvalidDataException("ERP 설치 경로와 DB 연결 설정을 확인하세요.");}
    }
 }
}
