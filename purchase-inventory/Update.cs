using System;
using System.IO;
using System.Diagnostics;
using System.Linq;
using System.Net;
using System.Text;
using System.Reflection;
using System.Security.Cryptography;
using System.Threading.Tasks;
using System.Windows.Forms;
namespace PurchaseInventory {
 internal sealed class UpdateFeed {
    internal const string BaseUrl="https://raw.githubusercontent.com/swsgood79-beep/Tool/purchase-inventory/";
    const string ApiUrl="https://api.github.com/repos/swsgood79-beep/Tool/contents/";
    internal static string Display(Version v) { return v.ToString(v.Revision!=0 ? 4 : v.Build!=0 ? 3 : 2); }
    const string Modulus="zoEQubOZ8iLHAtC+HT/pdTwm+pArZ5RymryUQlPBgVPkhOwEXkr4i36CW9iz9TcaQq/UjLuRlai2mWFOoDfyOfacM4Hgncs0eruEbT/mrhp3d0aFXgQ/uZ68if5nA7eeUC+tHvlEul9w7k4rXPqBvaYxCfL1m1JwYKiXFVjCzlbO1XckR1OanJRpiMDnT1ABR826vEcf3TugYyKoTuM5vYzDDxsPPi2SUeeZY1QAJgqKOzrFvyO0mmOrsfdLUhaXKMPRy0CzfGh0LSfFi0HDUowpGlUul7q2VxTcYUU1jwHnU+29J68YKsc5KXzFS437jNgas2Dg6R+3/BIuHh8ufflnv2GWnWLhNcKsFE3Ulp0SU98KXg9+UXU1zOn/dKBT8SSpSlVTcjza+Oezyneuh8i2fc8tFhJpq3av24TPO5xsk9oY00NO+8Z72RmICO7Z475bBg2CKZv8yWKzLWrERNOi1x2ocwiGPyxaTyVsn105slutPvn4HcSngPA7YAMt";
    const int MaxFile=4194304;
    internal static readonly Version Current=Assembly.GetExecutingAssembly().GetName().Version;
    internal static readonly string Root=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"AlphaRobot","PurchaseInventory","updates");
    internal readonly Version Version;
    readonly string hash;
    readonly int size;
    readonly byte[] manifest;
    internal string Name {get{return "PurchaseInventory-"+Version+".exe";}}
    internal UpdateFeed(byte[] bytes){
        if(bytes.Length>4096)throw new InvalidDataException();
        var lines=Encoding.ASCII.GetString(bytes).TrimEnd('\r','\n').Split('\n');
        if(lines.Length!=2)throw new InvalidDataException();
        string header=lines[0].TrimEnd('\r');
        using(var rsa=new RSACryptoServiceProvider())
        using(var hashAlgorithm=SHA256.Create()){
            rsa.ImportParameters(new RSAParameters{Modulus=Convert.FromBase64String(Modulus),Exponent=new byte[]{1,0,1}});
            if(!rsa.VerifyData(Encoding.ASCII.GetBytes(header),hashAlgorithm,Convert.FromBase64String(lines[1])))
                throw new InvalidDataException();
        }
        var parts=header.Split('|');
        if(parts.Length!=4||parts[0]!="PurchaseInventory")throw new InvalidDataException();
        Version=System.Version.Parse(parts[1]);
        size=int.Parse(parts[2]);hash=parts[3];
        if(size<=0||size>MaxFile||hash.Length!=64||Version.Revision<0)throw new InvalidDataException();
        manifest=(byte[])bytes.Clone();
    }
    static byte[] Read(Stream stream,int limit){
        using(var output=new MemoryStream()){
            byte[] block=new byte[16384];int n;
            while((n=stream.Read(block,0,block.Length))>0){
                if(output.Length+n>limit)throw new InvalidDataException();
                output.Write(block,0,n);
            }
            return output.ToArray();
        }
    }
    internal static byte[] Fetch(string file,int limit,bool api){
        string url = api ? ApiUrl+file+"?ref=purchase-inventory&" : BaseUrl+file+"?";
        // On older .NET versions the system default may only offer TLS 1.0.
        var protocols=ServicePointManager.SecurityProtocol;
        if((int)protocols!=0 && (protocols & SecurityProtocolType.Tls12)==0)
            ServicePointManager.SecurityProtocol=protocols | SecurityProtocolType.Tls12;
        var req=(HttpWebRequest)WebRequest.Create(url+"v="+Guid.NewGuid().ToString("N"));
        req.Timeout=req.ReadWriteTimeout=file=="latest.txt" ? 4500 : 15000;
        req.AllowAutoRedirect=false;
        req.UserAgent="PurchaseInventory-Updater";
        if(api)req.Accept="application/vnd.github.raw+json";
        req.CachePolicy=new System.Net.Cache.RequestCachePolicy(System.Net.Cache.RequestCacheLevel.NoCacheNoStore);
        using(var response=(HttpWebResponse)req.GetResponse()){
            if(response.StatusCode!=HttpStatusCode.OK||response.ContentLength>limit)throw new InvalidDataException();
            using(var input=response.GetResponseStream())return Read(input,limit);
        }
    }
    internal static UpdateFeed Check(Func<bool,byte[]> read){
        // A cached branch head may lag behind a newly published version.
        var tasks=new[]{false,true}.Select(api=>Task.Run(()=>new UpdateFeed(read(api)))).ToArray();
        try { Task.WaitAll(tasks); } catch(AggregateException) { }
        var best=tasks.Where(t=>t.Status==TaskStatus.RanToCompletion).Select(t=>t.Result)
            .OrderByDescending(r=>r.Version).FirstOrDefault();
        if(best!=null)return best;
        if(tasks.All(t=>t.Exception.GetBaseException() is WebException))throw new WebException();
        throw new InvalidDataException();
    }
    internal void Verify(byte[] data){
        if(data.Length!=size)throw new InvalidDataException();
        using(var sha=SHA256.Create()){
            if(BitConverter.ToString(sha.ComputeHash(data)).Replace("-","").ToLowerInvariant()!=hash)throw new InvalidDataException();
        }
    }
    internal void Install(string root,byte[] data,Version running){
        if(Version<=running)throw new InvalidDataException();
        Verify(data);
        Directory.CreateDirectory(root);
        string stage=Path.Combine(root,"stage-"+Guid.NewGuid().ToString("N"));
        string target=Path.Combine(root,Version.ToString());
        Directory.CreateDirectory(stage);
        try{
            var path=Path.Combine(stage,Name);
            File.WriteAllBytes(path,data);
            File.WriteAllBytes(Path.Combine(stage,"latest.txt"),manifest);
            ValidateFile(path);
            if(Directory.Exists(target)){
                if(IsValid(target))return;
                Directory.Move(target,Path.Combine(root,"invalid-"+Guid.NewGuid().ToString("N")));
            }
            // Each installed version runs in its own directory. Only carry local
            // drawings into the private staging directory of the next update.
            if(String.Equals(root,Root,StringComparison.OrdinalIgnoreCase))
                DrawingFiles.CarryUploads(DrawingFiles.UploadRoot,stage);
            Directory.Move(stage,target);
        }finally{if(Directory.Exists(stage))Directory.Delete(stage,true);}
    }
    void ValidateFile(string path){
        using(var f=File.OpenRead(path)){
            Verify(Read(f,size));
            var info=AssemblyName.GetAssemblyName(path);
            if(info.Name!="PurchaseInventory"||info.Version!=Version)throw new InvalidDataException();
        }
    }
    bool IsValid(string folder){
        try{
            using(var f=File.OpenRead(Path.Combine(folder,"latest.txt"))){
                if(!Read(f,4096).SequenceEqual(manifest))return false;
            }
            ValidateFile(Path.Combine(folder,Name));return true;
        }catch{return false;}
    }
    internal static string FindInstalled(string root,Version running){
        if(!Directory.Exists(root))return null;
        var versions=Directory.GetDirectories(root).Select(path=>{
            Version v;
            return System.Version.TryParse(Path.GetFileName(path),out v)?v:null;
        }).Where(v=>v!=null&&v>running).OrderByDescending(v=>v);
        foreach(var v in versions){
            try{
                string dir=Path.Combine(root,v.ToString());
                using(var f=File.OpenRead(Path.Combine(dir,"latest.txt"))){
                    var update=new UpdateFeed(Read(f,4096));
                    if(update.Version==v&&update.IsValid(dir))return Path.Combine(dir,update.Name);
                }
            }catch{continue;}
        }
        return null;
    }
    internal static bool LaunchInstalled(){
        try{
            var path=FindInstalled(Root,Current);
            if(path==null)return false;
            using(var process=Process.Start(new ProcessStartInfo(path){UseShellExecute=false,WorkingDirectory=Path.GetDirectoryName(path)}))
                return process!=null;
        }catch{return false;}
    }
    internal void Download(){
        byte[] bytes;
        try {
            bytes=Fetch(Name,size,false);
            Verify(bytes);
        } catch(Exception e) when(e is WebException || e is IOException || e is InvalidDataException) {
            bytes=Fetch(Name,size,true);
        }
        Install(Root,bytes,Current);
    }
 }
 internal sealed partial class MainForm {
    private readonly Button updateButton;
    internal Func<bool,byte[]> ReadFeed = api => UpdateFeed.Fetch("latest.txt",4096,api);
    private async void CheckForUpdate(){
        if(busy || dialogOpen)return;
        busy=true;
        UpdateControls();
        updateButton.Text="버전 확인 중";
        Inform("구매팀 재고관리 업데이트를 확인하는 중입니다.");
        try{
            var release=await Task.Run(()=>UpdateFeed.Check(ReadFeed));
            if(IsDisposed)return;
            if(release.Version<=UpdateFeed.Current){
                Inform(release.Version==UpdateFeed.Current
                    ? "최신 버전입니다.  ·  구매팀 재고관리 "+UpdateFeed.Display(UpdateFeed.Current)
                    : "배포 정보가 현재 버전보다 이전입니다. 잠시 후 다시 확인하세요.");
                return;
            }
            string prompt=UpdateFeed.Display(UpdateFeed.Current)+"  →  "+UpdateFeed.Display(release.Version)
                +" 버전으로 업데이트하고 다시 시작할까요?\n\nERP 폴더 설정과 실사 수량, 납품 차감 내역은 유지됩니다.";
            if(MessageBox.Show(this,prompt,"구매팀 재고관리 업데이트",MessageBoxButtons.YesNo,MessageBoxIcon.Question)!=DialogResult.Yes){
                Inform("현재 버전을 유지합니다.");
                return;
            }
            updateButton.Text="설치 중";
            Inform("업데이트 파일을 내려받아 서명과 내용을 확인하고 있습니다.");
            await Task.Run(()=>release.Download());
            if(IsDisposed)return;
            if(UpdateFeed.LaunchInstalled())Close();
            else Inform("새 버전을 시작하지 못했습니다. 프로그램을 다시 열어 주세요.");
        }catch(WebException){
            if(!IsDisposed)Inform("업데이트에 연결하지 못했습니다. 인터넷 연결과 GitHub 접속을 확인하세요.");
        }catch(Exception){
            if(!IsDisposed)Inform("업데이트 파일 검증 또는 설치에 실패했습니다. 현재 버전을 유지합니다.");
        }finally{
            if(!IsDisposed){
                busy=false;
                updateButton.Text="업데이트 확인";
                UpdateControls();
            }
        }
    }
 }
}
