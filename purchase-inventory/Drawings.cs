using System;
using System.Drawing;
using System.Drawing.Imaging;
using System.Drawing.Printing;
using System.Drawing.Drawing2D;
using System.IO;
using System.Linq;
using System.Text.RegularExpressions;
using System.Threading;
using System.Threading.Tasks;
using System.Windows.Forms;

namespace PurchaseInventory
{
    internal sealed class DrawingPage : IDisposable
    {
        internal readonly Bitmap Picture;
        internal readonly int Index, Total;
        internal DrawingPage(Bitmap picture,int index=0,int total=1)
        {
            Picture=picture; Index=index; Total=total;
        }
        public void Dispose() { Picture.Dispose(); }
    }

    internal static class DrawingFiles
    {
        internal const string UploadName="도면폴더";
        internal static string UploadRoot => Path.Combine(Application.StartupPath,UploadName);
        internal static void CarryUploads(string current,string stage)
        {
            if(!Directory.Exists(current))return;
            var dest=Path.Combine(stage,UploadName);
            foreach(var path in Directory.EnumerateFiles(current)){
                if(!Supported(Path.GetExtension(path)) || (File.GetAttributes(path)&FileAttributes.ReparsePoint)!=0)continue;
                Directory.CreateDirectory(dest);
                File.Copy(path,Path.Combine(dest,Path.GetFileName(path)),false);
            }
        }
        internal const string Pattern="*.pdf;*.png;*.jpg;*.jpeg;*.bmp;*.tif;*.tiff";
        private static readonly string[] Extensions=Pattern.Split(';').Select(p=>p.Substring(1)).ToArray();

        internal static string Stem(string code)
        {
            // Strip slashes only for the filename, then validate the resulting Windows stem.
            code=code?.Replace("/","");
            if (String.IsNullOrWhiteSpace(code) || code.Contains("／") ||
                Regex.IsMatch(code,@"[\x00-\x1f<>:""\\|?*]|^(?:CON|PRN|AUX|NUL|COM[1-9]|LPT[1-9])(?:\.|$)",RegexOptions.IgnoreCase) ||
                code=="." || code=="..")
                throw new InvalidDataException("Windows 파일명으로 사용할 수 없는 품번입니다.");
            return code;
        }

        // v0.10 used a full-width slash. Read old names without renaming files on shared drives.
        internal static string FileStem(string path) =>
            Path.GetFileNameWithoutExtension(path).Replace('／',',');

        internal static string LegacyStem(string code) => code.Replace('/',',');

        internal static bool Matches(string path,string code)
        {
            if (!Supported(Path.GetExtension(path))) return false;
            var name=FileStem(path);
            return String.Equals(name,Stem(code),StringComparison.OrdinalIgnoreCase) ||
                (code.Contains("/") && String.Equals(name,LegacyStem(code),StringComparison.OrdinalIgnoreCase));
        }

        internal static bool Supported(string extension) =>
            Extensions.Contains(extension,StringComparer.OrdinalIgnoreCase);

        internal static string Find(string folder,string code,bool allowLegacy=true)
        {
            var index=DrawingIndex.Scan(folder,CancellationToken.None);
            if (index.Skipped>0 && index.Files==0) throw new InvalidDataException("도면 폴더 접근 권한을 확인하세요.");
            return index.Lookup(code,allowLegacy);
        }

        internal static byte[] Read(string path)
        {
            using (var f=new FileStream(path,FileMode.Open,FileAccess.Read,FileShare.Read|FileShare.Delete))
            {
                if (f.Length==0 || f.Length>128L*1024*1024) throw new InvalidDataException("빈 파일이거나 128MB를 초과한 도면입니다.");
                var data=new byte[(int)f.Length];
                int offset=0;
                while (offset<data.Length)
                {
                    int n=f.Read(data,offset,data.Length-offset);
                    if(n==0) throw new EndOfStreamException();
                    offset+=n;
                }
                return data;
            }
        }

        internal static DrawingPage Decode(string path,byte[] data,int index)
        {
            if (Path.GetExtension(path).Equals(".pdf",StringComparison.OrdinalIgnoreCase))
            {
                if (System.Text.Encoding.ASCII.GetString(data,0,Math.Min(1024,data.Length)).IndexOf("%PDF-",StringComparison.Ordinal)<0)
                    throw new InvalidDataException("올바른 PDF 파일이 아닙니다.");
                return WindowsPdf.Render(data,index);
            }
            using(var stream=new MemoryStream(data,false))
            using(var image=Image.FromStream(stream,true,true))
            {
                Guid fmt=image.RawFormat.Guid;
                if (fmt!=ImageFormat.Jpeg.Guid && fmt!=ImageFormat.Png.Guid && fmt!=ImageFormat.Bmp.Guid && fmt!=ImageFormat.Tiff.Guid)
                    throw new InvalidDataException("이미지 형식을 확인하세요.");
                if ((long)image.Width*image.Height>100000000) throw new InvalidDataException("도면 이미지 해상도가 너무 큽니다.");
                double scale=Math.Min(1,4000.0/Math.Max(image.Width,image.Height));
                return new DrawingPage(new Bitmap(image,Math.Max(1,(int)(image.Width*scale)),Math.Max(1,(int)(image.Height*scale))));
            }
        }

        internal static void Import(string source,string folder,string code,string confirmedTarget,bool usePartNumber=false)
        {
            if (!Supported(Path.GetExtension(source))) throw new InvalidDataException("PDF 또는 지원하는 이미지 파일을 선택하세요.");
            var stem=Stem(code);
            if (!usePartNumber && !Matches(source,code)) throw new InvalidDataException("파일명이 품번과 일치해야 합니다.\n예) "+Stem(code)+".pdf");
            var bytes=Read(source);
            using (Decode(source,bytes,0)) { }
            Directory.CreateDirectory(folder);
            var existing=usePartNumber ? DrawingIndex.Scan(folder,CancellationToken.None,true).Lookup(code,false)
                                       : Find(folder,code,allowLegacy:false);
            string target=existing??Path.Combine(folder,stem+Path.GetExtension(source));
            if (String.Equals(Path.GetFullPath(source),Path.GetFullPath(target),StringComparison.OrdinalIgnoreCase)) return;
            if (existing!=null && !String.Equals(existing,confirmedTarget,StringComparison.OrdinalIgnoreCase))
                throw new InvalidDataException("기존 도면을 확인한 후 다시 시도하세요.");
            if (!String.Equals(Path.GetExtension(source),Path.GetExtension(target),StringComparison.OrdinalIgnoreCase))
                throw new InvalidDataException("다른 형식의 도면이 있습니다. 기존 파일을 먼저 옮겨 주세요.");
            string tmp=Path.Combine(Path.GetDirectoryName(target),Guid.NewGuid().ToString("N")+".tmp");
            try
            {
                File.WriteAllBytes(tmp,bytes);
                if (existing==null) File.Move(tmp,target);
                else File.Replace(tmp,target,null);
            }
            finally { if (File.Exists(tmp)) File.Delete(tmp); }
        }
    }

    internal sealed partial class MainForm
    {
        private Panel drawingBox;
        private Label drawingTitle, drawingHint, drawingPages;
        internal PictureBox DrawingPreview;
        private Button drawFolder, drawUpload, drawOpen, drawPrev, drawNext;
        private readonly ToolTip drawTip=new ToolTip();
        private readonly SemaphoreSlim renderGate=new SemaphoreSlim(1,1);
        private int drawSerial, currentPage, pageCount;
        private string drawCode="", drawLocation="", chosenFolder="", sampleLocation="";
        private bool drawLoading;
        private string DirectFolder => sampleMode ? null : DrawingFiles.UploadRoot;
        private string DrawingLocation => sampleMode ?
            (sampleLocation!="" ? sampleLocation : Path.Combine(demoFolder,"drawings")) :
            (chosenFolder!="" ? chosenFolder : Path.Combine(home,"stock-"+shownSource,"drawings-100"));

        private void SetupDrawings()
        {
            try
            {
                var pref=Preference("drawing-folder.txt");
                if (File.Exists(pref)) chosenFolder=File.ReadAllText(pref).Trim();
            }
            catch (IOException) { }
            catch (UnauthorizedAccessException) { }
            drawingBox=new Panel { BackColor=Color.White, BorderStyle=BorderStyle.FixedSingle };
            layout.Controls.Add(drawingBox);
            drawingTitle=Label(drawingBox,"도면",10,2,260,30,10,true,Navy);
            drawingPages=Label(drawingBox,"",0,3,66,28,9,true,Teal);
            drawingPages.TextAlign=ContentAlignment.MiddleCenter;
            drawPrev=Btn(drawingBox,"◀",0,3,32,()=>DisplayDrawing(currentPage-1,true));
            drawNext=Btn(drawingBox,"▶",0,3,32,()=>DisplayDrawing(currentPage+1,true));
            drawPrev.Height=drawNext.Height=27;
            DrawingPreview=new PictureBox { BackColor=Color.White, SizeMode=PictureBoxSizeMode.Zoom, Cursor=Cursors.Hand };
            drawingBox.Controls.Add(DrawingPreview);
            DrawingPreview.Click+=(s,e)=>ZoomDrawing();
            drawingHint=Label(drawingBox,"품번을 선택하면 도면이 표시됩니다.",0,0,310,100,10,false,Muted);
            drawingHint.TextAlign=ContentAlignment.MiddleCenter;
            drawingHint.BringToFront();
            drawFolder=Btn(drawingBox,"도면 폴더 지정",0,0,130,ChooseDrawingFolder);
            drawUpload=Btn(drawingBox,"도면 업로드",0,0,118,UploadDrawing);
            drawOpen=Btn(drawingBox,"인쇄",0,0,98,ZoomDrawing,true);
            drawTip.SetToolTip(drawOpen,"도면을 크게 보고 현재 페이지를 인쇄합니다.");
            SetupIndex();
            layout.SizeChanged+=(s,e)=>ResizeDrawings();
            Grid.SizeChanged+=(s,e)=>ResizeDrawings();
            ResizeDrawings();
        }

        private void FitInventoryColumns()
        {
            // Reserve space for a vertical scrollbar even when only a few items are shown.
            int available=Grid.ClientSize.Width-Grid.Columns[MarkColumn].Width
                -SystemInformation.VerticalScrollBarWidth-2;
            int minWidth=Grid.Columns.Cast<DataGridViewColumn>().Skip(1).Sum(c=>c.MinimumWidth);
            int extra=Math.Max(0,available-minWidth);
            int target(int column,int share) => Grid.Columns[column].MinimumWidth+extra*share/100;
            Grid.Columns[1].Width=target(1,43);
            Grid.Columns[WarehouseColumn].Width=target(WarehouseColumn,7);
            Grid.Columns[FieldColumn].Width=target(FieldColumn,7);
            Grid.Columns[ActualColumn].Width=target(ActualColumn,7);
            Grid.Columns[MinimumColumn].Width=target(MinimumColumn,9);
        }

        private bool fittingDrawing;
        private void ResizeDrawings()
        {
            if (fittingDrawing || layout.ClientSize.Width<200) return;
            fittingDrawing=true;
            try
            {
                int gap=Math.Max(8,Grid.Top/12);
                int w=layout.ClientSize.Width-Grid.Left;
                // Keep the drawing actions usable, giving the stock grid priority on small screens.
                int scale=Math.Max(140,Grid.Top);
                int right=Math.Min(w*40/100,Math.Max(350*scale/140,w-gap-760*scale/140));
                Grid.Width=w-right-gap;
                FitInventoryColumns();
                drawingBox.SetBounds(Grid.Right+gap,Grid.Top,right,Grid.Height);
                int inner=drawingBox.ClientSize.Width, bottom=drawingBox.ClientSize.Height-drawUpload.Height-6;
                int unit=(inner-26)/3;
                drawFolder.SetBounds(7,bottom,unit+8,drawUpload.Height);
                drawUpload.SetBounds(drawFolder.Right+6,bottom,unit+4,drawUpload.Height);
                drawOpen.SetBounds(drawUpload.Right+6,bottom,unit-12,drawUpload.Height);
                drawNext.Left=inner-drawNext.Width-6;
                drawingPages.Left=drawNext.Left-drawingPages.Width;
                drawPrev.Left=drawingPages.Left-drawPrev.Width;
                indexLabel.Left=inner-indexLabel.Width-10;
                indexLabel.Visible=pageCount<=1;
                drawingTitle.Width=(pageCount>1 ? drawPrev.Left : indexLabel.Left)-16;
                DrawingPreview.SetBounds(6,drawingTitle.Bottom+1,inner-12,Math.Max(10,bottom-drawingTitle.Bottom-7));
                drawingHint.Bounds=DrawingPreview.Bounds;
            }
            finally { fittingDrawing=false; }
        }

        private void DrawingControls()
        {
            bool valid=!busy && Selection!=null && (sampleMode==(shownSource==SampleCatalog.DemoSource));
            drawFolder.Enabled=!busy;
            drawUpload.Enabled=valid;
            drawOpen.Enabled=valid && DrawingPreview.Image!=null && !drawLoading;
            drawPrev.Visible=drawNext.Visible=drawingPages.Visible=pageCount>1;
            drawPrev.Enabled=drawOpen.Enabled && currentPage>0;
            drawNext.Enabled=drawOpen.Enabled && currentPage+1<pageCount;
            drawingPages.Text=(currentPage+1)+" / "+pageCount;
            ResizeDrawings();
        }

        private void ClearPreview()
        {
            var old=DrawingPreview.Image;
            DrawingPreview.Image=null;
            if (old!=null) old.Dispose();
            pageCount=0;
        }

        private void CloseDrawings()
        {
            ++drawSerial;
            indexTimer.Dispose();
            StopIndex();
            ClearPreview();
            drawTip.Dispose();
        }

        private static string DrawingError(Exception ex)
        {
            if (ex is InvalidDataException) return ex.Message;
            if (ex is IOException || ex is UnauthorizedAccessException) return "도면 폴더와 파일 접근 권한을 확인하세요.";
            return "도면을 열 수 없습니다.\n파일 형식, 손상 또는 PDF 암호를 확인하세요.";
        }

        private async void DisplayDrawing(int page=0,bool force=false)
        {
            if (drawingBox==null || IsDisposed || Disposing) return;
            string code=Selection?.Item.Code??"";
            string folder=DrawingLocation;
            if (indexedFolder!=folder) StartIndex(folder);
            var lookup=indexTask;
            if (!force && code==drawCode && folder==drawLocation) return;
            int serial=++drawSerial;
            drawCode=code;
            drawLocation=folder;
            drawTip.SetToolTip(drawFolder,folder);
            drawTip.SetToolTip(drawUpload,"직접 업로드 저장 위치\n"+(DirectFolder??folder));
            drawTip.SetToolTip(drawingTitle,code);
            currentPage=Math.Max(0,page);
            ClearPreview();
            drawingTitle.Text=code=="" ? "도면" : "도면   ·   "+code;
            drawingHint.Visible=true;
            drawLoading=code!="";
            drawingHint.Text=drawLoading ? "도면을 찾고 있습니다…" : "품번을 선택하면 도면이 표시됩니다.";
            DrawingControls();
            if (!drawLoading) return;
            try
            {
                await Task.Delay(100);
                if (serial!=drawSerial) return;
                var map=await lookup;
                if (serial!=drawSerial) return;
                await renderGate.WaitAsync();
                DrawingPage rendered;
                try
                {
                    if (serial!=drawSerial) return;
                    int requested=currentPage;
                    rendered=await Task.Run(()=>{
                        string path=map.Lookup(code);
                        if (path==null) return null;
                        byte[] bytes=DrawingFiles.Read(path);
                        return DrawingFiles.Decode(path,bytes,requested);
                    });
                }
                finally { renderGate.Release(); }
                if (serial!=drawSerial || IsDisposed || Disposing) { rendered?.Dispose(); return; }
                if (rendered==null)
                {
                    drawingHint.Text="일치하는 도면이 없습니다.\n"+DrawingFiles.Stem(code)+".pdf 또는 같은 이름의 이미지";
                    return;
                }
                DrawingPreview.Image=rendered.Picture;
                currentPage=rendered.Index; pageCount=rendered.Total;
                drawingHint.Visible=false;
            }
            catch(Exception ex)
            {
                if (serial==drawSerial && !IsDisposed) drawingHint.Text=DrawingError(ex);
            }
            finally
            {
                if (serial==drawSerial && !IsDisposed)
                {
                    drawLoading=false;
                    DrawingControls();
                }
            }
        }

        internal void SetDrawingFolder(string path)
        {
            string full=Path.GetFullPath(path);
            if (!Directory.Exists(full)) throw new DirectoryNotFoundException();
            if (sampleMode) sampleLocation=full;
            else
            {
                Directory.CreateDirectory(home);
                File.WriteAllText(Preference("drawing-folder.txt"),full);
                chosenFolder=full;
            }
            RestartIndex();
        }

        private void ChooseDrawingFolder()
        {
            using(var picker=new FolderBrowserDialog { Description="도면 상위 폴더를 지정하세요. 모든 하위 폴더의 PDF와 이미지를 품번별로 연결합니다.",SelectedPath=DrawingLocation })
            {
                if (ShowModal(picker)!=DialogResult.OK) return;
                try
                {
                    SetDrawingFolder(picker.SelectedPath);
                    Inform("도면 자동 연결 · 하위 폴더 포함  ·  "+DrawingLocation);
                }
                catch(Exception ex) { Inform(DrawingError(ex)); }
            }
        }

        private void UploadDrawing()
        {
            if (!drawUpload.Enabled || Selection==null) return;
            string code=Selection.Item.Code, folder=DirectFolder??DrawingLocation;
            string source;
            using(var picker=new OpenFileDialog { Title="도면 업로드  ·  "+code+" 품번으로 복사",Filter="PDF 또는 이미지|"+DrawingFiles.Pattern,CheckFileExists=true })
            {
                if (ShowModal(picker)!=DialogResult.OK) return;
                source=picker.FileName;
            }
            Run("도면을 확인하는 중…",()=>{
                try
                {
                    string existing=DrawingIndex.Scan(folder,CancellationToken.None,true).Lookup(code,false);
                    if (existing!=null && !String.Equals(source,existing,StringComparison.OrdinalIgnoreCase))
                    {
                        if (!String.Equals(Path.GetExtension(source),Path.GetExtension(existing),StringComparison.OrdinalIgnoreCase))
                            throw new InvalidDataException("다른 형식의 도면이 있습니다. 기존 파일을 먼저 옮겨 주세요.");
                        bool replace=(bool)Invoke(new Func<bool>(()=>MessageBox.Show(this,
                            "선택한 파일로 기존 도면을 교체할까요?\n품번  "+code+"\n선택 파일  "+Path.GetFileName(source)+"\n기존 도면  "+existing,"도면 교체",MessageBoxButtons.YesNo,
                            MessageBoxIcon.Question,MessageBoxDefaultButton.Button2)==DialogResult.Yes));
                        if (!replace) return false;
                    }
                    DrawingFiles.Import(source,folder,code,existing,usePartNumber:true);
                    return true;
                }
                catch(Exception ex) { throw new InvalidDataException(DrawingError(ex)); }
            },done=>{
                if (done) RestartIndex();
                Inform(done ? "도면 등록 완료  ·  "+DrawingFiles.Stem(code)+Path.GetExtension(source)+"  ·  "+folder : "도면 교체를 취소했습니다.");
            });
        }

        // The preview is already rasterized. Discard only outer blank rows and columns,
        // and keep every visible mark including the drawing border and title block.
        internal static Rectangle DrawingBounds(Bitmap page)
        {
            var full=new Rectangle(Point.Empty,page.Size);
            int left=full.Width,top=full.Height,right=-1,bottom=-1;
            var data=page.LockBits(full,ImageLockMode.ReadOnly,PixelFormat.Format32bppArgb);
            try
            {
                int[] row=new int[page.Width];
                for(int y=0;y<full.Height;y++)
                {
                    System.Runtime.InteropServices.Marshal.Copy(IntPtr.Add(data.Scan0,y*data.Stride),row,0,row.Length);
                    int start=0,end=row.Length-1;
                    while(start<=end && BlankPixel(row[start])) start++;
                    if(start>end) continue;
                    while(end>start && BlankPixel(row[end])) end--;
                    left=Math.Min(left,start);
                    right=Math.Max(right,end);
                    top=Math.Min(top,y);
                    bottom=y;
                }
            }
            finally { page.UnlockBits(data); }
            if(right<left) return full;
            return Rectangle.FromLTRB(Math.Max(0,left-2),Math.Max(0,top-2),
                Math.Min(full.Width,right+3),Math.Min(full.Height,bottom+3));
        }
        private static bool BlankPixel(int argb)
        {
            return (argb>>24)==0 || (argb & 0x00fcfcfc)==0x00fcfcfc;
        }

        internal static RectangleF FitDrawing(Size picture, SizeF printable)
        {
            if (picture.Width<=0 || picture.Height<=0 || printable.Width<=0 || printable.Height<=0)
                throw new InvalidOperationException("프린터의 인쇄 가능 영역과 용지 크기를 확인하세요.");
            float scale=Math.Min(printable.Width/picture.Width,printable.Height/picture.Height);
            float w=picture.Width*scale, h=picture.Height*scale;
            return new RectangleF((printable.Width-w)/2,(printable.Height-h)/2,w,h);
        }

        internal static void PaintDrawing(Graphics graphics,Image picture,Rectangle source,SizeF printable)
        {
            var target=FitDrawing(source.Size,printable);
            graphics.InterpolationMode=InterpolationMode.HighQualityBicubic;
            graphics.PixelOffsetMode=PixelOffsetMode.HighQuality;
            graphics.DrawImage(picture,target,source,GraphicsUnit.Pixel);
        }

        internal static SizeF OrientedArea(SizeF area,bool landscape)
        {
            // Some drivers return the unrotated hardware area even in landscape.
            return (area.Width>area.Height)==landscape ? area : new SizeF(area.Height,area.Width);
        }

        private static void SetupPaper(PageSettings page,PrinterSettings printer,bool landscape)
        {
            var a4=printer.PaperSizes.Cast<PaperSize>().FirstOrDefault(p=>p.Kind==PaperKind.A4);
            if(a4!=null) page.PaperSize=a4;
            page.Landscape=landscape;
            page.Margins=new Margins(0,0,0,0);
        }

        internal Func<Form,PrintDocument,bool,bool> ConfirmPrint=(owner,document,landscape)=>{
            if(document.PrinterSettings.IsValid)
                SetupPaper(document.DefaultPageSettings,document.PrinterSettings,landscape);
            using(var dialog=new PrintDialog { Document=document, UseEXDialog=true,
                AllowSelection=false, AllowSomePages=false, AllowCurrentPage=false })
                return dialog.ShowDialog(owner)==DialogResult.OK;
        };

        private void PrintDrawing(Form owner,Bitmap picture,string name)
        {
            try
            {
                using(var document=new PrintDocument { DocumentName=name, OriginAtMargins=false })
                {
                    var source=DrawingBounds(picture);
                    bool landscape=source.Width>source.Height;
                    if(!ConfirmPrint(owner,document,landscape)) return;
                    // Apply to the printer actually chosen, even when different from the default.
                    SetupPaper(document.DefaultPageSettings,document.PrinterSettings,landscape);
                    document.PrintPage+=(sender,e)=>{
                        var area=OrientedArea(e.PageSettings.PrintableArea.Size,e.PageSettings.Landscape);
                        e.Graphics.PageUnit=GraphicsUnit.Display;
                        PaintDrawing(e.Graphics,picture,source,area);
                        e.HasMorePages=false;
                    };
                    document.Print();
                }
            }
            catch(Exception ex)
            {
                MessageBox.Show(owner,"도면을 인쇄할 수 없습니다. 프린터와 용지 설정을 확인하세요.\n"+ex.Message,
                    "도면 인쇄",MessageBoxButtons.OK,MessageBoxIcon.Warning);
            }
        }

        private void ZoomDrawing()
        {
            if (!drawOpen.Enabled || DrawingPreview.Image==null) return;
            dialogOpen=true;
            try
            {
                // Freeze the displayed page and its identity even if the watched folder changes.
                string name=drawCode+"   ·   "+(currentPage+1)+" / "+pageCount;
                using(var window=new Form { Text="도면 인쇄  ·  "+name,StartPosition=FormStartPosition.CenterParent,
                    Size=this.Size,WindowState=FormWindowState.Maximized,MinimumSize=new Size(610,400),KeyPreview=true,BackColor=Canvas,Font=this.Font })
                using(var copy=new Bitmap(DrawingPreview.Image))
                {
                    var bar=new Panel { Dock=DockStyle.Top,Height=48,BackColor=Navy };
                    var area=new Panel { Dock=DockStyle.Fill,AutoScroll=true };
                    var view=new PictureBox { Image=copy, SizeMode=PictureBoxSizeMode.Zoom,BackColor=Color.White };
                    area.Controls.Add(view);
                    window.Controls.Add(area); window.Controls.Add(bar);
                    double factor=1;
                    Action<double> zoom=n=>{
                        factor=Math.Max(1,Math.Min(n,12));
                        area.AutoScrollPosition=Point.Empty;
                        double scale=Math.Min((area.Width-20.0)/copy.Width,(area.Height-20.0)/copy.Height)*factor;
                        int w=Math.Max(1,(int)(copy.Width*scale)),h=Math.Max(1,(int)(copy.Height*scale));
                        view.SetBounds(Math.Max(0,(area.Width-w)/2),Math.Max(0,(area.Height-h)/2),w,h);
                    };
                    Btn(bar,"화면 맞춤",10,6,98,()=>zoom(1));
                    Btn(bar,"확대 ＋",116,6,86,()=>zoom(factor*1.5));
                    Btn(bar,"축소 −",210,6,86,()=>zoom(factor/1.5));
                    var print=Btn(bar,"인쇄",304,6,94,()=>PrintDrawing(window,copy,name),true);
                    Btn(bar,"닫기",406,6,76,()=>window.Close());
                    var title=Label(bar,name+"   ·   A4 한 장에 맞춤",497,6,Math.Max(1,bar.ClientSize.Width-505),35,10,true,Color.White);
                    bar.Resize+=(s,e)=>title.Width=Math.Max(1,bar.ClientSize.Width-title.Left-8);
                    window.KeyDown+=(s,e)=>{
                        if(e.KeyCode==Keys.Escape) window.Close();
                        if(e.Control && e.KeyCode==Keys.P) { e.SuppressKeyPress=true; print.PerformClick(); }
                    };
                    area.Resize+=(s,e)=>zoom(factor);
                    window.Shown+=(s,e)=>zoom(1);
                    window.ShowDialog(this);
                }
            }
            finally { dialogOpen=false; }
        }
    }
}
