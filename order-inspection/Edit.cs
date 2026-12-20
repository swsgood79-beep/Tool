using System;
using System.Collections.Generic;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Security.Cryptography;
using System.Text;
using System.Windows.Forms;

namespace AlphaSpecs {
    // Template edits refer to form rows. ERP part data is resolved when a report is built.
    internal sealed class EditEntry {
        internal readonly int Group;
        internal readonly string Key,Label,Value,Choices;
        internal bool Added { get { return Key.StartsWith("+",StringComparison.Ordinal); } }
        internal EditEntry(int group,string key,string label,string value,string choices){
            Group=group;Key=key;Label=label;Value=value;Choices=choices;
        }
        internal static string Hash(string s){
            using(var sha=SHA256.Create())return BitConverter.ToString(sha.ComputeHash(Encoding.UTF8.GetBytes(s))).Replace("-","");
        }
        internal static List<ReportRow> Apply(List<ReportRow> rows,List<EditEntry> edits){
            if(edits==null||edits.Count==0)return rows;
            var byKey=edits.ToDictionary(x=>x.Key);
            var result=new List<ReportRow>();
            for(int i=0;i<rows.Count;i++){
                var row=rows[i];
                EditEntry edit;
                if(!row.Heading&&byKey.TryGetValue(row.Key,out edit)&&row.Group==edit.Group){
                    var replacement=ReportRow.Field(edit.Label,row.AutomaticPart?row.Value:edit.Value,edit.Choices).Identify(row.Group,row.Key);
                    replacement.MotorOptions=row.MotorOptions;
                    replacement.AutomaticPart=row.AutomaticPart;
                    result.Add(replacement);
                }else result.Add(row);
                if(i==rows.Count-1||rows[i+1].Heading)
                    foreach(var extra in edits.Where(e=>e.Added&&e.Group==row.Group))
                        result.Add(ReportRow.Field(extra.Label,extra.Value,extra.Choices).Identify(row.Group,extra.Key));
            }
            return result;
        }
    }
    internal sealed class EditStore {
        readonly string file;
        internal EditStore(string root){file=Path.Combine(root,"report-template.dat");}
        internal List<EditEntry> Load(){
            var edits=new List<EditEntry>();
            if(!File.Exists(file))return edits;
            if(new FileInfo(file).Length>4194304)throw new InvalidDataException();
            using(var stream=File.OpenRead(file))
            using(var reader=new BinaryReader(stream,Encoding.UTF8)){
                if(reader.ReadString()!="OI-COMMON-1")throw new InvalidDataException();
                var keys=new HashSet<string>();
                while(stream.Position<stream.Length){
                    var edit=new EditEntry(reader.ReadInt32(),reader.ReadString(),reader.ReadString(),reader.ReadString(),reader.ReadString());
                    if(edit.Group<1||edit.Group>=PartCategory.Labels.Length||edit.Key.Length==0||
                       String.IsNullOrWhiteSpace(edit.Label)||!keys.Add(edit.Key))throw new InvalidDataException();
                    edits.Add(edit);
                }
            }
            return edits;
        }
        internal void Save(List<EditEntry> edits){
            if(edits.Count==0){if(File.Exists(file))File.Delete(file);return;}
            Directory.CreateDirectory(Path.GetDirectoryName(file));
            string temp=file+"."+Guid.NewGuid().ToString("N")+".tmp";
            try{
                using(var writer=new BinaryWriter(File.Create(temp),Encoding.UTF8)){
                    writer.Write("OI-COMMON-1");
                    foreach(var edit in edits){
                        writer.Write(edit.Group);writer.Write(edit.Key);writer.Write(edit.Label);
                        writer.Write(edit.Value);writer.Write(edit.Choices);
                    }
                    if(writer.BaseStream.Length>4194304)throw new InvalidDataException("저장할 문구가 너무 깁니다.");
                }
                if(File.Exists(file))File.Replace(temp,file,null);
                else File.Move(temp,file);
            }finally{if(File.Exists(temp))File.Delete(temp);}
        }
    }
    internal partial class FormMain {
        List<EditEntry> templateEdits=new List<EditEntry>();
        bool templateLoadFailed;

        void LoadTemplate(){
            try{templateEdits=new EditStore(root).Load();}
            catch(InvalidDataException){templateLoadFailed=true;}
            catch(IOException){templateLoadFailed=true;}
            catch(UnauthorizedAccessException){templateLoadFailed=true;}
        }

        internal void SaveTemplate(List<EditEntry> edits){
            new EditStore(root).Save(edits);
            templateEdits=edits;
            templateLoadFailed=false;
            Info("공통 양식을 저장했습니다. 모든 로봇 성적서에 적용됩니다.");
        }

        internal InspectionDocument CreateDocument(Sheet[] targets){
            return new InspectionDocument(targets,templateEdits);
        }

        internal ReportEditor OpenTemplateEditor(){
            return new ReportEditor(templateEdits,SaveTemplate);
        }

        void EditReport(){
            using(var editor=OpenTemplateEditor())editor.ShowDialog(this);
        }
    }
    internal sealed class ReportEditor:Window {
        internal readonly DataGridView grid;
        internal readonly ComboBox section;
        readonly Action<List<EditEntry>> save;
        readonly Dictionary<string,ReportRow> originals;
        readonly List<int> groups;
        readonly Label status;
        readonly Button undo;
        internal ReportEditor(List<EditEntry> edits,Action<List<EditEntry>> saveEdits)
          :base("공통 성적서 양식 편집",974,644){
            save=saveEdits;
            var source=InspectionPlan.Template();
            originals=source.Where(r=>!r.Heading).ToDictionary(r=>r.Key);
            groups=source.Where(r=>r.Heading).Select(r=>r.Group).ToList();
            Banner("공통 성적서 양식 편집",974);
            Caption("추가 위치",16,61,78,34,true);
            section=Put(new ComboBox{DropDownStyle=ComboBoxStyle.DropDownList},96,66,164,30);
            foreach(int group in groups)section.Items.Add(PartCategory.Labels[group]);
            section.SelectedIndex=0;
            Btn("+ 항목 추가",270,60,126,AddEntry,true);
            undo=Btn("선택 행 복원",405,60,135,UndoRow);
            Btn("전체 원본 복원",814,60,144,Reset);
            Caption("표에서 검사 항목과 규격을 바로 수정하세요. ‘확인란’을 켜면 작업자가 표시할 □ 확인이 인쇄됩니다.",16,99,944,32);
            grid=Put(new DataGridView{
                BackgroundColor=Color.White,BorderStyle=BorderStyle.FixedSingle,GridColor=Color.FromArgb(207,220,231),
                RowHeadersVisible=false,AllowUserToAddRows=false,AllowUserToDeleteRows=false,
                AllowUserToResizeRows=false,MultiSelect=false,SelectionMode=DataGridViewSelectionMode.CellSelect,
                EditMode=DataGridViewEditMode.EditOnEnter,AutoSizeRowsMode=DataGridViewAutoSizeRowsMode.AllCells,
                ColumnHeadersHeightSizeMode=DataGridViewColumnHeadersHeightSizeMode.DisableResizing,
                ColumnHeadersHeight=34,EnableHeadersVisualStyles=false
            },16,133,942,382);
            grid.ColumnHeadersDefaultCellStyle.BackColor=Pale;
            grid.ColumnHeadersDefaultCellStyle.ForeColor=Navy;
            grid.DefaultCellStyle.SelectionBackColor=Color.FromArgb(210,242,238);
            grid.DefaultCellStyle.SelectionForeColor=Navy;
            grid.DefaultCellStyle.ForeColor=Navy;
            grid.DefaultCellStyle.Padding=new Padding(3,0,3,0);
            grid.RowTemplate.MinimumHeight=34;
            grid.DefaultCellStyle.WrapMode=DataGridViewTriState.True;
            grid.Columns.Add(new DataGridViewTextBoxColumn{HeaderText="구분",Width=137,ReadOnly=true});
            grid.Columns.Add(new DataGridViewTextBoxColumn{HeaderText="검사 항목",Width=248,MaxInputLength=180});
            grid.Columns.Add(new DataGridViewTextBoxColumn{HeaderText="품번 / 규격 / 기준 문구",AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill,MaxInputLength=600});
            grid.Columns.Add(new DataGridViewCheckBoxColumn{HeaderText="확인란",Width=79});
            foreach(DataGridViewColumn c in grid.Columns)c.SortMode=DataGridViewColumnSortMode.NotSortable;
            grid.Columns[0].DefaultCellStyle.BackColor=Pale;
            grid.Columns[3].DefaultCellStyle.Alignment=DataGridViewContentAlignment.MiddleCenter;
            status=Caption("",17,519,939,30);
            status.ForeColor=Teal;
            grid.CurrentCellChanged+=(s,e)=>Describe();
            grid.CurrentCellDirtyStateChanged+=(s,e)=>{
                if(grid.IsCurrentCellDirty&&grid.CurrentCell is DataGridViewCheckBoxCell)grid.CommitEdit(DataGridViewDataErrorContexts.Commit);
            };
            Fill(InspectionPlan.Template(edits));
            Caption("저장하면 이 PC의 모든 로봇 성적서에 적용됩니다. 부품검사에 추가한 항목은 모든 성적서에 인쇄됩니다.",17,548,940,32);
            Btn("양식 미리보기",16,591,130,()=>Commit(true));
            var cancel=Btn("취소",672,591,84,()=>Close());CancelButton=cancel;
            Btn("공통 양식 저장",770,591,188,()=>Commit(false),true);
        }
        void Fill(List<ReportRow> rows){
            grid.Rows.Clear();
            foreach(var r in rows.Where(r=>!r.Heading))Insert(grid.Rows.Count,r);
            if(grid.Rows.Count>0)grid.CurrentCell=grid[0,0];
            Describe();
        }
        void Insert(int index,ReportRow r){
            bool extra=r.Key.StartsWith("+",StringComparison.Ordinal);
            grid.Rows.Insert(index,PartCategory.Labels[r.Group]+(extra?" +":""),r.Label,r.Value,r.Choices!="");
            var row=grid.Rows[index];row.Tag=r;
            if(r.AutomaticPart){
                row.Cells[2].ReadOnly=true;
                row.Cells[2].Style.BackColor=Pale;
            }
            if(extra)row.Cells[0].Style.BackColor=Color.FromArgb(218,246,238);
        }
        void Describe(){
            var r=grid.CurrentRow==null?null:grid.CurrentRow.Tag as ReportRow;
            if(r==null)return;
            ReportRow original;
            bool added=!originals.TryGetValue(r.Key,out original);
            undo.Text=added?"추가 행 삭제":"선택 행 복원";
            status.Text=r.Key==InspectionPlan.RailTorqueKey?
                "LM RAIL 품번에 따라 체결 토크 또는 ‘없음’을 표시합니다. 미등록 품번이 있거나 결과가 서로 다르면 위 문구를 사용합니다.":
                r.Key==InspectionPlan.CouplingTorqueKey?
                "S형은 청구 커플링 규격에 따라 50(M4), 60(M5), 101(M6) 중 하나를 표시합니다. 자동 판정이 어려우면 위 문구를 사용합니다.":
                r.AutomaticPart?InspectionPlan.AutomaticValue:added?"직접 추가한 항목입니다. 검사 항목은 필수이며 규격은 비워 둘 수 있습니다.":
                "원본    "+original.Label+"     "+original.Value;
        }
        internal void AddEntry(){
            if(!grid.EndEdit())return;
            int group=groups[section.SelectedIndex];
            var added=ReportRow.Field("","","□ 확인").Identify(group,"+"+Guid.NewGuid().ToString("N"));
            int at=grid.Rows.Cast<DataGridViewRow>().Last(r=>((ReportRow)r.Tag).Group==group).Index+1;
            Insert(at,added);
            grid.CurrentCell=grid[1,at];grid.BeginEdit(true);Describe();
        }
        internal void UndoRow(){
            if(grid.CurrentRow==null)return;
            grid.CancelEdit();
            var row=grid.CurrentRow;
            var key=((ReportRow)row.Tag).Key;
            ReportRow original;
            if(!originals.TryGetValue(key,out original))grid.Rows.RemoveAt(row.Index);
            else{
                grid.CurrentCell=row.Cells[0];
                row.Cells[1].Value=original.Label;row.Cells[2].Value=original.Value;row.Cells[3].Value=original.Choices!="";
            }
            Describe();
        }
        void Reset(){
            if(MessageBox.Show(this,"추가한 항목과 수정한 문구를 모두 원본으로 되돌릴까요? 적용 또는 저장 전에는 기존 내용이 유지됩니다.",
               "전체 원본 복원",MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)!=DialogResult.Yes)return;
            grid.CancelEdit();Fill(InspectionPlan.Template());
        }
        internal List<EditEntry> ReadEntries(){
            if(!grid.EndEdit())throw new InvalidDataException("현재 편집 중인 내용을 확인하세요.");
            var result=new List<EditEntry>();
            foreach(DataGridViewRow item in grid.Rows){
                var r=(ReportRow)item.Tag;
                string label=Convert.ToString(item.Cells[1].Value).Trim();
                string value=Convert.ToString(item.Cells[2].Value).Trim();
                string choices=Convert.ToBoolean(item.Cells[3].Value)?"□ 확인":"";
                if(label.Length==0){
                    grid.CurrentCell=item.Cells[1];throw new InvalidDataException((item.Index+1)+"행에 검사 항목을 입력하세요.");
                }
                ReportRow original;
                if(originals.TryGetValue(r.Key,out original)&&label==original.Label&&value==original.Value&&choices==original.Choices)continue;
                result.Add(new EditEntry(r.Group,r.Key,label,value,choices));
            }
            return result;
        }
        internal void Commit(bool preview){
            try{
                var changes=ReadEntries();
                var sample=new Sheet{Robot="공통 양식 미리보기",Order="",Line="",Unit=""};
                foreach(int group in InspectionPlan.Groups){
                    if(group==5){Motor.Prepare(sample);continue;}
                    sample.Parts.Add(new Part(PartCategory.Labels[group],"","ERP 품번 및 규격"){Group=group,Selected=true});
                }
                using(var doc=new InspectionDocument(new[]{sample},changes)){
                    doc.Prepare();
                    if(preview){
                        using(var p=new Preview(doc,false))p.ShowDialog(this);
                        return;
                    }
                }
                save(changes);Close();
            }catch(Exception ex){Warn(ex.Message);}
        }
    }
}
