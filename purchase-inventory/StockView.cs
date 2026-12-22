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
        private Button lowButton, adminButton, minimumButton, manualButton;
        private bool lowOnly;
        private int lowCount;
        private Dictionary<string,decimal> minimums=new Dictionary<string,decimal>(StringComparer.OrdinalIgnoreCase);
        private decimal? Minimum(Item item) => minimums.TryGetValue(InventoryStore.Key(shownSite.Code,item.Code),out var n)?n:(decimal?)null;
        private bool IsLow(Item item) => Record(item)?.Managed<=Minimum(item);
        private AdminPassword Admin => new AdminPassword(sampleMode ? demoFolder : adminFolder);

        private void ToggleLow(){
            if(busy || !showingFavorites)return;
            lowOnly=!lowOnly;
            ClearSearch();
            SearchActiveList();
            Inform(lowOnly ? "실재고가 최소재고 이하인 사용 품목 "+Q(lowCount)+"개입니다. ‘최소재고 이하’를 다시 누르면 전체 사용 품목이 보입니다." : FavoritesHint());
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
                    w.ActiveControl=w.Controls.OfType<TextBox>().FirstOrDefault(b=>b.UseSystemPasswordChar)??w.ActiveControl;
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
                Label(warning,"재고 수량과 입고·차감 내역은 유지됩니다.\n예전 백업을 복원하려면 백업 당시 비밀번호가 필요합니다.",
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
            var admin=Admin;
            bool changing=admin.Configured;
            string title="관리자 비밀번호 "+(changing?"변경":"설정");
            Action<string> reset=null;
            StockDialog(title,changing?342:297,w=>{
                Label(w,sampleMode?"예시 전용 비밀번호입니다. 실제 비밀번호를 사용하지 마세요.":
                    "실사 등록과 수기 차감에 사용할 프로그램 전용 비밀번호입니다.",20,12,465,32,10,true,Ink);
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
                        return ()=>Inform(title+" 완료 · 실사 등록과 수기 차감 때마다 확인합니다.");
                    };
                },AdminPassword.SetupError);
            });
            if(reset==null)return;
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
                        return ()=>Inform("관리자 비밀번호 재설정 완료 · 재고와 내역은 그대로 유지됩니다.");
                    };
                },AdminPassword.SetupError);
            });
        }

        private static decimal ParseAmount(string text){
            if(!decimal.TryParse(text.Trim(),NumberStyles.AllowDecimalPoint,CultureInfo.InvariantCulture,out var n) ||
                n>999999999999M || decimal.Round(n,6)!=n)
                throw new InvalidDataException("수량은 0 이상, 소수점 6자리까지 숫자로 입력하세요.");
            return n;
        }
        private void ApplyStock(InventoryStore store,Dictionary<string,CountRecord> rows,string message){
            counts=rows;
            minimums=store.Minimums;
            waiting=store.PendingOrders();
            RefreshView(null);
            Inform(message);
        }
        private void EditMinimum(){
            if(Selection==null || !minimumButton.Enabled)return;
            var item=Selection.Item;
            var store=Store(shownSource);
            StockDialog("최소재고 설정",300,w=>{
                Label(w,item.Code+"  ·  "+item.Name,20,12,460,34,11,true,Ink);
                var qty=Field(w,"최소재고 ("+item.Unit+")",62);
                qty.Text=Minimum(item)?.ToString("0.######",CultureInfo.InvariantCulture)??"";
                qty.SelectAll();
                var clear=new CheckBox{Text="이 품번의 최소재고 설정 해제",AutoSize=true,Location=new Point(153,101)};
                clear.CheckedChanged+=(s,e)=>qty.Enabled=!clear.Checked;
                w.Controls.Add(clear);
                Label(w,"실재고가 이 수량과 같거나 적으면 표시합니다.\n0으로 설정하면 실재고가 0 이하일 때 표시합니다. 실사 전 품목은 제외합니다.",20,136,462,54,9,false,Muted);
                Submit(w,"저장",()=>{
                    decimal? n=clear.Checked?(decimal?)null:ParseAmount(qty.Text);
                    return ()=>{
                        var rows=store.SetMinimum(shownSite,item,n);
                        return ()=>ApplyStock(store,rows,item.Code+" · 최소재고 "+(n.HasValue?Q(n.Value)+" "+item.Unit+" 설정":"설정 해제"));
                    };
                });
            });
        }
        private void EditDeduction(){
            if(Selection==null || !manualButton.Enabled)return;
            var item=Selection.Item;
            var selected=Record(item);
            var store=Store(shownSource);
            var admin=Admin;
            if(!admin.Configured){
                MessageBox.Show(this,"먼저 상단 ‘비밀번호 설정’에서 관리자 비밀번호를 지정하세요.","수기 차감",
                    MessageBoxButtons.OK,MessageBoxIcon.Information);
                return;
            }
            StockDialog("수기 차감",435,w=>{
                Label(w,item.Code+"  ·  "+item.Name,20,12,462,33,11,true,Ink);
                var password=Field(w,"관리자 비밀번호",59,true);
                var qty=Field(w,"차감 수량 ("+item.Unit+")",105);
                var reason=Field(w,"차감 사유 (필수)",151,false,72);
                var preview=Label(w,"",20,232,464,42,12,true,Teal);
                void ShowBalance(){
                    preview.Text="실재고  "+Q(selected.Managed)+" "+item.Unit;
                    try{
                        decimal amount=ParseAmount(qty.Text);
                        if(amount>0 && amount<=selected.InWarehouse)
                            preview.Text+="   →   차감 후  "+Q(selected.Managed-amount)+" "+item.Unit;
                    }catch(InvalidDataException){}
                }
                qty.TextChanged+=(s,e)=>ShowBalance();
                ShowBalance();
                Label(w,"창고재고 "+Q(selected.InWarehouse)+" "+item.Unit+" 이내에서 차감합니다. 현장재고는 유지됩니다.",20,275,464,42,9,false,Muted);
                Submit(w,"차감 확정",()=>{
                    string p=password.Text,why=reason.Text.Trim();
                    decimal amount=ParseAmount(qty.Text);
                    if(p.Length==0)throw new InvalidDataException("관리자 비밀번호를 입력하세요.");
                    if(amount<=0 || amount>selected.InWarehouse)throw new InvalidDataException("차감 수량은 0보다 크고 현재 창고재고 이하여야 합니다.");
                    if(why=="")throw new InvalidDataException("차감 사유를 입력하세요.");
                    return ()=>{
                        var rows=store.Deduct(selected,amount,why,admin,p);
                        return ()=>ApplyStock(store,rows,item.Code+" · 수기 차감 "+Q(amount)+" "+item.Unit+" 완료 · 실재고 "+Q(selected.Managed-amount)+" "+item.Unit);
                    };
                });
            });
        }
        private void CorrectDeduction(Form owner,Item item,CountRecord row,int pos){
            if(busy || row==null || pos<0 || pos>=row.Deductions.Count)return;
            var d=row.Deductions[pos];
            var store=Store(shownSource);
            var admin=Admin;
            bool prior=pos<row.CountedThrough;
            StockDialog("수기 차감 수정",450,w=>{
                Label(w,item.Code+"  ·  "+d.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss"),20,9,464,33,11,true,Ink);
                Label(w,"차감 전 "+Q(d.Before)+" "+item.Unit+"   ·   기존 차감 "+Q(d.Qty)+" "+item.Unit+
                    (prior?"   ·   이전 실사 기간":""),20,44,462,31,10,true,Muted);
                var qty=Field(w,"차감 수량 ("+item.Unit+")",84);
                qty.Text=d.Qty.ToString("0.######",CultureInfo.InvariantCulture);
                var reason=Field(w,"차감 사유 (필수)",128,false,64);
                reason.Text=d.Reason;
                var password=Field(w,"관리자 비밀번호",210,true);
                var preview=Label(w,"",20,248,464,42,11,true,Teal);
                decimal ReadQty(){
                    var n=ParseAmount(qty.Text);
                    if(n<=0 || n>d.Before)throw new InvalidDataException("0보다 크고 차감 전 수량 이하로 입력하세요.");
                    if(!prior && n>d.Qty && n-d.Qty>row.Managed)throw new InvalidDataException("추가 차감할 수량이 현재 실재고를 초과합니다.");
                    return n;
                }
                void ShowBalance(){
                    try{
                        var n=ReadQty();
                        preview.ForeColor=Teal;
                        preview.Text="현재 실재고  "+Q(row.Managed)+" "+item.Unit+(prior?"   ·   변동 없음":"   →   수정 후  "+Q(row.Managed+d.Qty-n)+" "+item.Unit);
                    }catch(InvalidDataException ex){preview.ForeColor=Color.Firebrick;preview.Text=ex.Message;}
                }
                qty.TextChanged+=(s,e)=>ShowBalance();
                ShowBalance();
                Label(w,prior?"재실사 이전 내역이므로 현재 실재고는 바뀌지 않습니다. 수정 이력은 남습니다.":
                    "수량 차이만 실재고에 반영합니다. 이전 수량과 사유는 수정 이력에 남습니다.",20,291,464,43,9,false,Muted);
                Submit(w,"수정 저장",()=>{
                    string p=password.Text,why=reason.Text.Trim();
                    decimal amount=ReadQty();
                    if(p.Length==0)throw new InvalidDataException("관리자 비밀번호를 입력하세요.");
                    if(why=="")throw new InvalidDataException("차감 사유를 입력하세요.");
                    if(amount==d.Qty && why==d.Reason)throw new InvalidDataException("수량 또는 사유를 변경하세요.");
                    return ()=>{
                        var rows=store.Correct(row,pos,amount,why,admin,p);
                        return ()=>{
                            ApplyStock(store,rows,item.Code+" · 수기 차감 수정 완료");
                            updateHistory?.Invoke();
                        };
                    };
                });
            },owner);
        }
        private static string ExplainDeduction(Deduction d,string unit){
            var msg=new System.Text.StringBuilder(d.Reason);
            if(d.Edits.Count==0)return msg.ToString();
            msg.AppendLine().Append("최초 차감 직후 ").Append(Q(d.Before-d.Edits[0].OldQty)).Append(" ").Append(unit)
                .Append("   ·   수정 이력 ").Append(d.Edits.Count).Append("건");
            for(int i=d.Edits.Count-1;i>=0;i--){
                var e=d.Edits[i];
                var next=i+1<d.Edits.Count ? d.Edits[i+1] : null;
                msg.AppendLine().Append(e.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss")).Append("  ").Append(e.Actor)
                    .Append("   ·   차감 ").Append(Q(e.OldQty)).Append(" → ").Append(Q(next?.OldQty??d.Qty))
                    .Append("   ·   실재고 ").Append(Q(e.StockBefore)).Append(" → ").Append(Q(e.StockAfter))
                    .AppendLine().Append("사유   ").Append(e.OldReason).Append(" → ").Append(next?.OldReason??d.Reason);
            }
            return msg.ToString();
        }
        private DetailPage ManualPage(Item item){
            var page=new DetailPage(1060,536);
            Label(page,item.Code+"  ·  "+item.Name+"  ·  수기 차감 내역 ("+item.Unit+")",16,8,704,34,11,true,Ink);
            var grid=HistoryGrid(page,new Rectangle(16,52,1028,275),
                new[]{"차감 일시","처리자","차감 사유","실사 구분","차감 전","차감 수량","차감 후"},
                new[]{186,98,318,110,102,108,102},new[]{160,80,140,82,75,86,75},4,6);
            var why=new TextBox{ReadOnly=true,Multiline=true,ScrollBars=ScrollBars.Vertical,
                Bounds=new Rectangle(16,338,1028,110),BackColor=Color.White,
                Anchor=AnchorStyles.Bottom|AnchorStyles.Left|AnchorStyles.Right};
            page.Controls.Add(why);
            CountRecord shown=null;
            int Position()=>grid.CurrentRow?.Tag is int i?i:-1;
            void Edit(){
                if(busy){page.Status.Text="ERP 동기화 후 다시 눌러 주세요.";return;}
                if(Position()>=0)CorrectDeduction(page.FindForm(),item,shown,Position());
            }
            var edit=Btn(page,"선택 내역 수정",890,8,154,Edit,true);
            edit.Anchor=AnchorStyles.Right|AnchorStyles.Top;
            void Describe(){
                int pos=Position();
                edit.Enabled=pos>=0;
                why.Text=pos>=0?ExplainDeduction(shown.Deductions[pos],item.Unit):"";
            }
            grid.CurrentCellChanged+=(s,e)=>Describe();
            grid.CellDoubleClick+=(s,e)=>{if(e.RowIndex>=0)Edit();};
            page.Status=Label(page,"",16,456,1028,34,10,true,Teal);
            page.Status.Anchor=AnchorStyles.Left|AnchorStyles.Bottom|AnchorStyles.Right;
            Label(page,"행을 더블클릭하면 수정합니다. ‘차감 후’는 수정 수량 기준이며 최초 잔량과 수정 이력은 위에 표시됩니다.",
                16,492,1028,31,9,false,Muted).Anchor=AnchorStyles.Left|AnchorStyles.Bottom|AnchorStyles.Right;
            page.Render=()=>{
                var current=Record(item);
                int n=current?.Deductions.Count??0;
                bool changed=shown==null || shown.CountedThrough!=current?.CountedThrough || shown.Deductions.Count!=n ||
                    shown.Deductions.Where((d,i)=>!d.SameVersion(current.Deductions[i])).Any();
                if(changed){
                    int pos=Position();
                    grid.Rows.Clear();
                    shown=current;
                    for(int i=n-1;i>=0;i--){
                        var d=current.Deductions[i];
                        int idx=grid.Rows.Add(d.At.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss"),d.Actor,d.Reason,
                            (i<current.CountedThrough?"이전":"현재")+(d.Edits.Count>0?" · 수정":""),Q(d.Before),Q(d.Qty),Q(d.After));
                        grid.Rows[idx].Tag=i;
                    }
                    if(n>0)grid.CurrentCell=grid.Rows[pos>=0 && pos<n?n-1-pos:0].Cells[0];
                }
                shown=current;
                Describe();
                page.Status.Text=n==0?"수기 차감 내역이 없습니다.":"전체 "+Q(n)+"건    ·    최근 실사 이후 수기 차감 "+Q(current.ManualAfter)+" "+item.Unit+"    ·    실재고 "+Q(current.Managed)+" "+item.Unit;
            };
            return page;
        }
    }
}
