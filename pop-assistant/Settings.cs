using System;
using System.IO;
using System.Linq;


using System.Text.RegularExpressions;

static class Operators {
    internal static readonly string Root=Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),"PopAssistant");
    internal static string[] Read(string file){
        if(!File.Exists(file)||new FileInfo(file).Length>65536)return new string[0];
        return File.ReadAllLines(file).Select(x=>x.Trim()).Where(x=>Regex.IsMatch(x,@"^[QA]\|[가-힣A-Za-z][가-힣A-Za-z .-]{0,35}(/\d{1,15})?$")).Distinct().ToArray();
    }
    internal static void Import(string from,string dest){
        if(!File.Exists(from))return;
        var rows=Read(from);
        if(rows.Length==0)return;
        Directory.CreateDirectory(Path.GetDirectoryName(dest));
        if(File.Exists(dest))return;
        using(var stream=new FileStream(dest,FileMode.CreateNew,FileAccess.Write))
        using(var writer=new StreamWriter(stream))foreach(string row in rows)writer.WriteLine(row);
    }
    internal static void ImportLocal(){
        try{Import(Path.Combine(AppDomain.CurrentDomain.BaseDirectory,"Operators.txt"),Path.Combine(Root,"Operators.txt"));}catch(IOException){}catch(UnauthorizedAccessException){}
    }
    internal static string[] List(string role){
        try{
            return Read(Path.Combine(Root,"Operators.txt")).Where(x=>x.StartsWith(role+"|")).Select(x=>x.Substring(2)).ToArray();
        }catch{return new string[0];}
    }
}

static class PopPace {
    internal static int Load(string root){
        try{
            var path=Path.Combine(root,"check-delay-ms.txt");
            int ms;
            if(File.Exists(path)&&new FileInfo(path).Length<=32&&int.TryParse(File.ReadAllText(path),out ms)&&ms>=0&&ms<=2000)return ms;
        }catch(IOException){}catch(UnauthorizedAccessException){}
        return 0;
    }
    internal static bool Store(string root,int ms){
        if(ms<0||ms>2000)return false;
        try{
            Directory.CreateDirectory(root);
            var path=Path.Combine(root,"check-delay-ms.txt");
            File.WriteAllText(path+".new",ms.ToString());
            if(File.Exists(path))File.Replace(path+".new",path,null);else File.Move(path+".new",path);
            return true;
        }catch(IOException){}catch(UnauthorizedAccessException){}
        return false;
    }
}
