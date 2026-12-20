using System;
using System.Windows.Forms;
using System.Drawing;
using System.Drawing.Printing;
using System.Linq;


namespace AlphaSpecs
{
    internal class Window : Form
    {
        protected static Color Navy=Color.FromArgb(20,46,77), Teal=Color.FromArgb(0,115,109), Pale=Color.FromArgb(232,240,248);
        public Window(string title,int w,int h)
        {
            AutoScaleMode=AutoScaleMode.Dpi;
            Font=new Font(Environment.OSVersion.Platform==PlatformID.Win32NT?"Malgun Gothic":"Noto Sans CJK KR",10);
            BackColor=Color.FromArgb(247,249,252); ForeColor=Navy;Text=title;StartPosition=FormStartPosition.CenterScreen;
            ClientSize=new Size(w,h);AutoScroll=true;AutoScrollMinSize=new Size(w,h);
            MaximizeBox=false;FormBorderStyle=FormBorderStyle.FixedSingle;
        }
        protected T Put<T>(T item,int x,int y,int w,int h) where T:Control
        {
            item.SetBounds(x,y,w,h);Controls.Add(item);return item;
        }
        protected Label Caption(string str,int x,int y,int w,int h,bool bold=false)
        {
            var l=Put(new Label{Text=str,TextAlign=ContentAlignment.MiddleLeft,AutoEllipsis=true},x,y,w,h);
            if(bold)l.Font=new Font(Font,FontStyle.Bold);return l;
        }
        protected Button Btn(string str,int x,int y,int w,Action action,bool accent=false)
        {
            var b=Put(new Button{Text=str,BackColor=accent?Teal:Pale,ForeColor=accent?Color.White:Navy,
                FlatStyle=FlatStyle.Flat,Cursor=Cursors.Hand},x,y,w,36);
            b.FlatAppearance.BorderSize=0;b.Click+=(s,e)=>action();return b;
        }
        protected void Banner(string title,int w)
        {
            var l=Caption("   "+title,0,0,w,50,true);
            l.BackColor=Navy;l.ForeColor=Color.White;l.Font=new Font(Font.FontFamily,13,FontStyle.Bold);
        }
        protected void Warn(string msg){MessageBox.Show(this,msg,Text,MessageBoxButtons.OK,MessageBoxIcon.Warning);}
        protected override void OnShown(EventArgs e){
            base.OnShown(e);
            var area=Screen.FromControl(this).WorkingArea;
            if(Height>area.Height||Width>area.Width){Size=new Size(Math.Min(Width,area.Width),Math.Min(Height,area.Height));CenterToScreen();}
        }
    }

    internal sealed class Preview : Window
    {
        internal readonly ComboBox reports;
        readonly PictureBox image;
        readonly Panel panel;
        readonly Label pageLabel;
        readonly Button back,next;
        readonly InspectionDocument doc;
        int page;
        bool zoom;
        public Preview(InspectionDocument document,bool allowPrint=true):base("공정검사성적서 미리보기   ·   A4 세로   ·   흑백",854,736)
        {
            doc=document;
            doc.Prepare();
            bool batch=doc.ReportCount>1;
            if(batch)Text="체크 미리보기   ·   로봇 "+doc.ReportCount+"건   ·   총 "+doc.PageCount+"쪽   ·   A4 세로   ·   흑백";
            back=Btn("이전",14,11,59,()=>Render(page-1));
            pageLabel=Caption("",76,11,110,36,true);
            pageLabel.TextAlign=ContentAlignment.MiddleCenter;
            next=Btn("다음",189,11,59,()=>Render(page+1));
            Btn("확대 / 맞춤",256,11,100,()=>{zoom=!zoom;ResizePreview();});
            reports=Put(new ComboBox{DropDownStyle=ComboBoxStyle.DropDownList,DropDownWidth=470,
                MaxDropDownItems=16,Visible=batch},365,17,260,30);
            reports.BeginUpdate();
            for(int i=0;i<doc.ReportCount;i++)reports.Items.Add(doc.ReportLabel(i));
            reports.EndUpdate();
            reports.SelectedIndexChanged+=(sender,e)=>{
                if(reports.SelectedIndex>=0&&reports.SelectedIndex!=doc.ReportIndex(page))
                    Render(doc.FirstPage(reports.SelectedIndex));
            };
            Btn("닫기",635,11,68,()=>Close());
            if(allowPrint)Btn(batch?"체크 인쇄 ("+doc.ReportCount+"건)":"인쇄",711,11,130,()=>{
                try{PrintPages(this,doc);}catch(Exception ex){Warn(ex.Message);}
            },true);
            panel=Put(new Panel{AutoScroll=true,BackColor=Color.FromArgb(215,223,232)},0,57,854,679);
            image=new PictureBox{SizeMode=PictureBoxSizeMode.Zoom};
            panel.Controls.Add(image);Render(0);
        }
        void Render(int index)
        {
            Bitmap bitmap=new Bitmap(1191,1684);bitmap.SetResolution(144,144);
            try{using(var g=Graphics.FromImage(bitmap)){g.Clear(Color.White);doc.ShowPage(g,index);}}
            catch{bitmap.Dispose();throw;}
            page=index;reports.SelectedIndex=doc.ReportIndex(page);
            pageLabel.Text=(page+1)+" / "+doc.PageCount+" 쪽";back.Enabled=page>0;next.Enabled=page+1<doc.PageCount;
            var old=image.Image;image.Image=bitmap;if(old!=null)old.Dispose();
            ResizePreview();
        }
        void ResizePreview(){
            panel.AutoScrollPosition=Point.Empty;
            int h=zoom?1130:panel.Height-18;
            image.Size=new Size((int)(h*210.0/297),h);
            image.Location=new Point(Math.Max(0,(panel.Width-image.Width-18)/2),8);
        }
        internal static void PrintPages(IWin32Window owner,InspectionDocument print){
            print.DefaultPageSettings.Color=false;
            if(print.ReportCount>1 && print.PrinterSettings.IsValid && print.PrinterSettings.CanDuplex)
                print.PrinterSettings.Duplex=Duplex.Simplex;
            using(var dialog=new PrintDialog{Document=print,UseEXDialog=true,AllowSelection=false,AllowSomePages=false}){
                if(dialog.ShowDialog(owner)!=DialogResult.OK)return;
                if(!print.PrinterSettings.IsValid)throw new InvalidOperationException("사용할 프린터를 확인하세요.");
                var paper=print.PrinterSettings.PaperSizes.Cast<PaperSize>().FirstOrDefault(x=>x.Kind==PaperKind.A4);
                if(paper==null)throw new InvalidOperationException("선택한 프린터에서 A4 용지를 찾을 수 없습니다.");
                print.DefaultPageSettings.PaperSize=paper;print.DefaultPageSettings.Landscape=false;
                print.DefaultPageSettings.Color=false;
                print.Print();
            }
        }
        protected override void Dispose(bool disposing){
            if(disposing){if(image!=null&&image.Image!=null){image.Image.Dispose();image.Image=null;}}
            base.Dispose(disposing);
        }
    }
}
