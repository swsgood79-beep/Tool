using System;
using System.Drawing;
using System.IO;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        readonly Button transferButton;
        void TransferMenu(){
            if(busy || dialogOpen || sampleMode)return;
            string id=shownSource!=""?shownSource:lastSource;
            bool backup=false,restore=false;
            var admin=Admin;
            bool configured=admin.Configured;
            StockDialog("데이터 백업·복원",350,w=>{
                Label(w,"기존 PC에서 백업하기",20,13,300,32,12,true,Navy);
                Label(w,"사용 품목, 실사수량, 기존 이력과 기본 폴더 도면을\n관리자 비밀번호로 암호화합니다. 외부 도면 폴더는 따로 옮겨 주세요.",20,48,475,52,9,false,Ink);
                var save=Btn(w,"백업 파일 만들기",20,106,162,()=>{backup=true;w.Close();},true);
                save.Enabled=configured && id!="";
                Label(w,id==""?"ERP 폴더를 먼저 지정하세요.":!configured?"먼저 비밀번호를 설정하세요.":"백업 당시 비밀번호를 기억해 주세요.",192,102,300,42,9,false,Muted);
                Label(w,"새 PC에서 복원하기",20,157,300,32,12,true,Navy);
                Label(w,"같은 ERP에 연결한 후 백업 파일을 선택하세요. 기존 자료가 있으면\n덮어쓰지 않습니다. 구버전 수량은 미입력으로 표시됩니다.",20,189,474,53,9,false,Ink);
                var load=Btn(w,"백업 파일 불러오기",20,249,162,()=>{restore=true;w.Close();},true);
                load.Enabled=connected && id!="" && id==lastSource && shownSource==id;
                Label(w,load.Enabled?"복원 후 사용 품목 목록을 다시 엽니다.":"먼저 ‘ERP 폴더’로 연결하세요.",192,246,304,42,9,false,Muted);
                w.CancelButton=Btn(w,"닫기",382,298,102,w.Close);
            });
            if(!backup && !restore)return;
            const string filter="구매재고 백업 (*.pstock)|*.pstock";
            string path;
            if(backup){
                using(var d=new SaveFileDialog{Title="백업 파일 저장",Filter=filter,DefaultExt="pstock",OverwritePrompt=false,
                    FileName="구매재고_"+DateTime.Now.ToString("yyyyMMdd_HHmmss")+".pstock"}){
                    if(ShowModal(d)!=DialogResult.OK)return;
                    path=d.FileName;
                }
            }else{
                using(var d=new OpenFileDialog{Title="백업 파일 불러오기",Filter=filter,CheckFileExists=true}){
                    if(ShowModal(d)!=DialogResult.OK)return;
                    path=d.FileName;
                }
            }
            var transfer=new Transfer(home,id,admin);
            bool skip=configured && admin.SkipPrompts;
            bool two=restore && configured && !skip;
            string summary=null;
            StockDialog(backup?"데이터 백업":"데이터 복원",two?330:backup && skip?231:282,w=>{
                Label(w,Path.GetFileName(path),20,10,463,34,10,true,Navy);
                var hint=Label(w,skip?(backup?
                    "이 PC의 관리자 비밀번호로 암호화합니다.\n다른 PC에서 복원하려면 백업 당시 비밀번호가 필요합니다.":
                    "이 PC의 관리자 비밀번호로 복원을 시도합니다.\n백업 당시 비밀번호가 다르면 직접 입력할 수 있습니다."):
                    backup?"이 비밀번호가 있어야 새 PC에서 파일을 열 수 있습니다.":
                    two?"새 PC의 관리자 비밀번호는 바뀌지 않습니다.":"백업 당시 비밀번호가 이 PC의 관리자 비밀번호로 설정됩니다.",20,45,464,40,9,false,Ink);
                var password=skip?null:Field(w,backup?"관리자 비밀번호":"백업 비밀번호",98,true);
                var current=two?Field(w,"이 PC 비밀번호",144,true):null;
                Button manual=null;
                void EnterArchivePassword(){
                    manual.Visible=false;
                    hint.Text="백업 당시 비밀번호를 입력하세요. 이 PC의 비밀번호는 바뀌지 않습니다.";
                    password=Field(w,"백업 비밀번호",98,true);
                    password.Focus();
                }
                if(skip && restore)manual=Btn(w,"백업 비밀번호 직접 입력",20,98,218,EnterArchivePassword);
                Submit(w,backup?"백업하기":"복원하기",()=>{
                    string secret=password?.Text,local=current?.Text;
                    if((password!=null && String.IsNullOrEmpty(secret)) || (two && String.IsNullOrEmpty(local)))
                        throw new InvalidDataException("비밀번호를 입력하세요.");
                    return ()=>{
                        var result=backup?transfer.Save(path,secret):transfer.Restore(path,secret,local,configured);
                        return ()=>summary=result;
                    };
                },ex=>{
                    if(skip && restore && password==null && ex is InvalidDataException && ex.Message==Transfer.PasswordMismatch)
                        EnterArchivePassword();
                    return ErrorSummary(ex);
                });
            });
            if(summary==null)return;
            string message=backup?"백업이 완료되었습니다.\n"+summary+"\n\n"+path+"\n\n이 파일을 새 PC로 옮기세요.":
                "복원이 완료되었습니다.\n"+summary+"\n\n저장한 실사수량을 불러옵니다. 기존 PC에서 추가로 입력한 자료는 자동으로 합쳐지지 않습니다.";
            dialogOpen=true;
            try{MessageBox.Show(this,message,"데이터 백업·복원",MessageBoxButtons.OK,MessageBoxIcon.Information);}
            finally{dialogOpen=false;}
            if(restore){
                ResetWatch();
                lastSync=default(DateTime);
                ClearSearch();
                RestartIndex();
                ShowSavedList();
            }
        }
    }
}
