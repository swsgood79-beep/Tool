using System;
using System.Data;
using System.Data.SqlClient;
using System.Globalization;
using System.Linq;
using System.Collections.Generic;
using System.Net;
using System.Net.Sockets;
using System.IO;
using System.Threading;
using System.Threading.Tasks;
using System.Reflection;
using System.Text;
using System.Text.RegularExpressions;
using System.Security.Cryptography;
using System.Web.Script.Serialization;
using System.Drawing;
using System.Diagnostics;
using PendingMobile;
using System.Windows.Forms;
[assembly:AssemblyTitle("발주대비 미입고 현황")]
[assembly:AssemblyVersion("0.3.0.0")]
internal static class Source {
  internal static string Connect(string folder){
    if(!Regex.IsMatch(folder,@"^[A-Za-z]:[\\/]"))throw new InvalidDataException("이 PC에 설치된 ERP 폴더를 선택하세요.");
    if(!Path.GetFileName(folder.TrimEnd('\\')).Equals("ini",StringComparison.OrdinalIgnoreCase))folder=Path.Combine(folder,"ini");
    var candidates=new[]{"DB_Information.ini","DB_Information"}.Select(n=>Path.Combine(folder,n)).Where(File.Exists).ToArray();
    if(candidates.Length!=1 || new FileInfo(candidates[0]).Length>65536)throw new InvalidDataException("ERP 설치 폴더 또는 ini 폴더를 선택하세요.");
    var values=new List<string>(); bool inSection=false;
    foreach(var raw in File.ReadAllLines(candidates[0],Encoding.Default)){
      string t=raw.Trim();
      if(t.StartsWith("[")){inSection=t.Equals("[DB_Information]",StringComparison.OrdinalIgnoreCase);continue;}
      Match m=Regex.Match(t,@"^DatabasePath\s*=(.*)$",RegexOptions.IgnoreCase);
      if(inSection && m.Success)values.Add(m.Groups[1].Value.Trim());
    }
    if(values.Count!=1)throw new InvalidDataException("ERP 연결 설정이 없거나 중복됩니다.");
    return Configure(values[0],false);
  }
  internal const int UntrustedRoot=unchecked((int)0x80090325);
  internal static string Configure(string original,bool consent){
    var b=new SqlConnectionStringBuilder(original);
    if(b.DataSource==""||b.InitialCatalog==""||b.UserInstance||b.AttachDBFilename!=""||(b.ShouldSerialize("Context Connection")&&b.ContextConnection))throw new InvalidDataException("ERP 연결 설정을 확인하세요.");
    b.ApplicationIntent=ApplicationIntent.ReadOnly;b.Encrypt=true;b.TrustServerCertificate=consent;b.PersistSecurityInfo=false;
    b.ApplicationName="Outstanding Mobile View";b.ConnectTimeout=7;b.Pooling=false;
    return b.ConnectionString;
  }
  internal static bool CanRetry(int number,string original){
    return number==UntrustedRoot && !new SqlConnectionStringBuilder(original).TrustServerCertificate;
  }
  internal static bool PrivateAddress(IPAddress addr){
    if(addr.IsIPv4MappedToIPv6)addr=addr.MapToIPv4();
    if(IPAddress.IsLoopback(addr))return true;
    byte[] b=addr.GetAddressBytes();
    if(b.Length==16)return (b[0]&0xfe)==0xfc;
    return b[0]==10||(b[0]==172&&b[1]>=16&&b[1]<=31)||(b[0]==192&&b[1]==168);
  }
  internal static bool InternalServer(string original){
    var b=new SqlConnectionStringBuilder(original);
    if(!String.IsNullOrWhiteSpace(b.FailoverPartner)||b.ShouldSerialize("Network Library")&&!String.IsNullOrWhiteSpace(b.NetworkLibrary)&&!string.Equals(b.NetworkLibrary,"dbmssocn",StringComparison.OrdinalIgnoreCase))return false;
    string server=b.DataSource.Trim();
    if(server.StartsWith("tcp:",StringComparison.OrdinalIgnoreCase))server=server.Substring(4).Trim();
    string name=server.Split('\\',',')[0].Trim().Trim('[',']');
    if(name=="."||name.Equals("(local)",StringComparison.OrdinalIgnoreCase))return true;
    if(name.Length==0)return false;
    IPAddress addr;
    if(IPAddress.TryParse(name,out addr))return PrivateAddress(addr);
    if(Uri.CheckHostName(name)!=UriHostNameType.Dns)return false;
    try{
      var ips=Dns.GetHostAddresses(name);
      return ips.Length>0&&ips.All(PrivateAddress);
    }catch(SocketException){return false;}
  }
  internal static string SqlMessage(int n){
    string why;
    switch(n){
      case UntrustedRoot: why="서버 인증서 발급기관을 신뢰할 수 없습니다. 사내 인증서를 확인하세요.";break;
      case -2146893022: why="인증서의 서버 이름이 일치하지 않습니다.";break;
      case -2146893016: why="서버 인증서가 만료되었습니다.";break;
      case 18456: why="ERP 서버 로그인 실패 · ERP 접속 설정을 확인하세요.";break;
      case 4060: why="ERP 데이터베이스를 열 수 없습니다. 계정과 DB 설정을 확인하세요.";break;
      case 229: why="ERP 조회 권한이 부족합니다. 담당자에게 읽기 권한을 확인하세요.";break;
      case 207: case 208: why="ERP 테이블 또는 열을 찾을 수 없습니다.";break;
      case 195: why="SQL 서버가 조회 함수를 지원하지 않습니다.";break;
      case -2: why="조회 시간 초과 · 사내망과 서버 상태를 확인하세요.";break;
      case 53: case 40: case 11001: why="ERP 서버를 찾지 못했습니다. 사내망과 ERP 설정을 확인하세요.";break;
      default: why="ERP 연결 또는 조회 실패 · 담당자에게 이 번호를 알려 주세요.";break;
    }
    return "ERP SQL "+n+" · "+why;
  }
  const string Query=@"SELECT TOP (20001) m.PROJECT,h.ITM_CD,it.item,h.SCH_DATE,
 ISNULL(h.PUR_QTY,0), ISNULL(h.IN_QTY,0), __CLIENT__, cust.name
FROM dbo.PURORD_HIS h JOIN dbo.PURORD_MST m
 ON m.UNT_CD=h.UNT_CD AND m.PURORD_DATE=h.PURORD_DATE AND m.PURORD_NO=h.PURORD_NO
OUTER APPLY (
 SELECT CASE WHEN COUNT(DISTINCT i.ITM_NM)=1 THEN MIN(i.ITM_NM) END item
 FROM dbo.ITMMST_INFO i WHERE i.ITM_CD=h.ITM_CD AND i.PARTS_TYPE=h.PARTS_TYPE
) it
OUTER APPLY (
 SELECT CASE WHEN COUNT(DISTINCT c.CST_NM)=1 THEN MIN(c.CST_NM) END name
 FROM dbo.CSTMST_INFO c WHERE c.CST_CD=__CLIENT__ __UNIT__
) cust
WHERE h.UNT_CD=@unit AND ISNULL(h.PUR_QTY,0)>ISNULL(h.IN_QTY,0) AND TRY_CONVERT(date,h.PURORD_DATE) >= @start AND TRY_CONVERT(date,h.PURORD_DATE) < @end
ORDER BY h.PURORD_DATE DESC,h.PURORD_NO DESC,h.PURORD_SEQ";
  static string S(object value){return Convert.ToString(value,CultureInfo.InvariantCulture).Trim();}
  static string Day(DateTime d){return d.ToString("yyyy-MM-dd",CultureInfo.InvariantCulture);}
  static string DateValue(object value){
    if(value is DateTime)return Day((DateTime)value);
    var m=Regex.Match(S(value),@"^(\d{4})[./-]?(\d\d)[./-]?(\d\d)");
    DateTime d;
    return m.Success && DateTime.TryParseExact(m.Groups[1].Value+m.Groups[2].Value+m.Groups[3].Value,"yyyyMMdd",CultureInfo.InvariantCulture,DateTimeStyles.None,out d)?Day(d):"";
  }
  internal static byte[] Read(string connection,int days,out string summary){
    DateTime now=DateTime.Now,start=now.Date.AddDays(1-days);
    var rows=new List<object>();bool truncated=false;
    using(var db=new SqlConnection(connection)){
      db.Open();
      string customer="m.CST_CD",unit="";
      using(var meta=db.CreateCommand()){
        meta.CommandTimeout=5;
        meta.CommandText="SELECT COL_LENGTH('dbo.PURORD_HIS','CST_CD'),COL_LENGTH('dbo.CSTMST_INFO','UNT_CD')";
        using(var rd=meta.ExecuteReader()){
          if(!rd.Read())throw new InvalidDataException("ERP 필드 확인 실패");
          if(!rd.IsDBNull(0))customer="COALESCE(NULLIF(LTRIM(RTRIM(h.CST_CD)),''),m.CST_CD)";
          if(!rd.IsDBNull(1))unit=" AND c.UNT_CD=h.UNT_CD";
        }
      }
      using(var cmd=db.CreateCommand()){
        cmd.CommandTimeout=20;
        cmd.CommandText=Query.Replace("__CLIENT__",customer).Replace("__UNIT__",unit);
        cmd.Parameters.Add("@unit",SqlDbType.VarChar,12).Value="100";
        cmd.Parameters.Add("@start",SqlDbType.Date).Value=start;
        cmd.Parameters.Add("@end",SqlDbType.Date).Value=now.Date.AddDays(1);
        using(var rd=cmd.ExecuteReader()){
          while(rd.Read()){
            if(rows.Count==20000){truncated=true;break;}
            decimal qty=Convert.ToDecimal(rd[4]),received=Convert.ToDecimal(rd[5]);
            rows.Add(new {project=S(rd[0]),code=S(rd[1]),item=S(rd[2]),due=DateValue(rd[3]),left=Math.Max(0m,qty-received),customerCode=S(rd[6]),vendor=S(rd[7])==""?S(rd[6]):S(rd[7])});
          }
        }
      }
    }
    string stamp=now.ToString("yyyy-MM-dd HH:mm:ss",CultureInfo.InvariantCulture);
    summary=stamp+"   ·   미입고 "+rows.Count+"건"+(truncated?" 이상 (2만 행 제한)":"");
    return Encoding.UTF8.GetBytes(new JavaScriptSerializer{MaxJsonLength=32000000}.Serialize(new {today=Day(now),start=Day(start),asOf=stamp,truncated=truncated,rows=rows}));
  }
}
internal sealed class Link {
  internal const string Site="https://pending-orders-mobile.swsgood79gmail-com.chatgpt.site";
  internal static readonly string Dir=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"PendingMobile");
  static readonly string FileName=Path.Combine(Dir,"link-v2.bin");
  readonly byte[] secret;
  readonly string write;
  internal readonly string Id;
  internal string Url {get{return Site+"/#"+Id+"."+Hex(secret);}}
  internal static string Hex(byte[] b){return BitConverter.ToString(b).Replace("-","").ToLowerInvariant();}
  internal Link(byte[] data){
    if(data.Length!=64)throw new InvalidDataException("전용 링크를 다시 발급하세요.");
    write=Hex(data.Take(32).ToArray());secret=data.Skip(32).ToArray();
    using(var sha=SHA256.Create())Id=Hex(sha.ComputeHash(Encoding.ASCII.GetBytes(write)));
  }
  internal static Link Load(bool reset){
    Directory.CreateDirectory(Dir);
    if(!reset&&File.Exists(FileName))return new Link(ProtectedData.Unprotect(File.ReadAllBytes(FileName),null,DataProtectionScope.CurrentUser));
    var b=new byte[64];using(var rng=RandomNumberGenerator.Create())rng.GetBytes(b);
    var next=FileName+".new";File.WriteAllBytes(next,ProtectedData.Protect(b,null,DataProtectionScope.CurrentUser));
    if(File.Exists(FileName))File.Replace(next,FileName,null);else File.Move(next,FileName);
    return new Link(b);
  }
  byte[] Mac(string value){using(var h=new HMACSHA256(secret))return h.ComputeHash(Encoding.UTF8.GetBytes(value));}
  internal string Sign(string s){return Hex(Mac(s));}
  internal bool Allowed(string token){
    if(!Regex.IsMatch(token,@"\A[a-f0-9]{32}\.[a-f0-9]{64}\z"))return false;
    string proof=Sign("request:"+token.Substring(0,32));int diff=0;
    for(int i=0;i<64;i++)diff|=proof[i]^token[33+i];
    return diff==0;
  }
  internal byte[] Wrap(byte[] data,string nonce){
    using(var aes=Aes.Create()){
      aes.Key=Mac("data");aes.GenerateIV();aes.Mode=CipherMode.CBC;aes.Padding=PaddingMode.PKCS7;
      string iv=Hex(aes.IV),body;
      using(var enc=aes.CreateEncryptor())body=Convert.ToBase64String(enc.TransformFinalBlock(data,0,data.Length));
      string proof=Sign("payload:"+nonce+":"+iv+":"+body);
      return Encoding.ASCII.GetBytes("{\"iv\":\""+iv+"\",\"body\":\""+body+"\",\"proof\":\""+proof+"\"}");
    }
  }
  internal void Publish(string address){
    var req=(HttpWebRequest)WebRequest.Create(Site+"/v1/"+Id);
    req.UserAgent="PendingMobile/0.3 (Windows; ERP read-only viewer)";req.Method="PUT";req.ContentType="application/json";req.Timeout=req.ReadWriteTimeout=12000;
    req.AllowAutoRedirect=false;req.Headers[HttpRequestHeader.Authorization]="Bearer "+write;
    string sig=Sign("endpoint:"+Id+":"+address);
    byte[] d=Encoding.ASCII.GetBytes("{\"endpoint\":\""+address+"\",\"proof\":\""+sig+"\"}");
    req.ContentLength=d.Length;
    using(var s=req.GetRequestStream())s.Write(d,0,d.Length);
    using(var r=(HttpWebResponse)req.GetResponse())using(var sr=new StreamReader(r.GetResponseStream()))
      if(r.StatusCode!=HttpStatusCode.OK||sr.ReadToEnd()!="OK")throw new IOException();
  }
}
internal sealed class Host : IDisposable {
  readonly TcpListener listener=new TcpListener(IPAddress.Loopback,0);
  byte[] snapshot;
  volatile bool stopped;
  readonly string connection;
  readonly int days;
  internal readonly Link Access;
  readonly Action<string> status,net;
  readonly object sync=new object();
  Process child;
  readonly int port;
  internal Host(string configured,int range,Action<string> report,Action<string> state){
    days=range;status=report;net=state;
    Access=Link.Load(false);
    connection=configured;
    string summary;snapshot=Source.Read(connection,days,out summary);
    listener.Server.ExclusiveAddressUse=true;listener.Start(16);
    port=((IPEndPoint)listener.LocalEndpoint).Port;
    status(summary);Task.Run((Action)Accept);Task.Run((Action)Refresh);Task.Run((Action)Tunnel);
  }
  const string toolHash="2493dbc168923bb3e59e5e7716f71deced92992eea9acd6e9d74f84ac7751343";
  static bool Verified(string p){
    if(!File.Exists(p))return false;
    using(var f=File.OpenRead(p))using(var sha=SHA256.Create())return Link.Hex(sha.ComputeHash(f))==toolHash;
  }
  string Tool(){
    string path=Path.Combine(Link.Dir,"cloudflared-2026.10.7.exe");
    if(Verified(path))return path;
    net("첫 연결 준비 중 · Cloudflare 연결 프로그램 다운로드");
    var tmp=path+"."+Guid.NewGuid().ToString("N")+".tmp";
    try{
      var req=(HttpWebRequest)WebRequest.Create("https://github.com/cloudflare/cloudflared/releases/download/2026.10.7/cloudflared-windows-amd64.exe");
      req.Timeout=req.ReadWriteTimeout=60000;req.UserAgent="PendingMobile/0.3";
      using(var resp=req.GetResponse())using(var s=resp.GetResponseStream())using(var f=File.Create(tmp)){
        byte[] b=new byte[65536];int n;
        while((n=s.Read(b,0,b.Length))>0){if(stopped||f.Length>80000000)throw new IOException();f.Write(b,0,n);}
      }
      if(!Verified(tmp))throw new InvalidDataException("외부 연결 프로그램 검증 실패");
      if(File.Exists(path))File.Replace(tmp,path,null);else File.Move(tmp,path);
      return path;
    }finally{if(File.Exists(tmp))File.Delete(tmp);}
  }
  void Pause(int seconds){for(int i=0;i<seconds*5&&!stopped;i++)Thread.Sleep(200);}
  static void CloseChild(Process p){try{if(p!=null&&!p.HasExited)p.Kill();}catch{}}
  void Tunnel(){
    while(!stopped){
      Process p=null;
      try{
        var tool=Tool();if(stopped)return;
        net("외부 연결 준비 중…");
        var info=new ProcessStartInfo(tool,"tunnel --url http://127.0.0.1:"+port+" --no-autoupdate --protocol http2"){
          CreateNoWindow=true,UseShellExecute=false,RedirectStandardError=true,RedirectStandardOutput=true,WorkingDirectory=Link.Dir
        };
        string endpoint=null;int started=0;
        DataReceivedEventHandler onLine=delegate(object sender,DataReceivedEventArgs e){
          if(e.Data==null)return;
          var m=Regex.Match(e.Data,@"https://[a-z0-9]+(?:-[a-z0-9]+)+\.trycloudflare\.com\b");
          if(m.Success)Interlocked.Exchange(ref endpoint,m.Value);
          if(e.Data.IndexOf("Registered tunnel connection",StringComparison.OrdinalIgnoreCase)>=0)Interlocked.Exchange(ref started,1);
        };
        p=new Process{StartInfo=info};p.ErrorDataReceived+=onLine;p.OutputDataReceived+=onLine;
        lock(sync){if(stopped)return;p.Start();child=p;}
        p.BeginOutputReadLine();p.BeginErrorReadLine();
        var t=Stopwatch.StartNew();
        while(!stopped&&!p.HasExited&&t.Elapsed.TotalSeconds<90&&(Volatile.Read(ref endpoint)==null||Volatile.Read(ref started)==0))Thread.Sleep(200);
        if(stopped)return;
        if(p.HasExited||endpoint==null||started==0)throw new IOException();
        while(!stopped&&!p.HasExited){
          try{Access.Publish(endpoint);net("외부 연결됨 · 전용 링크를 휴대폰에 저장하세요.");}
          catch{net("고정 주소 연결 실패 · 인터넷 확인 후 자동 재시도");Pause(12);continue;}
          for(int i=0;i<90&&!stopped&&!p.HasExited;i++)Thread.Sleep(1000);
        }
      }catch(Exception){if(!stopped)net("외부 연결 실패 · 인터넷과 GitHub 접근 확인 후 재시도");}
      finally{lock(sync){CloseChild(p);child=null;if(p!=null)p.Dispose();}}
      if(!stopped){net("외부 연결 대기 · 인터넷과 GitHub 확인 · 10초 후 재시도");Pause(10);}
    }
  }
  internal static string Error(Exception e){
    var sql=e as SqlException;
    if(sql!=null)return Source.SqlMessage(sql.Number);
    if(e is SocketException)return "PC의 로컬 연결을 시작할 수 없습니다.";
    if(e is InvalidDataException)return e.Message;
    return "연결 확인 필요 · "+e.GetType().Name;
  }
  void Refresh(){
    while(!stopped){
      for(int i=0;i<60&&!stopped;i++)Thread.Sleep(1000);
      if(stopped)return;
      try{
        string summary;var data=Source.Read(connection,days,out summary);
        if(stopped)return;
        Interlocked.Exchange(ref snapshot,data);status(summary);
      }catch(Exception e){Interlocked.Exchange(ref snapshot,null);if(!stopped)status(Error(e));}
    }
  }
  void Accept(){
    while(!stopped){
      try{
        using(var client=listener.AcceptTcpClient()){
          client.ReceiveTimeout=3000;client.SendTimeout=5000;
          using(var s=client.GetStream())Respond(s);
        }
      }catch(Exception){if(stopped)return;Thread.Sleep(50);}
    }
  }
  void Respond(NetworkStream stream){
    var all=new byte[16384];int pos=0;string raw="";
    var watch=Stopwatch.StartNew();
    while(pos<all.Length && watch.ElapsedMilliseconds<3500){
      int n=stream.Read(all,pos,all.Length-pos);if(n==0)return;
      pos+=n;raw=Encoding.ASCII.GetString(all,0,pos);
      if(raw.Contains("\r\n\r\n"))break;
    }
    int end=raw.IndexOf("\r\n\r\n",StringComparison.Ordinal);
    if(end<0||stopped)return;
    string[] lines=raw.Substring(0,end).Split(new[]{"\r\n"},StringSplitOptions.None);
    var tokens=lines.Where(l=>l.StartsWith("X-Viewer:",StringComparison.OrdinalIgnoreCase)).ToArray();
    var origin=lines.Where(l=>l.StartsWith("Origin:",StringComparison.OrdinalIgnoreCase)).ToArray();
    var result="403 Forbidden";byte[] body=new byte[0];
    if(origin.Length==1&&origin[0].Substring(7).Trim()==Link.Site){
      if(lines[0]=="OPTIONS /api/orders HTTP/1.1")result="204 No Content";
      if(lines[0]=="GET /api/orders HTTP/1.1"&&tokens.Length==1){
        var token=tokens[0].Substring(9).Trim();
        if(Access.Allowed(token)){
          var data=Interlocked.CompareExchange(ref snapshot,null,null);
          if(data==null)result="503 Service Unavailable";
          else{result="200 OK";body=Access.Wrap(data,token.Substring(0,32));}
        }
      }
    }
    byte[] head=Encoding.ASCII.GetBytes("HTTP/1.1 "+result+"\r\nContent-Type: application/json\r\nContent-Length: "+body.Length+"\r\nCache-Control: no-store, private\r\nAccess-Control-Allow-Origin: "+Link.Site+"\r\nAccess-Control-Allow-Methods: GET, OPTIONS\r\nAccess-Control-Allow-Headers: X-Viewer, Cache-Control, Pragma\r\nAccess-Control-Max-Age: 600\r\nX-Content-Type-Options: nosniff\r\nConnection: close\r\n\r\n");
    if(stopped)return;
    stream.Write(head,0,head.Length);stream.Write(body,0,body.Length);
  }
  public void Dispose(){stopped=true;listener.Stop();Interlocked.Exchange(ref snapshot,null);lock(sync)CloseChild(child);}
}
internal sealed class Viewer : Form {
  readonly Color ink=Color.FromArgb(16,53,74),teal=Color.FromArgb(0,108,102);
  TextBox folder;
  Button copy;Label linkStatus;
  Label status;
  Button start,browse,open;
  NumericUpDown range;
  Host host;
  bool connecting,checking;
  Button updates;
  Label versionStatus;
  readonly System.Windows.Forms.Timer updateClock=new System.Windows.Forms.Timer{Interval=6*60*60*1000};
  async void CheckUpdates(){
    if(checking||IsDisposed)return;
    checking=true;updates.Enabled=false;versionStatus.Text="업데이트 확인 중…";
    try{
      string result=await Task.Run(()=>{
        var feed=UpdateFeed.Check(api=>UpdateFeed.Fetch("latest.txt",4096,api));
        if(feed.Version<=UpdateFeed.Current)return feed.Version==UpdateFeed.Current?"최신 버전입니다.":"배포 정보 갱신 대기";
        if(!feed.ValidInstalled())feed.Download();
        return "v"+UpdateFeed.Display(feed.Version)+" 준비 완료 · 다음 실행 시 적용";
      });
      if(!IsDisposed)versionStatus.Text=result;
    }catch(WebException){if(!IsDisposed)versionStatus.Text="GitHub 연결 실패 · 현재 버전 유지";}
    catch(Exception){if(!IsDisposed)versionStatus.Text="업데이트 검증 또는 저장 실패 · 현재 버전 유지";}
    finally{checking=false;if(!IsDisposed)updates.Enabled=true;}
  }
  void OpenAsset(string name){
    try{
      var dir=Path.Combine(Link.Dir,"help",UpdateFeed.Current.ToString());
      Directory.CreateDirectory(dir);var path=Path.Combine(dir,name);
      using(var s=Assembly.GetExecutingAssembly().GetManifestResourceStream(name))
      using(var f=File.Create(path))s.CopyTo(f);
      Launch(path);
    }catch{MessageBox.Show(this,"안내 파일을 열 수 없습니다.");}
  }
  readonly string pref=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"PendingMobile","erp-folder.txt");
  T Add<T>(T c,int x,int y,int w,int h) where T:Control{
    c.SetBounds(x,y,w,h);Controls.Add(c);return c;
  }
  Button ActionButton(string title,int x,int y,int w,EventHandler handler){
    var b=Add(new Button{Text=title,FlatStyle=FlatStyle.Flat,BackColor=teal,ForeColor=Color.White,Cursor=Cursors.Hand},x,y,w,38);
    b.FlatAppearance.BorderSize=0;b.Click+=handler;return b;
  }
  Label Line(string s,int y,int h){
    return Add(new Label{Text=s,TextAlign=ContentAlignment.MiddleLeft},22,y,516,h);
  }
  void UpdateState(){
    bool running=host!=null;
    start.Enabled=!connecting;
    browse.Enabled=range.Enabled=folder.Enabled=!connecting&&!running;
    open.Enabled=copy.Enabled=running;
    start.Text=connecting?"조회 중…":running?"조회 중지":"조회 시작";

  }
  async void Toggle(object sender,EventArgs args){
    if(connecting)return;
    if(host!=null){
      var old=host;host=null;old.Dispose();
      status.Text="조회 중지 · 다음 시작 때 기존 링크로 연결됩니다.";linkStatus.Text="외부 연결 중지";UpdateState();return;
    }
    if(String.IsNullOrWhiteSpace(folder.Text)){browse.PerformClick();if(String.IsNullOrWhiteSpace(folder.Text))return;}
    string path=folder.Text.Trim().Trim('"');
    int n=(int)range.Value;
    connecting=true;UpdateState();status.Text="ERP 발주 자료를 조회하고 있습니다…";
    try{
      Host started=null;string initial="";bool compat=false;
      Action<string> report=delegate(string message){
        if(started==null){initial=message;return;}
        if(!IsDisposed&&IsHandleCreated)try{BeginInvoke((Action)delegate{if(host==started)status.Text=(compat?"사내 인증서 호환 · ":"")+message;});}catch(InvalidOperationException){}
      };
      linkStatus.Text="ERP 조회 후 외부 연결을 시작합니다.";
      Action<string> net=delegate(string state){
        if(!IsDisposed&&IsHandleCreated)try{BeginInvoke((Action)delegate{if(host==started||connecting)linkStatus.Text=state;});}catch(InvalidOperationException){}
      };
      string original=await Task.Run(()=>Source.Connect(path));
      try{
        started=await Task.Run(()=>new Host(original,n,report,net));
      }catch(SqlException sql) when(Source.CanRetry(sql.Number,original)){
        if(IsDisposed||!(await Task.Run(()=>Source.InternalServer(original))))throw;
        compat=true;
        status.Text="사내 인증서 호환 모드로 다시 연결하고 있습니다…";
        string retry=Source.Configure(original,true);
        started=await Task.Run(()=>new Host(retry,n,report,net));
      }
      if(IsDisposed){started.Dispose();return;}
      host=started;status.Text=(compat?"사내 인증서 호환 · ":"")+initial;
      try{Directory.CreateDirectory(Path.GetDirectoryName(pref));File.WriteAllText(pref,path);File.WriteAllText(Path.Combine(Link.Dir,"days-v2.txt"),n.ToString());}catch(IOException){}catch(UnauthorizedAccessException){}
    }catch(Exception e){status.Text=Host.Error(e);linkStatus.Text="외부 연결 전";}
    finally{connecting=false;if(!IsDisposed)UpdateState();}
  }
  void Launch(string url){
    try{Process.Start(new ProcessStartInfo(url){UseShellExecute=true});}catch{MessageBox.Show(this,"기본 웹 브라우저 설정을 확인하세요.");}
  }
  Viewer(){
    Text="미입고 현황 "+UpdateFeed.Display(UpdateFeed.Current)+" · 회사 PC";
    Font=new Font("Malgun Gothic",10);ClientSize=new Size(560,534);
    AutoScaleMode=AutoScaleMode.Dpi;BackColor=Color.FromArgb(243,247,250);ForeColor=ink;
    StartPosition=FormStartPosition.CenterScreen;FormBorderStyle=FormBorderStyle.FixedSingle;MaximizeBox=false;
    var title=Line("발주대비 미입고 현황",12,43);title.Font=new Font(Font.FontFamily,16,FontStyle.Bold);
    Line("ERP 설치 폴더   ·   사업장 100   ·   읽기 전용",60,26);
    folder=Add(new TextBox(),22,94,404,32);
    try{if(File.Exists(pref))folder.Text=File.ReadAllText(pref);}catch{}
    browse=ActionButton("폴더 선택",434,88,104,delegate{
      using(var d=new FolderBrowserDialog{Description="ERP 설치 폴더 또는 ini 폴더",ShowNewFolderButton=false}){
        if(d.ShowDialog(this)==DialogResult.OK)folder.Text=d.SelectedPath;
      }
    });
    Add(new Label{Text="최근 발주",TextAlign=ContentAlignment.MiddleLeft},22,143,77,30);
    range=Add(new NumericUpDown{Minimum=1,Maximum=730,Value=90},103,145,73,32);
    Add(new Label{Text="일",TextAlign=ContentAlignment.MiddleLeft},181,143,30,30);
    start=ActionButton("조회 시작",220,138,156,Toggle);
    open=ActionButton("PC 화면 열기",384,138,154,delegate{if(host!=null)Launch(host.Access.Url);});
    status=Line("설치 폴더를 고른 후 조회 시작을 누르세요.",185,49);
    status.ForeColor=teal;
    linkStatus=Line("조회 시작 시 외부 연결도 함께 시작합니다.",234,46);linkStatus.ForeColor=teal;
    copy=ActionButton("전용 링크 복사",22,285,244,delegate{
      if(host==null)return;
      try{Clipboard.SetText(host.Access.Url);linkStatus.Text="복사했습니다. 허용된 작업자에게만 전달하세요.";}
      catch{MessageBox.Show(this,"클립보드를 사용할 수 없습니다. 다시 눌러 주세요.");}
    });
    ActionButton("기존 링크 폐기 · 재발급",276,285,262,delegate{
      if(connecting)return;
      if(MessageBox.Show(this,"모든 기존 전용 링크의 다음 조회를 차단하고 새 링크를 만들까요?","링크 재발급",MessageBoxButtons.YesNo,MessageBoxIcon.Warning)!=DialogResult.Yes)return;
      bool restart=host!=null;
      if(restart)Toggle(this,EventArgs.Empty);
      try{Link.Load(true);linkStatus.Text="기존 링크를 폐기했습니다. 새 링크를 전달하세요.";}
      catch{MessageBox.Show(this,"링크 변경 실패 · 조회를 중지하고 저장 위치를 확인하세요.");return;}
      if(restart)Toggle(this,EventArgs.Empty);
    });
    Line("링크를 가진 사람은 로그인 없이 전체 미입고 목록을 볼 수 있습니다.\r\n회사 승인 후 사용하고 거래처에는 링크를 전달하지 마세요.",335,68);
    ActionButton("예시 화면",22,426,155,delegate{OpenAsset("index.html");});
    ActionButton("사용 안내",185,426,178,delegate{OpenAsset("Guide.txt");});
    ActionButton("닫기",371,426,167,delegate{Close();});
    updates=ActionButton("업데이트 확인",22,478,155,delegate{CheckUpdates();});
    versionStatus=Add(new Label{TextAlign=ContentAlignment.MiddleLeft},189,474,350,46);
    updateClock.Tick+=delegate{CheckUpdates();};
    FormClosing+=delegate(object o,FormClosingEventArgs e){if(connecting&&e.CloseReason==CloseReason.UserClosing){e.Cancel=true;status.Text="연결 시도가 끝나면 닫을 수 있습니다.";}};
    FormClosed+=delegate{updateClock.Dispose();if(host!=null)host.Dispose();};UpdateState();
    Shown+=delegate{
      CheckUpdates();updateClock.Start();
      int n;string p=Path.Combine(Link.Dir,"days-v2.txt");
      try{if(File.Exists(p)&&int.TryParse(File.ReadAllText(p),out n)&&n>=1&&n<=730&&folder.Text.Length>0){
        range.Value=n;Toggle(this,EventArgs.Empty);
      }}catch(IOException){}catch(UnauthorizedAccessException){}
    };
  }
  [STAThread] static void Main(){
    if(UpdateFeed.LaunchInstalled())return;
    using(var mutex=new Mutex(true,@"Local\PendingMobileV02",out bool created)){
      if(!created){MessageBox.Show("이미 실행 중인 미입고 현황 창을 확인하세요.");return;}
      ServicePointManager.SecurityProtocol=SecurityProtocolType.Tls12;
      Application.EnableVisualStyles();Application.SetCompatibleTextRenderingDefault(false);Application.Run(new Viewer());
    }
  }
}
