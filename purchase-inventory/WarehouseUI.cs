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
    private string PhoneRequest(Warehouse active,string[] fields){
        if(IsDisposed||!IsHandleCreated)return Warehouse.Fail("PC 연결을 다시 확인하세요.");
        Item item=null;CountRecord prior=null; AdminPassword admin=null;
        string dir=null;bool sample=false;
        var reply=(string)Invoke((Func<string>)(()=>{
            if(active!=phone||!active.Ready||active.Source!=shownSource||!connected||sampleMode)
                return Warehouse.Fail("PC에서 ERP 동기화와 휴대폰 연결을 확인하세요.");
            if(fields[0]=="list"){
                var result=new StringBuilder(Warehouse.Pack("list",fields[1],lastSync==default(DateTime)?"":lastSync.ToString("MM-dd HH:mm:ss")));
                foreach(var i in favorites.Values.Where(v=>!removed.ContainsKey(v.Id)).OrderBy(v=>v.Code)){
                    var r=Record(i);var min=Minimum(i);
                    result.Append('\n').Append(Warehouse.Pack(i.Code,i.Name,i.Unit,r==null?"":Warehouse.Number(r.Managed),
                        min.HasValue?Warehouse.Number(min.Value):"",PhoneVersion(i,r)));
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
