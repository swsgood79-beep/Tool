using System;
using System.IO;
using System.Diagnostics;
using System.Linq;
using System.Net;
using System.Text;
using System.Reflection;
using System.Security.Cryptography;
using System.Threading.Tasks;
namespace PendingMobile {
 internal sealed class UpdateFeed {
    internal const string BaseUrl="https://raw.githubusercontent.com/swsgood79-beep/Tool/pending-mobile/";
    const string ApiUrl="https://api.github.com/repos/swsgood79-beep/Tool/contents/";
    internal static string Display(Version v) { return v.ToString(v.Revision!=0 ? 4 : v.Build!=0 ? 3 : 2); }
    const string Modulus="unyJ7wZzIfdXt5H7MJjRkt3A7MXkILsLrtJFoLbncse0GH1qpaTCLQaiTEcvxjF7d2fbv4wBOGYc8flkgqNu6A3fypvyEBWjnqRkpHZatOcC2eBX+NNrVfI2NGnOWRxtLE8Ck4TjjkTcDWD61ZJfE+Dj+idhKesmTrexxA+RqbJs2XxzWxeRW5OCVbi9ZXo7W/HI2BM7eSbziy9lQs0twlDJiLyvV+GJv8/s7ypn/2U3nTUIy4i4z9za/hDaNh2Y4fdnk09fP7EUaXkFJGsgS5EoFSp9U+5qKuhDP0QTmh5xGlmOe9HX4inLqQ+FsANAdoC/wBeKYXsw11g/7fsIETFVKpqnZ8WjpihYfV0MmEj61JdDbwuzYREKjHQ6NuHIA+0ys+Xn+CQlnO+NbcZcaA+b/gWSQlWxki0V1E958uiVDU99SjgbvoBAP2K31zUx4+6hf9c1eoECyNJBqSwpTa3istxw9Qww1gAyOv9v3CI7/YgS06dNt9dMQME3xnoJ";
    const int MaxFile=4194304;
    internal static readonly Version Current=Assembly.GetExecutingAssembly().GetName().Version;
    internal static readonly string Root=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"PendingMobile","updates");
    internal readonly Version Version;
    readonly string hash;
    readonly int size;
    readonly byte[] manifest;
    internal string Name {get{return "PendingMobile-"+Version+".exe";}}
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
        if(parts.Length!=4||parts[0]!="PendingMobile")throw new InvalidDataException();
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
        string url = api ? ApiUrl+file+"?ref=pending-mobile&" : BaseUrl+file+"?";
        // On older .NET versions the system default may only offer TLS 1.0.
        var protocols=ServicePointManager.SecurityProtocol;
        if((int)protocols!=0 && (protocols & SecurityProtocolType.Tls12)==0)
            ServicePointManager.SecurityProtocol=protocols | SecurityProtocolType.Tls12;
        var req=(HttpWebRequest)WebRequest.Create(url+"v="+Guid.NewGuid().ToString("N"));
        req.Timeout=req.ReadWriteTimeout=file=="latest.txt" ? 4500 : 15000;
        req.AllowAutoRedirect=false;
        req.UserAgent="PendingMobile-Updater";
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
            Directory.Move(stage,target);
        }finally{if(Directory.Exists(stage))Directory.Delete(stage,true);}
    }
    void ValidateFile(string path){
        using(var f=File.OpenRead(path)){
            Verify(Read(f,size));
            var info=AssemblyName.GetAssemblyName(path);
            if(info.Name!="PendingMobile"||info.Version!=Version)throw new InvalidDataException();
        }
    }
    internal bool ValidInstalled(){return IsValid(Path.Combine(Root,Version.ToString()));}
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
}
