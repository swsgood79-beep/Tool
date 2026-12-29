using System;
using System.Collections.Generic;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Security.Cryptography;
using System.Text;
using System.Text.RegularExpressions;
using System.Windows.Forms;

namespace PurchaseInventory
{
    // One ERP source per file. The source fingerprint and all names are encrypted.
    // Format v1: magic, 32-byte tag, salt, IV, ciphertext. Validate before parsing.
    internal sealed class Transfer
    {
        static readonly byte[] Magic=Encoding.ASCII.GetBytes("PSTOCK01");
        static readonly string[] Names={"inventory.xml","favorites-100.xml","removed-100.xml",InventoryStore.ExclusionsFile};
        static readonly string[] Locks={"inventory.lock","favorites-100.xml.lock","removed-100.xml.lock"};
        const string Drawings="drawings-100";
        const string Invalid="백업 파일이 손상되었거나 지원하지 않는 형식입니다.";
        internal const string PasswordMismatch="백업 당시 비밀번호가 다르거나 파일이 손상되었습니다.";
        const string Occupied="이미 이 ERP의 자료가 있습니다. 기존 자료를 보호하기 위해 빈 PC에만 복원합니다.";
        readonly string root,source,live;
        readonly AdminPassword admin;
        internal Transfer(string home,string id,AdminPassword security){
            if(!Regex.IsMatch(id??"",@"^[A-F0-9]{64}\z"))throw new InvalidDataException("먼저 ERP 폴더를 지정하세요.");
            root=home;
            source=id;
            live=Path.Combine(root,"stock-"+source);
            admin=security;
        }
        static void Require(bool ok){if(!ok)throw new InvalidDataException(Invalid);}
        static byte[] Read(Stream f,int count){
            byte[] b=new byte[count];
            for(int p=0;p<count;){
                int n=f.Read(b,p,count-p);
                Require(n>0);
                p+=n;
            }
            return b;
        }
        static void Put(Stream f,byte[] b){f.Write(b,0,b.Length);}
        static byte[] Subkey(byte[] key,string label){
            using(var mac=new HMACSHA256(key))return mac.ComputeHash(Encoding.ASCII.GetBytes(label));
        }
        static byte[] Tag(FileStream f,byte[] key){
            f.Position=Magic.Length+32;
            using(var mac=new HMACSHA256(Subkey(key,"PSTOCK01 authentication")))return mac.ComputeHash(f);
        }
        static Aes Cipher(byte[] key,byte[] iv){
            var aes=Aes.Create();
            aes.Key=Subkey(key,"PSTOCK01 encryption");
            aes.IV=iv;
            aes.Mode=CipherMode.CBC;
            aes.Padding=PaddingMode.PKCS7;
            return aes;
        }
        static void NoLink(string path){
            if((File.GetAttributes(path)&FileAttributes.ReparsePoint)!=0)
                throw new InvalidDataException("연결된 파일이나 폴더가 있습니다. 실제 파일을 확인하세요.");
        }
        internal static string SafeName(string name){
            if(Names.Contains(name))return name;
            string[] parts=name.Split('/');
            Require(parts.Length>1 && parts[0]==Drawings && DrawingFiles.Supported(Path.GetExtension(name)));
            foreach(string part in parts){
                Require(part.Length>0 && part.Length<=255 && !part.EndsWith(" ") && !part.EndsWith(".") &&
                    !Regex.IsMatch(part,@"[\x00-\x1f<>:""\\|?*]|^(CON|PRN|AUX|NUL|COM[0-9¹²³]|LPT[0-9¹²³]) *(\.|$)",RegexOptions.IgnoreCase));
            }
            return String.Join(Path.DirectorySeparatorChar.ToString(),parts);
        }
        IEnumerable<string> Pictures(string dir){
            NoLink(dir);
            foreach(var path in Directory.EnumerateFileSystemEntries(dir)){
                NoLink(path);
                if(Directory.Exists(path)){
                    foreach(var child in Pictures(path))yield return child;
                }else if(DrawingFiles.Supported(Path.GetExtension(path)))
                    yield return path.Substring(live.Length+1).Replace(Path.DirectorySeparatorChar,'/');
            }
        }
        static string Inspect(string path,int pictures){
            var store=new InventoryStore(path,"100");
            var rows=store.Load();
            store.ReadFieldExclusions();
            var hidden=store.Removed.Read();
            var list=store.Favorites.Read(rows);
            int active=list.Keys.Count(k=>!hidden.ContainsKey(k));
            return "사용 품목 "+active+"개 · 실사 "+rows.Values.Count(r=>r.Site.Code=="100")+"개 · 도면 "+pictures+"개";
        }
        static void Copy(Stream from,Stream to,long left,byte[] buffer){
            Require(left>=0);
            while(left>0){
                int n=from.Read(buffer,0,(int)Math.Min(left,buffer.Length));
                Require(n>0);
                to.Write(buffer,0,n);
                left-=n;
            }
        }
        string Pack(Stream output){
            var list=Names.Where(n=>File.Exists(Path.Combine(live,n))).ToList();
            int xml=list.Count;
            if(Directory.Exists(Path.Combine(live,Drawings)))list.AddRange(Pictures(Path.Combine(live,Drawings)));
            if(list.Count==0)throw new InvalidDataException("백업할 자료가 없습니다.");
            Require(list.Count<=1000000);
            string summary=Inspect(live,list.Count-xml);
            byte[] buffer=new byte[81920];
            using(var writer=new BinaryWriter(output,Encoding.UTF8,true)){
                writer.Write(Encoding.ASCII.GetBytes(source));
                writer.Write(list.Count);
                foreach(string entry in list){
                    string path=Path.Combine(live,SafeName(entry));
                    NoLink(path);
                    byte[] name=Encoding.UTF8.GetBytes(entry);
                    Require(name.Length<=4096);
                    writer.Write(name.Length);
                    writer.Write(name);
                    using(var f=File.OpenRead(path)){
                        long size=f.Length;
                        writer.Write(size);
                        Copy(f,output,size,buffer);
                    }
                }
            }
            return summary;
        }
        string Unpack(Stream input,string stage){
            if(Encoding.ASCII.GetString(Read(input,64))!=source)
                throw new InvalidDataException("백업과 현재 ERP가 다릅니다. 기존 PC와 같은 ERP에 연결하세요.");
            using(var reader=new BinaryReader(input,Encoding.UTF8,true)){
                int count=reader.ReadInt32(),pictures=0;
                Require(count>0 && count<=1000000);
                var seen=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
                byte[] buffer=new byte[81920];
                for(int i=0;i<count;i++){
                    int len=reader.ReadInt32();
                    Require(len>0 && len<=4096);
                    string name=new UTF8Encoding(false,true).GetString(Read(input,len));
                    string path=Path.Combine(stage,SafeName(name));
                    Require(seen.Add(path));
                    if(!Names.Contains(name))pictures++;
                    Directory.CreateDirectory(Path.GetDirectoryName(path));
                    using(var f=File.Open(path,FileMode.CreateNew,FileAccess.Write,FileShare.None))
                        Copy(input,f,reader.ReadInt64(),buffer);
                }
                Require(input.ReadByte()==-1);
                return Inspect(stage,pictures);
            }
        }
        internal string Save(string path,string password){
            if(!Directory.Exists(live))throw new InvalidDataException("저장된 자료가 없습니다.");
            if(File.Exists(path))throw new InvalidDataException("기존 백업을 보존합니다. 다른 파일 이름을 선택하세요.");
            NoLink(live);
            return admin.WithDesktop(password,verified=>{
                using(var a=Gate(0))using(var b=Gate(1))using(var c=Gate(2))
                    return SaveLocked(path,verified);
            });
        }
        string SaveLocked(string path,string password){
            string temp=path+"."+Guid.NewGuid().ToString("N")+".tmp";
            try{
                string summary;
                using(var f=new FileStream(temp,FileMode.CreateNew,FileAccess.ReadWrite,FileShare.None)){
                    var salt=new byte[16];
                    var iv=new byte[16];
                    using(var rng=RandomNumberGenerator.Create()){rng.GetBytes(salt);rng.GetBytes(iv);}
                    var key=PasswordKey.Derive(password,salt);
                    Put(f,Magic);Put(f,new byte[32]);Put(f,salt);Put(f,iv);
                    using(var aes=Cipher(key,iv))
                    using(var enc=new CryptoStream(f,aes.CreateEncryptor(),CryptoStreamMode.Write)){
                        summary=Pack(enc);
                        enc.FlushFinalBlock();
                        byte[] tag=Tag(f,key);
                        f.Position=Magic.Length;
                        Put(f,tag);
                        f.Flush(true);
                    }
                }
                File.Move(temp,path);
                return summary;
            }finally{if(File.Exists(temp))File.Delete(temp);}
        }

        internal static Dictionary<string,Item> ResetTargets(Dictionary<string,CountRecord> rows,
            Dictionary<string,Item> favorites,Dictionary<string,Item> removed){
            var result=ItemListFile.Empty();
            foreach(var entry in favorites)
                if(!removed.ContainsKey(entry.Key))result[entry.Key]=entry.Value;
            foreach(var r in rows.Values)
                if(r.Site.Code==Site.Alpha.Code)result[r.Item.Id]=r.Item;
            return result;
        }
        internal sealed class ResetResult {
            internal string Path;
            internal InventoryStore Store;
            internal Dictionary<string,CountRecord> Rows;
        }
        internal ResetResult ResetAll(string password,Func<ICatalog> open,Dictionary<string,Item> expected,
            Dictionary<string,CountRecord> displayed){
            return admin.WithPassword(password,()=>{
                NoLink(live);
                using(var a=Gate(0))using(var b=Gate(1))using(var c=Gate(2))
                using(var db=open()){
                    if(db.SourceKey!=source)throw new InvalidDataException("연결된 ERP가 다릅니다. 다시 조회하세요.");
                    var store=new InventoryStore(live,Site.Alpha.Code);
                    var rows=store.Load();
                    var targets=ResetTargets(rows,store.Favorites.Read(rows),store.Removed.Read());
                    if(targets.Count==0 || targets.Count!=expected.Count || targets.Keys.Any(code=>{
                        var key=InventoryStore.Key(Site.Alpha.Code,code);
                        rows.TryGetValue(key,out var current);
                        displayed.TryGetValue(key,out var prior);
                        return !expected.ContainsKey(code)||Warehouse.Version(current)!=Warehouse.Version(prior);
                    }))throw new InvalidDataException("품목이나 수량이 바뀌었습니다. 다시 조회하세요.");
                    var dir=Path.Combine(root,"reset-backups");
                    Directory.CreateDirectory(dir);
                    NoLink(dir);
                    var path=Path.Combine(dir,"구매재고_초기화전_"+DateTime.Now.ToString("yyyyMMdd_HHmmss_fff")+".pstock");
                    SaveLocked(path,password);
                    store.ZeroUnderLock(db,rows,targets);
                    return new ResetResult{Path=path,Store=store,Rows=rows};
                }
            });
        }
        FileStream Gate(int i)=>File.Open(Path.Combine(live,Locks[i]),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None);
        void CheckEmpty(){
            if(!Directory.Exists(live))return;
            NoLink(live);
            foreach(string entry in Directory.EnumerateFileSystemEntries(live)){
                NoLink(entry);
                if(!Locks.Contains(Path.GetFileName(entry)) || Directory.Exists(entry) || new FileInfo(entry).Length!=0)
                    throw new InvalidDataException(Occupied);
            }
        }
        internal string Restore(string path,string password,string localPassword,bool configured){
            CheckEmpty();
            // An omitted local password is accepted only by the desktop policy.
            // Hold that authorization through archive validation and installation.
            if(configured && localPassword==null)
                return admin.WithDesktop(null,verified=>RestoreVerified(path,password??verified,true));
            if(String.IsNullOrEmpty(password))throw new InvalidDataException("백업 비밀번호를 입력하세요.");
            if(configured)return admin.WithDesktop(localPassword,verified=>RestoreVerified(path,password,true));
            return RestoreVerified(path,password,false);
        }
        string RestoreVerified(string path,string password,bool configured){
            string stage=Path.Combine(root,"restore-"+Guid.NewGuid().ToString("N"));
            Directory.CreateDirectory(stage);
            try{
                string summary;
                using(var f=File.OpenRead(path)){
                    Require(f.Length>=Magic.Length+80 && Read(f,Magic.Length).SequenceEqual(Magic));
                    byte[] supplied=Read(f,32),salt=Read(f,16),iv=Read(f,16);
                    long start=f.Position;
                    var key=PasswordKey.Derive(password,salt);
                    var tag=Tag(f,key);
                    int diff=0;
                    for(int i=0;i<32;i++)diff|=supplied[i]^tag[i];
                    if(diff!=0)throw new InvalidDataException(PasswordMismatch);
                    f.Position=start;
                    using(var aes=Cipher(key,iv))
                    {
                        var dec=new CryptoStream(f,aes.CreateDecryptor(),CryptoStreamMode.Read);
                        // Some Framework implementations finalize an unread block on early rejection.
                        // Preserve the original validation error if that partial block has no padding.
                        bool complete=false;
                        try{summary=Unpack(dec,stage);complete=true;}
                        finally{try{dec.Dispose();}catch(CryptographicException) when(!complete){}}
                    }
                }
                // A fresh ERP connection may already have created empty lock files.
                // Never merge or replace a data directory, even if it appeared during validation.
                string Install(){
                    CheckEmpty();
                    if(Directory.Exists(live)){
                        foreach(string name in Locks){
                            string file=Path.Combine(live,name);
                            if(!File.Exists(file))continue;
                            using(var gate=File.Open(file,FileMode.Open,FileAccess.ReadWrite,FileShare.None))
                                Require(gate.Length==0);
                            File.Delete(file);
                        }
                        Directory.Delete(live,false);
                    }
                    Directory.Move(stage,live);
                    return summary;
                }
                if(configured)return Install();
                return admin.InstallNew(password,Install);
            }finally{if(Directory.Exists(stage))Directory.Delete(stage,true);}
        }
    }
}
