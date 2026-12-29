using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Security.Cryptography;
using System.Xml;
using System.Text;

namespace PurchaseInventory
{
    // Same PBKDF2-HMAC-SHA256 result as the .NET 4.7.2 overload, using only
    // .NET 4.5 APIs. Both stored formats use exactly one 32-byte block (RFC 8018).
    internal static class PasswordKey
    {
        internal static byte[] Derive(string password,byte[] salt) {
            byte[] secret=Encoding.UTF8.GetBytes(password??"");
            try {
                using(var hmac=new HMACSHA256(secret)){
                    byte[] block=new byte[salt.Length+4];
                    Buffer.BlockCopy(salt,0,block,0,salt.Length);
                    block[block.Length-1]=1;
                    byte[] u=hmac.ComputeHash(block);
                    byte[] result=(byte[])u.Clone();
                    for(int i=1;i<600000;i++){
                        u=hmac.ComputeHash(u);
                        for(int j=0;j<result.Length;j++)result[j]^=u[j];
                    }
                    Array.Clear(u,0,u.Length);
                    return result;
                }
            } finally {Array.Clear(secret,0,secret.Length);}
        }
    }

    // One application password shared by this installation. The sample uses an isolated temporary folder.
    internal sealed class AdminPassword
    {
        private readonly string folder, file;
        internal AdminPassword(string path) {
            folder=path;
            file=Path.Combine(folder,"deduction-admin.v1");
        }
        internal bool Configured => File.Exists(file);
        // An explicit, per-Windows-user choice. Keep the portable backup format
        // unchanged. The encrypted credential never enters stock or phone data.
        private string PromptFile => file+".windows-user";
        private byte[] Binding(){
            var data=File.ReadAllBytes(file);
            if(data.Length!=48)throw new InvalidDataException("관리자 설정 파일을 확인하세요.");
            using(var hash=SHA256.Create())return hash.ComputeHash(data);
        }
        // Remember only the identity of a successfully verified, protected blob.
        // A different Windows user, file or administrator revision needs verification again.
        private static volatile string verifiedBlob;
        private string Automatic(bool validate=false){
            if(!Configured || !File.Exists(PromptFile))return null;
            try{
                if(new FileInfo(PromptFile).Length>8192)return null;
                var protectedBytes=File.ReadAllBytes(PromptFile);
                var binding=Binding();
                var raw=ProtectedData.Unprotect(protectedBytes,binding,DataProtectionScope.CurrentUser);
                try{
                    var text=Encoding.UTF8.GetString(raw);
                    if(text.Length<8 || text.Length>128)return null;
                    if(validate){
                        string stamp;
                        using(var hash=SHA256.Create())
                            stamp=Convert.ToBase64String(hash.ComputeHash(binding.Concat(protectedBytes).ToArray()));
                        if(stamp!=verifiedBlob){Verify(text);verifiedBlob=stamp;}
                    }
                    return text;
                }finally{Array.Clear(raw,0,raw.Length);}
            }catch(Exception ex) when(ex is CryptographicException || ex is IOException ||
                ex is UnauthorizedAccessException || ex is NotSupportedException){return null;}
        }
        internal bool SkipPrompts => Automatic()!=null;
        internal void SetSkipPrompts(bool skip,string current){
            using(Lock()){
                if(!skip){File.Delete(PromptFile);return;}
                Verify(current);
                var raw=Encoding.UTF8.GetBytes(current);
                string temp=PromptFile+"."+Guid.NewGuid().ToString("N");
                try{
                    var data=ProtectedData.Protect(raw,Binding(),DataProtectionScope.CurrentUser);
                    File.WriteAllBytes(temp,data);
                    if(File.Exists(PromptFile))File.Replace(temp,PromptFile,null);
                    else File.Move(temp,PromptFile);
                }finally{
                    Array.Clear(raw,0,raw.Length);
                    if(File.Exists(temp))File.Delete(temp);
                }
            }
        }
        // No client flag authorizes a write. Check the setting inside the same
        // installation lock as changes to the mode or the administrator credential.
        internal T WithDesktop<T>(string supplied,Func<string,T> action){
            if(supplied!=null)return WithPassword(supplied,()=>action(supplied));
            using(Lock()){
                string current=Automatic(true);
                if(current==null)throw new InvalidDataException("관리자 비밀번호가 필요합니다. 다시 입력하세요.");
                return action(current);
            }
        }
        internal long Revision => Configured ? File.GetLastWriteTimeUtc(file).Ticks : 0;
        internal static string SetupError(Exception error) {
            if(error is InvalidDataException)return error.Message;
            var e=error.GetBaseException();
            string code=" ["+e.HResult.ToString("X8")+"]";
            if(e is UnauthorizedAccessException || e is System.Security.SecurityException)
                return "비밀번호 저장 권한이 없습니다. 이 PC의 프로그램 보안 폴더 권한을 확인하세요."+code;
            if(e is IOException){
                int n=e.HResult&65535;
                if(n==32 || n==33)return "비밀번호 파일을 사용 중입니다. 다른 구매재고 창을 닫고 다시 시도하세요."+code;
                if(n==112 || n==39)return "비밀번호를 저장할 디스크 공간이 부족합니다."+code;
                return "비밀번호 파일 저장 실패 · 이 PC의 보안 폴더와 디스크 상태를 확인하세요."+code;
            }
            if(e is CryptographicException || e is MissingMethodException || e is TypeLoadException || e is NotSupportedException)
                return "암호 처리 실패 · Windows의 .NET Framework 버전과 보안 설정을 확인하세요."+code;
            return "관리자 비밀번호 설정 실패 · "+e.GetType().Name+code;
        }
        private void Verify(string password) {
            if(!Configured)throw new InvalidDataException("먼저 관리자 비밀번호를 설정하세요.");
            var bytes=File.ReadAllBytes(file);
            if(bytes.Length!=48)throw new InvalidDataException("관리자 설정 파일을 확인하세요.");
            var actual=PasswordKey.Derive(password,bytes.Take(16).ToArray());
            int diff=0;
            for(int i=0;i<32;i++)diff|=actual[i]^bytes[16+i];
            if(diff!=0)throw new InvalidDataException("관리자 비밀번호가 일치하지 않습니다.");
        }
        private FileStream Lock() {
            Directory.CreateDirectory(folder);
            return new FileStream(file+".lock",FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None);
        }
        internal void Set(string current,string next,bool changing) {
            SaveCredential(current,next,changing,()=>true);
        }
        internal T InstallNew<T>(string next,Func<T> install) => SaveCredential(null,next,false,install);
        // The desktop dialog calls this only after the user accepts its warning.
        // Keep the original file in place until the replacement has been fully written.
        internal Action<string> PrepareLocalReset() {
            if(!Configured)throw new InvalidDataException("관리자 설정이 변경되었습니다. 다시 열어 주세요.");
            var previous=File.ReadAllBytes(file);
            return next=>SaveCredential(null,next,true,()=>true,previous);
        }
        private T SaveCredential<T>(string current,string next,bool changing,Func<T> install,byte[] resetSnapshot=null) {
            if(String.IsNullOrWhiteSpace(next) || next.Length<8 || next.Length>128)
                throw new InvalidDataException("새 비밀번호는 8~128자로 입력하세요.");
            using(Lock()){
                if(changing!=Configured)throw new InvalidDataException("관리자 설정이 변경되었습니다. 다시 열어 주세요.");
                if(resetSnapshot!=null){
                    if(!changing || !File.ReadAllBytes(file).SequenceEqual(resetSnapshot))
                        throw new InvalidDataException("다른 창에서 비밀번호가 바뀌었습니다. 다시 열어 주세요.");
                }else if(changing)Verify(current);
                var salt=new byte[16];
                using(var rng=RandomNumberGenerator.Create())rng.GetBytes(salt);
                string temp=file+"."+Guid.NewGuid().ToString("N");
                try {
                    File.WriteAllBytes(temp,salt.Concat(PasswordKey.Derive(next,salt)).ToArray());
                    File.Delete(PromptFile);
                    if(changing)File.Replace(temp,file,null);
                    else File.Move(temp,file);
                } finally { if(File.Exists(temp))File.Delete(temp); }
                try { return install(); }
                catch { if(!changing)File.Delete(file); throw; }
            }
        }
        internal T WithPassword<T>(string password,Func<T> action) {
            if(!Configured)throw new InvalidDataException("먼저 관리자 비밀번호를 설정하세요.");
            // A reader cannot replace the password during a deduction on Windows.
            using(var hold=File.Open(file,FileMode.Open,FileAccess.Read,FileShare.Read)){
                Verify(password);
                return action();
            }
        }
    }

    internal sealed class DeductionEdit
    {
        internal readonly DateTime At;
        internal readonly string Actor, OldReason;
        internal readonly decimal OldQty, StockBefore, StockAfter;
        internal DeductionEdit(DateTime at,string actor,string oldReason,decimal oldQty,decimal stockBefore,decimal stockAfter){
            At=at; Actor=actor; OldReason=oldReason; OldQty=oldQty; StockBefore=stockBefore; StockAfter=stockAfter;
        }
        internal void Write(XmlWriter w){
            w.WriteStartElement("edit");
            w.WriteAttributeString("at",XmlConvert.ToString(At.Ticks));
            w.WriteAttributeString("actor",Actor);
            w.WriteAttributeString("oldReason",OldReason);
            w.WriteAttributeString("oldQty",XmlConvert.ToString(OldQty));
            w.WriteAttributeString("stockBefore",XmlConvert.ToString(StockBefore));
            w.WriteAttributeString("stockAfter",XmlConvert.ToString(StockAfter));
            w.WriteEndElement();
        }
    }

    internal sealed class Deduction
    {
        internal readonly DateTime At;
        internal readonly string Actor, Reason;
        internal readonly decimal Before, Qty;
        internal decimal After => Before-Qty;
        internal readonly List<DeductionEdit> Edits=new List<DeductionEdit>();
        internal bool SameVersion(Deduction other) =>
            At==other.At && Actor==other.Actor && Before==other.Before && Qty==other.Qty &&
            Reason==other.Reason && Edits.Count==other.Edits.Count &&
            (Edits.Count==0 || Edits.Last().At==other.Edits.Last().At);
        internal Deduction(DateTime at,string actor,string reason,decimal before,decimal qty){
            if(String.IsNullOrWhiteSpace(actor) || String.IsNullOrWhiteSpace(reason) ||
                reason.Length>500 || qty<=0 || qty>before || decimal.Round(qty,6)!=qty)
                throw new InvalidDataException("차감 수량과 사유를 확인하세요. 실재고 이내의 양수만 가능합니다.");
            At=at; Actor=actor; Reason=reason; Before=before; Qty=qty;
        }
        internal void Write(XmlWriter writer){
            writer.WriteStartElement("deduction");
            writer.WriteAttributeString("at",XmlConvert.ToString(At.Ticks));
            writer.WriteAttributeString("actor",Actor);
            writer.WriteAttributeString("reason",Reason);
            writer.WriteAttributeString("before",XmlConvert.ToString(Before));
            writer.WriteAttributeString("qty",XmlConvert.ToString(Qty));
            writer.WriteAttributeString("after",XmlConvert.ToString(After));
            foreach(var edit in Edits)edit.Write(writer);
            writer.WriteEndElement();
        }
    }

    internal sealed partial class InventoryStore
    {
        internal readonly Dictionary<string,decimal> Minimums=new Dictionary<string,decimal>(StringComparer.OrdinalIgnoreCase);
        private void ReadMinimums(XmlElement root,Dictionary<string,CountRecord> rows) {
            foreach(XmlElement entry in root.SelectNodes("minimum")){
                decimal qty=Number(entry,"qty");
                if(qty<0)throw new InvalidDataException("최소재고 설정을 확인하세요.");
                var site=Attr(entry,"site");var code=Attr(entry,"code");
                string label=entry.GetAttribute("name");
                if(!entry.HasAttribute("name")){
                    var known=rows.Values.FirstOrDefault(x=>x.Site.Code==site && String.Equals(x.Item.Code,code,StringComparison.OrdinalIgnoreCase))?.Item;
                    if(known==null && site=="100")known=Favorites.Read().Values.FirstOrDefault(x=>String.Equals(x.Code,code,StringComparison.OrdinalIgnoreCase));
                    label=known?.Name??"";
                }
                Minimums.Add(Key(site,Item.Identity(code,label)),qty);
            }
        }
        private void WriteMinimums(XmlWriter writer){
            foreach(var entry in Minimums){
                var parts=entry.Key.Split('\t');
                writer.WriteStartElement("minimum");
                writer.WriteAttributeString("site",parts[0]);
                writer.WriteAttributeString("code",parts[1]);
                if(parts.Length>2)writer.WriteAttributeString("name",parts[2]);
                writer.WriteAttributeString("qty",XmlConvert.ToString(entry.Value));
                writer.WriteEndElement();
            }
        }
        private static void ReadDeductions(XmlElement row,CountRecord record){
            foreach(XmlElement entry in row.SelectNodes("deduction")){
                var d=new Deduction(new DateTime(XmlConvert.ToInt64(Attr(entry,"at")),DateTimeKind.Utc),
                    Attr(entry,"actor"),Attr(entry,"reason"),Number(entry,"before"),Number(entry,"qty"));
                if(d.After!=Number(entry,"after"))throw new InvalidDataException("수기 차감 잔량을 확인하세요.");
                foreach(XmlElement e in entry.SelectNodes("edit")){
                    var edit=new DeductionEdit(new DateTime(XmlConvert.ToInt64(Attr(e,"at")),DateTimeKind.Utc),
                        Attr(e,"actor"),Attr(e,"oldReason"),Number(e,"oldQty"),Number(e,"stockBefore"),Number(e,"stockAfter"));
                    if(edit.OldQty<=0 || edit.OldQty>d.Before || decimal.Round(edit.OldQty,6)!=edit.OldQty ||
                        String.IsNullOrWhiteSpace(edit.OldReason) || String.IsNullOrWhiteSpace(edit.Actor))
                        throw new InvalidDataException("수기 차감 수정 내역을 확인하세요.");
                    d.Edits.Add(edit);
                }
                record.Deductions.Add(d);
            }
            if(row.HasAttribute("countedThrough") || record.Deductions.Count>0){
                record.CountedThrough=XmlConvert.ToInt32(Attr(row,"countedThrough"));
                if(record.CountedThrough<0 || record.CountedThrough>record.Deductions.Count)
                    throw new InvalidDataException("수기 차감 실사 기준을 확인하세요.");
            }
        }
        internal Dictionary<string,CountRecord> SetMinimum(Site site,Item item,decimal? qty){
            if(site.Code=="" || item.Code=="" || item.Code.Contains("\t") || (scope!=null && scope!=site.Code) ||
                qty<0 || qty>999999999999M || (qty.HasValue && decimal.Round(qty.Value,6)!=qty.Value))
                throw new InvalidDataException("최소재고는 0 이상, 소수점 6자리까지 입력하세요.");
            return Change(rows=>{
                string key=Key(site.Code,item.Id);
                if(qty.HasValue)Minimums[key]=qty.Value;
                else Minimums.Remove(key);
                return true;
            });
        }
        internal Dictionary<string,CountRecord> Correct(CountRecord selected,int position,decimal qty,string reason,
            AdminPassword admin,string password){
            return admin.WithPassword(password,()=>Change(rows=>{
                if(selected==null || (scope!=null && scope!=selected.Site.Code) ||
                    !rows.TryGetValue(Key(selected.Site.Code,selected.Item.Id),out var current) ||
                    current.Baseline.ReadAt!=selected.Baseline.ReadAt || current.Physical!=selected.Physical ||
                    current.Managed!=selected.Managed || current.CountedThrough!=selected.CountedThrough ||
                    current.Deductions.Count!=selected.Deductions.Count || position<0 || position>=current.Deductions.Count ||
                    !current.Deductions[position].SameVersion(selected.Deductions[position]))
                    throw new InvalidDataException("재고나 차감 내역이 변경되었습니다. 동기화 후 다시 선택하세요.");
                var old=current.Deductions[position];
                var revised=new Deduction(old.At,old.Actor,(reason??"").Trim(),old.Before,qty);
                if(old.Qty==qty && old.Reason==revised.Reason)throw new InvalidDataException("수량 또는 사유를 변경하세요.");
                decimal before=current.Managed;
                if(position>=current.CountedThrough && qty>old.Qty && qty-old.Qty>current.InWarehouse)
                    throw new InvalidDataException("추가 차감할 수량이 현재 창고재고를 초과합니다.");
                revised.Edits.AddRange(old.Edits);
                current.Deductions[position]=revised;
                revised.Edits.Add(new DeductionEdit(DateTime.UtcNow,"관리자",old.Reason,old.Qty,before,current.Managed));
                return true;
            }));
        }
        internal Dictionary<string,CountRecord> Deduct(CountRecord selected,decimal qty,string reason,AdminPassword admin,string password,bool mobile=false){
            return admin.WithPassword(password,()=>Change(rows=>{
                if(selected==null || (scope!=null && scope!=selected.Site.Code) ||
                    !rows.TryGetValue(Key(selected.Site.Code,selected.Item.Id),out var current) ||
                    current.Baseline.ReadAt!=selected.Baseline.ReadAt || current.Physical!=selected.Physical ||
                    current.Deductions.Count!=selected.Deductions.Count || current.Managed!=selected.Managed)
                    throw new InvalidDataException("재고가 변경되었습니다. 동기화 후 수량을 다시 확인하세요.");
                if(qty>current.InWarehouse)throw new InvalidDataException("수기 차감은 창고재고 범위에서만 가능합니다.");
                current.Deductions.Add(new Deduction(DateTime.UtcNow,mobile?"관리자 · 휴대폰":"관리자",
                    (reason??"").Trim(),current.Managed,qty));
                return true;
            }));
        }
    }
}
