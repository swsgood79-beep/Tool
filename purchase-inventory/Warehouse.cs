using System;
using System.Globalization;
using System.Linq;
using System.Collections.Generic;
using System.Net;
using System.Net.Sockets;
using System.IO;
using System.Threading;
using System.Threading.Tasks;
using System.Text;
using System.Text.RegularExpressions;
using System.Security.Cryptography;
using System.Diagnostics;

namespace PurchaseInventory {
internal sealed class WarehouseLink {
  internal const string Site="https://purchase-stock-mobile.swsgood79gmail-com.chatgpt.site";
  internal static readonly string Dir=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"AlphaRobot","PurchaseInventory","Phone");

  readonly byte[] secret;
  readonly string write;
  internal readonly string Id;
  internal string Url {get{return Site+"/#"+Id+"."+Hex(secret);}}
  internal static string Hex(byte[] b){return BitConverter.ToString(b).Replace("-","").ToLowerInvariant();}
  internal WarehouseLink(byte[] data){
    if(data.Length!=64)throw new InvalidDataException("전용 링크를 다시 발급하세요.");
    write=Hex(data.Take(32).ToArray());secret=data.Skip(32).ToArray();
    using(var sha=SHA256.Create())Id=Hex(sha.ComputeHash(Encoding.ASCII.GetBytes(write)));
  }
  internal static bool ValidSource(string source)=>Regex.IsMatch(source??"",@"\A[0-9A-F]{64}\z");
  internal static WarehouseLink Load(string source,bool reset,bool existingOnly=false){
    if(!ValidSource(source))throw new InvalidDataException("ERP를 연결하세요.");
    var FileName=Path.Combine(Dir,source+".bin");
    Directory.CreateDirectory(Dir);
    if(!reset&&File.Exists(FileName))return new WarehouseLink(ProtectedData.Unprotect(File.ReadAllBytes(FileName),null,DataProtectionScope.CurrentUser));
    if(existingOnly)throw new InvalidDataException("저장된 전용 링크를 찾지 못했습니다. 휴대폰 연결을 다시 설정하세요.");
    var b=new byte[64];using(var rng=RandomNumberGenerator.Create())rng.GetBytes(b);
    var next=FileName+".new";File.WriteAllBytes(next,ProtectedData.Protect(b,null,DataProtectionScope.CurrentUser));
    if(File.Exists(FileName))File.Replace(next,FileName,null);else File.Move(next,FileName);
    return new WarehouseLink(b);
  }
  byte[] Mac(string value){using(var h=new HMACSHA256(secret))return h.ComputeHash(Encoding.UTF8.GetBytes(value));}
  internal string Sign(string s){return Hex(Mac(s));}
  internal static bool Equal(string a,string b){
    if(a==null||b==null||a.Length!=b.Length)return false;
    int diff=0;for(int i=0;i<a.Length;i++)diff|=a[i]^b[i];return diff==0;
  }
  internal string Read(string nonce,string iv,string body,string proof,string address){
    if(!Equal(proof,Sign("stock:"+address+":"+nonce+":"+iv+":"+body)))return null;
    using(var aes=Aes.Create()){
      aes.Key=Mac("input");aes.IV=Convert.FromBase64String(iv);
      var bytes=Convert.FromBase64String(body);
      using(var d=aes.CreateDecryptor())return Encoding.UTF8.GetString(d.TransformFinalBlock(bytes,0,bytes.Length));
    }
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
    req.UserAgent="PurchaseInventory/0.35";req.Method="PUT";req.ContentType="application/json";req.Timeout=req.ReadWriteTimeout=12000;
    req.AllowAutoRedirect=false;req.Headers[HttpRequestHeader.Authorization]="Bearer "+write;
    string sig=Sign("endpoint:"+Id+":"+address);
    byte[] d=Encoding.ASCII.GetBytes("{\"endpoint\":\""+address+"\",\"proof\":\""+sig+"\"}");
    req.ContentLength=d.Length;
    using(var s=req.GetRequestStream())s.Write(d,0,d.Length);
    using(var r=(HttpWebResponse)req.GetResponse())using(var sr=new StreamReader(r.GetResponseStream()))
      if(r.StatusCode!=HttpStatusCode.OK||sr.ReadToEnd()!="OK")throw new IOException();
  }
}

internal sealed class Warehouse:IDisposable {
  internal readonly string Source;
  internal readonly WarehouseLink Access;
  internal volatile string Address;
  internal bool Ready=>Address!=null&&!stopped;
  readonly TcpListener listener=new TcpListener(IPAddress.Loopback,0);
  readonly object sync=new object();
  readonly Action<string> net;
  readonly Func<Warehouse,string[],string> handler;
  internal readonly PhoneDesk Desk=new PhoneDesk();
  readonly Dictionary<string,DateTime> seen=new Dictionary<string,DateTime>();
  readonly Queue<DateTime> errors=new Queue<DateTime>();
  volatile bool stopped;
  Process child;
  internal int port;
  internal Warehouse(string source, WarehouseLink link, Action<string> status, Func<Warehouse,string[],string> handle){
    Source=source;Access=link;net=status;handler=handle;
  }
  internal void Start(){
    ServicePointManager.SecurityProtocol|=SecurityProtocolType.Tls12;
    listener.Server.ExclusiveAddressUse=true;listener.Start(16);
    port=((IPEndPoint)listener.LocalEndpoint).Port;
    // The two lifetime loops block on sockets and process events. Keep
    // the shared pool free for interactive ERP queries on small PCs.
    Task.Factory.StartNew(Accept,CancellationToken.None,TaskCreationOptions.LongRunning,TaskScheduler.Default);
    Task.Factory.StartNew(Tunnel,CancellationToken.None,TaskCreationOptions.LongRunning,TaskScheduler.Default);
  }
  public void Dispose(){
    stopped=true;Address=null;
    try{listener.Stop();}catch{}
    lock(sync){CloseChild(child);}
  }
  internal static string Version(CountRecord r){
    if(r==null)return "new";
    var value=String.Join("|",r.Baseline.ReadAt.Ticks.ToString(),Number(r.Physical),Number(r.Managed),r.Deductions.Count.ToString(),r.History.Count.ToString(),Number(r.ManualAfter),Number(r.ReceivedAfter),Number(r.IssuedAfter),r.FieldLog.Count.ToString(),Number(r.FieldQty));
    using(var hash=SHA256.Create())return WarehouseLink.Hex(hash.ComputeHash(Encoding.UTF8.GetBytes(value)));
  }
  internal static string Number(decimal n)=>n.ToString("0.############################",CultureInfo.InvariantCulture);
  internal static string Pack(params string[] fields)=>String.Join(".",fields.Select(f=>Convert.ToBase64String(Encoding.UTF8.GetBytes(f??""))));
  internal static string Fail(string message)=>Pack("error",message);
  const string toolHash="2493dbc168923bb3e59e5e7716f71deced92992eea9acd6e9d74f84ac7751343";
  static bool Verified(string p){
    if(!File.Exists(p))return false;
    using(var f=File.OpenRead(p))using(var sha=SHA256.Create())return WarehouseLink.Hex(sha.ComputeHash(f))==toolHash;
  }
  string Tool(){
    string path=Path.Combine(WarehouseLink.Dir,"cloudflared-2026.10.7.exe");
    if(Verified(path))return path;
    net("첫 연결 준비 중 · Cloudflare 연결 프로그램 다운로드");
    var tmp=path+"."+Guid.NewGuid().ToString("N")+".tmp";
    try{
      var req=(HttpWebRequest)WebRequest.Create("https://github.com/cloudflare/cloudflared/releases/download/2026.10.7/cloudflared-windows-amd64.exe");
      req.Timeout=req.ReadWriteTimeout=60000;req.UserAgent="PurchaseInventory/0.35";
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
          CreateNoWindow=true,UseShellExecute=false,RedirectStandardError=true,RedirectStandardOutput=true,WorkingDirectory=WarehouseLink.Dir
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
          try{Access.Publish(endpoint);Address=endpoint;net("휴대폰 연결됨 · 전용 링크를 사용하세요.");}
          catch{net("고정 주소 연결 실패 · 인터넷 확인 후 자동 재시도");Pause(12);continue;}
          for(int i=0;i<90&&!stopped&&!p.HasExited;i++)Thread.Sleep(1000);
        }
      }catch(Exception){if(!stopped)net("외부 연결 실패 · 인터넷과 GitHub 접근 확인 후 재시도");}
      finally{Address=null;lock(sync){CloseChild(p);child=null;if(p!=null)p.Dispose();}}
      if(!stopped){net("외부 연결 대기 · 인터넷과 GitHub 확인 · 10초 후 재시도");Pause(10);}
    }
  }
  // One-use write tickets are created only after a signed list request.
  // A retry cannot commit twice, including after the PC is restarted.
  internal byte[] ProcessMessage(string envelope){
    var parts=envelope.Split(':');
    var address=Address;
    if(!Ready||parts.Length!=4||!Regex.IsMatch(parts[0],@"\A[a-f0-9]{32}\z"))return null;
    string plain=Access.Read(parts[0],parts[1],parts[2],parts[3],address);
    if(plain==null)return null;
    var fields=plain.Split('.').Select(f=>Encoding.UTF8.GetString(Convert.FromBase64String(f))).ToArray();
    var now=DateTime.UtcNow;
    foreach(var expired in seen.Where(kv=>kv.Value<=now).Select(kv=>kv.Key).ToArray())seen.Remove(expired);
    while(errors.Count>0 && errors.Peek()<now.AddMinutes(-2))errors.Dequeue();
    string answer;
    if(fields.Length==1&&(fields[0]=="list" || fields[0]=="ticket")){
      if(seen.Count>=100)seen.Remove(seen.OrderBy(kv=>kv.Value).First().Key);
      var key=new byte[24];using(var rng=RandomNumberGenerator.Create())rng.GetBytes(key);
      var ticket=WarehouseLink.Hex(key);
      answer=fields[0]=="ticket"?Pack("ticket",ticket):handler(this,new[]{"list",ticket});
      seen[ticket]=now.AddMinutes(10);
    }else if(fields.Length==7 && (fields[0]=="count" || fields[0]=="deduct" || PhoneDesk.Supported(fields[0]))){
      if(!seen.Remove(fields[6]))answer=Fail("이미 처리했거나 입력 시간이 지났습니다. 재고를 다시 확인하세요.");
      else if(errors.Count>=5)answer=Fail("입력 오류가 반복되었습니다. 2분 후에 다시 시도하세요.");
      else{
        answer=handler(this,fields);
        if(answer.StartsWith(Pack("error")+".") || answer.StartsWith(Pack("denied")+"."))errors.Enqueue(now);
      }
    }else return null;
    return Ready && address==Address ? Access.Wrap(Encoding.UTF8.GetBytes(answer),parts[0]):null;
  }
  void Accept(){
    while(!stopped){
      try{
        using(var c=listener.AcceptTcpClient()){
          c.ReceiveTimeout=4500;c.SendTimeout=8000;
          using(var stream=c.GetStream())Reply(stream);
        }
      }catch(Exception){if(!stopped)Thread.Sleep(30);}
    }
  }
  internal void Reply(Stream stream){
    var bytes=new byte[110592];
    int n=0,end=-1;
    while(n<12288){
      int k=stream.Read(bytes,n,bytes.Length-n);if(k==0)return;n+=k;
      end=Encoding.ASCII.GetString(bytes,0,n).IndexOf("\r\n\r\n",StringComparison.Ordinal);
      if(end>=0)break;
    }
    if(end<0||end>12288)return;
    var lines=Encoding.ASCII.GetString(bytes,0,end).Split(new[]{"\r\n"},StringSplitOptions.None);
    string Header(string key)=>lines.Skip(1).Where(l=>l.StartsWith(key+":",StringComparison.OrdinalIgnoreCase)).Select(l=>l.Substring(key.Length+1).Trim()).SingleOrDefault();
    byte[] data=null;
    if(lines[0]=="POST /stock HTTP/1.1" && Header("Origin")==WarehouseLink.Site &&
       Header("Transfer-Encoding")==null && (Header("Content-Type")??"").Split(';')[0]=="text/plain" &&
       int.TryParse(Header("Content-Length"),out int length) && length>0 && length<=96000){
      int at=end+4;
      while(n<at+length){int k=stream.Read(bytes,n,at+length-n);if(k<=0)return;n+=k;}
      if(n==at+length)data=ProcessMessage(Encoding.ASCII.GetString(bytes,at,length));
    }
    var head=Encoding.ASCII.GetBytes("HTTP/1.1 "+(data==null?"403 Forbidden":"200 OK")+"\r\nAccess-Control-Allow-Origin: "+WarehouseLink.Site+
      "\r\nContent-Type: application/json\r\nCache-Control: no-store\r\nConnection: close\r\nContent-Length: "+(data==null?0:data.Length)+"\r\n\r\n");
    stream.Write(head,0,head.Length);if(data!=null)stream.Write(data,0,data.Length);
  }
}
}
