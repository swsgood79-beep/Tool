using System;
using System.Collections.Generic;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Threading.Tasks;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed partial class MainForm
    {
        private Button lowButton, adminButton;
        private bool lowOnly;
        private int lowCount;
        private bool NotCounted(Item item) => Record(item)?.ManualCount==null;
        private AdminPassword Admin => new AdminPassword(sampleMode ? demoFolder : adminFolder);

        private void ToggleLow(){
            if(busy || !showingFavorites)return;
            lowOnly=!lowOnly;
            ClearSearch();
            SearchActiveList();
            Inform(lowOnly ? "실사수량 미입력 품목 "+Q(lowCount)+"개입니다. ‘미입력만’을 다시 누르면 전체 사용 품목이 보입니다." : FavoritesHint());
        }

        private bool editingDeduction;
        private void StockDialog(string title,int height,Action<Form> build,Form owner=null){
            if(busy || editingDeduction || (dialogOpen && owner==null))return;
            bool previous=dialogOpen;
            editingDeduction=owner!=null;
            dialogOpen=true;
            try{
                using(var w=new Form{Text=title,ClientSize=new Size(504,height),Font=Font,BackColor=Color.White,
                    FormBorderStyle=FormBorderStyle.FixedDialog,MaximizeBox=false,MinimizeBox=false,
                    StartPosition=FormStartPosition.CenterParent}){
                    build(w);
                    w.ShowDialog(owner??this);
                }
            } finally {editingDeduction=false;dialogOpen=previous; UpdateControls();}
        }
        private TextBox Field(Form w,string title,int y,bool password=false,int height=26){
            Label(w,title,20,y-3,130,30,10,true,Ink);
            var box=new TextBox{AccessibleName=title,Location=new Point(153,y),Width=328,Multiline=height>26,
                MaxLength=password?128:height>26?500:22,UseSystemPasswordChar=password,Height=height};
            if(box.Multiline)box.ScrollBars=ScrollBars.Vertical;
            w.Controls.Add(box);
            return box;
        }
        // Capture inputs before starting background I/O. Prevent double submission and
        // keep the dialog open on errors so a rejected password never loses the reason.
        private void Submit(Form w,string caption,Func<Func<Action>> prepare,Func<Exception,string> describe=null){
            int y=w.ClientSize.Height-57;
            var error=Label(w,"",20,y-54,462,50,9,true,Color.Firebrick);
            var cancel=Btn(w,"취소",224,y,106,w.Close);
            w.CancelButton=cancel;
            bool writing=false;
            w.FormClosing+=(s,e)=>{if(writing)e.Cancel=true;};
            async void Save(){
                if(writing)return;
                writing=true;
                w.Enabled=false;
                try{
                    var job=prepare();
                    error.Text="확인 중…";
                    var done=await Task.Run(job);
                    writing=false;
                    w.DialogResult=DialogResult.OK;
                    done();
                }catch(Exception ex){
                    error.Text=describe==null?ErrorSummary(ex):describe(ex);
                    foreach(var box in w.Controls.OfType<TextBox>().Where(b=>b.UseSystemPasswordChar))box.Clear();
                    w.ActiveControl=w.Controls.OfType<TextBox>().FirstOrDefault(b=>b.UseSystemPasswordChar && b.Visible)??w.ActiveControl;
                }finally{
                    writing=false;
                    if(!w.IsDisposed)w.Enabled=true;
                }
            }
            var submit=Btn(w,caption,340,y,141,Save,true);
            if(caption!="차감 확정" && caption!="수정 저장")w.AcceptButton=submit;
        }
        private bool ConfirmPasswordReset(Form parent){
            using(var warning=new Form{Text="비밀번호 재설정 경고",ClientSize=new Size(504,265),Font=Font,
                BackColor=Color.White,FormBorderStyle=FormBorderStyle.FixedDialog,MaximizeBox=false,
                MinimizeBox=false,StartPosition=FormStartPosition.CenterParent}){
                Label(warning,"현재 비밀번호 없이 재설정하시겠습니까?",20,13,466,38,13,true,Color.Firebrick);
                Label(warning,sampleMode?"예시 모드의 비밀번호만 변경됩니다.":
                    "이 PC를 사용하는 누구나 관리자 비밀번호를 바꿀 수 있습니다.\n재설정 후 PC와 휴대폰에서 저장할 때 새 비밀번호를 사용하세요.",
                    20,54,466,64,10,true,Ink);
                Label(warning,"실사수량과 기존 이력은 유지됩니다.\n예전 백업을 복원하려면 백업 당시 비밀번호가 필요합니다.",
                    20,119,466,66,10,false,Muted);
                var cancel=Btn(warning,"취소",210,205,110,()=>warning.DialogResult=DialogResult.Cancel);
                var proceed=Btn(warning,"재설정 계속",330,205,150,()=>warning.DialogResult=DialogResult.OK,true);
                proceed.BackColor=Color.Firebrick;
                warning.CancelButton=cancel;
                warning.ActiveControl=cancel;
                return warning.ShowDialog(parent)==DialogResult.OK;
            }
        }
        private void PasswordSettings(){
            if(busy || dialogOpen || editingDeduction)return;
            var admin=Admin;
            if(!admin.Configured && !EditAdminPassword(admin,false))return;
            StockDialog("비밀번호 설정",405,w=>{
                Label(w,sampleMode?"예시 모드 · 비밀번호 확인":"비밀번호 확인 · PC 및 연결된 휴대폰",
                    20,12,463,34,12,true,Navy);
                var ask=new RadioButton{Name="askEveryTime",Text="매번 물어보기",ForeColor=Ink,
                    Location=new Point(20,54),Size=new Size(193,32),Checked=true};
                var skip=new RadioButton{Name="skipPrompts",Text="물어보지 않기",ForeColor=Ink,
                    Location=new Point(235,54),Size=new Size(237,32)};
                w.Controls.AddRange(new Control[]{ask,skip});
                Label(w,sampleMode?"예시 비밀번호만 사용하세요. 이 설정은 예시 모드에만 적용됩니다.":
                    "비밀번호 입력을 생략하려면 현재 비밀번호를 한 번 입력하세요.\n이 Windows 계정에 암호화하여 저장합니다.",
                    20,92,465,48,10,false,Muted);
                Label(w,sampleMode?"예시 모드에서는 휴대폰에 연결되지 않습니다.":
                    "‘물어보지 않기’를 켜면 이 PC 사용자와 휴대폰 링크를 가진\n사람은 누구나 비밀번호 없이 실사수량을 저장할 수 있습니다.",
                    20,143,465,49,10,true,Color.Firebrick);

                var prompt=Label(w,"현재 비밀번호",20,206,130,30,10,true,Ink);
                var current=new TextBox{Name="currentPassword",AccessibleName=prompt.Text,
                    Location=new Point(153,209),Width=328,MaxLength=128,UseSystemPasswordChar=true};
                w.Controls.Add(current);
                var statusLine=Label(w,"",20,204,465,34,10,true,Teal);
                Label(w,"비밀번호를 잊었다면 ‘비밀번호 변경’에서 재설정하세요.",
                    20,251,465,30,9,false,Muted);
                bool savedSkip=false;
                void ShowChoice(){
                    bool verify=skip.Checked && !savedSkip;
                    current.Visible=current.Enabled=prompt.Visible=verify;
                    if(!verify)current.Clear();
                    statusLine.Visible=!verify;
                    statusLine.Text=skip.Checked?"현재 설정 · 물어보지 않기":
                        savedSkip?"적용하면 매번 비밀번호를 확인합니다.":"현재 설정 · 매번 물어보기";
                }
                void LoadChoice(){
                    current.Clear();
                    try{savedSkip=admin.SkipPrompts;}
                    catch(Exception ex){
                        savedSkip=false;
                        MessageBox.Show(w,AdminPassword.SetupError(ex),"비밀번호 설정");
                    }
                    ask.Checked=!savedSkip;
                    skip.Checked=savedSkip;
                    ShowChoice();
                }
                skip.CheckedChanged+=(s,e)=>ShowChoice();
                var change=Btn(w,"비밀번호 변경",20,348,164,()=>{
                    current.Clear();
                    if(EditAdminPassword(admin,true,w))LoadChoice();
                });
                change.Name="changePassword";
                Submit(w,"적용",()=>{
                    bool disable=skip.Checked,wasDisabled=savedSkip;
                    string password=current.Text;
                    if(disable && !wasDisabled && password.Length==0)
                        throw new InvalidDataException("현재 비밀번호를 입력하세요.");
                    return ()=>{
                        if(disable && wasDisabled){
                            if(!admin.SkipPrompts)
                                throw new InvalidDataException("비밀번호 설정이 바뀌었습니다. 창을 닫고 다시 열어 주세요.");
                        }else admin.SetSkipPrompts(disable,password);
                        return ()=>Inform("비밀번호 설정 적용 · "+(disable?"물어보지 않기":"매번 물어보기"));
                    };
                },AdminPassword.SetupError);
                ((Button)w.AcceptButton).Name="applySettings";
                LoadChoice();
            });
        }
        private bool EditAdminPassword(AdminPassword admin,bool changing,Form owner=null){
            bool saved=false;
            string title="관리자 비밀번호 "+(changing?"변경":"설정");
            Action<string> reset=null;
            StockDialog(title,changing?342:297,w=>{
                Label(w,sampleMode?"예시 전용 비밀번호입니다. 실제 비밀번호를 사용하지 마세요.":
                    "실사수량 입력에 사용할 프로그램 전용 비밀번호입니다.",20,12,465,32,10,true,Ink);
                var current=changing?Field(w,"현재 비밀번호",61,true):null;
                int y=changing?106:61;
                var next=Field(w,"새 비밀번호",y,true);
                var again=Field(w,"한 번 더 입력",y+45,true);
                Label(w,changing?"현재 비밀번호를 모르면 아래 ‘비밀번호 재설정’을 누르세요.":"8~128자로 입력하세요.",20,y+80,463,40,9,false,Muted);
                if(changing){
                    var button=Btn(w,"비밀번호 재설정",20,285,164,()=>{
                        if(!ConfirmPasswordReset(w))return;
                        try{reset=admin.PrepareLocalReset();}
                        catch(Exception ex){MessageBox.Show(w,AdminPassword.SetupError(ex),"비밀번호 재설정");return;}
                        w.DialogResult=DialogResult.OK;
                    });
                    button.ForeColor=Color.Firebrick;
                }
                Submit(w,changing?"변경":"설정",()=>{
                    string old=current?.Text,p=next.Text;
                    if(p!=again.Text)throw new InvalidDataException("새 비밀번호를 두 칸에 똑같이 입력하세요.");
                    return ()=>{
                        admin.Set(old,p,changing);
                        return ()=>{saved=true;Inform(title+" 완료 · 매번 비밀번호를 확인합니다.");};
                    };
                },AdminPassword.SetupError);
            },owner);
            if(reset==null)return saved;
            StockDialog("관리자 비밀번호 재설정",297,w=>{
                Label(w,sampleMode?"예시 비밀번호 재설정":"이 PC에서 사용할 새 관리자 비밀번호를 입력하세요.",20,12,465,32,10,true,Ink);
                var next=Field(w,"새 비밀번호",61,true);
                var again=Field(w,"한 번 더 입력",106,true);
                Label(w,"8~128자로 입력하세요. 취소하면 기존 비밀번호가 유지됩니다.",20,141,465,42,9,false,Muted);
                Submit(w,"재설정",()=>{
                    var password=next.Text;
                    if(password!=again.Text)throw new InvalidDataException("새 비밀번호를 두 칸에 똑같이 입력하세요.");
                    return ()=>{
                        reset(password);
                        return ()=>{saved=true;Inform("관리자 비밀번호 재설정 완료 · 재고와 내역은 그대로 유지됩니다.");};
                    };
                },AdminPassword.SetupError);
            },owner);
            return saved;
        }

        private static decimal ParseAmount(string text){
            if(!decimal.TryParse(text.Trim(),NumberStyles.AllowDecimalPoint,CultureInfo.InvariantCulture,out var n) ||
                n>999999999999M || decimal.Round(n,6)!=n)
                throw new InvalidDataException("수량은 0 이상, 소수점 6자리까지 숫자로 입력하세요.");
            return n;
        }
        private void ApplyStock(InventoryStore store,Dictionary<string,CountRecord> rows,string message){
            counts=rows;

            RefreshView(null);
            Inform(message);
        }
    }
}
