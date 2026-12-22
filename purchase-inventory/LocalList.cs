using System;
using System.Collections.Generic;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Windows.Forms;
using System.Xml;

namespace PurchaseInventory
{
    // List preferences are independent of stock counts and the delivery ledger.
    internal sealed class ItemListFile
    {
        private readonly string file;
        private readonly string root;
        private readonly string title;
        internal ItemListFile(string folder, bool favorites=false)
        {
            root = favorites ? "favorites" : "removed";
            title = favorites ? "사용 품목" : "삭제 목록";
            file = Path.Combine(folder,root+"-100.xml");
        }
        internal static Dictionary<string,Item> Empty() =>
            new Dictionary<string,Item>(StringComparer.OrdinalIgnoreCase);

        // Counted parts join the working list without modifying the inventory ledger.
        // A manual removal applies only to that count, so a later recount restores it.
        private static Dictionary<string,long> Exclusions() =>
            new Dictionary<string,long>(StringComparer.OrdinalIgnoreCase);

        private static Dictionary<string,Item> IncludeCounts(Dictionary<string,Item> saved,
            Dictionary<string,long> excluded, Dictionary<string,CountRecord> counts)
        {
            if (counts!=null)
                foreach (var row in counts.Values)
                {
                    string code=row.Item.Id;
                    if (row.Site.Code!="100" || saved.ContainsKey(code)) continue;
                    if ((excluded.TryGetValue(code,out long stamp) || excluded.TryGetValue(row.Item.Code,out stamp)) &&
                        stamp==row.ListStamp) continue;
                    saved.Add(code,row.Item);
                }
            return saved;
        }

        internal Dictionary<string,Item> Read(Dictionary<string,CountRecord> counts=null)
        {
            var excluded=Exclusions();
            return IncludeCounts(ReadFile(excluded),excluded,counts);
        }

        private Dictionary<string,Item> ReadFile(Dictionary<string,long> excluded)
        {
            var result = Empty();
            if (!File.Exists(file)) return result;
            using (var stream = new FileStream(file,FileMode.Open,FileAccess.Read,FileShare.Read | FileShare.Delete))
            {
                using (var reader = XmlReader.Create(stream,new XmlReaderSettings { DtdProcessing = DtdProcessing.Prohibit, XmlResolver=null }))
                {
                    if (reader.MoveToContent()!=XmlNodeType.Element || reader.Name!=root)
                        throw new InvalidDataException(title+" 파일을 확인하세요.");
                    while (reader.Read())
                    {
                        if (reader.NodeType!=XmlNodeType.Element) continue;
                        string code = reader["code"];
                        if (root=="favorites" && reader.Name=="excluded" && !String.IsNullOrWhiteSpace(code))
                        {
                            excluded[Item.Identity(code,reader["name"])]=XmlConvert.ToInt64(reader["baseline"]);
                            continue;
                        }
                        if (reader.Name!="item" || String.IsNullOrWhiteSpace(code))
                            throw new InvalidDataException(title+"에 품번이 누락됐습니다.");
                        result[Item.Identity(code,reader["name"])] = new Item(code,reader["name"]??"",reader["spec"]??"",reader["part"]??"",reader["unit"]??"");
                    }
                }
            }
            return result;
        }

        internal Dictionary<string,Item> Change(IEnumerable<Item> selected, bool remove, Dictionary<string,CountRecord> counts=null)
        {
            Directory.CreateDirectory(Path.GetDirectoryName(file));
            using (var gate = new FileStream(file+".lock",FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None))
            {
                var excluded=Exclusions();
                var result = ReadFile(excluded);
                foreach (var item in selected)
                {
                    excluded.Remove(item.Id);
                    if (remove)
                    {
                        result.Remove(item.Id);
                        if (counts!=null && counts.TryGetValue(InventoryStore.Key("100",item.Id),out var row))
                            excluded[item.Id]=row.ListStamp;
                    }
                    else result[item.Id] = item;
                }
                string temp = file+"."+Guid.NewGuid().ToString("N")+".tmp";
                try
                {
                    using (var writer = XmlWriter.Create(temp,new XmlWriterSettings { NewLineHandling=NewLineHandling.Entitize }))
                    {
                        writer.WriteStartElement(root);
                        foreach (var entry in excluded)
                        {
                            writer.WriteStartElement("excluded");
                            writer.WriteAttributeString("code",Item.Number(entry.Key));
                            writer.WriteAttributeString("name",Item.Label(entry.Key));
                            writer.WriteAttributeString("baseline",XmlConvert.ToString(entry.Value));
                            writer.WriteEndElement();
                        }
                        foreach (var i in result.Values)
                        {
                            writer.WriteStartElement("item");
                            writer.WriteAttributeString("code",i.Code);
                            writer.WriteAttributeString("name",i.Name);
                            writer.WriteAttributeString("spec",i.Spec);
                            writer.WriteAttributeString("part",i.PartNumber);
                            writer.WriteAttributeString("unit",i.Unit);
                            writer.WriteEndElement();
                        }
                        writer.WriteEndElement();
                    }
                    if (File.Exists(file)) File.Replace(temp,file,null);
                    else File.Move(temp,file);
                }
                finally { if (File.Exists(temp)) File.Delete(temp); }
                return IncludeCounts(result,excluded,counts);
            }
        }
    }

    internal sealed partial class MainForm
    {
        private const int MarkColumn = 0, WarehouseColumn = 3, FieldColumn = 4, ActualColumn = 5, MinimumColumn = 6;
        private List<ItemResult> catalog = new List<ItemResult>();
        private Dictionary<string,Item> removed = ItemListFile.Empty();
        private readonly HashSet<string> marked = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        // Only undo checks made by the last Shift gesture when moving its endpoint.
        private readonly HashSet<string> rangeAdded = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        private string rangeAnchor;
        private bool descending;
        private int sortBy = -1;
        // Keep newly removed parts out of the current result during background refresh.
        // An explicit ERP query includes every part again, with excluded entries labeled.
        private readonly HashSet<string> justRemoved=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        private bool RestoreMarked => marked.Count>0 && marked.All(removed.ContainsKey);
        private Button changeList;
        private readonly MarkHeaderCell markHeader=new MarkHeaderCell();

        // Draw on the header surface itself, using its on-screen bounds on every repaint.
        internal sealed class MarkHeaderCell : DataGridViewColumnHeaderCell
        {
            internal CheckState MarkState { get; private set; }
            internal bool CanToggle { get; private set; }

            internal void UpdateState(bool enabled,int selected,int total)
            {
                var next=selected==0 ? CheckState.Unchecked :
                    selected==total ? CheckState.Checked : CheckState.Indeterminate;
                if(CanToggle==enabled && MarkState==next)return;
                CanToggle=enabled;
                MarkState=next;
                ToolTipText=next==CheckState.Checked?"현재 목록 전체 해제":"현재 목록 전체 선택";
                if(DataGridView!=null)DataGridView.InvalidateCell(this);
            }

            protected override void Paint(Graphics g,Rectangle clip,Rectangle cell,int rowIndex,
                DataGridViewElementStates state,object value,object formatted,string error,
                DataGridViewCellStyle style,DataGridViewAdvancedBorderStyle border,DataGridViewPaintParts parts)
            {
                base.Paint(g,clip,cell,rowIndex,state,"","",error,style,border,parts);
                if((parts & DataGridViewPaintParts.ContentForeground)==0)return;
                int size=Math.Min(Math.Min(cell.Width,cell.Height)-4,(int)Math.Round(16*g.DpiX/96f));
                if(size<8)return;
                int x=cell.Left+(cell.Width-size)/2,y=cell.Top+(cell.Height-size)/2;
                int line=Math.Max(1,(int)Math.Round(size/9f));
                bool empty=MarkState==CheckState.Unchecked;
                using(var brush=new SolidBrush(!CanToggle?Color.FromArgb(144,164,184):empty?Muted:Blue))
                    g.FillRectangle(brush,x,y,size,size);
                if(empty){
                    g.FillRectangle(Brushes.White,x+line,y+line,size-2*line,size-2*line);
                }else if(MarkState==CheckState.Indeterminate){
                    g.FillRectangle(Brushes.White,x+size/4,y+(size-line)/2,size/2,line);
                }else{
                    var original=g.Save();
                    try{
                        g.SmoothingMode=System.Drawing.Drawing2D.SmoothingMode.AntiAlias;
                        using(var pen=new Pen(Color.White,line))
                            g.DrawLines(pen,new[]{new PointF(x+.19f*size,y+.49f*size),
                                new PointF(x+.41f*size,y+.71f*size),new PointF(x+.79f*size,y+.27f*size)});
                    }finally{g.Restore(original);}
                }
            }
        }

        private void ToggleAllMarks()
        {
            if(busy || drawing || items.Count==0)return;
            bool select=marked.Count!=items.Count;
            ClearSelectionMarks();
            if(select)marked.UnionWith(items.Select(r=>r.Item.Id));
            RefreshMarks();
        }

        internal Func<string,bool> ConfirmListChange;

        private void SetupList()
        {
            editFavorites = Btn(layout,"사용 품목에 추가",favoriteView.Right+5,100,139,ChangeFavorites);
            editFavorites.ForeColor = Teal;
            editFavorites.BackColor = Color.FromArgb(213,243,234);
            lowButton=Btn(layout,"최소재고 이하 (0)",editFavorites.Right+5,100,126,ToggleLow);
            changeList = Btn(layout,"선택 삭제",editFavorites.Right+5,100,126,ChangeList);
            qualityButton=Btn(layout,"전체 불량 이력",932,100,116,()=>ShowDetails(null,PageKind.Defects));
            qualityButton.Anchor=AnchorStyles.Top|AnchorStyles.Right;
            qualityButton.ForeColor=Color.Firebrick;
            ConfirmListChange = message => MessageBox.Show(this,message,"이 PC의 품번 목록",
                MessageBoxButtons.YesNo,MessageBoxIcon.Question,MessageBoxDefaultButton.Button2) == DialogResult.Yes;
            var box = new DataGridViewCheckBoxColumn { Name="Mark", HeaderCell=markHeader, HeaderText="선택",
                AutoSizeMode=DataGridViewAutoSizeColumnMode.None, Width=46, MinimumWidth=42,
                SortMode=DataGridViewColumnSortMode.NotSortable, ReadOnly=true };
            Grid.Columns.Add(box);
            markHeader.ToolTipText="현재 목록 전체 선택";
            box.DefaultCellStyle.Alignment = DataGridViewContentAlignment.MiddleCenter;
            Grid.CellMouseClick += (s,e) => {
                if (e.Button==MouseButtons.Left && e.ColumnIndex>=0 && e.RowIndex>=0)
                    MarkRow(e.RowIndex,e.ColumnIndex==MarkColumn,(ModifierKeys & Keys.Shift)!=0);
            };
            Grid.KeyDown += (s,e) => {
                if (e.KeyCode==Keys.Space && Grid.CurrentCell!=null)
                {
                    e.SuppressKeyPress=true;
                    MarkRow(Grid.CurrentCell.RowIndex,true,e.Shift);
                }
            };
            // Count each press once even when the OS groups quick clicks as a double-click.
            Grid.MouseDown+=(s,e)=>{
                if(e.Button!=MouseButtons.Left || e.Y>Grid.ColumnHeadersHeight)return;
                var bounds=Grid.GetCellDisplayRectangle(MarkColumn,-1,false);
                bounds.Width-=4; // Leave the resize divider alone.
                if(bounds.Contains(e.Location))ToggleAllMarks();
            };
            Grid.ColumnHeaderMouseClick += (s,e) => {
                if (!busy && e.Button==MouseButtons.Left && e.ColumnIndex>MarkColumn)
                {
                    rangeAdded.Clear();
                    descending = sortBy==e.ColumnIndex && !descending;
                    sortBy = e.ColumnIndex;
                    SortItems();
                    RenderRows();
                }
            };
        }

        private void StartRange(string code)
        {
            rangeAnchor = code;
            rangeAdded.Clear();
        }

        private void ClearSelectionMarks()
        {
            marked.Clear();
            StartRange(null);
        }

        private void MarkRow(int row, bool toggle, bool shift)
        {
            if (busy || drawing || row<0 || row>=Grid.RowCount) return;
            var entry = At(row);
            if (entry==null) return;
            string code = entry.Item.Id;
            if (shift)
            {
                // Anchor by part code so sorting or refreshing cannot silently change the starting item.
                int start = rangeAnchor==null ? -1 :
                    items.FindIndex(r=>StringComparer.OrdinalIgnoreCase.Equals(r.Item.Id,rangeAnchor));
                int end = row;
                if (start<0)
                {
                    StartRange(code);
                    start = end;
                }
                marked.ExceptWith(rangeAdded);
                rangeAdded.Clear();
                for (int i=Math.Min(start,end); i<=Math.Max(start,end); ++i)
                {
                    string part = items[i].Item.Id;
                    if (marked.Add(part)) rangeAdded.Add(part);
                }
                RefreshMarks();
                return;
            }

            // Clicking a data cell still opens that item's details without checking it.
            StartRange(code);
            if (!toggle) return;
            if (!marked.Add(code)) marked.Remove(code);
            Grid.InvalidateCell(MarkColumn,row);
            ListButtons();
        }

        private void RefreshMarks()
        {
            Grid.InvalidateColumn(MarkColumn);
            ListButtons();
        }

        private void ListButtons()
        {
            favoriteView.Enabled = !busy;
            favoriteView.Text = "사용 품목 ("+Q(favoriteCount)+")";
            favoriteView.BackColor = showingFavorites ? Teal : Color.FromArgb(213,243,234);
            favoriteView.ForeColor = showingFavorites ? Color.White : Teal;
            showAll.BackColor = !showingFavorites ? Teal : Pale;
            showAll.ForeColor = !showingFavorites ? Color.White : Ink;
            editFavorites.Enabled = !busy && marked.Count>0;
            editFavorites.Text = showingFavorites ? "목록에서 빼기 ("+Q(marked.Count)+")" : "사용 품목에 추가";
            editFavorites.BackColor = showingFavorites ? Color.FromArgb(213,243,234) : Teal;
            editFavorites.ForeColor = showingFavorites ? Teal : Color.White;
            changeList.Visible = !showingFavorites;
            lowButton.Visible=showingFavorites;
            lowButton.Enabled=!busy && shownSource!="";
            lowButton.Text=(lowCount>=1000?"최소이하 (":"최소재고 이하 (")+Q(lowCount)+")";
            lowButton.BackColor=lowOnly ? Color.FromArgb(148,19,31) : Color.FromArgb(204,37,49);
            lowButton.ForeColor=Color.White;
            markHeader.UpdateState(!busy && items.Count>0,marked.Count,items.Count);
            bool restore=RestoreMarked;
            changeList.Enabled=!busy && marked.Count>0 && (restore || !marked.Any(removed.ContainsKey));
            changeList.Text = (restore ? "선택 복원" : "선택 삭제") + " (" + Q(marked.Count) + ")";
            changeList.ForeColor = restore ? Teal : Color.Firebrick;
            changeList.BackColor = restore ? Color.FromArgb(219,244,237) : Color.FromArgb(255,233,231);
        }

        private void ChangeList()
        {
            if (busy || showingFavorites || marked.Count==0 || shownSource=="" || sampleMode!=(shownSource==SampleCatalog.DemoSource)) return;
            bool restore=RestoreMarked;
            var batch = items.Where(r=>marked.Contains(r.Item.Id) && removed.ContainsKey(r.Item.Id)==restore).Select(r=>r.Item).ToList();
            if (batch.Count==0) return;
            string count = Q(batch.Count);
            string message = "선택한 품번 "+count+"개를 이 PC의 목록"+(restore ? "에 복원할까요?" : "에서 삭제할까요?")
                + "\n\n" + String.Join("\n", batch.Take(5).Select(i=>i.Code+"   "+i.Name))
                + (batch.Count>5 ? "\n외 "+Q(batch.Count-5)+"개" : "")
                + "\n\nERP 원본과 실사·입고·납품 기록은 그대로 유지됩니다."
                + (restore ? "" : "\n‘ERP 전체목록’에서 [제외] 품번을 다시 추가할 수 있습니다.");
            dialogOpen = true;
            try { if (!ConfirmListChange(message)) return; }
            finally { dialogOpen = false; }
            var local = Store(shownSource).Removed;
            int index = SelectedIndex, first = FirstVisible;
            Run("이 PC에 품번 목록을 저장하는 중…",()=> local.Change(batch,restore),saved=>{
                removed = saved;
                RecountFavorites();
                ClearSelectionMarks();
                if(!restore)justRemoved.UnionWith(batch.Select(i=>i.Id));
                FilterList();
                RenderRows(index,first);
                Inform("품번 "+count+"개를 이 PC의 목록"+(restore ? "에 복원했습니다." : "에서 삭제했습니다. ‘ERP 전체목록’에서 다시 추가할 수 있습니다."));
            });
        }

        private void FilterList()
        {
            lowCount=showingFavorites ? catalog.Count(row=>!removed.ContainsKey(row.Item.Id) &&
                favorites.ContainsKey(row.Item.Id) && IsLow(row.Item)) : 0;
            items=catalog.Where(row=>showingFavorites
                ? !removed.ContainsKey(row.Item.Id) && favorites.ContainsKey(row.Item.Id) &&
                    (!lowOnly || IsLow(row.Item)) && appliedSearch.Matches(row.Item)
                : appliedSearch.Matches(row.Item) && (justRemoved.Count==0 || !justRemoved.Contains(row.Item.Id))).ToList();
            if (rangeAnchor!=null && !items.Any(r=>StringComparer.OrdinalIgnoreCase.Equals(r.Item.Id,rangeAnchor)))
                StartRange(null);
            if (marked.Count>0) marked.IntersectWith(items.Select(r=>r.Item.Id));
            SortItems();
        }

        private static readonly StringComparer TextOrder = StringComparer.Create(CultureInfo.GetCultureInfo("ko-KR"),true);
        private void SortItems()
        {
            if (sortBy<0) return;
            IOrderedEnumerable<ItemResult> ordered;
            if (sortBy==ActualColumn || sortBy==WarehouseColumn || sortBy==FieldColumn || sortBy==MinimumColumn)
            {
                Func<ItemResult,decimal?> qty = r => sortBy==ActualColumn ? Record(r.Item)?.Managed : sortBy==MinimumColumn ? Minimum(r.Item) :
                    sortBy==FieldColumn ? Record(r.Item)?.FieldQty : Record(r.Item)?.InWarehouse;
                // Nulls always come last. A zero is an actual balance.
                ordered = items.OrderBy(r=>!qty(r).HasValue);
                ordered = descending ? ordered.ThenByDescending(qty) : ordered.ThenBy(qty);
            }
            else
            {
                Func<ItemResult,string> key = r => sortBy==1 ? r.Item.Code : r.Item.Name;
                ordered = items.OrderBy(r=>String.IsNullOrWhiteSpace(key(r)));
                ordered = descending ? ordered.ThenByDescending(key,TextOrder) : ordered.ThenBy(key,TextOrder);
            }
            items = ordered.ThenBy(r=>r.Item.Id,StringComparer.OrdinalIgnoreCase).ToList();
        }
    }
}
