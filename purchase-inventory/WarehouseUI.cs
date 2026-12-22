using System;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Text;
using System.Windows.Forms;
using System.Collections.Generic;

namespace PurchaseInventory {
 internal sealed partial class MainForm {
    private readonly Button phoneButton;
    private Warehouse phone;
    private bool phoneWriting;
    private PhoneStartup startup;
    private bool startupEnabled;
    private readonly System.Diagnostics.Stopwatch startupRetry=new System.Diagnostics.Stopwatch();
    private FileStream phoneLease;

    private void ReadStartup(){
        try{startupEnabled=startup!=null && startup.Enabled;}
        catch{startupEnabled=false;Inform("Windows 시작 프로그램 설정을 읽지 못했습니다. 휴대폰 연결 설정을 확인하세요.");}
    }
    private bool RetryStartupLoad(){
        // The usual ERP poll needs a loaded list. At sign-in the network may
        // not yet be ready, so retry the first load separately.
        if(!startupEnabled||sampleMode||IsDisposed||!CanSync||dialogOpen||shownSource!=""||
           !WarehouseLink.ValidSource(lastSource)||startupRetry.ElapsedMilliseconds<20000)return false;
        LoadPage(ItemSearch.Empty,true);
        return true;
    }
    private void ResumePhoneAfterSync(){
        if(!startupEnabled||phone!=null||sampleMode||!connected||lastSync==default(DateTime)||
           !WarehouseLink.ValidSource(shownSource)||shownSource!=lastSource||!Admin.Configured)return;
        try{
            var link=WarehouseLink.Load(shownSource,false,true);
            if(!startup.Matches(shownSource,link)){
                Inform("자동 연결 대상이 다릅니다. 휴대폰 연결에서 다시 설정하세요.");return;
            }
            StartPhone(shownSource,link);
            Inform("휴대폰 자동 연결 준비 중 · 저장한 전용 링크를 그대로 사용하세요.");
        }catch(InvalidDataException ex){Inform(ex.Message);}
        catch{Inform("휴대폰 자동 연결을 시작하지 못했습니다. 휴대폰 연결 설정을 확인하세요.");}
    }
    private void StopPhone(){
        var old=phone;phone=null;old?.Dispose();
        phoneLease?.Dispose();phoneLease=null;
        if(phoneButton!=null&&!phoneButton.IsDisposed)phoneButton.Text="휴대폰 연결";
    }
    private void StartPhone(string source,WarehouseLink link){
        if(phone!=null){
            if(phone.Source==source&&phone.Access.Id==link.Id)return;
            StopPhone();
        }
        try{
            Directory.CreateDirectory(home);
            // Two program windows must not publish different routes for the same link.
            try{phoneLease=File.Open(Path.Combine(home,"phone-session.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None);}
            catch(IOException){throw new InvalidDataException("다른 구매재고 창의 휴대폰 연결을 먼저 꺼 주세요.");}
            Warehouse active=null;
            active=new Warehouse(source,link,msg=>{
                if(IsDisposed||!IsHandleCreated)return;
                try{
                    BeginInvoke((Action)(()=>{
                        if(phone==active){Inform(msg);UpdateControls();}
                    }));
                }catch(InvalidOperationException){}
            },PhoneRequest);
            phone=active;active.Start();
        }catch{StopPhone();throw;}
    }
    private bool DisablePhoneStartup(){
        StopPhone();
        try{
            if(startupEnabled)startup.Disable();
            startupEnabled=false;
            Inform("휴대폰 연결과 Windows 로그인 시 자동 실행을 껐습니다.");
            return true;
        }catch{
            MessageBox.Show(this,"현재 연결은 꺼졌지만 Windows 시작 프로그램 설정을 해제하지 못했습니다. Windows 시작 앱에서 구매재고를 확인하세요.","자동 실행 해제");
            return false;
        }
    }
    private void PhoneSettings(){
        if(busy||dialogOpen)return;
        ReadStartup();
        if(phone==null&&(sampleMode||!connected||shownSource==""||!Admin.Configured)){
            if(startupEnabled&&!sampleMode){
                if(MessageBox.Show(this,"ERP 연결 또는 비밀번호 설정을 확인하세요.\nWindows 로그인 시 자동 실행과 휴대폰 자동 연결을 해제할까요?",
                    "자동 실행 설정",MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)==DialogResult.Yes)DisablePhoneStartup();
            }else MessageBox.Show(this,"ERP 동기화와 관리자 비밀번호 설정 후 이용하세요. 예시 모드에서는 연결할 수 없습니다.","휴대폰 연결");
            return;
        }
        var source=shownSource;
        var admin=Admin;
        var running=phone!=null;
        StockDialog("구매재고 · 휴대폰 연결",466,w=>{
            Label(w,running?(phone.Ready?"연결됨 · 저장한 휴대폰 아이콘을 사용하세요.":"연결 준비 중 · PC 하단 상태를 확인하세요."):
             "전용 링크를 한 번 열고 휴대폰 홈 화면에 추가하세요.",20,12,465,38,11,true,Ink);
            Label(w,"링크를 가진 사람은 사용 품목과 재고를 볼 수 있습니다.\n실사와 수기 차감은 저장할 때마다 비밀번호를 확인합니다.",
                20,54,470,54,10,false,Muted);
            var password=Field(w,"관리자 비밀번호",126,true);
            var auto=new CheckBox{Text="Windows 로그인 시 구매재고 실행 및 휴대폰 자동 연결",
                Checked=startupEnabled,AutoSize=true,ForeColor=Teal,Location=new Point(20,179)};
            w.Controls.Add(auto);
            Label(w,"이 Windows 계정에서 ERP 동기화 후 Cloudflare로 연결합니다.\n기존 링크는 유지되며 비밀번호는 자동 실행에 저장하지 않습니다.",
                20,207,467,62,9,false,Muted);
            var replace=new CheckBox{Text="기존 링크 폐기 후 새 링크 발급",AutoSize=true,Location=new Point(20,280)};
            w.Controls.Add(replace);
            if(running||startupEnabled)Btn(w,"연결 끄기",343,272,138,()=>{
                if(DisablePhoneStartup())w.Close();
            });
            Label(w,"‘연결 끄기’를 누르면 다음 로그인부터 자동 실행도 해제됩니다.",20,315,468,34,9,false,Muted);
            Submit(w,"저장·링크 복사",()=>{
                var secret=password.Text;var reset=replace.Checked;var enable=auto.Checked;
                return ()=>{
                    var link=admin.WithPassword(secret,()=>{
                        var selected=WarehouseLink.Load(source,reset);
                        if(enable||startupEnabled){
                            try{
                                if(enable)startup.Enable(source,selected);
                                else startup.Disable();
                            }catch(InvalidDataException){throw;}
                            catch{throw new InvalidDataException("Windows 시작 프로그램을 변경하지 못했습니다. PC의 시작 앱 설정과 저장 권한을 확인하세요.");}
                        }
                        return selected;
                    });
                    return ()=>{
                        startupEnabled=enable;
                        try{StartPhone(source,link);}
                        catch(Exception ex){
                            var message=ex is InvalidDataException?ex.Message:"현재 연결을 열 수 없습니다. 휴대폰 연결에서 다시 시도하세요.";
                            MessageBox.Show(this,message,"휴대폰 연결",MessageBoxButtons.OK,MessageBoxIcon.Warning);return;
                        }
                        try{
                            Clipboard.SetText(link.Url);
                            Inform((enable?"자동 실행 켜짐 · ":"")+"전용 링크 복사 완료 · 휴대폰 홈 화면에 추가하세요.");
                        }catch{Inform("자동 복사 실패 · 휴대폰 연결에서 다시 복사하세요.");}
                    };
                };
            });
        });
    }
    internal static string PhoneVersion(Item i,CountRecord row){
        return Warehouse.Version(row)+":"+Convert.ToBase64String(Encoding.UTF8.GetBytes(i.Id));
    }
    // Use the same immutable snapshot and filename rules as the PC preview.
    // No per-item filesystem calls or filenames in the mobile list.
    internal static string PhoneDrawing(DrawingIndex map,string code,bool customFolder){
        if(map==null)return "pending";
        if(map.Missing)return customFolder?"folder":"none";
        try{
            if(map.Lookup(code)!=null)return "file";
            return map.Skipped>0 || (map.FallbackMissing && customFolder)?"folder":"none";
        }catch(InvalidDataException){return "check";}
    }
    private string PhoneRequest(Warehouse active,string[] fields){
        if(IsDisposed||!IsHandleCreated)return Warehouse.Fail("PC 연결을 다시 확인하세요.");
        if(PhoneDesk.Supported(fields[0]))return DeskRequest(active,fields);
        Item item=null;CountRecord prior=null; AdminPassword admin=null;
        string dir=null;bool sample=false;
        var reply=(string)Invoke((Func<string>)(()=>{
            if(active!=phone||!active.Ready||active.Source!=shownSource||!connected||sampleMode)
                return Warehouse.Fail("PC에서 ERP 동기화와 휴대폰 연결을 확인하세요.");
            if(fields[0]=="list"){
                var snapshot=indexedFolder==DrawingLocation?indexTask:null;
                var complete=snapshot!=null && snapshot.Status==System.Threading.Tasks.TaskStatus.RanToCompletion
                    && System.Threading.Interlocked.Read(ref changedAt)==0;
                var map=complete?snapshot.Result:null;
                var result=new StringBuilder(Warehouse.Pack("list",fields[1],lastSync==default(DateTime)?"":lastSync.ToString("MM-dd HH:mm:ss"),"51"));
                foreach(var i in favorites.Values.Where(v=>!removed.ContainsKey(v.Id)).OrderBy(v=>v.Code)){
                    var r=Record(i);var min=Minimum(i);
                    result.Append('\n').Append(Warehouse.Pack(i.Code,i.Name,i.Unit,r==null?"":Warehouse.Number(r.Managed),
                        min.HasValue?Warehouse.Number(min.Value):"",PhoneVersion(i,r),r==null?"":Warehouse.Number(r.InWarehouse),r==null?"":Warehouse.Number(r.FieldQty),i.Id,
                        snapshot!=null&&snapshot.IsFaulted?"folder":PhoneDrawing(map,i.Code,chosenFolder!="")));
                }
                return result.ToString();
            }
            if(busy||dialogOpen||!Enabled)return Warehouse.Fail("PC 작업 중입니다. 잠시 후 다시 조회하세요.");
            item=favorites.Values.FirstOrDefault(i=>i.Code==fields[1] && !removed.ContainsKey(i.Id) && PhoneVersion(i,Record(i))==fields[2]);
            if(item==null)return Warehouse.Fail("품목 또는 재고가 변경되었습니다. 다시 조회하세요.");
            prior=Record(item);
            fields[2]=Warehouse.Version(prior);
            admin=Admin;dir=folder;sample=sampleMode;
            busy=phoneWriting=true;UpdateControls();Inform("휴대폰에서 재고 저장 중…");
            return null;
        }));
        if(reply!=null)return reply;
        string note="휴대폰 입력을 저장하지 못했습니다.";
        Dictionary<string,CountRecord> rows=null;
        InventoryStore store=null;
        try{
            decimal amount=ParseAmount(fields[3]);
            string password=fields[5];
            if(password.Length<1||password.Length>128)return Warehouse.Fail("비밀번호를 확인하세요.");
            store=Store(active.Source);
            if(fields[0]=="count"){
                rows=admin.WithPassword(password,()=>{
                    using(var db=Open(sample,dir)){
                        if(!active.Ready||db.SourceKey!=active.Source)throw new InvalidDataException("ERP 연결 대상을 확인하세요.");
                        return store.Refresh(db,item,shownSite,amount,fields[2]);
                    }
                });
            }else if(fields[0]=="deduct"){
                if(prior==null||amount<=0||amount>prior.Managed||String.IsNullOrWhiteSpace(fields[4])||fields[4].Length>500)
                    return Warehouse.Fail("실재고 이내의 차감 수량과 사유를 입력하세요.");
                rows=store.Deduct(prior,amount,fields[4],admin,password,true);
            }else return Warehouse.Fail("입력 종류를 확인하세요.");
            var after=rows[InventoryStore.Key(shownSite.Code,item.Id)].Managed;
            note="휴대폰 · "+item.Code+" "+item.Name+(fields[0]=="count"?" 실사 ":" 수기 차감 ")+Q(amount)+" 저장 · 실재고 "+Q(after);
            return Warehouse.Pack("ok",item.Code,Warehouse.Number(after));
        }catch(InvalidDataException ex){
            if(ex.Message.Contains("비밀번호"))return Warehouse.Fail("관리자 비밀번호를 확인하세요.");
            if(ex.Message.Contains("재고가 변경"))return Warehouse.Fail("재고가 변경되었습니다. 다시 조회하세요.");
            return Warehouse.Fail("수량과 사유, PC 동기화 상태를 확인하세요.");
        }catch(Exception){return Warehouse.Fail("저장 결과를 확인할 수 없습니다. 다시 조회해 확인하세요.");}
        finally{
            Invoke((Action)(()=>{
                try{if(rows!=null){RecountAfterPhone(store,rows,note);}else Inform(note);}
                finally{busy=phoneWriting=false;UpdateControls();}
            }));
        }
    }
    private void RecountAfterPhone(InventoryStore store,Dictionary<string,CountRecord> rows,string message){
        counts=rows;RecountFavorites();ApplyStock(store,rows,message);
    }
 }
}

namespace PurchaseInventory {
 using System.Globalization;
 using System.Security.Cryptography;
 using static PurchaseInventory.Warehouse;
 using FieldScreen=PurchaseInventory.MainForm.FieldWindow;

 internal sealed class PhoneDesk {
    internal static bool Supported(string op){
        switch(op){
            case "unlock":case "order":case "move":case "events":case "correct":
            case "search":case "add":case "minimum":case "picture":return true;
            default:return false;
        }
    }
    string grant,viewGrant,viewId;
    long revision;
    DateTime until,viewUntil;
    static string RandomKey(){
        byte[] data=new byte[24];
        using(var rng=RandomNumberGenerator.Create())rng.GetBytes(data);
        return WarehouseLink.Hex(data);
    }
    internal static string Hash(IEnumerable<string> values){
        using(var sha=SHA256.Create())return WarehouseLink.Hex(sha.ComputeHash(Encoding.UTF8.GetBytes(Pack(values.ToArray()))));
    }
    static string EditTag(CountRecord row,int pos){
        var d=row.Deductions[pos];
        return Hash(new[]{row.Item.Id,Version(row),pos.ToString(),d.At.Ticks.ToString(),d.Reason,Number(d.Qty),d.Edits.Count.ToString()});
    }
    internal Dictionary<string,CountRecord> Rows;
    internal Dictionary<string,Item> Favorites,Removed;
    internal bool Changed,Added;
    internal string Note;
    internal sealed class Notice:Exception{internal Notice(string s):base(s){}}
    static void Require(bool ok,string error){if(!ok)throw new Notice(error);}
    static decimal Amount(string value){
        decimal qty;
        Require(value.Length<=20 && decimal.TryParse(value,NumberStyles.AllowDecimalPoint,CultureInfo.InvariantCulture,out qty),"수량을 확인하세요.");
        qty=decimal.Parse(value,NumberStyles.AllowDecimalPoint,CultureInfo.InvariantCulture);
        Require(qty<=999999999999M && decimal.Round(qty,6)==qty,"수량은 소수점 6자리까지 입력하세요.");
        return qty;
    }
    internal static string RunError(Exception e){
        if(e is Notice)return Pack("notice",e.Message);
        if(e is InvalidDataException && e.Message.Contains("비밀번호"))return Pack("denied","관리자 비밀번호를 확인하세요.");
        if(e is InvalidDataException && !e.Message.Contains("\\") && !e.Message.Contains("/") && e.Message.Length<160)return Pack("notice",e.Message);
        return Pack("notice","처리 결과를 확인할 수 없습니다. 구매 PC와 내역을 확인한 뒤 다시 조회하세요.");
    }
    static string[] ResolveOrder(IClaims source,string term){
        Require(term.Trim()!="" && term.Length<=120,"수주번호 또는 프로젝트명을 입력하세요.");
        var found=source.Orders(term);
        var match=found.FirstOrDefault(x=>String.Equals(x[0],term.Trim(),StringComparison.OrdinalIgnoreCase));
        Require(found.Count>0,"해당 수주가 없습니다.");
        Require(match!=null || found.Count==1,"여러 수주가 검색됐습니다. 정확한 수주번호를 입력하세요.");
        return match??found[0];
    }
    static string Key(string id)=>InventoryStore.Key(Site.Alpha.Code,id);
    CountRecord Row(string id)=>Rows.TryGetValue(Key(id),out var row)?row:null;
    internal string Run(string[] a,InventoryStore store,AdminPassword admin,Func<ICatalog> open,string drawings,Func<bool> listening,string direct=null,bool customFolder=true){
        string op=a[0],id=a[1],arg=a[2],n=a[3],why=a[4],auth=a[5];
        Rows=null;Favorites=Removed=null;Changed=Added=false;Note="";
        bool read=op=="order"||op=="events"||op=="search";
        if(read && (DateTime.UtcNow>=until || !WarehouseLink.Equal(auth,grant) || revision!=admin.Revision))
            return Pack("locked","조회 시간이 지났습니다. 다시 인증하세요.");
        if(!read && (auth.Length<1||auth.Length>128))return Pack("denied","관리자 비밀번호를 입력하세요.");
        if(op=="unlock"){
            revision=admin.WithPassword(auth,()=>admin.Revision);
            grant=RandomKey();until=DateTime.UtcNow.AddMinutes(10);
            return Pack("grant",grant);
        }
        void Check(){Require(listening(),"PC 연결을 다시 확인하세요.");}
        Check();
        Rows=store.Load();Favorites=store.Favorites.Read(Rows);Removed=store.Removed.Read();
        bool Active(string key)=>Favorites.ContainsKey(key)&&!Removed.ContainsKey(key);
        if(op=="picture"){
            Require(Active(id),"사용 품목에서 도면을 선택하세요.");
            int page;
            Require(int.TryParse(arg,out page)&&page>=0,"도면 페이지를 확인하세요.");
            if(n!="page"){
                viewGrant=admin.WithPassword(auth,()=>RandomKey());viewId=id;
                viewUntil=DateTime.UtcNow.AddMinutes(5);viewRevision=admin.Revision;
            }else if(viewId!=id||DateTime.UtcNow>=viewUntil||viewRevision!=admin.Revision||!WarehouseLink.Equal(viewGrant,auth))
                return Pack("locked","도면을 다시 열어 주세요.");
            Check();return Picture(drawings,Favorites[id],page,viewGrant,direct,customFolder);
        }
        if(op=="minimum" || op=="correct"){
            Require(Active(id),"목록을 새로고침하세요.");
            var item=Favorites[id];var row=Row(id);
            if(op=="minimum"){
                decimal? q=n==""?(decimal?)null:Amount(n);
                string old=store.Minimums.TryGetValue(Key(id),out var value)?Number(value):"";
                Require(old==arg,"최소재고가 변경되었습니다. 목록을 다시 확인하세요.");
                Rows=admin.WithPassword(auth,()=>{Check();return store.SetMinimum(Site.Alpha,item,q);});
                Note="최소재고 "+(q.HasValue?Number(q.Value)+" 저장":"해제");
            }else{
                int pos;
                Require(int.TryParse(arg,out pos)&&row!=null&&pos>=0&&pos<row.Deductions.Count,"차감 내역을 다시 조회하세요.");
                Require(EditTag(row,pos)+(pos<row.CountedThrough?"*":"")==why.Split('\n')[0],"재고 또는 차감 내역이 바뀌었습니다. 다시 조회하세요.");
                var reason=why.Substring(why.IndexOf('\n')+1).Trim();
                Require(why.Contains("\n") && reason.Length>0 && reason.Length<=500,"차감 사유를 확인하세요.");
                Rows=store.Correct(row,pos,Amount(n),reason,admin,auth);Note="수기 차감 수정 완료";
            }
            Changed=true;return Pack("ok",Note);
        }
        if(op=="move" || op=="add")admin.WithPassword(auth,()=>true);
        using(var db=open()){
            Check();
            if(op=="search"||op=="add"){
                var term=op=="add"?Item.Number(id):id.Trim();
                Require(term.Length<=120 && (op=="search"||term!=""),"품번 또는 품명을 확인하세요.");
                var result=db.Find(new ItemSearch(term,"","",false,false),Site.Alpha.Code);
                if(op=="add"){
                    var item=result.Select(x=>x.Item).FirstOrDefault(i=>i.Id==id);
                    Require(item!=null && item.Name.Trim()!="","ERP 품번과 품명을 다시 확인하세요.");
                    Check();
                    admin.WithPassword(auth,()=>{
                        Check();Favorites=store.Favorites.Change(new[]{item},false,Rows);
                        if(Removed.ContainsKey(id))Removed=store.Removed.Change(new[]{item},true);
                        return true;
                    });
                    Added=Changed=true;Note="사용 품목에 추가했습니다.";return Pack("ok",Note);
                }
                int offset;
                Require(int.TryParse(arg,out offset)&&offset>=0,"검색 범위를 확인하세요.");
                var reply=new StringBuilder(Pack("search",result.Count.ToString()));
                foreach(var v in result.Skip(offset).Take(60))
                    reply.Append('\n').Append(Pack(v.Item.Code,v.Item.Name,v.Item.Unit,v.Item.Id,Active(v.Item.Id)?"1":"0"));
                return reply.ToString();
            }
            if(op=="events")return Events(db,id,arg);
            Require(op=="move" || op=="order","지원하지 않는 작업입니다.");
            var source=(IClaims)db;
            var order=ResolveOrder(source,id);
            bool back=arg=="return";Require(back||arg=="issue","불출 또는 반납을 선택하세요.");
            var lines=source.ClaimsFor(order[0]);var hidden=store.ReadFieldExclusions();
            foreach(var line in lines)line.Project=order[1];
            Check();
            Rows=store.Refresh(db);Changed=true;Note="휴대폰 수주 조회 · 재고 동기화";
            var groups=new List<FieldScreen.PartGroup>();
            var packed=new List<string>();
            var fingerprint=new List<string>{order[0],order[1],arg};
            foreach(var part in lines.Where(FieldScreen.ListedPart).GroupBy(x=>x.ItemId,StringComparer.OrdinalIgnoreCase)){
                var first=part.First();
                if(hidden.Contains(InventoryStore.CleanPartName(first.Name)))continue;
                var row=Row(part.Key);var g=FieldScreen.BuildGroup(part.ToArray(),row,back,false);
                if(back && g.Here<=0)continue;
                var info=Pack(first.Code,first.Name,first.Unit,Number(part.Sum(x=>x.Qty)),Number(g.Maximum),
                    row==null?"":Number(row.InWarehouse),Number(g.Here),row==null?"":Number(row.Managed),g.Reason??"");
                groups.Add(g);packed.Add(info);
                fingerprint.Add(info);fingerprint.Add(Version(row));
                foreach(var c in part)fingerprint.Add(Pack(c.Id,c.ItemId,Number(c.Qty),Number(c.Delivered),Number(c.Ordered),c.Unit));
            }
            var stamp=Hash(fingerprint);
            if(op=="order")return String.Join("\n",new[]{Pack("order",order[0],FieldScreen.ProjectCaption(order[2],order[1]),stamp)}.Concat(packed));
            Require(order[0]==id && stamp==n,"재고나 청구가 바뀌었습니다. 수주를 다시 조회하세요.");
            var selections=why.Split(',');var seen=new HashSet<int>();var edits=new List<FieldEdit>();
            foreach(var pair in selections){
                var cell=pair.Split(':');int index=-1;
                Require(cell.Length==2 && int.TryParse(cell[0],out index)&&index>=0&&index<groups.Count&&seen.Add(index),"선택한 품목을 확인하세요.");
                var g=groups[index];var q=Amount(cell[1]);
                Require(g.Reason==null&&q>0&&q<=g.Maximum,"처리 가능 수량을 확인하세요.");
                foreach(var c in g.Lines){
                    decimal take=Math.Min(q,InventoryStore.Room(c,g.Stock,back));
                    if(take>0)edits.Add(new FieldEdit{Claim=c,Qty=take,Version=Version(g.Stock)});
                    q-=take;if(q==0)break;
                }
                Require(q==0,"불출·반납 수량을 다시 확인하세요.");
            }
            Check();
            Rows=store.MoveField(db,id,edits,back,"관리자 · 휴대폰",admin,auth);
            Note=seen.Count+"품목 "+(back?"반납":"불출")+" 완료";
            return Pack("ok",Note);
        }
    }
    long viewRevision;
    internal static string Picture(string root,Item item,int page,string view,string direct=null,bool customFolder=true){
        var map=DrawingIndex.Combined(root,direct,System.Threading.CancellationToken.None);
        var state=MainForm.PhoneDrawing(map,item.Code,customFolder);
        if(state!="file")return Pack("notice",state=="none"?"도면파일없음":state=="folder"?"PC 도면 폴더 확인 필요":"PC 도면 파일명 확인 필요",state);
        var path=map.Lookup(item.Code);
        try{
            using(var image=DrawingFiles.Decode(path,DrawingFiles.Read(path),page))
            using(var stream=new MemoryStream()){
                image.Picture.Save(stream,System.Drawing.Imaging.ImageFormat.Jpeg);
                Require(stream.Length<6000000,"도면이 너무 큽니다. PC에서 확인하세요.");
                return Pack("picture",image.Index.ToString(),image.Total.ToString(),view,Convert.ToBase64String(stream.ToArray()));
            }
        }catch(FileNotFoundException){return Pack("notice","도면파일없음","none");}
        catch(DirectoryNotFoundException){return Pack("notice","PC 도면 폴더 확인 필요","folder");}
        catch(Notice){throw;}catch(Exception){throw new Notice("도면을 열 수 없습니다. 구매 PC의 PDF 미리 보기와 이미지 형식을 확인하세요.");}
    }
    string Events(ICatalog db,string start,string stop){
        DateTime Day(string value){
            DateTime dt;
            Require(DateTime.TryParseExact(value,"yyyy-MM-dd",CultureInfo.InvariantCulture,DateTimeStyles.None,out dt),"조회 기간을 확인하세요.");
            return dt;
        }
        var period=(Day(stop)-Day(start)).TotalDays;
        Require(period>=0 && period<93,"시작일부터 최대 93일까지 조회할 수 있습니다.");
        var events=new List<Tuple<string,string>>();
        void Add(string date,string id,string kind,string qty,string desc,string pos="",string hash="",string supplier="",string project=""){
            if(date.Length<10||String.CompareOrdinal(date.Substring(0,10),start)<0||String.CompareOrdinal(date.Substring(0,10),stop)>0)return;
            if(!Favorites.TryGetValue(id,out var i)||Removed.ContainsKey(id))return;
            Require(events.Count<20000,"조회 기간을 줄여 주세요.");
            var line=Pack(date,i.Id,i.Code,i.Name,i.Unit,kind,qty,desc,pos,hash);
            if(kind=="입고")line+="."+Pack(supplier,project);
            events.Add(Tuple.Create(date,line));
        }
        if(db is ErpDatabase erp){
            foreach(var entry in erp.PhoneReceipts(start,stop))Add(entry[0],entry[1],"입고",entry[2],entry[3]==""?"":"발주 "+entry[3],supplier:entry[4],project:entry[5]);
        }else{
            foreach(var item in Favorites.Values)
                foreach(var line in db.Receipts(Site.Alpha.Code,item.Code).Lines)
                    Add(line.Date,item.Id,"입고",Number(line.Quantity),line.Purchase,supplier:line.Supplier,project:line.Project);
        }
        foreach(var row in Rows.Values.Where(x=>x.Site.Code==Site.Alpha.Code)){
            string key=row.Item.Id;
            foreach(var m in row.History.Where(m=>!m.Hidden))
                Add(ReceiptReport.Day(m.DeliveryDate),key,m.Qty<0?"납품 취소":"납품",Number(-m.Qty),m.Order);
            foreach(var f in row.FieldLog.Where(f=>!f.Kind.StartsWith("납품")))
                Add(f.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm"),key,f.Change>0?"현장 불출":"창고 반납",Number(Math.Abs(f.Change)),f.Order+" · "+f.Project);
            for(int j=0;j<row.Deductions.Count;j++){
                var d=row.Deductions[j];var old=j<row.CountedThrough;
                Add(d.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm"),key,"수기 차감",Number(-d.Qty),d.Reason,j.ToString(),EditTag(row,j)+(old?"*":""));
            }
        }
        return String.Join("\n",new[]{Pack("events")}.Concat(events.OrderByDescending(e=>e.Item1).Select(e=>e.Item2)));
    }
 }

 internal sealed partial class MainForm {
    private string DeskRequest(Warehouse active,string[] a){
        AdminPassword admin=null;string dir=null,draw=null;
        bool reindex=false,custom=false;
        var desk=active.Desk;
        var ok=(bool)Invoke((Func<bool>)(()=>{
            if(active!=phone||!active.Ready||active.Source!=shownSource||!connected||sampleMode||busy||dialogOpen||!Enabled)return false;
            admin=Admin;dir=folder;draw=DrawingLocation;custom=chosenFolder!="";
            busy=phoneWriting=true;UpdateControls();return true;
        }));
        if(!ok)return Pack("notice","구매 PC의 작업이 끝난 뒤 다시 시도하세요.");
        var store=Store(active.Source);
        List<ItemResult> fresh=null;
        try{
            ICatalog Db(){
                var db=Open(false,dir);
                if(db.SourceKey==active.Source)return db;
                db.Dispose();throw new PhoneDesk.Notice("ERP 연결 대상을 확인하세요.");
            }
            var answer=desk.Run(a,store,admin,Db,draw,()=>active.Ready,DrawingFiles.UploadRoot,custom);
            reindex=a[0]=="picture" && answer.StartsWith(Pack("notice")+".",StringComparison.Ordinal);
            if(desk.Added){
                using(var db=Db())fresh=FavoriteRows(db,desk.Favorites);
            }
            return answer;
        }catch(Exception e){return PhoneDesk.RunError(e);}
        finally{
            Invoke((Action)(()=>{
                try{
                    if(reindex && active==phone && draw==DrawingLocation)RestartIndex();
                    if(desk.Changed && active==phone && active.Source==shownSource){
                        favorites=desk.Favorites;removed=desk.Removed;RecountFavorites();
                        if(fresh!=null && showingFavorites)catalog=fresh;
                        ApplyStock(store,desk.Rows,"휴대폰 · "+desk.Note);
                    }
                }finally{desk.Rows=null;desk.Favorites=desk.Removed=null;busy=phoneWriting=false;UpdateControls();}
            }));
        }
    }
 }
}
