using System;
using System.Collections.Generic;
using System.Linq;

namespace PurchaseInventory
{
    internal sealed partial class SampleCatalog : ICatalog
    {
        internal const string DemoSource = "SAMPLE";

        private readonly List<Item> items = new List<Item>
        {
            new Item("DEMO-1001", "근접 센서", "M8 · 2m 케이블", "SAMPLE-S8", "EA"),
            new Item("DEMO-1002", "타이밍 벨트", "폭 15 mm · 450 mm", "SAMPLE-B450", "EA"),
            new Item("DEMO-1003", "리니어 가이드", "레일 300 mm", "SAMPLE-G300", "EA"),
            new Item("DEMO-1004", "볼 베어링", "내경 12 mm", "SAMPLE-B12", "EA"),
            new Item("DEMO-1005", "고정 브라켓", "알루미늄 · 25 mm", "", "EA"),
            new Item("DEMO-1006-V1", "볼 스크루", "직경 16 mm · 리드 5 mm", "SAMPLE-S1605", "EA"),
            new Item("DEMO-1007-V2", "드라이브 커플링", "축 10 × 12 mm", "SAMPLE-C1012", "EA"),
            new Item("DEMO-1008-V3", "클램프", "고정폭 20 mm", "", "EA"),
        };
        private readonly Dictionary<string, Totals> stock = new Dictionary<string, Totals>(StringComparer.OrdinalIgnoreCase);

        public string SourceKey { get { return DemoSource; } }

        internal SampleCatalog()
        {
            Set("100", "DEMO-1001", 125, 25);
            Set("100", "DEMO-1002", 52, 32);
            Set("100", "DEMO-1003", 18, 18);
            Set("100", "DEMO-1004", 35, 10);
            Set("100", "DEMO-1005", 90, 27);
            Set("100", "DEMO-1006-V1", 32, 25);
            Set("100", "DEMO-1007-V2", 18, 6);
            Set("100", "DEMO-1008-V3", 50, 14);
            Set("200", "DEMO-1001", 30, 18);
            Set("200", "DEMO-1002", 20, 8);
        }

        internal readonly Dictionary<string,string> Active = new Dictionary<string,string>(StringComparer.OrdinalIgnoreCase);
        internal readonly List<PartUse> Claims = new List<PartUse>();
        public Dictionary<string,string> Deliveries(string site)
        {
            return site == "100" ? new Dictionary<string,string>(Active, StringComparer.OrdinalIgnoreCase)
                                  : new Dictionary<string,string>(StringComparer.OrdinalIgnoreCase);
        }

        public Dictionary<string,OrderDetails> OrderNames(string site,string[] orders)
        {
            return orders.Where(n=>site=="100" && n.StartsWith("SAMPLE-"))
                .ToDictionary(n=>n,n=>new OrderDetails("예시모션","조립 자동화 라인"),StringComparer.OrdinalIgnoreCase);
        }

        public List<PartUse> Parts(string site, string[] orders)
        {
            return Claims.Where(p => site == "100" && orders.Contains(p.Order))
                .Select(p=>new PartUse(p.Order,items.FirstOrDefault(i=>i.Code==p.Code)?.Id??p.Code,p.Qty)).ToList();
        }

        internal void AddDelivery(string code)
        {
            string order = "SAMPLE-" + (Active.Count + 1).ToString("D4");
            Active[order] = DateTime.Today.ToString("yyyy-MM-dd");
            Claims.Add(new PartUse(order, code, 3));
        }

        internal void Set(string site,string code, decimal incoming, decimal outgoing)
        {
            stock[InventoryStore.Key(site, code)] = new Totals(incoming, outgoing, DateTime.UtcNow);
        }

        private readonly Dictionary<string,List<ReceiptLine>> receipts=new Dictionary<string,List<ReceiptLine>>(StringComparer.OrdinalIgnoreCase);
        public ReceiptReport Receipts(string site,string code)
        {
            code=Item.Number(code);
            var report=new ReceiptReport();
            if (receipts.TryGetValue(InventoryStore.Key(site,code),out var lines))
                foreach (var line in lines) { report.Lines.Add(line); report.AddStock(line.Date,line.Quantity); }
            var reading=Read(site,code);
            var opening=reading.Received-report.Total;
            if(opening!=0) {
                string date=ReceiptReport.Day(DateTime.Today.AddDays(-1));
                report.Lines.Add(new ReceiptLine(date,opening,"예시부품",""));
                }
            if(reading.HasRecords) report.AddStock(ReceiptReport.Day(DateTime.Today.AddDays(-1)),opening,reading.Issued);
            return report;
        }

        internal void AddExampleReceipt(string site, string code)
        {
            var current = Read(site, code);
            Set(site, code, current.Received + 5, current.Issued);
            string key=InventoryStore.Key(site,code);
            if(!receipts.TryGetValue(key,out var lines)) receipts[key]=lines=new List<ReceiptLine>();
            lines.Insert(0,new ReceiptLine(ReceiptReport.Day(DateTime.Today),5,"예시정밀","조립 자동화 라인","DEMO-PO-01"));
        }

        private Totals Read(string site, string code)
        {
            if(!stock.ContainsKey(InventoryStore.Key(site,code)))code=Item.Number(code);
            var values = site == ""
                ? Sites().Select(x => InventoryStore.Key(x.Code, code)).Where(stock.ContainsKey).Select(key => stock[key]).ToArray()
                : stock.ContainsKey(InventoryStore.Key(site, code)) ? new[] { stock[InventoryStore.Key(site, code)] } : new Totals[0];
            return new Totals(values.Sum(x => x.Received), values.Sum(x => x.Issued), DateTime.UtcNow, values.Length > 0);
        }

        public List<Site> Sites()
        {
            return new List<Site> { new Site("100", "예시 본사"), new Site("200", "예시 공장") };
        }

        public List<ItemResult> Find(ItemSearch term, string site)
        {
            return items.Where(term.Matches)
                .Select(item => new ItemResult(item, Read(site, item.Code))).ToList();
        }

        internal bool FailReads = false;
        public Dictionary<string, Totals> Snapshots(IEnumerable<CountRecord> records)
        {
            if (FailReads) throw new System.IO.IOException();
            return records.ToDictionary(row => InventoryStore.Key(row.Site.Code, row.Item.Id),
                row => Read(row.Site.Code, row.Item.Id), StringComparer.OrdinalIgnoreCase);
        }

        public Dictionary<string, Totals> Snapshots(string site, string[] codes)
        {
            return codes.ToDictionary(code => InventoryStore.Key(site, code),
                code => Read(site, code), StringComparer.OrdinalIgnoreCase);
        }

        internal readonly List<Inspection> Checks=new List<Inspection>();
        public string QualityDiagnostic => "";
        internal bool FailChecks=false;
        public List<Inspection> Inspections(CountRecord[] tracked){
            if(FailChecks)throw new System.IO.IOException();
            return Checks.Select(x=>{
                var copy=x.Copy();
                if(copy.Name=="")copy.Name=items.FirstOrDefault(i=>i.Code==x.Code)?.Name??"";
                return copy;
            }).ToList();
        }
        public string MovementStamp()
        {
            return String.Join("|",stock.OrderBy(p=>p.Key).Select(p=>p.Key+":"+p.Value.Received+":"+p.Value.Issued))
                +"/" + String.Join("|",Checks.Select(x=>x.Key+x.Decision+x.Bad+x.Action+x.Reason))
                +"/"+String.Join("|",Active.OrderBy(p=>p.Key).Select(p=>p.Key+":"+p.Value));
        }
        public void Dispose() { }
    }
}
