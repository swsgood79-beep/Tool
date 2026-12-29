using System;
using System.Collections.Generic;
using System.Drawing;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Reflection;
using System.Text.RegularExpressions;
using System.Threading.Tasks;
using System.Windows.Forms;

[assembly: AssemblyTitle("구매팀 재고 실사")]
[assembly: AssemblyVersion("0.60.0.0")]
[assembly: System.Runtime.Versioning.TargetFramework(".NETFramework,Version=v4.8")]

namespace PurchaseInventory
{
    internal static class Program
    {
        [STAThread]
        private static void Main()
        {
            if (UpdateFeed.LaunchInstalled()) return;
            Application.EnableVisualStyles();
            Application.SetCompatibleTextRenderingDefault(false);
            Application.Run(new MainForm());
        }
    }

    internal sealed partial class MainForm : Form
    {
        private static readonly Color Ink = Color.FromArgb(27, 47, 74);
        private static readonly Color Muted = Color.FromArgb(75, 98, 121);
        private static readonly Color Navy = Color.FromArgb(21, 43, 73);
        private static readonly Color Blue = Color.FromArgb(23, 94, 164);
        private static readonly Color Teal = Color.FromArgb(0, 106, 94);
        private static readonly Color Pale = Color.FromArgb(233, 242, 249);
        private static readonly Color Canvas = Color.FromArgb(245, 248, 252);

        private readonly string home, adminFolder;
        private readonly string demoFolder;
        private readonly System.Windows.Forms.Timer timer;
        private readonly SampleCatalog demo = new SampleCatalog();

        internal readonly DataGridView Grid;
        private readonly Button showAll;
        private bool drawing;
        private static readonly Site shownSite = PurchaseInventory.Site.Alpha;
        internal readonly TextBox SearchBox;
        internal readonly Button SetCount;

        private readonly Button search, chooseFolder, sample, refresh;

        private readonly Label mode, caption, status, itemCountLabel, itemTitle, countText, movementText;
        private readonly Panel layout;
        private string folder = "";
        private string lastSource = "";
        private string shownSource = "";
        private bool busy, dialogOpen, sampleMode, connected;
        private DateTime lastSync;
        private List<ItemResult> items = new List<ItemResult>();
        private Dictionary<string, CountRecord> counts = EmptyCounts();

        internal MainForm(string storage = null)
        {
            home = storage ?? Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData),
                "AlphaRobot", "PurchaseInventory");
            adminFolder=storage ?? Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.CommonApplicationData),
                "AlphaRobot","PurchaseInventory","Security");
            demoFolder = Path.Combine(Path.GetTempPath(), "purchase-inventory-demo-" + Guid.NewGuid().ToString("N"));
            if(storage==null)startup=PhoneStartup.Windows(home);
            Text = "구매팀 재고 실사 " + UpdateFeed.Display(UpdateFeed.Current);
            Font = new Font(Environment.OSVersion.Platform == PlatformID.Win32NT ? "Malgun Gothic" : "Noto Sans CJK KR", 9.5F);
            ClientSize = new Size(1180, 720);
            MinimumSize = new Size(1060, 574);
            AutoScaleMode = AutoScaleMode.Dpi;
            StartPosition = FormStartPosition.CenterScreen;
            BackColor = Canvas;
            KeyPreview = true;

            var header = new Panel { Dock = DockStyle.Top, Height = 68, BackColor = Navy };
            Controls.Add(header);
            var heading = Label(header, "구매팀 재고 실사", 22, 11, 310, 42, 17, true, Color.White);
            heading.AccessibleName = "구매팀 재고 실사";
            adminButton=Btn(header,"비밀번호 설정",317,16,133,PasswordSettings);
            transferButton=Btn(header,"백업·복원",458,16,119,TransferMenu);
            phoneButton=Btn(header,"휴대폰 연결",585,16,120,PhoneSettings);
            mode = Label(header, "ERP 연결 대기", 720, 15, 274, 38, 10, true, Color.FromArgb(168, 226, 222));
            mode.Anchor = AnchorStyles.Top | AnchorStyles.Left;
            mode.TextAlign = ContentAlignment.MiddleRight;
            mode.AutoEllipsis = true;

            updateButton = Btn(header, "업데이트 확인", 1010, 16, 148, CheckForUpdate);
            updateButton.Anchor = AnchorStyles.Top | AnchorStyles.Right;

            layout = new Panel { Location = new Point(20, 84), Size = new Size(1140, 614), BackColor = Canvas,
                Anchor = AnchorStyles.Top | AnchorStyles.Bottom | AnchorStyles.Left | AnchorStyles.Right };
            Controls.Add(layout);
            layout.BringToFront();

            var toolbar = new Panel { Location = new Point(0, 0), Size = new Size(1140, 96), BackColor = Color.White,
                Anchor = AnchorStyles.Top | AnchorStyles.Left | AnchorStyles.Right };
            layout.Controls.Add(toolbar);
            Label(toolbar,"품번",12,4,46,24,9,true,Ink);
            FamilyOnly=MatchOption(toolbar,"계열 일치",82);
            CodeBox=ChoiceBox(toolbar,"품번",12,165,FamilyOnly,true);
            var nameTitle=Label(toolbar,"품명",186,4,46,24,9,true,Ink);
            ExactName=MatchOption(toolbar,"완전 일치",269);
            NameBox=ChoiceBox(toolbar,"품명",186,182,ExactName,false);
            var generalTitle=Label(toolbar,"통합 검색 (규격·부품번호 등)",377,4,191,24,9,true,Ink);
            SearchBox = new TextBox { AccessibleName="통합 검색",Location = new Point(377,33), Width=182, MaxLength=120, ForeColor=Ink };
            SearchBox.KeyDown+=SearchKey;
            toolbar.Controls.Add(SearchBox);
            search = Btn(toolbar, "검색", 710, 27, 66, Search, true);
            clearSearch = Btn(toolbar,"초기화",782,27,68,()=>{ ClearSearch(); Search(); });
            favoriteView = Btn(layout, "사용 품목", 222, 100, 136, ShowFavorites);
            showAll = Btn(layout, "ERP 전체목록", 812, 100, 114, () => {
                ClearSearch();
                LoadPage(ItemSearch.Empty,favoritesOnly:false);
            });
            showAll.Anchor=AnchorStyles.Top|AnchorStyles.Right;
            refresh = Btn(toolbar, "목록 갱신", 856, 27, 96, () => Synchronize(false));
            chooseFolder = Btn(toolbar, "ERP 폴더", 958, 27, 82, PickFolder);
            sample = Btn(toolbar, "예시 보기", 1046, 27, 82, ToggleSample);
            foreach(var b in new[]{search,clearSearch,refresh,chooseFolder,sample})
                b.Anchor=AnchorStyles.Top|AnchorStyles.Right;
            // Use the scaled button positions, including on displays above 100% DPI.
            void LayoutSearchFields(){
                int gap=Math.Max(4,CodeBox.Left*3/4);
                int width=Math.Max(1,(search.Left-CodeBox.Left-3*gap)/3);
                CodeBox.Width=width;
                NameBox.Left=nameTitle.Left=CodeBox.Right+gap;
                NameBox.Width=width;
                SearchBox.Left=generalTitle.Left=NameBox.Right+gap;
                SearchBox.Width=Math.Max(1,search.Left-SearchBox.Left-gap);
                ExactName.Left=NameBox.Right-ExactName.Width;
                FamilyOnly.Left=CodeBox.Right-FamilyOnly.Width;
            }
            LayoutSearchFields();
            search.LocationChanged+=(s,e)=>LayoutSearchFields();
            Label(toolbar, "실사수량만 직접 입력", 12, 66, 184, 24, 9, false, Muted);
            Label(toolbar, "범위 선택 · 첫 행 → Shift + 끝 행", 200, 66, 204, 24, 9, true, Teal);
            duplicateButton=Btn(toolbar,"중복 품번 조회",408,64,114,CheckDuplicates);
            duplicateButton.Height=28;duplicateButton.ForeColor=Teal;
            excelButton=Btn(toolbar,"엑셀 저장",530,64,108,ExportList);
            excelButton.Height=duplicateButton.Height;
            excelButton.BackColor=Teal;
            excelButton.ForeColor=Color.White;
            // On narrow windows use the free end of the search toolbar for ERP status.
            var compactMode=Label(toolbar,"",765,65,363,26,9,true,Teal);
            compactMode.TextAlign=ContentAlignment.MiddleRight;
            void FitStatus(){
                int gap=Math.Max(4,8);
                mode.Width=Math.Max(0,updateButton.Left-gap-mode.Left);
                compactMode.Width=Math.Max(0,toolbar.ClientSize.Width-CodeBox.Left-compactMode.Left);
                bool compact=mode.Width<TextRenderer.MeasureText(mode.Text,mode.Font).Width;
                compactMode.Text=mode.Text;
                compactMode.Visible=compact;
                mode.Visible=!compact;
            }
            mode.TextChanged+=(s,e)=>FitStatus();
            updateButton.LocationChanged+=(s,e)=>FitStatus();
            toolbar.SizeChanged+=(s,e)=>FitStatus();
            FitStatus();


            caption = Label(layout, "품목 목록", 0, 104, 219, 30, 10, true, Ink);
            itemCountLabel = Label(layout, "", 1054, 105, 84, 28, 9, true, Muted);
            itemCountLabel.Anchor = AnchorStyles.Top | AnchorStyles.Right;
            itemCountLabel.TextAlign = ContentAlignment.MiddleRight;

            Grid = new DataGridView { Location = new Point(0, 140), Size = new Size(1140, 337),
                Anchor = AnchorStyles.Top | AnchorStyles.Bottom | AnchorStyles.Left | AnchorStyles.Right,
                BackgroundColor = Color.White, BorderStyle = BorderStyle.FixedSingle, ReadOnly = true,
                VirtualMode = true, RowHeadersVisible = false, SelectionMode = DataGridViewSelectionMode.FullRowSelect,
                MultiSelect = false, AllowUserToAddRows = false, AllowUserToDeleteRows = false,
                AllowUserToResizeRows = false, AutoSizeColumnsMode = DataGridViewAutoSizeColumnsMode.None,
                EnableHeadersVisualStyles = false, GridColor = Color.FromArgb(218, 230, 242),
                ColumnHeadersHeight = 37 };
            Grid.RowTemplate.Height = 33;
            // The current cell can also select its column header on Windows.
            // Keep the selection cue on the row and the sort glyph on the header.
            Grid.ColumnHeadersDefaultCellStyle.BackColor = Pale;
            Grid.ColumnHeadersDefaultCellStyle.SelectionBackColor = Pale;
            Grid.ColumnHeadersDefaultCellStyle.ForeColor = Navy;
            Grid.ColumnHeadersDefaultCellStyle.SelectionForeColor = Navy;
            Grid.ColumnHeadersDefaultCellStyle.Font = new Font(Font, FontStyle.Bold);
            Grid.DefaultCellStyle.ForeColor = Ink;
            Grid.DefaultCellStyle.SelectionForeColor = Navy;
            Grid.DefaultCellStyle.SelectionBackColor = Color.FromArgb(210, 231, 246);
            Grid.AlternatingRowsDefaultCellStyle.BackColor = Color.FromArgb(247, 250, 253);
            Grid.CellBorderStyle = DataGridViewCellBorderStyle.SingleHorizontal;
            SetupList();
            AddColumn("품번",120);
            AddColumn("품명",85);
            AddColumn("실사수량",112,true);
            Grid.Columns[2].AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill;
            Grid.Columns[ActualColumn].DefaultCellStyle.Padding=new Padding(0,0,8,0);
            Grid.Columns[1].DefaultCellStyle.ForeColor = Blue;
            Grid.CellValueNeeded += ProvideCell;
            Grid.CellFormatting += FormatManaged;
            Grid.SelectionChanged += (sender,e) => { if (!drawing) ShowItem(); };
            Grid.CellMouseDoubleClick += (sender,e) => {
                if(e.Button != MouseButtons.Left || e.RowIndex < 0 || e.ColumnIndex <= MarkColumn ||
                    (ModifierKeys & Keys.Shift) != 0 || busy || dialogOpen) return;
                var row = At(e.RowIndex);
                if(row != null) EditCount();
            };
            layout.Controls.Add(Grid);
            SetupDrawings();

            var detail = new Panel { Location = new Point(0, 521), Size = new Size(1140, 92), BackColor = Color.White,
                Anchor = AnchorStyles.Bottom | AnchorStyles.Left | AnchorStyles.Right };
            layout.Controls.Add(detail);
            itemTitle = Label(detail, "품목을 선택하세요", 12, 5, 510, 29, 11, true, Ink);
            countText = Label(detail, "", 12, 37, 410, 27, 12, true, Teal);
            movementText = Label(detail, "", 12, 66, 700, 21, 9, false, Muted);
            var menu=new ContextMenuStrip();
            menu.Items.Add("품번 복사",null,(s,e)=>CopyCode());
            Grid.Disposed+=(s,e)=>menu.Dispose();
            Grid.CellMouseDown+=(s,e)=>{
                if(e.Button!=MouseButtons.Right || e.RowIndex<0 || busy)return;
                Grid.CurrentCell=Grid.Rows[e.RowIndex].Cells[1];
                menu.Show(Cursor.Position);
            };
            Grid.KeyDown+=(s,e)=>{
                if(e.Control && e.KeyCode==Keys.C){CopyCode();e.SuppressKeyPress=true;}
            };
            SetCount=Btn(detail,"실사수량 입력",940,26,182,EditCount,true);
            SetCount.Height=42;
            SetCount.BackColor=Teal;
            SetCount.ForeColor=Color.White;
            movementText.Width = itemTitle.Width = 910;
            movementText.Anchor = itemTitle.Anchor = AnchorStyles.Top | AnchorStyles.Left | AnchorStyles.Right;
            SetCount.Anchor=AnchorStyles.Top|AnchorStyles.Right;

            status = Label(layout, "", 0, 480, 1140, 36, 9, false, Muted);
            status.Anchor = AnchorStyles.Left | AnchorStyles.Bottom | AnchorStyles.Right;
            timer = new System.Windows.Forms.Timer { Interval = 1000 };
            timer.Tick += (sender,e) => RetryStartupLoad();
            timer.Start();
            FormClosing += (sender,e) => { if(phoneWriting)e.Cancel=true; };
            FormClosed += (sender,e) =>
            {
                StopPhone();
                timer.Dispose();
                CloseDrawings();
                try { if (Directory.Exists(demoFolder)) Directory.Delete(demoFolder, true); } catch (IOException) { }
            };
            KeyDown += (sender,e) =>
            {
                if (e.Control && e.KeyCode == Keys.F) { SearchBox.Focus(); SearchBox.SelectAll(); e.SuppressKeyPress = true; }
            };
            // Grow after creating the anchored panels so the extra space reaches the list.
            Width=Math.Min(Width+80,Screen.FromPoint(Cursor.Position).WorkingArea.Width);
            ReadPreferences();
            caption.Text = "사용 품목   ·   " + shownSite;
            UpdateControls();
            Inform(FavoritesHint());
            Shown += (sender, e) =>
            {
                ReadStartup();
                if (lastSource != "")
                    LoadPage(ItemSearch.Empty,favoritesOnly:true);
            };
        }

        private Label Label(Control parent, string text, int x, int y, int width, int height, float size, bool bold, Color color)
        {
            var label = new Label { Text = text, AutoEllipsis = true, TextAlign = ContentAlignment.MiddleLeft,
                ForeColor = color, Font = new Font(Font.FontFamily, size, bold ? FontStyle.Bold : FontStyle.Regular) };
            label.SetBounds(x, y, width, height);
            parent.Controls.Add(label);
            return label;
        }

        private Button Btn(Control parent, string text, int x, int y, int width, Action action, bool primary = false)
        {
            var button = new Button { Text = text, BackColor = primary ? Blue : Pale, ForeColor = primary ? Color.White : Ink,
                FlatStyle = FlatStyle.Flat, Cursor = Cursors.Hand };
            button.FlatAppearance.BorderSize = 0;
            button.SetBounds(x, y, width, 35);
            button.Click += (sender, e) => action();
            parent.Controls.Add(button);
            return button;
        }

        private void AddColumn(string title, int min, bool right = false)
        {
            var col = new DataGridViewTextBoxColumn { HeaderText = title,
                MinimumWidth = min, SortMode = DataGridViewColumnSortMode.Programmatic };
            if (right)
                col.DefaultCellStyle.Alignment = DataGridViewContentAlignment.MiddleRight;
            Grid.Columns.Add(col);
        }

        private string Preference(string name) { return Path.Combine(home, name); }

        private void ReadPreferences()
        {
            try
            {
                if (File.Exists(Preference("erp-folder.txt")))
                    folder = File.ReadAllText(Preference("erp-folder.txt")).Trim();
                if (File.Exists(Preference("last-source.txt")))
                    lastSource = File.ReadAllText(Preference("last-source.txt")).Trim();
                if (!Regex.IsMatch(lastSource, @"^[0-9A-F]{64}\z"))
                    lastSource = "";
            }
            catch (IOException) { }
            catch (UnauthorizedAccessException) { }
        }

        private void SavePreferences()
        {
            try
            {
                Directory.CreateDirectory(home);
                File.WriteAllText(Preference("erp-folder.txt"), folder);
                File.WriteAllText(Preference("last-source.txt"), lastSource);
            }
            catch (IOException) { Inform("ERP 연결 선택을 이번 실행에서만 사용합니다."); }
            catch (UnauthorizedAccessException) { Inform("ERP 연결 선택을 이번 실행에서만 사용합니다."); }
        }

        private void PickFolder()
        {
            using (var dialog = new FolderBrowserDialog { Description = "PrimeERP 또는 PrimeXAR 설치 폴더",
                ShowNewFolderButton = false, SelectedPath = folder })
            {
                if (ShowModal(dialog) != DialogResult.OK)
                    return;
                folder = dialog.SelectedPath;
                ResetWatch();
            }
            sampleMode = false;
            connected = false;
            SavePreferences();
            ClearSearch();
            LoadPage(ItemSearch.Empty,favoritesOnly:true);
        }

        private DialogResult ShowModal(CommonDialog dialog)
        {
            dialogOpen = true;
            try { return dialog.ShowDialog(this); }
            finally { dialogOpen = false; }
        }

        private static Dictionary<string, CountRecord> EmptyCounts()
        {
            return new Dictionary<string, CountRecord>(StringComparer.OrdinalIgnoreCase);
        }

        private InventoryStore Store(string source)
        {
            if (source == SampleCatalog.DemoSource)
                return new InventoryStore(demoFolder, shownSite.Code);
            if (!Regex.IsMatch(source ?? "", @"^[0-9A-F]{64}\z"))
                throw new InvalidDataException("ERP를 먼저 조회하세요.");
            return new InventoryStore(Path.Combine(home, "stock-" + source), shownSite.Code);
        }

        private ICatalog Open(bool isSample, string erpFolder)
        {
            return isSample ? (ICatalog)demo : new ErpDatabase(erpFolder);
        }

        private sealed class CatalogPage
        {

            internal List<ItemResult> Rows;
            internal Dictionary<string,Item> Removed, Favorites;
            internal bool FavoritesOnly;

            internal string Source;
            internal Dictionary<string, CountRecord> Counts;
        }

        private void StartSample()
        {
            ResetWatch();
            sampleMode = true;
            connected = false;
            lastSync = default(DateTime);
            ClearSearch();
            LoadPage(ItemSearch.Empty,favoritesOnly:true);
        }

        private void Search()
        {
            if (busy) return;
            if (showingFavorites)
            {
                SearchActiveList();
                return;
            }
            // The ERP view always loads the entire catalog. Search the snapshot,
            // and let ERP sync replace it without submitting partial edits.
            appliedSearch=SearchCriteria();
            justRemoved.Clear();
            ClearSelectionMarks();
            FilterList();
            RenderRows();
            Inform("ERP 전체목록 중 "+Q(items.Count)+"개 표시 · 새 품목은 목록 갱신으로 갱신하세요.");
        }

        private int FirstVisible { get { return Math.Max(0, Grid.FirstDisplayedScrollingRowIndex); } }

        private void LoadPage(ItemSearch term, bool favoritesOnly)
        {
            bool isSample = sampleMode;
            string erpFolder = folder;
            if(!isSample&&shownSource=="")startupRetry.Restart();
            Run("품목 목록을 불러오는 중…", () =>
            {
                using (var db = Open(isSample, erpFolder))
                {
                    if (!db.Sites().Any(s => s.Code == shownSite.Code))
                        throw new InvalidDataException("ERP에서 사업장 100을 찾을 수 없습니다. ERP 폴더를 확인하세요.");
                    var store = Store(db.SourceKey);
                    var records = store.Load();
                    var saved = store.Favorites.Read(records);
                    var hidden = store.Removed.Read();
                    bool useFavorites = favoritesOnly;
                    var rows = useFavorites ? FavoriteRows(saved) : db.Find(term,shownSite.Code);
                    return new CatalogPage {  Source = db.SourceKey, Counts = records, Rows = rows, Removed = hidden,
                        Favorites = saved, FavoritesOnly = useFavorites };
                }
            }, result =>
            {
                if (!isSample && lastSource != result.Source)
                {
                    ResetWatch();
                    lastSource = result.Source;
                    SavePreferences();
                }
                connected = !isSample;
                Apply(result, term);
                if (showingFavorites) Inform(FavoritesHint());
                else Inform(items.Count == 0 ? "검색 결과가 없습니다." : "쓸 품번을 체크하고 ‘사용 품목에 추가’를 누르세요. [제외] 품번도 다시 추가할 수 있습니다.");
                lastSync = DateTime.Now;
                if(connected)ResumePhoneAfterSync();
            });
        }

        private void ShowSavedList()
        {
            string source=lastSource;
            Run("저장한 사용 품목을 불러오는 중…", () =>
            {
                var store=Store(source);
                var records=store.Load();
                var saved=store.Favorites.Read(records);
                var rows=saved.Values.OrderBy(i=>i.Code,StringComparer.OrdinalIgnoreCase)
                    .Select(i=>new ItemResult(i,records.TryGetValue(InventoryStore.Key(shownSite.Code,i.Id),out var row)
                        ? row.Last : new Totals(0,0,DateTime.MinValue,false))).ToList();
                return new CatalogPage {  Source=source, Counts=records, Favorites=saved, FavoritesOnly=true,
                    Removed=store.Removed.Read(),  Rows=rows };
            }, result =>
            {
                Apply(result,ItemSearch.Empty);
                Inform("저장한 사용 품목입니다. 실사수량은 이 PC에 저장됩니다.");
            });
        }

        private void Apply(CatalogPage result, ItemSearch term)
        {

            counts = result.Counts;

            shownSource = result.Source;
            catalog = result.Rows;
            lowOnly=false;
            showingFavorites = result.FavoritesOnly;
            favorites = result.Favorites;
            removed = result.Removed;
            RecountFavorites();
            ClearSelectionMarks();
            justRemoved.Clear();
            appliedSearch = term;
            if(showingFavorites)erpChoices=null;
            else if(term.IsEmpty)erpChoices=catalog.Select(row=>row.Item).ToList();
            FilterList();
            RenderRows();
        }

        private CountRecord Record(Item item)
        {
            CountRecord row;
            counts.TryGetValue(InventoryStore.Key(shownSite.Code, item.Id), out row);
            return row;
        }

        private CountRecord[] Records(Item item)
        {
            var row = Record(item);
            return row == null ? new CountRecord[0] : new[]{row};
        }

        private static string Q(decimal amount) { return amount.ToString("#,0.######", CultureInfo.InvariantCulture); }
        private static string Qty(Totals reading) { return reading == null || reading.Basis!="" || !reading.HasRecords ? "—" : Q(reading.OnHand); }

        private ItemResult At(int row)
        {
            return row < 0 || row >= items.Count ? null : items[row];
        }

        private void ProvideCell(object sender, DataGridViewCellValueEventArgs e)
        {
            var result = At(e.RowIndex);
            if (result == null) return;
            var item = result.Item;
            switch(e.ColumnIndex)
            {
                case MarkColumn: e.Value = marked.Contains(item.Id); break;
                case 1: e.Value = showingFavorites ? item.Code : (removed.ContainsKey(item.Id) ? "[제외] " : favorites.ContainsKey(item.Id) ? "[사용 중] " : "")+item.Code; break;
                case 2: e.Value = item.Name; break;
                case ActualColumn:
                    var value=Record(item)?.ManualCount;
                    e.Value=value.HasValue?Q(value.Value):"미입력";
                    break;
            }
        }

        private void FormatManaged(object sender, DataGridViewCellFormattingEventArgs e)
        {
            if(e.ColumnIndex!=ActualColumn || e.RowIndex<0)return;
            var row=At(e.RowIndex);
            if(row==null)return;
            bool entered=Record(row.Item)?.ManualCount!=null;
            var style=e.CellStyle;
            style.BackColor=entered?Color.FromArgb(221,246,238):Color.FromArgb(255,246,221);
            style.SelectionBackColor=entered?Color.FromArgb(185,233,218):Color.FromArgb(255,228,155);
            style.SelectionForeColor=style.ForeColor=entered?Teal:Color.FromArgb(139,84,8);
            style.Font=Grid.ColumnHeadersDefaultCellStyle.Font;
        }

        private int SelectedIndex { get { return Grid.CurrentCell == null ? -1 : Grid.CurrentCell.RowIndex; } }
        private ItemResult Selection { get { return Grid.CurrentCell == null ? null : At(Grid.CurrentCell.RowIndex); } }

        private void RenderRows(int index = 0, int first = 0)
        {
            drawing = true;
            Grid.SuspendLayout();
            try
            {
                index = Math.Max(0, Math.Min(index, items.Count-1));
                int count = items.Count;
                if (Grid.RowCount > count) Grid.Rows.Clear();
                if (Grid.RowCount != count) Grid.RowCount = count;
                if (count > 0)
                {
                    Grid.CurrentCell = Grid.Rows[index].Cells[1];
                    Grid.FirstDisplayedScrollingRowIndex = Math.Min(Math.Max(0, first),count-1);
                }
                Grid.Invalidate();
            }
            finally
            {
                Grid.ResumeLayout();
                drawing = false;
            }
            for (int c=1; c<Grid.ColumnCount; c++)
                Grid.Columns[c].HeaderCell.SortGlyphDirection = c!=sortBy ? SortOrder.None :
                    (descending ? SortOrder.Descending : SortOrder.Ascending);
            itemCountLabel.Text = "총 " + Q(items.Count) + "개";
            caption.Text = lowOnly ? "미입력  ·  사용 품목" : (showingFavorites ? "사용 품목" : "ERP 전체") +
                "  ·  " + (sampleMode ? "100 예시" : "100 알파로보틱스");
            ShowItem();
        }

        private void ShowItem()
        {
            DisplayDrawing();
            var selected = Selection;
            if (selected == null)
            {
                itemTitle.Text = "품목을 선택하세요";
                countText.Text=movementText.Text="";
            }
            else
            {
                var item=selected.Item;
                var record=Record(item);
                itemTitle.Text=item.Code+"   ·   "+item.Name;
                bool counted=record?.ManualCount!=null;
                countText.Text="실사수량   "+(counted?Q(record.ManualCount.Value)+" "+item.Unit:"미입력");
                movementText.Text=counted?"저장일시   "+record.ManualTime.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss"):
                    "품목을 두 번 클릭하거나 실사수량 입력을 누르세요.";
            }
            UpdateControls();
        }

        private void UpdateControls()
        {
            mode.Text=sampleMode?"예시 모드":connected?"품목 연결됨  ·  직접 입력":shownSource!=""?"저장한 사용 품목":"ERP 연결 대기";
            sample.Text = sampleMode ? "예시 닫기" : "예시 보기";
            duplicateButton.Enabled=!busy;
            excelButton.Enabled=!busy && items.Count>0;
            updateButton.Enabled = !busy;
            search.Enabled = chooseFolder.Enabled = sample.Enabled = showAll.Enabled =
                CodeBox.Enabled=NameBox.Enabled=FamilyOnly.Enabled=ExactName.Enabled=clearSearch.Enabled=
                SearchBox.Enabled = Grid.Enabled = !busy;
            ListButtons();
            DrawingControls();
            refresh.Enabled = !busy && (sampleMode || connected || lastSource != "");
            SetCount.Enabled = !busy && Selection != null && shownSite.Code != "" &&
                (sampleMode ? shownSource == SampleCatalog.DemoSource : shownSource != "");
            SetCount.Text=Selection!=null && Record(Selection.Item)?.ManualCount!=null?"실사수량 수정":"실사수량 입력";
            adminButton.Enabled=!busy;
            phoneButton.Enabled=!busy;
            phoneButton.Text=phone==null?"휴대폰 연결":phone.Ready?(startupEnabled?"자동 연결 중 ✓":"휴대폰 연결 중 ✓"):"연결 확인";
            if(phone!=null && (phone.Source!=shownSource || sampleMode))StopPhone();
            transferButton.Enabled=!busy && !sampleMode;
        }

        internal void ToggleSample()
        {
            if (!sampleMode) { StartSample(); return; }
            ResetWatch();
            sampleMode = connected = false;
            lastSync = default(DateTime);

            shownSource = "";
            appliedSearch=ItemSearch.Empty;
            erpChoices=null;
            justRemoved.Clear();
            ClearSearch();
            ClearSelectionMarks();
            catalog.Clear();
            removed.Clear();
            favorites.Clear();
            showingFavorites = true;
            lowOnly=false;
            RecountFavorites();
            items.Clear();
            counts = EmptyCounts();
            RenderRows();
            if (lastSource!="") LoadPage(ItemSearch.Empty,favoritesOnly:true);
            else Inform(FavoritesHint());
        }

        private void CopyCode()
        {
            if (Selection == null) return;
            try { Clipboard.SetText(Selection.Item.Code); Inform("품번을 복사했습니다."); }
            catch (System.Runtime.InteropServices.ExternalException) { Inform("클립보드를 사용할 수 없습니다."); }
        }

        private void EditCount()
        {
            var selected=Selection;
            if(selected==null || !SetCount.Enabled || busy || dialogOpen)return;
            var admin=Admin;
            if(!admin.Configured){
                MessageBox.Show(this,"먼저 상단 ‘비밀번호 설정’에서 관리자 비밀번호를 지정하세요.",
                    "실사 등록",MessageBoxButtons.OK,MessageBoxIcon.Information);
                return;
            }
            var item=selected.Item;
            var prior=Record(item);
            string source=shownSource;
            string expected=Warehouse.Version(prior);
            bool skip=admin.SkipPrompts;
            StockDialog("실사수량 입력",skip?282:330,w=>{
                Label(w,item.Code+"  ·  "+item.Name,20,12,464,45,11,true,Ink);
                Label(w,"현재 실사수량   "+(prior?.ManualCount==null?"미입력":Q(prior.ManualCount.Value)+" "+item.Unit),
                    20,57,464,30,10,true,Teal);
                var input=Field(w,"실사수량 ("+item.Unit+")",100);
                if(prior?.ManualCount!=null)input.Text=Warehouse.Number(prior.ManualCount.Value);
                var password=skip?null:Field(w,"관리자 비밀번호",148,true);
                Label(w,"직접 센 전체 수량을 입력하세요. 재고가 없으면 0을 입력하세요.",20,skip?142:190,465,35,10,false,Muted);
                w.Shown+=(sender,e)=>{input.Focus();input.SelectAll();};
                Submit(w,"수량 저장",()=>{
                    decimal quantity=ParseAmount(input.Text);
                    string secret=password?.Text;
                    if(!skip && secret.Length==0)throw new InvalidDataException("관리자 비밀번호를 입력하세요.");
                    var store=Store(source);
                    return ()=>{
                        var rows=admin.WithDesktop(secret,_=>store.SaveCount(item,quantity,expected));
                        var saved=store.Favorites.Read(rows);
                        return ()=>{
                            favorites=saved;
                            RecountFavorites();
                            lastSync=DateTime.Now;
                            ApplyStock(store,rows,item.Code+" · "+item.Name+"   실사수량 "+Q(quantity)+" "+item.Unit+" 저장 완료");
                        };
                    };
                });
            });
        }

        private void RefreshView(List<ItemResult> fresh)
        {
            int first = FirstVisible;
            string code = Selection?.Item.Id;
            if (fresh != null) {
                catalog = fresh;
                if(!showingFavorites)erpChoices=fresh.Select(row=>row.Item).ToList();
            }

            FilterList();
            int index = code == null ? 0 : items.FindIndex(r => r.Item.Id == code);
            RenderRows(index, index < 0 ? 0 : first);
        }

        private bool CanSync => !busy && !dialogOpen;
        private void ResetWatch(){
            StopPhone();
            lastSync=default(DateTime);
        }
        internal void Synchronize(bool automatic,bool justLoaded=false){
            if(CanSync && !automatic)LoadPage(ItemSearch.Empty,showingFavorites);
        }

        private async void Run<T>(string progress, Func<T> work, Action<T> apply, Action onFailure=null)
        {
            if (busy) return;
            busy = true;
            Inform(progress);
            UpdateControls();
            try
            {
                T result = await Task.Run(work);
                if (!IsDisposed) apply(result);
            }
            catch (Exception ex)
            {
                if (IsDisposed) return;
                onFailure?.Invoke();
                if (ex is System.Data.SqlClient.SqlException || ex is TimeoutException) connected = false;
                string message = ErrorSummary(ex);
                if (!sampleMode && lastSource != "" && shownSource == "")
                    message += startupEnabled ? " ERP 연결을 자동으로 다시 시도합니다." : " 저장한 수량은 ‘사용 품목’에서 확인할 수 있습니다.";
                Inform(message);
            }
            finally
            {
                busy = false;
                if (!IsDisposed) UpdateControls();
            }
        }

        private static string ErrorSummary(Exception error)
        {
            if (error is InvalidDataException)
                return error.Message;
            var sql = error as System.Data.SqlClient.SqlException;
            if (sql != null)
                return "ERP 조회 실패 · 사내망, ERP 연결 정보 또는 읽기 권한을 확인하세요. (SQL " + sql.Number + ")";
            if (error is IOException || error is UnauthorizedAccessException || error is System.Xml.XmlException)
                return "재고 파일을 확인할 수 없습니다. 이 PC의 저장 폴더나 파일 권한을 확인하세요.";
            return "조회 또는 저장 중 오류가 발생했습니다. ERP 폴더와 저장 위치를 확인하세요.";
        }

        private void Inform(string text) { status.Text = text; }
    }
    internal sealed partial class MainForm
    {
        readonly Button duplicateButton;
        void CheckDuplicates(){
            if(busy || dialogOpen)return;
            bool demoMode=sampleMode;
            var path=folder;var expected=shownSource;
            using(var w=new Form{Text="중복 품번 조회"+(demoMode?" · 예시 모드":""),Font=Font,BackColor=Canvas,
                ClientSize=new Size(980,565),MinimumSize=new Size(910,490),StartPosition=FormStartPosition.CenterParent,AutoScaleMode=AutoScaleMode.Dpi}){
                var top=new Panel{Dock=DockStyle.Top,Height=60,BackColor=Navy};w.Controls.Add(top);
                Label(top,"중복 품번 조회",16,8,178,44,15,true,Color.White);
                Label(top,demoMode?"예시 자료  ·  ERP 연결 안 함":"기초코드관리  ›  품목정보    ·    전체 사용구분    ·    읽기 전용",200,10,542,40,10,false,Color.FromArgb(185,233,232));
                var close=Btn(top,"닫기",870,12,94,w.Close);close.Anchor=AnchorStyles.Top|AnchorStyles.Right;w.CancelButton=close;
                var status=Label(w,"",16,68,948,32,11,true,Ink);
                status.Anchor=AnchorStyles.Left|AnchorStyles.Top|AnchorStyles.Right;
                Label(w,"품번 · 품명",16,106,92,35,10,true,Ink);
                var searchBox=new TextBox{AccessibleName="중복 품번 검색",Location=new Point(108,111),Width=256,MaxLength=120};
                var different=new CheckBox{Text="품명 다른 것만",Location=new Point(378,106),Size=new Size(152,35),ForeColor=Ink};
                w.Controls.Add(searchBox);w.Controls.Add(different);
                var table=new DataGridView{Location=new Point(16,152),Size=new Size(948,355),ReadOnly=true,VirtualMode=true,RowHeadersVisible=false,
                    Anchor=AnchorStyles.Left|AnchorStyles.Right|AnchorStyles.Top|AnchorStyles.Bottom,BackgroundColor=Color.White,
                    AllowUserToAddRows=false,AllowUserToDeleteRows=false,AllowUserToResizeRows=false,SelectionMode=DataGridViewSelectionMode.FullRowSelect,
                    ColumnHeadersHeight=36,EnableHeadersVisualStyles=false,GridColor=Color.FromArgb(216,229,241)};
                table.RowTemplate.Height=32;table.ColumnHeadersDefaultCellStyle.BackColor=Pale;table.ColumnHeadersDefaultCellStyle.ForeColor=Ink;
                int[] weights={96,224,210,90,85,178,58};
                for(int j=0;j<weights.Length;j++)
                    table.Columns.Add(new DataGridViewTextBoxColumn{HeaderText=DuplicateGroup.Headers[j],AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill,
                        FillWeight=weights[j],SortMode=DataGridViewColumnSortMode.NotSortable});
                w.Controls.Add(table);
                var help=Label(w,"",16,514,948,40,9,false,Muted);
                help.Anchor=AnchorStyles.Bottom|AnchorStyles.Left|AnchorStyles.Right;
                var groups=new List<DuplicateGroup>();
                string[][] visible=new string[0][];
                table.CellValueNeeded+=(s,e)=>{
                    if(e.RowIndex>=0 && e.RowIndex<visible.Length)e.Value=visible[e.RowIndex][e.ColumnIndex];
                };
                table.CellFormatting+=(s,e)=>{
                    if(e.ColumnIndex==0 && e.RowIndex>=0 && e.RowIndex<visible.Length){
                        bool risk=visible[e.RowIndex][0]!="품명 같음";
                        e.CellStyle.ForeColor=risk?Color.Firebrick:Ink;
                        e.CellStyle.BackColor=risk?Color.MistyRose:Pale;
                    }
                };
                var export=Btn(w,"전체 CSV 저장",818,106,146,()=>{
                    using(var dlg=new SaveFileDialog{Title="중복 품번 전체 저장",Filter="CSV 파일 (*.csv)|*.csv",FileName=(demoMode?"예시-":"")+"중복품번-"+DateTime.Now.ToString("yyyyMMdd-HHmmss")+".csv"}){
                        if(dlg.ShowDialog(w)!=DialogResult.OK)return;
                        try{
                            using(var file=new FileStream(dlg.FileName,FileMode.CreateNew,FileAccess.Write,FileShare.None))DuplicateGroup.WriteReport(file,groups);
                            help.Text="전체 "+Q(groups.Count)+"개 중복 품번의 등록 내역을 저장했습니다.";
                        }catch(Exception){help.Text="저장하지 못했습니다. 다른 파일 이름이나 저장 폴더를 선택하세요.";}
                    }
                },true);
                export.Anchor=AnchorStyles.Top|AnchorStyles.Right;
                void Filter(){
                    var term=searchBox.Text.Trim();
                    var shown=groups.Where(g=>(!different.Checked || g.Status=="품명 다름") &&
                        (term=="" || g.Rows.Any(r=>r[0].IndexOf(term,StringComparison.OrdinalIgnoreCase)>=0 || r[1].IndexOf(term,StringComparison.OrdinalIgnoreCase)>=0))).ToList();
                    visible=shown.SelectMany(g=>g.Values()).ToArray();
                    table.RowCount=visible.Length;table.ClearSelection();table.Invalidate();
                    help.Text="표시 "+Q(shown.Count)+"품번 · "+Q(visible.Length)+"행    /    같은 품번의 등록 내용을 함께 표시합니다. 저장은 검색 조건과 관계없이 전체입니다.";
                }
                searchBox.TextChanged+=(s,e)=>Filter();different.CheckedChanged+=(s,e)=>Filter();
                bool closed=false;
                w.FormClosed+=(s,e)=>closed=true;
                Button refreshReport=null;
                async void Reload(){
                    export.Enabled=refreshReport.Enabled=searchBox.Enabled=different.Enabled=false;
                    visible=new string[0][];table.RowCount=0;groups.Clear();help.Text="";
                    status.Text="ERP 품목정보에서 전체 중복 품번을 확인하고 있습니다…";status.ForeColor=Ink;
                    try{
                        var found=await Task.Run(()=>{
                            if(demoMode)return DuplicateGroup.Collect(new[]{
                                new[]{"TEST-001","예시 브래킷","A","1","100","EA"},new[]{"TEST-001","예시 커버","B","1","120","EA"},
                                new[]{"TEST-002","예시 홀더","A","1","","EA"},new[]{"TEST-002","예시 홀더","C","0","","EA"}});
                            using(var db=new ErpDatabase(path)){
                                if(expected!="" && db.SourceKey!=expected)throw new InvalidDataException("ERP 연결이 변경되었습니다. 메인에서 동기화 후 다시 조회하세요.");
                                return DuplicateGroup.Collect(db.DuplicateItems());
                            }
                        });
                        if(closed)return;
                        groups=found;
                        status.Text="전체 중복 "+Q(groups.Count)+"품번   ·   품명 다름 "+Q(groups.Count(g=>g.Status=="품명 다름"))+
                            "개   ·   품명 같음 "+Q(groups.Count(g=>g.Status=="품명 같음"))+"개   ·   품명 누락 "+Q(groups.Count(g=>g.Status=="품명 누락"))+"개";
                        searchBox.Enabled=different.Enabled=true;export.Enabled=groups.Count>0;
                        Filter();searchBox.Focus();
                    }catch(Exception ex){if(!closed){status.ForeColor=Color.Firebrick;status.Text="조회 실패 · "+ErrorSummary(ex);}}
                    finally{if(!closed)refreshReport.Enabled=true;}
                }
                refreshReport=Btn(w,"다시 조회",701,106,110,Reload);refreshReport.Anchor=AnchorStyles.Top|AnchorStyles.Right;
                w.Shown+=(s,e)=>Reload();
                dialogOpen=true;
                try{w.ShowDialog(this);}finally{dialogOpen=false;UpdateControls();}
            }
        }
    }
}
