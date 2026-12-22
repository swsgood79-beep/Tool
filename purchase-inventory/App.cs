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

[assembly: AssemblyTitle("구매팀 품목·재고 관리")]
[assembly: AssemblyVersion("0.55.0.0")]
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

        private readonly Button search, chooseFolder, sample, refresh, exampleReceipt, exampleDelivery, history, receipts, pending;
        private string[] waiting = new string[0];
        private readonly Label minimumText, mode, caption, status, itemCountLabel, itemTitle, erpText, countText, movementText;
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
            Text = "구매팀 품목·재고 관리 " + UpdateFeed.Display(UpdateFeed.Current);
            Font = new Font(Environment.OSVersion.Platform == PlatformID.Win32NT ? "Malgun Gothic" : "Noto Sans CJK KR", 9.5F);
            ClientSize = new Size(1180, 720);
            MinimumSize = new Size(1060, 574);
            AutoScaleMode = AutoScaleMode.Dpi;
            StartPosition = FormStartPosition.CenterScreen;
            BackColor = Canvas;
            KeyPreview = true;

            var header = new Panel { Dock = DockStyle.Top, Height = 68, BackColor = Navy };
            Controls.Add(header);
            var heading = Label(header, "구매팀 품목·재고 관리", 22, 11, 310, 42, 17, true, Color.White);
            heading.AccessibleName = "구매팀 품목·재고 관리";
            adminButton=Btn(header,"비밀번호 설정",317,16,133,PasswordSettings);
            transferButton=Btn(header,"백업·복원",458,16,119,TransferMenu);
            phoneButton=Btn(header,"휴대폰 연결",585,16,120,PhoneSettings);
            fieldButton=Btn(header,"수주별 불출·반납",713,16,148,ShowField);
            fieldButton.BackColor=Teal;
            fieldButton.ForeColor=Color.White;
            mode = Label(header, "ERP 연결 대기", 869, 15, 133, 38, 10, true, Color.FromArgb(168, 226, 222));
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
            refresh = Btn(toolbar, "ERP 동기화", 856, 27, 96, () => Synchronize(false));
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
            Label(toolbar, "실재고 = 창고재고 + 현장재고", 12, 66, 184, 24, 9, false, Muted);
            Label(toolbar, "범위 선택 · 첫 행 → Shift + 끝 행", 200, 66, 204, 24, 9, true, Teal);
            duplicateButton=Btn(toolbar,"중복 품번 조회",408,64,114,CheckDuplicates);
            duplicateButton.Height=28;duplicateButton.ForeColor=Teal;
            pending = Btn(toolbar, "", 528, 64, 225, PendingOrders);
            pending.Height = 28;
            // On narrow windows use the free end of the search toolbar for ERP status.
            var compactMode=Label(toolbar,"",765,65,363,26,9,true,Teal);
            compactMode.TextAlign=ContentAlignment.MiddleRight;
            void FitStatus(){
                int gap=Math.Max(4,fieldButton.Left-phoneButton.Right);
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
            pending.ForeColor = Color.Firebrick;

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
            AddColumn("창고재고",76,true);
            AddColumn("현장재고",76,true);
            AddColumn("실재고",70,true);
            AddColumn("최소재고",84,true);
            // Only the name absorbs the remaining pixels and scrollbar changes.
            Grid.Columns[2].AutoSizeMode=DataGridViewAutoSizeColumnMode.Fill;
            Grid.Columns[MinimumColumn].DefaultCellStyle.Padding=new Padding(0,0,7,0);
            Grid.Columns[FieldColumn].DefaultCellStyle.ForeColor=Teal;
            Grid.Columns[FieldColumn].DefaultCellStyle.BackColor=Color.FromArgb(222,246,240);
            Grid.Columns[1].DefaultCellStyle.ForeColor = Blue;
            Grid.CellValueNeeded += ProvideCell;
            Grid.CellFormatting += FormatManaged;
            Grid.SelectionChanged += (sender,e) => { if (!drawing) ShowItem(); };
            Grid.CellMouseDoubleClick += (sender,e) => {
                if(e.Button != MouseButtons.Left || e.RowIndex < 0 || e.ColumnIndex <= MarkColumn ||
                    (ModifierKeys & Keys.Shift) != 0 || busy || dialogOpen) return;
                var row = At(e.RowIndex);
                if(row != null) ShowDetails(row.Item,PageKind.Receipts);
            };
            layout.Controls.Add(Grid);
            SetupDrawings();

            var detail = new Panel { Location = new Point(0, 521), Size = new Size(1140, 92), BackColor = Color.White,
                Anchor = AnchorStyles.Bottom | AnchorStyles.Left | AnchorStyles.Right };
            layout.Controls.Add(detail);
            itemTitle = Label(detail, "품목을 선택하세요", 12, 5, 510, 29, 11, true, Ink);
            erpText = Label(detail, "", 12, 36, 146, 24, 10, false, Muted);
            countText = Label(detail, "", 161, 34, 136, 29, 12, true, Teal);
            minimumText=Label(detail,"",301,36,133,24,10,true,Muted);
            movementText = Label(detail, "", 12, 62, 700, 24, 9, false, Muted);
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
            receipts=Btn(detail,"입고 내역",570,28,96,ShowReceipts);
            history=Btn(detail,"차감 내역",672,28,96,ShowHistory);
            SetCount=Btn(detail,"실사 수량 등록",786,28,116,EditCount,true);
            minimumButton=Btn(detail,"최소재고 설정",908,28,114,EditMinimum);
            manualButton=Btn(detail,"수기 차감",1028,28,98,EditDeduction);
            manualButton.BackColor=Teal;
            manualButton.ForeColor=Color.White;
            exampleReceipt = Btn(toolbar, "예시 입고 +5", 528, 64, 108, AddDemoReceipt);
            exampleDelivery = Btn(toolbar, "예시 납품 3개", 642, 64, 108, AddDemoDelivery);
            exampleDelivery.Height=exampleReceipt.Height=28;
            movementText.Width = itemTitle.Width = 545;
            movementText.Anchor = itemTitle.Anchor = AnchorStyles.Top | AnchorStyles.Left | AnchorStyles.Right;
            foreach (var button in new[] { SetCount, history, receipts, minimumButton, manualButton })
                button.Anchor = AnchorStyles.Top | AnchorStyles.Right;

            status = Label(layout, "", 0, 480, 1140, 36, 9, false, Muted);
            status.Anchor = AnchorStyles.Left | AnchorStyles.Bottom | AnchorStyles.Right;
            timer = new System.Windows.Forms.Timer { Interval = 1000 };
            timer.Tick += async (sender,e) => {
                if(sampleMode)return;
                if(!RetryStartupLoad())await CheckMovements();
            };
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
            internal Dictionary<string,decimal> Minimums;
            internal List<ItemResult> Rows;
            internal Dictionary<string,Item> Removed, Favorites;
            internal bool FavoritesOnly;
            internal string[] Waiting;
            internal string QualityWarning="",Source;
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
            Inform("ERP 전체목록 중 "+Q(items.Count)+"개 표시 · 새 품목은 ERP 동기화로 갱신하세요.");
        }

        private int FirstVisible { get { return Math.Max(0, Grid.FirstDisplayedScrollingRowIndex); } }

        private void LoadPage(ItemSearch term, bool favoritesOnly)
        {
            bool isSample = sampleMode;
            string erpFolder = folder;
            if(!isSample&&shownSource=="")startupRetry.Restart();
            Run("ERP 품목과 재고를 조회하는 중…", () =>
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
                    var rows = useFavorites ? FavoriteRows(db,saved) : db.Find(term,shownSite.Code);
                    return new CatalogPage { Minimums=store.Minimums, Source = db.SourceKey, Counts = records, Rows = rows, Removed = hidden,
                        Favorites = saved, FavoritesOnly = useFavorites, Waiting = store.PendingOrders() };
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
                if(connected && counts.Values.Any(x=>x.BeforeSplit && x.Site.Code==shownSite.Code) && resetOffered.Add(shownSource)){
                    BeginInvoke((Action)(()=>{
                        if(IsDisposed || busy || !connected || shownSource!=result.Source)return;
                        if(Admin.Configured)ResetQuantities(shownSource,Admin,true);
                        else Inform("비밀번호 설정 후 백업·복원에서 전체 수량을 초기화하세요.");
                        if(!IsDisposed && !busy)Synchronize(true,true);
                    }));
                }
                else if (connected && lastSync == default(DateTime))
                    BeginInvoke((Action)(() => Synchronize(true, true)));
            });
        }

        readonly HashSet<string> resetOffered=new HashSet<string>();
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
                return new CatalogPage { Minimums=store.Minimums, Source=source, Counts=records, Favorites=saved, FavoritesOnly=true,
                    Removed=store.Removed.Read(), Waiting=store.PendingOrders(), Rows=rows };
            }, result =>
            {
                Apply(result,ItemSearch.Empty);
                Inform("저장된 사용 품목입니다. ERP 연결 후 ‘ERP 동기화’를 눌러 현재 재고를 확인하세요.");
            });
        }

        private void Apply(CatalogPage result, ItemSearch term)
        {
            qualityWarning=result.QualityWarning;
            counts = result.Counts; minimums=result.Minimums;
            waiting = result.Waiting;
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
                case FieldColumn: case WarehouseColumn:
                    var r=Record(item);
                    e.Value=r==null?"미등록":Q(e.ColumnIndex==FieldColumn?r.FieldQty:r.InWarehouse); break;
                case MinimumColumn:
                    var limit=Minimum(item);
                    e.Value=limit.HasValue?Q(limit.Value):"미설정";
                    break;
                case ActualColumn:
                    var record = Record(item);
                    e.Value = record == null ? "미등록" : Q(record.Managed);
                    break;
            }
        }

        private void HighlightActual(DataGridViewCellStyle style,CountRecord record)
        {
            style.BackColor = Color.FromArgb(255,243,177);
            style.SelectionBackColor = Color.FromArgb(255,221,108);
            style.Font = Grid.ColumnHeadersDefaultCellStyle.Font;
            style.SelectionForeColor = style.ForeColor = record == null ? Muted : record.Managed < 0 ? Color.Firebrick : Teal;
        }

        private void FormatManaged(object sender, DataGridViewCellFormattingEventArgs e)
        {
            if (e.ColumnIndex != ActualColumn) return;
            var row = At(e.RowIndex);
            if (row == null) return;
            HighlightActual(e.CellStyle,Record(row.Item));
            if(IsLow(row.Item)){
                e.CellStyle.BackColor=Color.FromArgb(255,232,231);
                e.CellStyle.SelectionBackColor=Color.FromArgb(255,210,209);
                e.CellStyle.SelectionForeColor=e.CellStyle.ForeColor=Color.FromArgb(169,28,36);
            }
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
            caption.Text = lowOnly ? "최소재고 이하  ·  사용 품목" : (showingFavorites ? "사용 품목" : "ERP 전체") +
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
                minimumText.Text = erpText.Text = countText.Text = movementText.Text = "";
            }
            else
            {
                var item = selected.Item;
                var rows = Records(item);
                var minimum=Minimum(item);
                minimumText.Text="최소재고  "+(minimum.HasValue?Q(minimum.Value):"미설정");
                minimumText.ForeColor=IsLow(item)?Color.Firebrick:Muted;
                countText.ForeColor=IsLow(item)?Color.Firebrick:Teal;
                itemTitle.Text = item.Code + "   ·   " + item.Name;
                erpText.Text = selected.Erp.Basis=="named"?"품명별 입고 반영":selected.Erp.Basis=="missing"?"품명 확인 필요":"ERP 재고  " + Qty(selected.Erp) + " " + item.Unit;
                countText.Text = "실재고  " + (rows.Length == 0 ? "미등록" : Q(rows.Sum(row => row.Managed)) + " " + item.Unit);
                movementText.Text = rows.Length == 0 ? "이 품번과 품명의 실사 수량을 등록하세요."
                    : String.Format("실사 {0}    입고 {1}    납품 차감 {2}{4}    수기 차감 {3}    불량 증감 {5}",
                        Q(rows.Sum(row => row.Physical)), Q(rows.Sum(row => row.ReceivedAfter)), Q(rows.Sum(row => row.IssuedAfter)),
                        Q(rows[0].ManualAfter),
                        rows.Sum(r => r.Carried) == 0 ? "" : "    구버전 출고 " + Q(rows.Sum(r => r.Carried)), Q(rows[0].Quality.Adjustment));
            }
            UpdateControls();
        }

        private void PendingOrders()
        {
            dialogOpen = true;
            try
            {
                using (var box = new Form { Text = "납품 · 청구 확인 필요", ClientSize = new Size(560, 380),
                    Font = Font, StartPosition = FormStartPosition.CenterParent, BackColor = Canvas })
                {
                    Label(box, "수주별 납품 · 청구 확인 필요", 18, 10, 520, 32, 11, true, Ink);
                    box.Controls.Add(new TextBox { ReadOnly = true, Multiline = true, ScrollBars = ScrollBars.Vertical,
                        Location = new Point(18, 48), Size = new Size(524, 264), Lines = waiting });
                    Label(box, "납품은 해당 청구의 현장 잔량까지만 차감합니다. 불출 기록이 없으면 차감하지 않습니다.",
                        18, 318, 524, 54, 9, false, Muted);
                    box.ShowDialog(this);
                }
            }
            finally { dialogOpen = false; }
        }

        private void UpdateControls()
        {
            mode.Text = sampleMode ? "예시 모드 · ERP 연결 안 함" : connected ? (watchDelayed ? "ERP 변동 확인 지연 · 재시도 중" : "ERP 입고·납품 변동 확인 중") : shownSource!="" ? "ERP 미연결 · 저장된 재고" : "ERP 연결 대기";
            sample.Text = sampleMode ? "예시 닫기" : "예시 보기";
            duplicateButton.Enabled=qualityButton.Enabled=!busy;
            qualityButton.Text=qualityWarning==""?"전체 불량 이력":"전체 불량 이력 (!)";
            if(qualityWarning!="")mode.Text="수입검사 확인 필요";
            updateButton.Enabled = !busy;
            search.Enabled = chooseFolder.Enabled = sample.Enabled = showAll.Enabled =
                CodeBox.Enabled=NameBox.Enabled=FamilyOnly.Enabled=ExactName.Enabled=clearSearch.Enabled=
                SearchBox.Enabled = Grid.Enabled = !busy;
            ListButtons();
            DrawingControls();
            refresh.Enabled = !busy && (sampleMode || connected || lastSource != "");
            SetCount.Enabled = !busy && Selection != null && shownSite.Code != "" &&
                (sampleMode ? shownSource == SampleCatalog.DemoSource : shownSource != "");
            SetCount.Text = Selection != null && Records(Selection.Item).Length > 0 ? "다시 실사 등록" : "실사 수량 등록";
            fieldButton.Enabled=!busy;
            pending.Visible = waiting.Length > 0 && !sampleMode;
            pending.Enabled = !busy;
            pending.Text = "납품 확인 필요 " + waiting.Length + "건 보기";
            receipts.Enabled = !busy && Selection != null && shownSource != "" && sampleMode == (shownSource == SampleCatalog.DemoSource);
            // A modal history window temporarily disables its owner during a sync.
            // Use selection state directly instead of reading another button's effective Enabled.
            bool counted = !busy && Selection != null && Record(Selection.Item) != null;
            history.Enabled = counted;
            adminButton.Enabled=!busy;
            phoneButton.Enabled=!busy;
            phoneButton.Text=phone==null?"휴대폰 연결":phone.Ready?(startupEnabled?"자동 연결 중 ✓":"휴대폰 연결 중 ✓"):"연결 확인";
            if(phone!=null && (phone.Source!=shownSource || sampleMode))StopPhone();
            transferButton.Enabled=!busy && !sampleMode;
            minimumButton.Enabled=SetCount.Enabled;
            manualButton.Enabled=counted && SetCount.Enabled && Record(Selection.Item).Managed>0;
            exampleDelivery.Visible = exampleReceipt.Visible = sampleMode;
            exampleDelivery.Enabled = counted && shownSite.Code == "100";
            exampleReceipt.Enabled = SetCount.Enabled;
        }

        internal void ToggleSample()
        {
            if (!sampleMode) { StartSample(); return; }
            ResetWatch();
            sampleMode = connected = false;
            lastSync = default(DateTime);
            waiting = new string[0];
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
            lowOnly=false; minimums.Clear();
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
            bool isSample=sampleMode;
            string erpFolder=folder,expectedSource=shownSource;
            StockDialog(prior==null?"실사 수량 등록":"다시 실사 등록",370,w=>{
                Label(w,item.Code+"  ·  "+item.Name,20,12,464,33,11,true,Ink);
                Label(w,prior==null?"불합격 수량을 제외한 사용 가능 수량을 입력하세요.":
                    "창고 + 현장 합계를 입력하세요. 현장 "+Q(prior.FieldQty)+" "+item.Unit+" 유지 · 납품 차감 기준 초기화.",
                    20,49,464,46,10,false,prior==null?Muted:Color.Firebrick);
                Label(w,"실사 수량 ("+item.Unit+")",20,103,130,30,10,true,Ink);
                var qty=new NumericUpDown{AccessibleName="실사 수량",Location=new Point(153,105),
                    Width=328,Maximum=999999999999M,DecimalPlaces=6,ThousandsSeparator=true,Increment=1};
                qty.Value=prior==null?0:Math.Max(0,Math.Min(qty.Maximum,prior.Managed));
                w.Controls.Add(qty);
                var password=Field(w,"관리자 비밀번호",155,true);
                Label(w,"수기 차감과 같은 비밀번호를 입력하세요.\n실사 후에도 불량 이력과 수기 차감 기록은 남습니다.",20,196,464,55,9,false,Muted);
                w.Shown+=(sender,e)=>{qty.Focus();qty.Select(0,qty.Text.Length);};
                Submit(w,"실사 등록",()=>{
                    decimal quantity=qty.Value;
                    string secret=password.Text;
                    if(secret.Length==0)throw new InvalidDataException("관리자 비밀번호를 입력하세요.");
                    return ()=>{
                        // Authenticate every submit before opening the ERP or updating the count baseline.
                        var result=admin.WithPassword(secret,()=>{
                            using(var db=Open(isSample,erpFolder)){
                                if(db.SourceKey!=expectedSource)
                                    throw new InvalidDataException("조회한 ERP와 연결 대상이 다릅니다. 품목을 다시 조회하세요.");
                                var store=Store(db.SourceKey);
                                var records=store.Refresh(db,item,shownSite,quantity,Warehouse.Version(prior));
                                return new CatalogPage { Minimums=store.Minimums, QualityWarning=store.QualityWarning,
                                    Counts=records,Favorites=store.Favorites.Read(records),Removed=store.Removed.Read(),
                                    Waiting=store.PendingOrders() };
                            }
                        });
                        return ()=>{
                            qualityWarning=result.QualityWarning;
                            counts=result.Counts;
                            minimums=result.Minimums;
                            waiting=result.Waiting;
                            removed=result.Removed;
                            favorites=result.Favorites;
                            RecountFavorites();
                            RefreshView(null);
                            Inform(item.Code+" · 실사 "+Q(quantity)+" 등록 · 이후 입고와 납품등록을 반영합니다.");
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
            for (int i=0; i<catalog.Count; i++)
            {
                CountRecord row = Record(catalog[i].Item);
                if (row != null && row.Last.ReadAt >= catalog[i].Erp.ReadAt)
                    catalog[i] = new ItemResult(catalog[i].Item, row.Last);
            }
            FilterList();
            int index = code == null ? 0 : items.FindIndex(r => r.Item.Id == code);
            RenderRows(index, index < 0 ? 0 : first);
        }

        private void AddDemoReceipt()
        {
            if (!sampleMode || Selection == null || shownSite.Code == "") return;
            demo.AddExampleReceipt(shownSite.Code, Selection.Item.Code);
            Synchronize(false);
        }

        private void AddDemoDelivery()
        {
            if (!sampleMode || Selection == null || shownSite.Code != "100") return;
            demo.AddDelivery(Selection.Item.Code);
            Synchronize(false);
        }

        private Label openHistoryStatus;
        private void DelayWatch()
        {
            retryClock.Restart();
            watchDelayed=true;
            if(openHistoryStatus!=null && !openHistoryStatus.IsDisposed){
                openHistoryStatus.Text="ERP 확인이 지연되어 마지막 수량을 표시합니다. 자동으로 다시 확인합니다.";
                openHistoryStatus.ForeColor=Color.Firebrick;
            }
        }
        private Action updateHistory;
        private Action<ReceiptReport> updateReceipts;
        private string receiptCode;
        private int watchGeneration;
        private bool watching,watchDelayed;
        private string appliedStamp;
        private readonly System.Diagnostics.Stopwatch qualityClock=new System.Diagnostics.Stopwatch();
        private readonly System.Diagnostics.Stopwatch fullClock=new System.Diagnostics.Stopwatch();
        private readonly System.Diagnostics.Stopwatch retryClock=new System.Diagnostics.Stopwatch();

        private void ResetWatch()
        {
            StopPhone();
            watchGeneration++;
            appliedStamp=null;
            lastSync=default(DateTime);
            fullClock.Reset();
            qualityClock.Reset();
            retryClock.Reset();
            watchDelayed=false;
        }

        private bool CanSync => !editingDeduction && !busy && (!dialogOpen || updateHistory!=null || updateReceipts!=null);
        // Only a changed stamp triggers an early refresh. No grid reset, inventory
        // file write, or full catalog request on an idle one-second tick.
        internal async Task CheckMovements()
        {
            // Let the main window take input before resuming any overdue automatic checks.
            if(fieldReturn.IsRunning && fieldReturn.ElapsedMilliseconds<5000)return;
            if(IsDisposed || watching || !CanSync || shownSource=="" ||
                shownSource!=(sampleMode?SampleCatalog.DemoSource:lastSource))return;
            if(retryClock.IsRunning && retryClock.ElapsedMilliseconds<5000)return;
            if(!fullClock.IsRunning || fullClock.ElapsedMilliseconds>=60000 || (!sampleMode && !connected)){
                Synchronize(true);
                return;
            }
            var source=shownSource;
            var path=folder;
            var demoMode=sampleMode;
            var generation=watchGeneration;
            bool qualityChanged=false;
            var previousStamp=appliedStamp;
            var warning=qualityWarning;
            var poll=counts.Count!=0 && (!qualityClock.IsRunning || qualityClock.ElapsedMilliseconds>=5000);
            watching=true;
            try{
                string stamp=await Task.Run(()=>{
                    using(var db=Open(demoMode,path)){
                        if(db.SourceKey!=source)throw new InvalidDataException("ERP 연결이 바뀌었습니다. 다시 조회하세요.");
                        var current=db.MovementStamp();
                        if(current==previousStamp && poll){
                            var store=Store(source);
                            qualityChanged=store.PollQuality(db);
                            warning=store.QualityWarning;
                        }
                        return current;
                    }
                });
                if(IsDisposed || generation!=watchGeneration || !CanSync || shownSource!=source)return;
                if(poll)qualityClock.Restart();
                if(stamp!=appliedStamp || watchDelayed || qualityChanged || warning!=qualityWarning)
                    Synchronize(true,false,stamp);
            }catch(Exception ex){
                if(IsDisposed || generation!=watchGeneration)return;
                DelayWatch();
                Inform("입고·납품 변동 확인 지연 · "+ErrorSummary(ex));
                UpdateControls();
            }finally{watching=false;}
        }

        internal void Synchronize(bool automatic, bool justLoaded = false, string detectedStamp = null)
        {
            if (!CanSync) return;
            string source = sampleMode ? SampleCatalog.DemoSource : lastSource;
            if (source == "" || shownSource != source)
            {
                if (!automatic)
                    Inform("동기화할 ERP 품목을 먼저 조회하세요.");
                return;
            }
            bool isSample = sampleMode, savedOnly = showingFavorites;
            string erpFolder = folder;

            Site site = shownSite;
            int favoritesCount=favorites.Count;
            var receiptTarget=updateReceipts;
            var detailsCode=receiptCode;
            var generation=++watchGeneration;
            string stamp=detectedStamp;
            bool failedProbe=false;
            ReceiptReport details=null;
            Run("ERP 입고와 납품등록을 확인하는 중…", () =>
            {
                using (var db = Open(isSample, erpFolder))
                {
                    if (db.SourceKey != source)
                        throw new InvalidDataException("조회한 ERP와 연결 대상이 다릅니다. 품목을 다시 조회하세요.");
                    // Sample before reconciling. A transaction committed during
                    // the refresh will still be observed on the next tick.
                    if(stamp==null){
                        try { stamp=db.MovementStamp(); }
                        catch(System.Data.SqlClient.SqlException){failedProbe=true;}
                        catch(InvalidDataException){failedProbe=true;}
                    }
                    var store = Store(source);
                    var records = store.Refresh(db);
                    var saved = store.Favorites.Read(records);
                    // Counted favorites already have a fresh ERP snapshot in records.
                    bool countedOnly=savedOnly && saved.Count==favoritesCount &&
                        saved.Keys.All(code=>records.ContainsKey(InventoryStore.Key(site.Code,code)));
                    var catalog = justLoaded || countedOnly
                        ? null : savedOnly ? FavoriteRows(db,saved) : db.Find(ItemSearch.Empty,site.Code);
                    if(receiptTarget!=null)details=db.Receipts(site.Code,detailsCode);
                    return new CatalogPage { Minimums=store.Minimums, QualityWarning=store.QualityWarning, Counts = records, Rows = catalog, Favorites = saved,
                        Removed = store.Removed.Read(), Waiting = store.PendingOrders() };
                }
            }, result =>
            {
                qualityWarning=result.QualityWarning;
                counts = result.Counts; minimums=result.Minimums;
                waiting = result.Waiting;
                removed = result.Removed;
                if (result.Favorites!=null) favorites = result.Favorites;
                RecountFavorites();
                RefreshView(result.Rows);
                lastSync = DateTime.Now;
                if(generation==watchGeneration){
                    qualityClock.Restart();
                    appliedStamp=stamp;
                    watchDelayed=failedProbe;
                    if(failedProbe)retryClock.Restart();else retryClock.Reset();
                    if(detectedStamp==null)fullClock.Restart();
                }
                if(receiptTarget!=null && receiptTarget==updateReceipts)receiptTarget(details);
                updateHistory?.Invoke();
                if (!automatic) RestartIndex();
                connected = !isSample;
                Inform("동기화 " + lastSync.ToString("HH:mm:ss") + " · 사용 품목 " + Q(favoriteCount) + "개 · "
                    + (waiting.Length > 0 ? "청구 부품 미확인 " + waiting.Length + "건 · 다음 조회 때 재확인" : isSample ? "예시 데이터" : failedProbe ? "변동 확인 지연 · 60초 전체 대조 유지" :
                        "입고·납품 1초 · 수입검사 5초 · 전체 대조 60초"));
                if(!isSample)ResumePhoneAfterSync();
            }, DelayWatch);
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

        private void Inform(string text) { status.Text = qualityWarning=="" ? text : qualityWarning+"  ·  "+text; }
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
