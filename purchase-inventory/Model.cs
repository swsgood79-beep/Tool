using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Linq;
using System.Threading;
using System.Xml;


namespace PurchaseInventory
{
    internal sealed class Site
    {
        internal static readonly Site Alpha = new Site("100", "(주)알파로보틱스");
        public string Code { get; private set; }
        public string Name { get; private set; }

        internal Site(string code, string name)
        {
            Code = code;
            Name = name;
        }

        public override string ToString()
        {
            return Code == "" ? Name : Code + " · " + Name;
        }
    }

    internal sealed class Item
    {
        private string code,name,identity;
        public string Code { get=>code; set{code=value;identity=null;} }
        public string Name { get=>name; set{name=value;identity=null;} }
        // Only the raw code goes to ERP or to the display. All stock lookups use both fields.
        internal string Id => identity ?? (identity=Identity(Code,Name));
        internal static string Identity(string code,string name){
            string part=(code??"").Trim(), label=InventoryStore.CleanPartName(name);
            if(part.Contains("\t"))throw new InvalidDataException("품번에 탭이 포함되어 있습니다.");
            return label.Length==0?part:part+"\t"+label;
        }
        internal static string Number(string id)=>id.Split('\t')[0];
        internal static string Label(string id)=>id.Contains("\t")?id.Substring(id.IndexOf('\t')+1):"";
        public string Spec { get; set; }
        public string PartNumber { get; set; }
        public string Unit { get; set; }

        internal Item(string code, string name, string spec, string partNumber, string unit)
        {
            Code = code;
            Name = name;
            Spec = spec;
            PartNumber = partNumber;
            Unit = unit;
        }

        internal bool Matches(string term)
        {
            const StringComparison cmp=StringComparison.OrdinalIgnoreCase;
            return Code.IndexOf(term,cmp)>=0 || Name.IndexOf(term,cmp)>=0 ||
                Spec.IndexOf(term,cmp)>=0 || PartNumber.IndexOf(term,cmp)>=0;
        }
    }

    internal sealed class Totals
    {
        internal readonly decimal Received;
        internal readonly decimal Issued;
        internal readonly DateTime ReadAt;
        internal readonly bool HasRecords;
        internal readonly string Basis;

        internal Totals(decimal received, decimal issued, DateTime readAt, bool hasRecords = true,string basis="")
        {
            Received = received;
            Issued = issued;
            ReadAt = readAt;
            HasRecords = hasRecords; Basis=basis;
        }

        internal decimal OnHand { get { return Received - Issued; } }
    }

    internal sealed class PartUse
    {
        internal readonly string Order, Code;
        internal readonly decimal Qty;
        internal PartUse(string order, string code, decimal qty)
        {
            Order = order; Code = code; Qty = qty;
        }
    }

    internal sealed class Movement
    {
        internal readonly string Order, DeliveryDate;
        internal readonly decimal Qty;
        internal readonly DateTime At;
        // Presentation only. Hidden movements still participate in all stock and reversal calculations.
        internal bool Hidden;
        internal Movement(string order, string date, decimal qty, DateTime at)
        {
            Order = order; DeliveryDate = date; Qty = qty; At = at;
        }
    }

    internal sealed class DeliveryState
    {
        internal HashSet<string> Active = new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        internal Dictionary<string,DateTime> Pending = new Dictionary<string,DateTime>(StringComparer.OrdinalIgnoreCase);
    }

    internal sealed class CountRecord
    {
        internal readonly Item Item;
        internal readonly Site Site;
        internal readonly decimal Physical;
        // Absence means never counted under the manual-only rules, including
        // every legacy balance. A physical zero is an explicit count.
        internal decimal? ManualCount;
        internal DateTime ManualTime;

        // Keep explicit working-list exclusions across a bulk zero count.
        internal long ListStamp;
        internal Totals Baseline {get;private set;}
        internal bool BeforeSplit;
        internal Totals Last { get; private set; }

        internal CountRecord(Item item, Site site, decimal physical, Totals baseline, Totals last)
        {
            Item = item;
            Site = site;
            Physical = physical;
            ListStamp=baseline.ReadAt.ToUniversalTime().Ticks;
            Baseline = baseline;
            Last = last;
        }

        internal decimal ReceivedAfter { get { return Last.Received - Baseline.Received; } }
        internal readonly List<Movement> History = new List<Movement>();
        internal decimal Carried;
        internal readonly List<FieldEvent> FieldLog=new List<FieldEvent>();
        internal decimal FieldQty => FieldLog.Sum(f=>f.Change);
        internal decimal Here(string id) => FieldLog.Where(f=>f.Id==id).Sum(f=>f.Change);
        internal decimal InWarehouse => Managed-FieldQty;
        internal decimal IssuedAfter { get { return History.Sum(move => move.Qty); } }
        internal QualityLedger Quality=new QualityLedger();
        internal readonly List<Deduction> Deductions=new List<Deduction>();
        internal int CountedThrough;
        internal decimal ManualAfter => Deductions.Skip(CountedThrough).Sum(d=>d.Qty);
        internal decimal Managed { get { return Physical + ReceivedAfter - Carried - IssuedAfter + Quality.Adjustment - ManualAfter; } }

        internal bool Update(Totals snapshot)
        {
            if (snapshot.ReadAt < Last.ReadAt)
                return false;
            // A master change must not post all historical receipts as a new movement.
            if(Last.Basis!=snapshot.Basis)
                Baseline=new Totals(snapshot.Received-ReceivedAfter,Baseline.Issued,Baseline.ReadAt,Baseline.HasRecords,snapshot.Basis);
            Last = snapshot;
            return true;
        }
    }

    internal sealed partial class InventoryStore
    {
        private readonly Dictionary<string,DeliveryState> states = new Dictionary<string,DeliveryState>(StringComparer.OrdinalIgnoreCase);
        private bool legacy, upgrade, stockFormat, revisionFormat, fieldFormat;
        internal string QualityWarning="";
        internal int Missing { get { return states.Values.Sum(v => v.Pending.Count); } }
        internal string[] PendingOrders()
        {
            return review.Concat(states.Where(p=>scope==null || p.Key==scope).SelectMany(p => p.Value.Pending.Select(o =>
                p.Key + "    " + o.Key + "    " + o.Value.ToLocalTime().ToString("yyyy-MM-dd HH:mm:ss")))
                .OrderBy(v => v)).Distinct().ToArray();
        }
        private readonly string folder;
        internal ItemListFile Removed => new ItemListFile(folder);
        internal ItemListFile Favorites => new ItemListFile(folder,true);
        private readonly string file;
        private static readonly CultureInfo Format = CultureInfo.InvariantCulture;

        private readonly string scope;
        internal InventoryStore(string folder, string scope = null)
        {
            this.scope = scope;
            this.folder = folder;
            file = Path.Combine(folder, "inventory.xml");
        }

        internal static string Key(string site, string item)
        {
            return site.Trim() + "\t" + item.Trim();
        }

        private static string Attr(XmlElement element, string name)
        {
            XmlAttribute value = element.Attributes[name];
            if (value == null)
                throw new InvalidDataException("재고 저장 파일의 형식을 확인하세요.");
            return value.Value;
        }

        private static decimal Number(XmlElement element, string name)
        {
            return Decimal.Parse(Attr(element, name), NumberStyles.AllowLeadingSign | NumberStyles.AllowDecimalPoint, Format);
        }

        private static void WriteSnapshot(XmlWriter writer, string name, Totals totals)
        {
            writer.WriteStartElement(name);
            writer.WriteAttributeString("in", XmlConvert.ToString(totals.Received));
            writer.WriteAttributeString("out", XmlConvert.ToString(totals.Issued));
            writer.WriteAttributeString("read", XmlConvert.ToString(totals.ReadAt.ToUniversalTime().Ticks));
            if(totals.Basis!="")writer.WriteAttributeString("basis",totals.Basis);
            writer.WriteAttributeString("active", XmlConvert.ToString(totals.HasRecords));
            writer.WriteEndElement();
        }

        private static Totals ParseSnapshot(XmlElement element)
        {
            if (element == null)
                throw new InvalidDataException("ERP 입출고 기준 정보가 없습니다.");
            return new Totals(Number(element, "in"), Number(element, "out"),
                new DateTime(Int64.Parse(Attr(element, "read"), Format), DateTimeKind.Utc),
                XmlConvert.ToBoolean(Attr(element, "active")),element.GetAttribute("basis"));
        }

        internal Dictionary<string, CountRecord> Load()
        {
            states.Clear(); review.Clear();
            Minimums.Clear();
            fieldFormat = revisionFormat = stockFormat = upgrade = legacy = false;
            var rows = new Dictionary<string, CountRecord>(StringComparer.OrdinalIgnoreCase);
            if (!File.Exists(file))
                return rows;
            var document = new XmlDocument { XmlResolver = null };
            using (var stream = File.Open(file, FileMode.Open, FileAccess.Read, FileShare.Read | FileShare.Delete))
            using (var reader = XmlReader.Create(stream, new XmlReaderSettings { DtdProcessing = DtdProcessing.Prohibit, XmlResolver = null }))
                document.Load(reader);
            XmlElement root = document.DocumentElement;
            if (root == null || root.Name != "purchaseInventory" || (root.GetAttribute("version") != "1" && root.GetAttribute("version") != "2" && root.GetAttribute("version") != "3" && root.GetAttribute("version") != "4" && root.GetAttribute("version") != "5" && root.GetAttribute("version") != "6" && root.GetAttribute("version") != "7" && root.GetAttribute("version") != "8"))
                throw new InvalidDataException("재고 저장 파일의 형식을 확인하세요.");
            bool manual=root.GetAttribute("version")=="8";
            bool paired=manual || root.GetAttribute("version")=="7";
            fieldFormat=root.GetAttribute("version")=="6" || paired;
            revisionFormat=root.GetAttribute("version")=="5" || fieldFormat;
            stockFormat=revisionFormat || root.GetAttribute("version")=="4";

            upgrade=root.GetAttribute("version")=="2" ||
                (root.GetAttribute("version")=="3" && root.GetAttribute("qualityVersion")!="2");
            legacy = root.GetAttribute("version") == "1";
            foreach (XmlElement ledger in root.SelectNodes("deliveries"))
            {
                var state = new DeliveryState();
                foreach (XmlElement order in ledger.SelectNodes("order"))
                {
                    string id = Attr(order, "id");
                    state.Active.Add(id);
                    if (order.HasAttribute("waiting"))
                        state.Pending.Add(id, new DateTime(XmlConvert.ToInt64(Attr(order, "waiting")), DateTimeKind.Utc));
                }
                states.Add(Attr(ledger, "site"), state);
            }
            foreach (XmlElement row in root.ChildNodes.OfType<XmlElement>())
            {
                if (row.Name != "item")
                    continue;
                var item = new Item(Attr(row, "code"), Attr(row, "name"), Attr(row, "spec"), Attr(row, "part"), Attr(row, "unit"));
                var site = new Site(Attr(row, "site"), Attr(row, "siteName"));
                var record = new CountRecord(item, site, Number(row, "physical"),
                    ParseSnapshot(row["baseline"]), ParseSnapshot(row["last"]));
                if(manual && row.HasAttribute("manualCount")){
                    record.ManualCount=Number(row,"manualCount");
                    record.ManualTime=new DateTime(XmlConvert.ToInt64(Attr(row,"manualTime")),DateTimeKind.Utc);
                    ValidateCount(record.ManualCount.Value);
                }
                if(row.HasAttribute("listStamp"))record.ListStamp=XmlConvert.ToInt64(row.GetAttribute("listStamp"));
                ReadDeductions(row,record); ReadField(row,record);
                record.Quality.Read(row["quality"],item.Code);
                record.Carried = legacy ? record.Last.Issued - record.Baseline.Issued : Number(row, "carried");
                foreach (XmlElement entry in row.SelectNodes("movement"))
                    record.History.Add(new Movement(Attr(entry,"order"), Attr(entry,"date"), Number(entry,"quantity"),
                        new DateTime(XmlConvert.ToInt64(Attr(entry,"time")), DateTimeKind.Utc)) { Hidden=entry.GetAttribute("hidden")=="true" });
                if (!legacy && !states.ContainsKey(site.Code) && row.GetAttribute("untracked") != "true")
                    throw new InvalidDataException("사업장별 납품등록 기준을 확인하세요.");
                record.BeforeSplit=!paired;
                rows.Add(Key(site.Code, item.Id), record);
            }
            ReadMinimums(root,rows);
            return rows;
        }

        private void Save(Dictionary<string, CountRecord> rows)
        {
            bool firstField=!fieldFormat && rows.Values.Any(r=>r.FieldLog.Count>0);
            bool splitting=rows.Values.Any(r=>r.BeforeSplit);
            bool firstEdit=!revisionFormat && rows.Values.Any(r=>r.Deductions.Any(d=>d.Edits.Count>0));
            bool stockUpgrade=!stockFormat && (Minimums.Count>0 || rows.Values.Any(r=>r.Deductions.Count>0));
            string temp = Path.Combine(folder, "inventory-" + Guid.NewGuid().ToString("N") + ".tmp");
            try
            {
                using (var stream = new FileStream(temp, FileMode.CreateNew, FileAccess.Write, FileShare.None))
                {
                    using (var writer = XmlWriter.Create(stream, new XmlWriterSettings { Indent = true }))
                    {
                        writer.WriteStartElement("purchaseInventory");
                        writer.WriteAttributeString("version","8");
                        writer.WriteAttributeString("qualityVersion","2");
                        WriteMinimums(writer);
                        foreach (var pair in states)
                        {
                            writer.WriteStartElement("deliveries");
                            writer.WriteAttributeString("site", pair.Key);
                            foreach (string order in pair.Value.Active)
                            {
                                writer.WriteStartElement("order");
                                writer.WriteAttributeString("id", order);
                                DateTime waiting;
                                if (pair.Value.Pending.TryGetValue(order, out waiting))
                                    writer.WriteAttributeString("waiting", XmlConvert.ToString(waiting.Ticks));
                                writer.WriteEndElement();
                            }
                            writer.WriteEndElement();
                        }
                        foreach (CountRecord row in rows.Values)
                        {
                            writer.WriteStartElement("item");
                            if (!states.ContainsKey(row.Site.Code)) writer.WriteAttributeString("untracked", "true");
                            if(row.ListStamp!=row.Baseline.ReadAt.ToUniversalTime().Ticks)
                                writer.WriteAttributeString("listStamp",XmlConvert.ToString(row.ListStamp));
                            writer.WriteAttributeString("code", row.Item.Code);
                            writer.WriteAttributeString("name", row.Item.Name);
                            writer.WriteAttributeString("spec", row.Item.Spec);
                            writer.WriteAttributeString("part", row.Item.PartNumber);
                            writer.WriteAttributeString("unit", row.Item.Unit);
                            writer.WriteAttributeString("site", row.Site.Code);
                            writer.WriteAttributeString("siteName", row.Site.Name);
                            if(row.ManualCount.HasValue){
                                writer.WriteAttributeString("manualCount",XmlConvert.ToString(row.ManualCount.Value));
                                writer.WriteAttributeString("manualTime",XmlConvert.ToString(row.ManualTime.Ticks));
                            }
                            writer.WriteAttributeString("physical", XmlConvert.ToString(row.Physical));
                            writer.WriteAttributeString("carried", XmlConvert.ToString(row.Carried));
                            if(row.Deductions.Count>0){
                                writer.WriteAttributeString("countedThrough",XmlConvert.ToString(row.CountedThrough));
                                foreach(var deduction in row.Deductions)deduction.Write(writer);
                            }
                            foreach (var move in row.History)
                            {
                                writer.WriteStartElement("movement");
                                writer.WriteAttributeString("order", move.Order);
                                writer.WriteAttributeString("date", move.DeliveryDate);
                                writer.WriteAttributeString("time", XmlConvert.ToString(move.At.Ticks));
                                writer.WriteAttributeString("quantity", XmlConvert.ToString(move.Qty));
                                if(move.Hidden)writer.WriteAttributeString("hidden","true");
                                writer.WriteEndElement();
                            }
                            foreach(var f in row.FieldLog)f.Write(writer);
                            row.Quality.Write(writer);
                            WriteSnapshot(writer, "baseline", row.Baseline);
                            WriteSnapshot(writer, "last", row.Last);
                            writer.WriteEndElement();
                        }
                        writer.WriteEndElement();
                    }
                    stream.Flush(true);
                }
                if (File.Exists(file))
                    File.Replace(temp, file, (splitting || legacy || upgrade || stockUpgrade || firstEdit || firstField) ? Path.Combine(folder, (splitting?"inventory-pre-0.50-":firstField?"inventory-pre-0.38-":firstEdit?"inventory-pre-0.33-":legacy?"inventory-0.1-":upgrade?"inventory-pre-quality-":"inventory-pre-0.28-") + Guid.NewGuid().ToString("N") + ".bak") : null);
                else
                    File.Move(temp, file);
            }
            finally
            {
                if (File.Exists(temp))
                    File.Delete(temp);
            }
        }

        private Dictionary<string, CountRecord> Change(Func<Dictionary<string, CountRecord>, bool> edit)
        {
            Directory.CreateDirectory(folder);
            FileStream gate = null;
            for (int attempt = 0; attempt < 12; attempt++)
            {
                try
                {
                    gate = new FileStream(Path.Combine(folder, "inventory.lock"), FileMode.OpenOrCreate, FileAccess.ReadWrite, FileShare.None);
                    break;
                }
                catch (IOException) when (attempt < 11)
                {
                    Thread.Sleep(50);
                }
            }

            using (gate)
            {
                var rows = Load();
                if (edit(rows))
                    Save(rows);
                return rows;
            }
        }

        static void ValidateCount(decimal count){
            if(count<0 || count>999999999999M || decimal.Round(count,6)!=count)
                throw new InvalidDataException("실사수량은 0 이상, 소수점 6자리까지 입력하세요.");
        }
        // The password is verified by the submitting PC or phone. No ERP
        // connection or reconciliation is needed inside the inventory lock.
        internal Dictionary<string,CountRecord> SaveCount(Item item,decimal count,string expected){
            ValidateCount(count);
            var site=Site.Alpha;
            if(scope!=site.Code || String.IsNullOrWhiteSpace(item.Code))
                throw new InvalidDataException("사용 품목을 다시 선택하세요.");
            return Change(rows=>{
                string key=Key(site.Code,item.Id);
                rows.TryGetValue(key,out var row);
                if(Warehouse.Version(row)!=expected)
                    throw new InvalidDataException("재고가 변경되었습니다. 새로고침 후 다시 입력하세요.");
                var now=DateTime.UtcNow;
                if(row==null){
                    var empty=new Totals(0,0,now,false);
                    rows[key]=row=new CountRecord(item,site,0,empty,empty);
                }
                row.ManualCount=count;
                row.ManualTime=now>row.ManualTime?now:row.ManualTime.AddTicks(1);
                row.ListStamp=row.ManualTime.Ticks;
                return true;
            });
        }

        // A history is append-only until the next physical count. Use its original
        // positions, not the display positions or order numbers (which may repeat).
        internal Dictionary<string,CountRecord> SetDeliveryHidden(CountRecord snapshot, int[] positions, bool hidden)
        {
            var key=Key(snapshot.Site.Code,snapshot.Item.Id);
            const string stale="납품 내역이 변경되었습니다. 동기화 후 다시 선택하세요.";
            return Change(rows=>{
                if((scope!=null && scope!=snapshot.Site.Code) || !rows.TryGetValue(key,out var current) ||
                    current.Baseline.ReadAt!=snapshot.Baseline.ReadAt)throw new InvalidDataException(stale);
                foreach(int pos in positions.Distinct()){
                    if(pos<0 || pos>=snapshot.History.Count || pos>=current.History.Count)
                        throw new InvalidDataException(stale);
                    var before=snapshot.History[pos];
                    var now=current.History[pos];
                    if(now.Order!=before.Order || now.At!=before.At || now.DeliveryDate!=before.DeliveryDate ||
                        now.Qty!=before.Qty || now.Hidden!=before.Hidden)throw new InvalidDataException(stale);
                    now.Hidden=hidden;
                }
                return positions.Length>0;
            });
        }

        private void ApplyDeliveries(ICatalog db, string site, Dictionary<string,CountRecord> rows, DateTime now)
        {
            var deliveries = db.Deliveries(site);
            var active = new HashSet<string>(deliveries.Keys, StringComparer.OrdinalIgnoreCase);
            DeliveryState state;
            if (!states.TryGetValue(site, out state))
            {
                // First count or upgrade. Exclude everything already registered.
                states.Add(site, new DeliveryState { Active = active });
                return;
            }
            // Delivery registrations and reversals must leave the warehouse unchanged.
            // Never replay old order-wide debits or credit them to the warehouse on cancellation.
            var tracked = rows.Values.Where(r => r.Site.Code == site).ToArray();
            var before = tracked.Select(r => r.InWarehouse).ToArray();
            foreach (var order in state.Active.Where(o => !active.Contains(o)))
                state.Pending.Remove(order);

            foreach (string order in active)
                if (!state.Active.Contains(order)) state.Pending.Add(order, now);

            // Only the matched requisition ledger can post a delivery (or its reversal).
            if (db is IClaims claims && site == Site.Alpha.Code)
                SyncField(claims, site, rows, now, active, state);

            // Unissued orders are informational only. Do not use the ERP requisition
            // quantity as an issue, even if this item has never had a field movement.
            if (state.Pending.Count != 0)
            {
                var uses = db.Parts(site, state.Pending.Keys.ToArray());
                foreach (var group in uses.Where(u => u.Code != "" && u.Qty > 0).GroupBy(u => u.Order, StringComparer.OrdinalIgnoreCase))
                {
                    DateTime firstSeen = state.Pending[group.Key];
                    if (group.Any(u => rows.TryGetValue(Key(site,u.Code),out var row) && row.Baseline.ReadAt < firstSeen))
                        review.Add(group.Key + " · 불출 기록 없음 · 재고 차감 제외");
                    else if (group.Any(u => Item.Label(u.Code)=="" && tracked.Any(r => String.Equals(r.Item.Code,u.Code,StringComparison.OrdinalIgnoreCase))))
                        review.Add(group.Key + " · 청구 품명 미확인 · 재고 차감 제외");
                    state.Pending.Remove(group.Key);
                }
            }
            for (int i = 0; i < tracked.Length; i++)
                if (tracked[i].InWarehouse != before[i])
                    throw new InvalidDataException("납품 처리 중 창고재고 변동이 감지되어 저장하지 않았습니다.");
            state.Active = active;
        }

        private bool ApplyQuality(ICatalog db,CountRecord[] tracked,DateTime now,Item item=null,Site site=null)
        {
            bool changed=false;
            QualityWarning="";
            if(tracked.Length!=0){
                List<Inspection> inspections=null;
                try { inspections=db.Inspections(tracked); }
                catch(Exception ex) when(ex is System.Data.SqlClient.SqlException || ex is InvalidDataException || ex is IOException || ex is InvalidCastException || ex is OverflowException || ex is FormatException){
                    if(item!=null && tracked.Any(r=>r.Item.Id==item.Id && r.Quality.Held>0))throw new InvalidDataException("수입검사를 확인할 수 없어 재실사를 보류합니다. 기존 수량은 유지됩니다.",ex);
                    var sql=ex as System.Data.SqlClient.SqlException;
                    QualityWarning="수입검사 조회 실패"+(sql==null?"":" ("+sql.Number+")")+" · 이전 불량수량 유지";
                }
                if(inspections!=null){
                    var byCode=inspections.ToLookup(r=>r.ItemId,StringComparer.OrdinalIgnoreCase);
                    int warnings=0;
                    foreach(var rec in tracked){
                        bool counting=item!=null && rec.Site.Code==site.Code && String.Equals(item.Id,rec.Item.Id,StringComparison.OrdinalIgnoreCase);
                        int before=rec.Quality.Events.Count;
                        bool ready=rec.Quality.Ready;
                        int problems=rec.Quality.Apply(byCode[rec.Item.Id],now,rec.Baseline.ReadAt,counting);
                        if(counting && problems>0 && rec.Quality.Held>0)throw new InvalidDataException("수입검사 판정과 불량수량을 확인한 뒤 실사를 등록하세요.");
                        changed |= !ready || before!=rec.Quality.Events.Count;
                        warnings+=problems;
                    }
                    if(db.QualityDiagnostic!="")QualityWarning=db.QualityDiagnostic;
                    else if(warnings>0)QualityWarning="수입검사 "+warnings+"건 확인 필요 · 해당 건 기존 수량 유지";
                }
            }
            return changed;
        }

        internal bool PollQuality(ICatalog db)
        {
            bool changed=false;
            Change(rows=>{
                var tracked=rows.Values.Where(r=>r.Site.Code==Site.Alpha.Code && (scope==null || scope==r.Site.Code)).ToArray();
                changed=ApplyQuality(db,tracked,DateTime.UtcNow);
                return changed;
            });
            return changed;
        }

        // The calling transfer holds all three file locks through backup and atomic replacement.
        internal void ZeroUnderLock(ICatalog db, Dictionary<string,CountRecord> rows, Dictionary<string,Item> targets){
            var site=Site.Alpha;
            if(scope!=site.Code || targets.Count==0)throw new InvalidDataException("초기화할 재고가 없습니다.");
            var active=new HashSet<string>(db.Deliveries(site.Code).Keys,StringComparer.OrdinalIgnoreCase);
            var fresh=new List<CountRecord>();
            var codes=targets.Keys.ToArray();
            for(int offset=0;offset<codes.Length;offset+=ErpDatabase.BatchSize){
                var batch=codes.Skip(offset).Take(ErpDatabase.BatchSize).ToArray();
                var values=db.Snapshots(site.Code,batch);
                foreach(var code in batch){
                    string key=Key(site.Code,code);
                    rows.TryGetValue(key,out var old);
                    if(!values.TryGetValue(key,out var total)||old!=null && total.ReadAt<old.Last.ReadAt)
                        throw new InvalidDataException("ERP 재고와 PC 시간을 확인하세요. 초기화하지 않았습니다.");
                    // Unmatched saved items can also be zeroed. Their ERP movements remain on hold.
                    var next=new CountRecord(targets[code],site,0,total,total);
                    if(old!=null){
                        next.ListStamp=old.ListStamp;
                        if(!old.BeforeSplit)next.Quality=old.Quality;
                        next.Deductions.AddRange(old.Deductions);
                        next.CountedThrough=old.Deductions.Count;
                    }
                    rows[key]=next;
                    fresh.Add(next);
                }
            }
            var checks=db.Inspections(fresh.ToArray()).ToLookup(x=>x.ItemId,StringComparer.OrdinalIgnoreCase);
            var now=DateTime.UtcNow;
            foreach(var row in fresh){
                int warnings=row.Quality.Apply(checks[row.Item.Id],now,row.Baseline.ReadAt,true);
                if(warnings>0 && row.Quality.Held>0)
                    throw new InvalidDataException("수입검사 판정과 불량수량을 확인하세요. 초기화하지 않았습니다.");
            }
            states[site.Code]=new DeliveryState{Active=active};
            Save(rows);
        }

        // Keep the order checkpoint, per-item debits and receipts in one atomic file.
        internal Dictionary<string,CountRecord> Refresh(ICatalog db, Item item = null, Site site = null, decimal physical = 0, string expectedVersion = null)
        {
            if (item != null && (site == null || (scope != null && site.Code != scope) || site.Code == "" || item.Code == "" || physical < 0))
                throw new InvalidDataException("사업장과 실사 수량을 확인하세요.");
            return Change(rows =>
            {
                // Keep other sites in the same file without querying or updating their balances.
                var selected = rows.Where(p => scope == null || p.Value.Site.Code == scope).ToArray();
                if (selected.Length == 0 && item == null) return false;
                var now = DateTime.UtcNow;
                var sites = new HashSet<string>(selected.Select(p => p.Value.Site.Code), StringComparer.OrdinalIgnoreCase);
                if (item != null) sites.Add(site.Code);
                foreach (string code in sites) ApplyDeliveries(db, code, rows, now);
                var values = db.Snapshots(selected.Select(p => p.Value));
                foreach (var pair in selected)
                {
                    Totals value;
                    if (!values.TryGetValue(pair.Key, out value) || !pair.Value.Update(value))
                        throw new InvalidDataException("ERP 조회 시각과 PC 시간을 확인하세요. 재고는 변경되지 않았습니다.");
                }
                if (item != null)
                {
                    string key = Key(site.Code, item.Id);
                    Totals baseline;
                    if (!values.TryGetValue(key, out baseline))
                        baseline = db.Snapshots(site.Code, new[]{item.Id})[key];
                    if(baseline.Basis=="missing" || item.Name.Trim()=="")throw new InvalidDataException("ERP 품번과 품명을 확인한 뒤 실사를 등록하세요.");
                    rows.TryGetValue(key,out var prior);
                    if(expectedVersion!=null && Warehouse.Version(prior)!=expectedVersion)
                        throw new InvalidDataException("재고가 변경되었습니다. 새로 조회한 뒤 다시 등록하세요.");
                    rows[key] = new CountRecord(item, site, physical, baseline, baseline);
                    if(prior!=null){
                        if(physical<prior.FieldQty)throw new InvalidDataException("실사 수량이 현장재고보다 작습니다. 불출·반납 내역을 확인하세요.");
                        rows[key].FieldLog.AddRange(prior.FieldLog);
                        rows[key].Quality=prior.Quality;
                        rows[key].Deductions.AddRange(prior.Deductions);
                        rows[key].CountedThrough=prior.Deductions.Count;
                    }
                }
                var tracked=rows.Values.Where(r=>r.Site.Code==Site.Alpha.Code && sites.Contains(r.Site.Code)).ToArray();
                ApplyQuality(db,tracked,now,item,site);
                return true;
            });
        }
    }
}
