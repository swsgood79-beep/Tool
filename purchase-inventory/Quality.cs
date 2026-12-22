using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Xml;

namespace PurchaseInventory
{
    internal sealed class Inspection
    {
        internal string Name="";
        internal string ItemId=>Item.Identity(Code,Name);
        internal string Code="", Day="", Number="", Seq="", Date="", Supplier="", Decision="", Type="", Reason="", Action="", Inspector="";
        internal decimal Received, Bad;
        internal string Key => Day+"\t"+Number+"\t"+Seq;
        internal bool Same(Inspection other) => Decision==other.Decision && Bad==other.Bad && Received==other.Received &&
            Date==other.Date && Type==other.Type && Reason==other.Reason && Action==other.Action && Supplier==other.Supplier && Inspector==other.Inspector;
        internal Inspection Copy() => (Inspection)MemberwiseClone();
    }

    internal sealed class QualityEvent
    {
        internal Inspection Row;
        internal DateTime Seen;
        internal decimal Held, Delta;
        internal string Label;
    }

    internal sealed class QualityLedger
    {
        internal readonly List<QualityEvent> Events=new List<QualityEvent>();
        private readonly Dictionary<string,QualityEvent> last=new Dictionary<string,QualityEvent>();
        private decimal baseline;
        internal decimal Held {get; private set;}
        internal decimal Adjustment => baseline-Held;
        internal bool Ready;
        // v0.20 could mark an item ready while its verdict was still unknown.
        private bool readDecisions;
        internal bool Pending => last.Values.Any(x=>x.Label=="판정 확인 필요");
        internal IEnumerable<Inspection> Follow => last.Values.Select(x=>x.Row);
        internal IEnumerable<Inspection> Open => last.Values.Where(x=>x.Held>0).Select(x=>x.Row);
        private void Add(QualityEvent e)
        {
            last.TryGetValue(e.Row.Key,out var previous);
            Held+=e.Held-(previous?.Held??0);
            last[e.Row.Key]=e;
            Events.Add(e);
        }
        internal int Apply(IEnumerable<Inspection> input,DateTime now,DateTime countTime,bool recount)
        {
            int warnings=0;
            var seen=new HashSet<string>();
            foreach(var group in input.GroupBy(x=>x.Key)){
                var row=group.First();
                seen.Add(group.Key);
                last.TryGetValue(group.Key,out var old);
                var held=old?.Held??0;
                bool fail=row.Decision=="불합격",pass=row.Decision=="합격";
                if(string.IsNullOrEmpty(row.Number)||string.IsNullOrEmpty(row.Seq)||string.IsNullOrEmpty(row.Day)
                    ||group.Any(other=>!row.Same(other))){warnings++;continue;}
                if(old==null && !fail && row.Bad==0)continue;
                bool valid=pass || (fail && row.Bad>0 && row.Bad<=row.Received);
                if(!valid && (row.Decision!="" || row.Bad!=0 || held>0))warnings++;
                if(old!=null && row.Same(old.Row))continue;
                decimal next=valid?(pass?0:row.Bad):held;
                // A usable count already excludes open defects. During migration,
                // protect older inspections that predate the physical count.
                bool beforeCount=DateTime.TryParse(row.Date,CultureInfo.InvariantCulture,DateTimeStyles.None,out var checkedOn)
                    && checkedOn.Date<countTime.ToLocalTime().Date;
                bool wasPending=old!=null && old.Label=="판정 확인 필요";
                bool included=recount || (!readDecisions && held==0 && fail && valid &&
                    (old==null || wasPending) && (beforeCount || (wasPending && old.Seen<=countTime && old.Row.Bad==row.Bad)));
                if(included)baseline+=next-held;
                Add(new QualityEvent{Row=row.Copy(),Seen=now,Held=next,Delta=included?0:held-next,
                    Label=!valid?"판정 확인 필요":included?"실사 기준":pass && held>0?"합격 복원":
                        next>held?"불량 차감":next<held?"수량 복원":old==null?"최초 확인":"내용 변경"});
            }
            warnings+=Open.Count(x=>!seen.Contains(x.Key));
            if(recount)baseline=Held;
            Ready=true;
            readDecisions=true;
            return warnings;
        }

        internal void Write(XmlWriter w)
        {
            w.WriteStartElement("quality");
            if(readDecisions)w.WriteAttributeString("source","DECIDE_TYPE");
            w.WriteAttributeString("baseline",XmlConvert.ToString(baseline));
            w.WriteAttributeString("ready",XmlConvert.ToString(Ready));
            foreach(var e in Events){
                var r=e.Row;
                w.WriteStartElement("event");
                w.WriteAttributeString("at",XmlConvert.ToString(e.Seen.Ticks));
                w.WriteAttributeString("held",XmlConvert.ToString(e.Held));
                w.WriteAttributeString("delta",XmlConvert.ToString(e.Delta));
                w.WriteAttributeString("label",e.Label);
                w.WriteAttributeString("day",r.Day);
                w.WriteAttributeString("number",r.Number);
                w.WriteAttributeString("seq",r.Seq);
                w.WriteAttributeString("decision",r.Decision);
                w.WriteAttributeString("date",r.Date);
                w.WriteAttributeString("vendor",r.Supplier);
                w.WriteAttributeString("received",XmlConvert.ToString(r.Received));
                w.WriteAttributeString("bad",XmlConvert.ToString(r.Bad));
                w.WriteAttributeString("type",r.Type);
                w.WriteAttributeString("reason",r.Reason);
                w.WriteAttributeString("action",r.Action);
                w.WriteAttributeString("inspector",r.Inspector);
                w.WriteEndElement();
            }
            w.WriteEndElement();
        }
        internal void Read(XmlElement node,string code)
        {
            if(node==null)return;
            readDecisions=node.GetAttribute("source")=="DECIDE_TYPE";
            baseline=XmlConvert.ToDecimal(node.GetAttribute("baseline"));
            Ready=XmlConvert.ToBoolean(node.GetAttribute("ready"));
            foreach(XmlElement child in node.SelectNodes("event")){
                Func<string,string> a=child.GetAttribute;
                var r=new Inspection{Code=code,Day=a("day"),Number=a("number"),Seq=a("seq"),Decision=a("decision"),
                    Date=a("date"),Supplier=a("vendor"),Received=XmlConvert.ToDecimal(a("received")),
                    Bad=XmlConvert.ToDecimal(a("bad")),Type=a("type"),Reason=a("reason"),Action=a("action"),Inspector=a("inspector")};
                Add(new QualityEvent{Row=r,Label=a("label"),Seen=new DateTime(XmlConvert.ToInt64(a("at")),DateTimeKind.Utc),
                    Held=XmlConvert.ToDecimal(a("held")),Delta=XmlConvert.ToDecimal(a("delta"))});
            }
        }
    }
}
