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
namespace AlphaSpecs {
 internal sealed class UpdateFeed {
    internal const string BaseUrl="https://raw.githubusercontent.com/swsgood79-beep/Tool/order-inspection/";
    const string Modulus="vwwj7sevH76yEy/hagjy4YI2BSx7XKf8lC9kzXDKJ81u2ITKtUPO/2qHFEvpWvNxjplzno/VSgpG+yhvpeP0vcxFEkKyvkyVr6ikX9nmGAsacyK/er8rjJ3PMgevqWgMvtM+fFxLAeD9LkEloYSEiD/BE4fTGMu6HJ9mufxtqfBxDuJ6fpdO/Q9VwuzyV1VHtcYaR4vedQ8VMSAqj6hxrSZkdCxUepIAoe21eWutxfIk9Sgd4g07Xho7RGoQAUyU6eynNeo605sMuAbhOcK7fAy7koTMZisYCbCn+TRcJATg+sGmp579Nv3QAFlFTXJtUV9liRkfAe7V9rxa8bndfuta5DmqJVFgUcmK67Ues1h53YdJSvpwv+5+2mNw2N+yqbiLOp8fYncck5xSLxmhthZna9q0R+bFYYL0k4UwEeRtvcbIimtdOVZdKF9E9HcB4YNCj5OtR7jlFnZEMFRI+XHHNPM13gekSQHYmcdA6NOoCdsN9527W4FcUXl3F5fh";
    const int MaxFile=4194304;
    internal static readonly Version Current=Assembly.GetExecutingAssembly().GetName().Version;
    internal static readonly string Root=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"AlphaRobot","ProcessOrder","updates");
    internal readonly Version Version;
    readonly string hash;
    readonly int size;
    readonly byte[] manifest;
    internal string Name {get{return "OrderInspection-"+Version+".exe";}}
    internal UpdateFeed(byte[] bytes){
        if(bytes.Length>4096)throw new InvalidDataException();
        var lines=Encoding.ASCII.GetString(bytes).TrimEnd('\r','\n').Split('\n');
        if(lines.Length!=2)throw new InvalidDataException();
        string header=lines[0].TrimEnd('\r');
        using(var rsa=RSA.Create()){
            rsa.ImportParameters(new RSAParameters{Modulus=Convert.FromBase64String(Modulus),Exponent=new byte[]{1,0,1}});
            if(!rsa.VerifyData(Encoding.ASCII.GetBytes(header),Convert.FromBase64String(lines[1]),HashAlgorithmName.SHA256,RSASignaturePadding.Pkcs1))
                throw new InvalidDataException();
        }
        var parts=header.Split('|');
        if(parts.Length!=4||parts[0]!="OrderInspection")throw new InvalidDataException();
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
    internal static byte[] Fetch(string file,int limit){
        var req=(HttpWebRequest)WebRequest.Create(BaseUrl+file);
        req.Timeout=15000;req.ReadWriteTimeout=15000;
        req.AllowAutoRedirect=false;
        req.UserAgent="OrderInspection-Updater";
        req.CachePolicy=new System.Net.Cache.RequestCachePolicy(System.Net.Cache.RequestCacheLevel.NoCacheNoStore);
        using(var response=(HttpWebResponse)req.GetResponse()){
            if(response.StatusCode!=HttpStatusCode.OK||response.ContentLength>limit)throw new InvalidDataException();
            using(var input=response.GetResponseStream())return Read(input,limit);
        }
    }
    internal static UpdateFeed Check(){return new UpdateFeed(Fetch("latest.txt",4096));}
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
            Directory.Move(stage,target);
        }finally{if(Directory.Exists(stage))Directory.Delete(stage,true);}
    }
    void ValidateFile(string path){
        using(var f=File.OpenRead(path)){
            Verify(Read(f,size));
            var info=AssemblyName.GetAssemblyName(path);
            if(info.Name!="OrderInspection"||info.Version!=Version)throw new InvalidDataException();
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
    internal void Download(){Install(Root,Fetch(Name,size),Current);}
 }
 internal partial class FormMain {
    internal Button updateButton;
    bool updating;
    async void CheckForUpdate(){
        if(loading||updating)return;
        updating=true;
        updateButton.Enabled=search.Enabled=false;
        updateButton.Text="버전 확인 중";
        try{
            var release=await Task.Run(()=>UpdateFeed.Check());
            if(IsDisposed)return;
            if(release.Version<=UpdateFeed.Current){
                Info("최신 버전입니다.  ·  "+UpdateFeed.Current.ToString(3));
                return;
            }
            string prompt=UpdateFeed.Current.ToString(3)+"  →  "+release.Version.ToString(3)+" 버전으로 업데이트하고 다시 시작할까요?\n\nERP 폴더 설정은 유지됩니다. 현재 조회와 입력 내용은 초기화됩니다.";
            if(MessageBox.Show(this,prompt,"공정검사 성적서 업데이트",MessageBoxButtons.YesNo,MessageBoxIcon.Question)!=DialogResult.Yes)return;
            updateButton.Text="설치 중";
            Enabled=false;
            await Task.Run(()=>release.Download());
            if(IsDisposed)return;
            if(UpdateFeed.LaunchInstalled())Close();
            else Info("새 버전을 시작하지 못했습니다. 프로그램을 다시 열어 주세요.",true);
        }catch(WebException){
            if(!IsDisposed)Info("업데이트에 연결하지 못했습니다. 인터넷 연결과 GitHub 접속을 확인하세요.",true);
        }catch(Exception){
            if(!IsDisposed)Info("업데이트 파일 검증 또는 설치에 실패했습니다. 현재 버전을 유지합니다.",true);
        }finally{
            if(!IsDisposed){
                updating=false;Enabled=true;updateButton.Enabled=search.Enabled=true;updateButton.Text="업데이트 확인";
            }
        }
    }
 }
}
