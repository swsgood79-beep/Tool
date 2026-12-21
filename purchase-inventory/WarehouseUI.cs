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
    private void StopPhone(){
        var old=phone;phone=null;old?.Dispose();
        if(phoneButton!=null&&!phoneButton.IsDisposed)phoneButton.Text="휴대폰 연결";
    }
    private void PhoneSettings(){
        if(busy||dialogOpen)return;
        if(phone==null&&(sampleMode||!connected||shownSource==""||!Admin.Configured)){
            MessageBox.Show(this,"ERP 동기화와 관리자 비밀번호 설정 후 이용하세요. 예시 모드에서는 연결할 수 없습니다.","휴대폰 연결");return;
        }
        var source=shownSource;
        var admin=Admin;
        var running=phone!=null;
        StockDialog("구매재고 · 휴대폰 연결",390,w=>{
            Label(w,running?(phone.Ready?"연결됨 · 링크를 복사해 휴대폰에서 여세요.":"연결 준비 중 · PC 하단 상태를 확인하세요."):
             "전용 링크를 한 번 열고 휴대폰 홈 화면에 추가하세요.",20,14,465,38,11,true,Ink);
            Label(w,"링크를 가진 사람은 사용 품목과 재고를 볼 수 있습니다.\n실사와 수기 차감은 관리자 비밀번호가 필요합니다.\nPC에서 켜 두는 동안 Cloudflare를 통해 연결됩니다.",20,56,470,87,10,false,Muted);
            var password=Field(w,"관리자 비밀번호",152,true);
            var replace=new CheckBox{Text="기존 링크 폐기 후 새 링크 발급",AutoSize=true,Location=new Point(20,210)};
            w.Controls.Add(replace);
            if(running)Btn(w,"연결 끄기",344,202,135,()=>{
                StopPhone();Inform("휴대폰 연결을 껐습니다.");w.Close();
            });
            Label(w,"PC 프로그램을 다시 열면 같은 링크로 연결을 다시 켜세요.",20,246,468,30,9,false,Muted);
            Submit(w,running?"전용 링크 복사":"켜고 링크 복사",()=>{
                var secret=password.Text;var reset=replace.Checked;
                return ()=>{
                    var link=admin.WithPassword(secret,()=>WarehouseLink.Load(source,reset));
                    return ()=>{
                        if(reset)StopPhone();
                        if(phone==null) {
                            Warehouse active=null;
                            active=new Warehouse(source,link,msg=>{
                                if(IsDisposed||!IsHandleCreated)return;
                                BeginInvoke((Action)(()=>{
                                    if(phone==active){Inform(msg);UpdateControls();}
                                }));
                            },PhoneRequest);
                            phone=active;
                            try{active.Start();}catch{StopPhone();throw;}
                        }
                        try{
                            Clipboard.SetText(link.Url);
                            Inform("전용 링크 복사 완료 · 본인 휴대폰에서 열고 홈 화면에 추가하세요.");
                        }catch{Inform("자동 복사 실패 · 휴대폰 연결에서 다시 복사하세요.");}
                    };
                };
            });
        });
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
                foreach(var i in favorites.Values.Where(v=>!removed.ContainsKey(v.Code)).OrderBy(v=>v.Code)){
                    var r=Record(i);var min=Minimum(i);
                    result.Append('\n').Append(Warehouse.Pack(i.Code,i.Name,i.Unit,r==null?"":Warehouse.Number(r.Managed),
                        min.HasValue?Warehouse.Number(min.Value):"",Warehouse.Version(r)));
                }
                return result.ToString();
            }
            if(busy||dialogOpen||!Enabled)return Warehouse.Fail("PC 작업 중입니다. 잠시 후 다시 조회하세요.");
            if(!favorites.TryGetValue(fields[1],out item)||removed.ContainsKey(fields[1]))return Warehouse.Fail("사용 품목을 다시 조회하세요.");
            prior=Record(item);
            if(Warehouse.Version(prior)!=fields[2])return Warehouse.Fail("재고가 변경되었습니다. 다시 조회한 뒤 수량을 확인하세요.");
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
            var after=rows[InventoryStore.Key(shownSite.Code,item.Code)].Managed;
            note="휴대폰 · "+item.Code+(fields[0]=="count"?" 실사 ":" 수기 차감 ")+Q(amount)+" 저장 · 실재고 "+Q(after);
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
