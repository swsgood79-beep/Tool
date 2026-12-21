using System;
using System.IO;
using System.Text;
using System.Linq;
using System.Security.Cryptography;
using Microsoft.Win32;

namespace PurchaseInventory {
 // One visible Windows Startup Apps entry, scoped to the user who opted in.
 // The argument identifies the approved ERP/link pair. It cannot open the link.
 internal sealed class PhoneStartup {
    private const string RunKey=@"Software\Microsoft\Windows\CurrentVersion\Run";
    private const string ValueName="AlphaRobot PurchaseInventory";
    private const string Marker=" --phone-auto=";
    private readonly Func<string> read;
    private readonly Action<string> write;
    private readonly Func<string> executable;

    internal PhoneStartup(Func<string> read,Action<string> write,Func<string> executable){
        this.read=read;this.write=write;this.executable=executable;
    }
    internal static PhoneStartup Windows(string home){
        return new PhoneStartup(()=>{
            using(var key=Registry.CurrentUser.OpenSubKey(RunKey))
                return key?.GetValue(ValueName) as string;
        },command=>{
            using(var key=Registry.CurrentUser.CreateSubKey(RunKey)){
                if(key==null)throw new UnauthorizedAccessException();
                if(command==null)key.DeleteValue(ValueName,false);
                else key.SetValue(ValueName,command,RegistryValueKind.String);
            }
        },()=>StableExecutable(home,typeof(PhoneStartup).Assembly.Location,UpdateFeed.Current));
    }
    // A portable ZIP may later be moved. Use a versioned copy in this user's
    // program data. Its normal signed-update launcher still selects newer builds.
    internal static string StableExecutable(string home,string path,Version version){
        var folder=Path.Combine(home,"Startup",version.ToString());
        var target=Path.Combine(folder,"PurchaseInventory.exe");
        if(String.Equals(path,target,StringComparison.OrdinalIgnoreCase))return target;
        Directory.CreateDirectory(folder);
        var bytes=File.ReadAllBytes(path);
        if(File.Exists(target)&&File.ReadAllBytes(target).SequenceEqual(bytes))return target;
        var temp=target+"."+Guid.NewGuid().ToString("N")+".tmp";
        try{
            File.WriteAllBytes(temp,bytes);
            if(!File.ReadAllBytes(temp).SequenceEqual(bytes))throw new IOException();
            if(File.Exists(target))File.Replace(temp,target,null);
            else File.Move(temp,target);
        }finally{if(File.Exists(temp))File.Delete(temp);}
        return target;
    }
    private static string Binding(string source,WarehouseLink link){
        using(var sha=SHA256.Create())
            return WarehouseLink.Hex(sha.ComputeHash(Encoding.ASCII.GetBytes(source+":"+link.Id)));
    }
    internal bool Enabled{
        get{
            var command=read();
            return command!=null && command.Contains(Marker);
        }
    }
    internal bool Matches(string source,WarehouseLink link){
        var command=read();
        return command!=null && command.EndsWith(Marker+Binding(source,link),StringComparison.Ordinal);
    }
    internal void Enable(string source,WarehouseLink link){
        if(!WarehouseLink.ValidSource(source)||link==null)throw new InvalidDataException("ERP와 휴대폰 연결을 먼저 확인하세요.");
        var command="\""+executable()+"\""+Marker+Binding(source,link);
        if(command.Length>=260)throw new InvalidDataException("Windows 시작 프로그램의 경로가 너무 깁니다.");
        write(command);
        if(read()!=command)throw new IOException();
    }
    internal void Disable(){
        write(null);
        if(read()!=null)throw new IOException();
    }
 }
}
