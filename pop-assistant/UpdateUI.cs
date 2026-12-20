using System;
using System.Threading.Tasks;
using System.Windows.Forms;
sealed partial class App {
    Button updateButton;
    Label updateInfo;
    bool checking,restart;
    async void CheckUpdate(bool manual){
        if(checking||busy)return;
        checking=true;updateButton.Enabled=false;
        string current="v"+UpdateFeed.Display(UpdateFeed.Current);
        updateInfo.Text=current+" · 업데이트 확인 중";
        try{
            var release=await Task.Run(()=>UpdateFeed.Check(api=>UpdateFeed.Fetch("latest.txt",4096,api)));
            if(IsDisposed||Disposing)return;
            if(release.Version<=UpdateFeed.Current){
                updateInfo.Text=current+(release.Version==UpdateFeed.Current?" · 최신 버전":" · 이전 배포 정보");
                return;
            }
            string target="v"+UpdateFeed.Display(release.Version);
            updateInfo.Text=target+" · 다운로드 중";
            await Task.Run(()=>release.Download());
            if(IsDisposed||Disposing)return;
            updateInfo.Text=target+" · 다음 실행 시 적용";
            if(manual&&!busy&&MessageBox.Show(this,target+" 업데이트가 준비됐습니다. 지금 다시 시작할까요?\n화면에서 선택한 항목은 초기화됩니다.","POP 업데이트",MessageBoxButtons.YesNo,MessageBoxIcon.Question)==DialogResult.Yes){
                restart=true;Close();
            }
        }catch(Exception ex){
            if(!IsDisposed&&!Disposing)updateInfo.Text=current+(ex is System.Net.WebException?" · 연결 실패":" · 업데이트 확인 실패");
        }finally{
            checking=false;if(!IsDisposed&&!Disposing)updateButton.Enabled=!busy;
        }
    }
}

