using System;
using System.Drawing;
using System.IO;
using System.Linq;
using System.Collections.Generic;
using System.Windows.Forms;
namespace AlphaClaims {
static class Checks{
 static void Check(bool condition,string msg){if(!condition)throw new Exception(msg);Console.WriteLine("PASS "+msg);}
 static Line L(string date,string id,decimal qty,string unit="EA")=>new Line{Day=DateTime.Parse(date),Request=id,Seq="001",Order="0012",Code="00123",Name="=1+2",Unit=unit,Qty=qty,Type="10"};
 [STAThread] static void Main(){
    var f=new Filter{Start=new DateTime(2025,1,1),End=new DateTime(2025,12,31),Demo=true};
    var data=new List<Line>{L("2024-02-29","A",4),L("2025-01-01","B",2),L("2025-12-31","C",5.5m),L("2025-06-01","D",-1),L("2026-01-01","E",5),L("2025-02-05","F",1,"M")};
    var ps=Part.Summarize(f,data);var p=ps.First();
    Check(ps.Count==2&&p.Total==6.5m&&p.Prior==4&&p.Months.Count==12&&p.Months[1].Qty==0&&p.Months.Sum(x=>x.Qty)==p.Total,"boundary, units, leap year, negative and fractional");
    var rolling=new Filter{Start=new DateTime(2024,12,31),End=new DateTime(2025,12,30)};
    Check(Part.Summarize(rolling,data)[0].Divisor==12,"rolling twelve months");
    Workbook.Save("build/edge.xlsx",f,ps,p);
    data.Add(data[0]);bool rejected=false;try{Part.Summarize(f,data);}catch(InvalidDataException){rejected=true;}
    Check(rejected,"duplicate refusal");
    Application.EnableVisualStyles();
    using(var w=new Dashboard()){
        w.Shown+=async(o,e)=>{
          try{
            w.start.Value=f.Start;w.end.Value=f.End;
            await w.LoadData(true);
            Check(w.parts.Count==7&&w.rank.RowCount==7,"ranking");
            w.rank.CurrentCell=w.rank[1,2];Application.DoEvents();
            Check(w.selected==w.parts[2]&&w.month.RowCount==12&&w.detail.RowCount==w.selected.Lines.Length,"selection");
            w.code.Text="SGM7J";w.exact.Checked=false;w.name.Text="서보";await w.LoadData(true);
            Check(w.parts.Count==2,"partial search");
            w.code.Text="SGM7J-01A7A21";w.exact.Checked=true;await w.LoadData(true);
            Check(w.parts.Count==1&&w.selected.Total==w.selected.Lines.Sum(l=>l.Qty),"exact and total");
            Workbook.Save("build/sample.xlsx",f,w.parts,w.selected);
            w.code.Text="";w.name.Text="";await w.LoadData(true);
            w.rank.CurrentCell=w.rank[1,0];Application.DoEvents();
            using(var b=new Bitmap(w.Width,w.Height)){w.DrawToBitmap(b,w.ClientRectangle);b.Save("build/ui.png");}
            w.code.Text="NULLITEM";await w.LoadData(true);Check(w.parts.Count==0&&w.selected==null,"clear stale data");
            w.start.Value=f.End.AddDays(5);await w.LoadData(true);Check(w.parts.Count==0,"invalid dates");
          }catch(Exception ex){Console.WriteLine(ex);Environment.ExitCode=1;}finally{w.Close();}
        };
        Application.Run(w);
    }
 }
}}
