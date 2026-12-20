using System;
using System.Data;
using System.Data.SqlClient;
using System.Drawing;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text;
using System.Security.Cryptography;
using System.Threading.Tasks;
using System.Windows.Forms;
namespace AlphaSpecs {
 internal sealed class Customer {
    public readonly string Name,Key;
    public Customer(string name){
        Name=name.Replace("\r"," ").Replace("\n"," ").Trim();
        Key=Name.Normalize(NormalizationForm.FormC).ToUpperInvariant();
    }
    public override string ToString(){return Name;}
 }
 internal partial class Orders {
    internal const string CustomerQuery=@"SELECT DISTINCT TOP (5001) R.UNT_CD,R.RCVORD_NO,R.CLIENT,R.PROJECT
FROM dbo.RCVORD_MST R
WHERE R.RCVORD_NO=@ord";
    internal const string CustomerSearch=@"SELECT DISTINCT TOP (100) LTRIM(RTRIM(CLIENT)) AS EndCustomerName
FROM dbo.RCVORD_MST
WHERE CHARINDEX(@term,CLIENT)>0 AND LTRIM(RTRIM(CLIENT))<>''
ORDER BY EndCustomerName";

    internal void AssignCustomers(IEnumerable<string[]> customers){
        foreach(var unit in rows.Values.GroupBy(s=>s.Unit)){
            var orderInfo=customers.Where(v=>v[0]==unit.Key&&String.Equals(v[1],order,StringComparison.OrdinalIgnoreCase))
                .ToList();
            var matches=orderInfo.Where(v=>!String.IsNullOrWhiteSpace(v[2]))
                .Select(v=>new Customer(v[2])).GroupBy(c=>c.Key).ToList();
            var projects=orderInfo.Select(v=>v[3].Trim()).Where(name=>name.Length>0)
                .Distinct(StringComparer.OrdinalIgnoreCase);
            string project=String.Join(" / ",projects);
            foreach(var sheet in unit){
                sheet.EndCustomer=matches.Count==1?matches[0].First():null;
                sheet.Project=project;
            }
        }
    }
    void ReadCustomers(SqlConnection db){
        using(var cmd=new SqlCommand(CustomerQuery,db)){
            cmd.CommandTimeout=10;cmd.Parameters.Add("@ord",SqlDbType.VarChar,64).Value=order;
            var found=new List<string[]>();
            using(var reader=cmd.ExecuteReader()){
                while(reader.Read()){
                    if(found.Count>=5000){Warning+=" 최종고객 조회 한도 초과";return;}
                    found.Add(Enumerable.Range(0,4).Select(i=>Convert.ToString(reader[i]).Trim()).ToArray());
                }
            }
            AssignCustomers(found);
        }
    }
    internal static List<Customer> Search(string folder,bool compat,string key){
        using(var db=new SqlConnection(Settings(Locate(folder),compat).ConnectionString))
        using(var cmd=new SqlCommand(CustomerSearch,db)){
            cmd.CommandTimeout=10;cmd.Parameters.Add("@term",SqlDbType.NVarChar,80).Value=key;
            db.Open();
            var result=new List<Customer>();
            using(var reader=cmd.ExecuteReader()){
                while(reader.Read()){
                    var item=new Customer(Convert.ToString(reader[0]));
                    if(item.Key!="")result.Add(item);
                }
            }
            return result;
        }
    }
 }
 internal sealed class NoteStore {
    readonly string DirectoryPath;
    public NoteStore(string root){
        DirectoryPath=Path.Combine(root,"end-customer-notes");
    }
    string FileName(Customer customer){
        if(customer==null||customer.Key=="")throw new InvalidDataException();
        using(var hash=SHA256.Create())return Path.Combine(DirectoryPath,
            "order-note-"+BitConverter.ToString(hash.ComputeHash(Encoding.UTF8.GetBytes(customer.Key))).Replace("-","")+".txt");
    }
    string[] Read(string path){
        if(new FileInfo(path).Length>8192)throw new InvalidDataException();
        var data=File.ReadAllText(path).Split(new[]{'\n'},3);
        if(data.Length!=3)throw new InvalidDataException();
        return data;
    }
    public List<Customer> List(){
        if(!Directory.Exists(DirectoryPath))return new List<Customer>();
        return Directory.GetFiles(DirectoryPath,"order-note-*.txt").Select(path=>{
            var data=Read(path);return new Customer(data[1]);
        }).OrderBy(x=>x.Name).ToList();
    }
    public string Load(Customer client){
        var path=FileName(client);
        if(!File.Exists(path)){
            return "";
        }
        var data=Read(path);
        if(data[0].Trim()!=client.Key)throw new InvalidDataException();
        return data[2].Trim();
    }
    public void Save(Customer client,string text){
        var path=FileName(client);
        if(String.IsNullOrWhiteSpace(text)){File.Delete(path);return;}
        if(text.Length>500||!InspectionDocument.FitsNote(text))throw new InvalidDataException();
        Directory.CreateDirectory(DirectoryPath);
        string tmp=path+"."+Guid.NewGuid().ToString("N")+".tmp";
        try{
            File.WriteAllText(tmp,client.Key+"\n"+client.Name.Replace("\n"," ")+"\n"+text.Trim(),new UTF8Encoding(true));
            if(File.Exists(path))File.Replace(tmp,path,null);
            else File.Move(tmp,path);
        }finally{if(File.Exists(tmp))File.Delete(tmp);}
    }
 }
 internal partial class FormMain {
    internal Button notesButton;
    internal Label remarksBar;
    internal void LoadNotes(IEnumerable<Sheet> items){
        try{
            var store=new NoteStore(root);
            foreach(var group in items.Where(s=>s.EndCustomer!=null&&!s.CustomRemark).GroupBy(s=>s.EndCustomer.Key)){
                string text=store.Load(group.First().EndCustomer);
                foreach(var s in group)s.Remark=text;
            }
        }catch{warning+=" 특이사항 폴더 확인 필요";}
    }
    void ShowNote(){
        string customer=current==null?"":current.EndCustomer==null?"최종고객 미등록 또는 확인 불가":"최종고객 "+current.EndCustomer.Name;
        string content=current==null?"수주 조회 전에도 최종고객별 문구를 등록할 수 있습니다.":current.Remark==""?"클릭하여 입력":current.Remark.Replace("\r","").Replace("\n","   ");
        remarksBar.Text="    "+(current!=null&&current.CustomRemark?"이번 성적서":"특이사항")+"    "+customer+"    |    "+content;
        tip.SetToolTip(remarksBar,current==null?"최종고객 특이사항":current.Remark);
    }
    void EditNotes(){
        if(loading||updating)return;
        try{
            using(var dialog=new NoteEditor(root,location,compat.Checked,current)){
                dialog.ShowDialog(this);
                LoadNotes(robot.Items.Cast<Sheet>());
                ShowNote();
                if(dialog.Changed)Info("특이사항을 반영했습니다. 인쇄 전 미리보기에서 확인하세요.");
            }
        }catch{Warn("특이사항 폴더에 접근할 수 없습니다. 저장 위치와 권한을 확인하세요.");}
    }
 }
 internal sealed class NoteEditor:Window {
    readonly string erp;
    readonly bool compat;
    readonly Sheet sheet;
    NoteStore store;
    internal ListBox clients;
    internal TextBox editor,query;
    Label active,status;
    Button save,once,restore,search;
    internal bool Changed;
    bool busy;
    Customer Selected {get{return clients.SelectedItem as Customer;}}
    public NoteEditor(string root,string erp,bool compat,Sheet sheet):base("최종고객 특이사항",824,474){
        this.erp=erp;this.compat=compat;this.sheet=sheet;store=new NoteStore(root);
        Banner("최종고객 특이사항",824);
        query=Put(new TextBox{MaxLength=80},18,72,176,30);
        search=Btn("최종고객 검색",202,66,132,Search,true);
        query.KeyDown+=(s,e)=>{if(e.KeyCode==Keys.Enter){e.SuppressKeyPress=true;Search();}};
        clients=Put(new ListBox{IntegralHeight=false,HorizontalScrollbar=true},18,114,316,256);
        clients.SelectedIndexChanged+=(s,e)=>ShowCustomer();
        Btn("이 PC에 저장된 최종고객",18,379,316,Reload);
        active=Caption("",351,65,453,36,true);
        editor=Put(new TextBox{Multiline=true,AcceptsReturn=true,ScrollBars=ScrollBars.Vertical,MaxLength=500},352,114,453,176);
        Caption("고정된 인쇄 칸에 맞게 작성하세요. 줄바꿈도 인쇄됩니다.",352,294,456,30);
        restore=Btn("저장 문구 불러오기",352,334,164,()=>ReadNote(false));
        Btn("내용 지우기",525,334,121,()=>editor.Clear());
        once=Btn("이번 성적서만 적용",352,379,216,ApplyOnce);
        save=Btn("최종고객 기본 문구 저장",577,379,228,Save,true);
        status=Caption("",18,424,790,40);
        status.ForeColor=Teal;
        Reload();
    }
    void Reload(){
        var values=new List<Customer>();
        if(sheet!=null&&sheet.EndCustomer!=null)values.Add(sheet.EndCustomer);
        try{values.AddRange(store.List());status.Text="최종고객 특이사항은 이 PC의 현재 Windows 계정에만 저장됩니다.";}
        catch{status.Text="이 PC에 저장된 문구를 읽을 수 없습니다. 폴더 권한을 확인하세요.";}
        Bind(values);
    }
    internal void Bind(IEnumerable<Customer> values){
        clients.Items.Clear();
        clients.Items.AddRange(values.GroupBy(c=>c.Key).Select(g=>g.First()).ToArray());
        if(clients.Items.Count>0&&!(sheet!=null&&sheet.EndCustomer==null&&query.Text.Trim()==""))clients.SelectedIndex=0;
        ShowCustomer();
    }
    void ShowCustomer(){
        var c=Selected;
        active.Text=c!=null?c.ToString():sheet!=null?"이번 성적서  ·  "+sheet.Robot:"최종고객 이름을 검색해 주세요.";
        restore.Enabled=save.Enabled=c!=null;
        once.Enabled=sheet!=null&&(c==null||(sheet.EndCustomer!=null&&c.Key==sheet.EndCustomer.Key));
        editor.Enabled=c!=null||sheet!=null;
        ReadNote(true);
    }
    void ReadNote(bool showOverride){
        editor.Clear();
        if(showOverride&&once.Enabled&&sheet.CustomRemark){editor.Text=sheet.Remark;return;}
        try{if(Selected!=null)editor.Text=store.Load(Selected);}
        catch{status.Text="저장 문구를 읽지 못했습니다. 저장 폴더를 확인하세요.";}
    }
    async void Search(){
        if(busy)return;
        var term=query.Text.Trim();
        if(term==""){Reload();return;}
        busy=true;search.Enabled=false;status.Text="최종고객 조회 중";
        try{
            var result=await Task.Run(()=>Orders.Search(erp,compat,term));
            if(IsDisposed)return;
            Bind(result);status.Text=result.Count==0?"검색된 최종고객이 없습니다.":result.Count+"개 최종고객 조회 · 최대 100개";
        }catch{if(!IsDisposed)status.Text="조회 실패 · ERP 연결과 최종고객 조회 권한을 확인하세요.";}
        finally{busy=false;if(!IsDisposed)search.Enabled=true;}
    }
    bool Fits(){
        if(editor.TextLength<=500&&InspectionDocument.FitsNote(editor.Text.Trim()))return true;
        Warn("특이사항 칸을 넘습니다. 문구나 줄바꿈을 줄여 주세요.");return false;
    }
    internal void ApplyOnce(){
        if(!once.Enabled||!Fits())return;
        sheet.CustomRemark=true;sheet.Remark=editor.Text.Trim();Changed=true;Close();
    }
    internal void Save(){
        var c=Selected;
        if(c==null||!Fits())return;
        var text=editor.Text.Trim();
        if(text==""&&MessageBox.Show(this,c.ToString()+"의 기본 문구를 삭제할까요?",Text,MessageBoxButtons.YesNo)!=DialogResult.Yes)return;
        try{
            store.Save(c,text);
            if(sheet!=null&&sheet.EndCustomer!=null&&sheet.EndCustomer.Key==c.Key){
                sheet.CustomRemark=false;sheet.Remark=text;
            }
            Changed=true;status.Text=c.ToString()+(text==""?"  ·  기본 문구 삭제 완료":"  ·  이 PC에 저장했습니다. 다음 조회부터 자동으로 적용됩니다.");
        }catch{Warn("저장하지 못했습니다. 저장 위치와 쓰기 권한을 확인하세요.");}
    }
 }
}
