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
            bool backup=false,restore=false,reset=false;
            var admin=Admin;
            bool configured=admin.Configured;
            StockDialog("데이터 백업·복원",455,w=>{
                Label(w,"기존 PC에서 백업하기",20,13,300,32,12,true,Navy);
                Label(w,"현재 ERP의 사용 품목, 실사·최소재고, 차감·불량 기록과 기본 폴더 도면을\n관리자 비밀번호로 암호화합니다. 외부 도면 폴더는 따로 옮겨 주세요.",20,48,475,52,9,false,Ink);
                var save=Btn(w,"백업 파일 만들기",20,106,162,()=>{backup=true;w.Close();},true);
                save.Enabled=configured && id!="";
                Label(w,id==""?"ERP 폴더를 먼저 지정하세요.":!configured?"먼저 비밀번호를 설정하세요.":"백업 당시 비밀번호를 기억해 주세요.",192,102,300,42,9,false,Muted);
                Label(w,"새 PC에서 복원하기",20,157,300,32,12,true,Navy);
                Label(w,"같은 ERP에 연결한 후 백업 파일을 선택하세요. 기존 자료가 있으면\n덮어쓰지 않습니다. 입고 내역은 ERP에서 다시 조회합니다.",20,189,474,53,9,false,Ink);
                var load=Btn(w,"백업 파일 불러오기",20,249,162,()=>{restore=true;w.Close();},true);
                load.Enabled=connected && id!="" && id==lastSource && shownSource==id;
                Label(w,load.Enabled?"복원 후 사용 품목 목록을 다시 엽니다.":"먼저 ‘ERP 폴더’로 연결하세요.",192,246,304,42,9,false,Muted);
                Label(w,"재고조사 준비",20,298,320,32,12,true,Navy);
                var zero=Btn(w,"전체 수량 초기화",20,345,162,()=>{reset=true;w.Close();});
                zero.ForeColor=Color.Firebrick;
                zero.Enabled=load.Enabled && configured;
                Label(w,!configured?"먼저 비밀번호를 설정하세요.":!load.Enabled?"먼저 ERP에 연결하세요.":
                    "자동 백업 후 창고·현장·실재고를 모두 0으로 등록합니다.",192,334,295,57,9,false,Muted);
                w.CancelButton=Btn(w,"닫기",382,407,102,w.Close);
            });
            if(reset){ResetQuantities(id,admin);return;}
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
            bool two=restore && configured;
            string summary=null;
            StockDialog(backup?"데이터 백업":"데이터 복원",two?330:282,w=>{
                Label(w,Path.GetFileName(path),20,10,463,34,10,true,Navy);
                Label(w,backup?"이 비밀번호가 있어야 새 PC에서 파일을 열 수 있습니다.":
                    two?"새 PC의 관리자 비밀번호는 바뀌지 않습니다.":"백업 당시 비밀번호가 이 PC의 관리자 비밀번호로 설정됩니다.",20,45,464,40,9,false,Ink);
                var password=Field(w,backup?"관리자 비밀번호":"백업 비밀번호",98,true);
                var current=two?Field(w,"이 PC 비밀번호",144,true):null;
                Submit(w,backup?"백업하기":"복원하기",()=>{
                    string secret=password.Text,local=current?.Text;
                    if(String.IsNullOrEmpty(secret) || (two && String.IsNullOrEmpty(local)))
                        throw new InvalidDataException("비밀번호를 입력하세요.");
                    return ()=>{
                        var result=backup?transfer.Save(path,secret):transfer.Restore(path,secret,local,configured);
                        return ()=>summary=result;
                    };
                });
            });
            if(summary==null)return;
            string message=backup?"백업이 완료되었습니다.\n"+summary+"\n\n"+path+"\n\n이 파일을 새 PC로 옮기세요.":
                "복원이 완료되었습니다.\n"+summary+"\n\nERP에서 최신 변동을 확인합니다. 기존 PC에서 추가로 입력한 자료는 자동으로 합쳐지지 않습니다.";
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
        void ResetQuantities(string id,AdminPassword admin,bool split=false){
            if(busy||dialogOpen||sampleMode||!connected||id==""||id!=shownSource||id!=lastSource)return;
            var targets=Transfer.ResetTargets(counts,favorites,removed);
            if(targets.Count==0){Inform("초기화할 사용 품목이나 실사 등록 품목이 없습니다.");return;}
            var displayed=counts;
            string erpFolder=folder,backupPath=null;
            var transfer=new Transfer(home,id,admin);
            StockDialog(split?"품번·품명별 관리 시작  ·  전체 수량 초기화":"전체 수량 초기화",400,w=>{
                Label(w,"사업장 100 · 전체 "+Q(targets.Count)+"품목을 0으로 등록합니다",20,10,466,39,12,true,Color.Firebrick);
                Label(w,"검색·체크와 관계없이 사용 품목과 기존 실사 품목이 모두 대상입니다.\n목록에서 뺀 실사 품목도 창고·현장·실재고가 모두 0이 됩니다.",20,53,465,60,9,true,Ink);
                Label(w,split?"같은 품번도 품명이 다르면 별도로 관리합니다.\n이전 수량과 이력을 백업하고 새로 실사할 수 있습니다.\n사용 품목, 최소재고, 도면과 ERP 원본은 유지됩니다.":"사용 품목, 최소재고, 도면과 ERP 원본은 유지됩니다.\n이전 납품·현장 이동 내역은 자동 백업에 보관합니다.\n초기화 이후 발생하는 ERP 변동은 다시 반영됩니다.",20,118,465,83,9,false,Ink);
                Label(w,"백업 당시 비밀번호가 있어야 백업을 복원할 수 있습니다.",20,208,466,32,9,false,Muted);
                var pw=Field(w,"관리자 비밀번호",251,true);
                Submit(w,"전체 0으로 등록",()=>{
                    var secret=pw.Text;
                    if(String.IsNullOrEmpty(secret))throw new InvalidDataException("관리자 비밀번호를 입력하세요.");
                    return ()=>{
                        var result=transfer.ResetAll(secret,()=>Open(false,erpFolder),targets,displayed);
                        return ()=>{
                            backupPath=result.Path;
                            qualityWarning="";
                            watchGeneration++;appliedStamp=null;
                            lastSync=DateTime.Now;
                            ClearSelectionMarks();
                            ApplyStock(result.Store,result.Rows,"전체 "+Q(targets.Count)+"품목 초기화 완료 · 창고·현장·실재고 0");
                        };
                    };
                });
                var submit=(Button)w.AcceptButton;
                w.AcceptButton=null;
                submit.BackColor=Color.Firebrick;
                w.ActiveControl=pw;
            });
            if(backupPath==null)return;
            dialogOpen=true;
            try{
                MessageBox.Show(this,"전체 "+Q(targets.Count)+"품목을 0으로 등록했습니다.\n\n초기화 전 암호화 백업\n"+backupPath+
                    "\n\n백업·복원에서 같은 ERP의 자료가 없는 PC에 복원할 수 있습니다.",
                    "전체 수량 초기화 완료",MessageBoxButtons.OK,MessageBoxIcon.Information);
            }finally{dialogOpen=false;}
        }
    }
}
