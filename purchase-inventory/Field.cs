using System;
using System.Linq;
using System.Collections.Generic;
using System.Xml;
using System.IO;

namespace PurchaseInventory {
 internal sealed class FieldEvent {
    internal string Id, Order, Request, Kind, Worker, Project;
    internal decimal Change, Requirement, Ordered, InitialSent, Used, Later;
    internal DateTime At;
    internal void Write(XmlWriter w){
        w.WriteStartElement("field");
        w.WriteAttributeString("key",Id);w.WriteAttributeString("order",Order);w.WriteAttributeString("request",Request);
        w.WriteAttributeString("kind",Kind);w.WriteAttributeString("worker",Worker);w.WriteAttributeString("project",Project);
        w.WriteAttributeString("at",XmlConvert.ToString(At.Ticks));
        w.WriteAttributeString("delta",XmlConvert.ToString(Change));w.WriteAttributeString("required",XmlConvert.ToString(Requirement));
        w.WriteAttributeString("ordered",XmlConvert.ToString(Ordered));w.WriteAttributeString("start",XmlConvert.ToString(InitialSent));
        if(Later>0)w.WriteAttributeString("later",XmlConvert.ToString(Later));
        w.WriteAttributeString("used",XmlConvert.ToString(Used));w.WriteEndElement();
    }
 }
 internal sealed class FieldEdit {
    internal Claim Claim;
    internal decimal Qty,Debit,Capacity;
    internal Claim[] Group;
    internal string Version;
 }
 internal sealed partial class InventoryStore {
    internal const string ExclusionsFile="field-exclusions-100.txt";
    const string ExclusionsHeader="FieldExclusions/1";
    internal static string CleanPartName(string name){
        return String.Join(" ",(name??"").Split((char[])null,StringSplitOptions.RemoveEmptyEntries));
    }
    internal HashSet<string> ReadFieldExclusions(){
        var result=new HashSet<string>(StringComparer.OrdinalIgnoreCase);
        try{
            using(var file=new FileStream(Path.Combine(folder,ExclusionsFile),FileMode.Open,FileAccess.Read,FileShare.Read|FileShare.Delete))
            using(var input=new StreamReader(file,new System.Text.UTF8Encoding(false,true))){
                if(input.ReadLine()!=ExclusionsHeader)throw new InvalidDataException("제외 품명 설정 파일을 확인하세요.");
                string line;
                while((line=input.ReadLine())!=null){
                    var name=CleanPartName(line);
                    if(name.Length==0 || name.Any(Char.IsControl) || !result.Add(name))
                        throw new InvalidDataException("제외 품명 설정 파일을 확인하세요.");
                }
                return result;
            }
        }catch(FileNotFoundException){}catch(DirectoryNotFoundException){}
        // An explicitly saved empty list must stay empty after restart.
        result.UnionWith(new[]{"BASE","MAIN COVER","SENSOR DOG","FRONT COVER","REAR COVER"});
        return result;
    }
    internal void SaveFieldExclusions(HashSet<string> original,HashSet<string> names){
        if(names.Any(n=>String.IsNullOrWhiteSpace(n)||n!=CleanPartName(n)||n.Any(Char.IsControl)))
            throw new InvalidDataException("제외할 품명을 확인하세요.");
        Directory.CreateDirectory(folder);
        var path=Path.Combine(folder,ExclusionsFile);
        var temp=path+"."+Guid.NewGuid().ToString("N")+".tmp";
        using(var gate=File.Open(Path.Combine(folder,"inventory.lock"),FileMode.OpenOrCreate,FileAccess.ReadWrite,FileShare.None)){
            if(!original.SetEquals(ReadFieldExclusions()))
                throw new InvalidDataException("다른 창에서 목록을 변경했습니다. 취소 후 다시 열어 주세요.");
            try{
                File.WriteAllLines(temp,new[]{ExclusionsHeader}.Concat(names.OrderBy(s=>s,StringComparer.OrdinalIgnoreCase)),new System.Text.UTF8Encoding(false,true));
                if(File.Exists(path))File.Replace(temp,path,null);
                else File.Move(temp,path);
            }finally{if(File.Exists(temp))File.Delete(temp);}
        }
    }

    readonly List<string> review=new List<string>();
    static void ReadField(XmlElement row,CountRecord record){
        foreach(XmlElement e in row.SelectNodes("field")){
            var f=new FieldEvent{Id=Attr(e,"key"),Order=Attr(e,"order"),Request=Attr(e,"request"),Kind=Attr(e,"kind"),
             Worker=Attr(e,"worker"),Project=Attr(e,"project"),At=new DateTime(XmlConvert.ToInt64(Attr(e,"at")),DateTimeKind.Utc),
             Change=Number(e,"delta"),Requirement=Number(e,"required"),Ordered=Number(e,"ordered"),InitialSent=Number(e,"start"),Used=Number(e,"used")};
            if(e.HasAttribute("later"))f.Later=Number(e,"later");
            if(f.Later<0 || f.Later>f.InitialSent || f.Id=="" || f.Change==0 || f.Order=="" || f.Requirement<=0 || f.Used<0 || f.InitialSent<0 ||
               !f.Id.StartsWith(f.Order+"\t",StringComparison.Ordinal) || !f.Id.EndsWith("\t"+record.Item.Code,StringComparison.OrdinalIgnoreCase))
                throw new InvalidDataException("현장 이동 내역을 확인하세요.");
            record.FieldLog.Add(f);
        }
        if(record.FieldLog.GroupBy(f=>f.Id).Any(g=>g.Sum(f=>f.Change)<0))throw new InvalidDataException("수주별 현장 잔량을 확인하세요.");
    }
    static FieldEvent Entry(Claim c,string kind,string worker,decimal change,decimal initial,decimal used,DateTime now){
        return new FieldEvent{Order=c.Order,Id=c.Id,Request=c.Request,Project=c.Project??"",Change=change,Kind=kind,
            Worker=worker,At=now,Requirement=c.Qty,Ordered=c.Ordered,InitialSent=initial,Used=used};
    }
    internal static decimal Room(Claim c,CountRecord row,bool back){
        if(row==null)return 0;
        decimal here=row.Here(c.Id);
        if(back)return here;
        if(!c.PartsSent.HasValue || c.Unit=="" || !String.Equals(c.Unit,row.Item.Unit,StringComparison.OrdinalIgnoreCase))return 0;
        return Math.Max(0,Math.Min(row.InWarehouse,c.Qty-c.PartsSent.Value-here));
    }
    // Late issues can consume only the unposted part of a shipment on the same claim.
    // A normal issue's opening delivery baseline remains outside the new count.
    internal static string LateLimit(Claim c,CountRecord row,out decimal capacity,out decimal outstanding){
        capacity=outstanding=0;
        if(row==null || row.BeforeSplit || row.Last.Basis=="missing")return "실사 확인";
        if(c.Qty<=0 || String.IsNullOrWhiteSpace(c.Unit) || !String.Equals(c.Unit,row.Item.Unit,StringComparison.OrdinalIgnoreCase))return "단위 확인";
        if(!c.PartsSent.HasValue || (c.Delivered>0 && String.IsNullOrWhiteSpace(c.DeliveredOn)))return "납품 확인";
        var prior=row.FieldLog.LastOrDefault(f=>f.Id==c.Id);
        if(prior!=null && (prior.Requirement!=c.Qty || prior.Ordered!=c.Ordered))return "청구 변경";
        decimal accounted=(prior?.InitialSent??0)+(prior?.Used??0);
        decimal here=row.Here(c.Id);
        outstanding=c.PartsSent.Value-accounted;
        if(outstanding<0 || (outstanding>0 && here>0))return "동기화 필요";
        capacity=c.Qty-accounted-here;
        if(c.Window!=null && c.Window.Unshipped){
            // Never charge an already delivered part on the unshipped tab.
            // A partial delivery with unposted usage needs reconciliation first.
            capacity=c.Qty-c.PartsSent.Value-here;
            if(outstanding!=0)return "납품분 우선";
            return capacity<0?"수량 확인":null;
        }
        if(c.Window!=null){
            var start=c.AtDelivered(c.BeforeRange);
            var end=c.AtDelivered(c.BeforeRange+c.InRange);
            if(!start.HasValue || !end.HasValue || c.InRange<=0 || end.Value>c.PartsSent.Value ||
               String.IsNullOrWhiteSpace(c.RangeDay))return "납품 확인";
            // Pre-window shipments form the opening balance. Shipments after the
            // window are temporarily excluded, not counted as already posted.
            var covered=accounted-(prior?.Later??0);
            outstanding=Math.Max(0,end.Value-Math.Max(start.Value,covered));
            capacity=c.Qty-c.PartsSent.Value-here+outstanding;
        }
        if(capacity<0 || outstanding>capacity)return "수량 확인";
        return null;
    }
    internal static bool LegacyDebit(CountRecord r,string order){
        // Older warehouse-only deliveries have no matching field movement.
        var byTime=r.FieldLog.Where(f=>f.Order==order && f.Kind.StartsWith("납품",StringComparison.Ordinal))
            .ToLookup(f=>f.At);
        return r.History.Where(m=>m.Order==order).GroupBy(m=>m.At)
            .Sum(g=>g.Sum(m=>m.Qty)+byTime[g.Key].Sum(f=>f.Change))>0;
    }
    internal static List<FieldEdit> LatePlan(Claim[] lines,CountRecord row,decimal amount){
        if(lines.Length==0 || amount<=0 || row==null || amount>row.InWarehouse || LegacyDebit(row,lines[0].Order))
            throw new InvalidDataException("창고재고와 기존 납품 차감 내역을 확인하세요.");
        var version=Warehouse.Version(row);
        var plan=new List<FieldEdit>();
        // Fill outstanding deliveries across the grouped item before assigning field stock.
        foreach(var line in lines){
            var reason=LateLimit(line,row,out var limit,out var due);
            if(reason!=null)throw new InvalidDataException(line.Code+" · "+reason);
            decimal debit=Math.Min(amount,due);
            plan.Add(new FieldEdit{Claim=line,Qty=debit,Debit=debit,Version=version,Capacity=limit,Group=lines});
            amount-=debit;
        }
        foreach(var edit in plan){
            decimal extra=Math.Min(amount,edit.Capacity-edit.Qty);
            edit.Qty+=extra;amount-=extra;
        }
        if(amount!=0)throw new InvalidDataException("청구 잔량을 초과했습니다.");
        return plan.Where(e=>e.Qty>0).ToList();
    }
    static void CheckLatePlan(List<FieldEdit> edits,Dictionary<string,Claim> latest,Dictionary<string,CountRecord> rows){
        var groups=latest.Values.GroupBy(c=>c.ItemId,StringComparer.OrdinalIgnoreCase)
            .ToDictionary(g=>g.Key,g=>g.ToDictionary(c=>c.Id),StringComparer.OrdinalIgnoreCase);
        foreach(var part in edits.GroupBy(e=>e.Claim.ItemId,StringComparer.OrdinalIgnoreCase)){
            var lines=part.First().Group;
            if(lines==null || !groups.TryGetValue(part.Key,out var current) || current.Count!=lines.Length ||
               !rows.TryGetValue(Key(Site.Alpha.Code,part.Key),out var row) ||
               lines.Any(c=>!current.TryGetValue(c.Id,out var fresh) || !fresh.Same(c) || fresh.DeliveredOn!=c.DeliveredOn || fresh.BeforeRange!=c.BeforeRange || fresh.InRange!=c.InRange || fresh.RangeDay!=c.RangeDay))
                throw new InvalidDataException("청구 또는 납품이 변경됐습니다. 다시 조회하세요.");
            var expected=LatePlan(lines,row,part.Sum(e=>e.Qty)).ToDictionary(e=>e.Claim.Id);
            if(expected.Count!=part.Count() || part.Any(e=>!expected.TryGetValue(e.Claim.Id,out var calc) ||
                calc.Qty!=e.Qty || calc.Debit!=e.Debit || calc.Version!=e.Version))
                throw new InvalidDataException("재고가 변경됐습니다. 수주를 다시 조회하세요.");
        }
    }
    internal Dictionary<string,CountRecord> MoveField(ICatalog db,string order,List<FieldEdit> edits,bool back,string worker,AdminPassword admin,string password,bool opening=false,bool late=false){
        if((late && (opening || back)) || edits.Count==0 || (scope!=null && scope!=Site.Alpha.Code) || (back && opening) || String.IsNullOrWhiteSpace(worker) || worker.Length>64)
            throw new InvalidDataException("선택 품목과 작업자를 확인하세요.");
        return admin.WithPassword(password,()=>Change(rows=>{
            var window=late?edits[0].Claim.Window:null;
            if(edits.Any(e=>e.Claim.Window!=window))throw new InvalidDataException("조회 기간을 다시 확인하세요.");
            var latest=(window==null?((IClaims)db).ClaimsFor(order):window.Read(db,order)).ToDictionary(c=>c.Id);
            if(late)CheckLatePlan(edits,latest,rows);
            var seen=new HashSet<string>();
            var snapshot=db.Snapshots(edits.Select(e=>e.Claim.ItemId).Distinct(StringComparer.OrdinalIgnoreCase)
                .Select(code=>rows.TryGetValue(Key(Site.Alpha.Code,code),out var r)?r:null).Where(r=>r!=null));
            var now=DateTime.UtcNow;
            var add=new List<Tuple<CountRecord,FieldEvent>>();
            foreach(var e in edits){
                var c=e.Claim;
                string key=Key(Site.Alpha.Code,c.ItemId);
                if(!seen.Add(c.Id)||order!=c.Order||!latest.TryGetValue(c.Id,out var check)||!c.Same(check)
                    ||!rows.TryGetValue(key,out var row)||Warehouse.Version(row)!=e.Version||!snapshot.TryGetValue(key,out var value)
                    ||value.Basis=="missing"||value.Basis!=row.Last.Basis||value.Received!=row.Last.Received
                    ||rows.Values.Any(other=>other!=row && other.FieldLog.Any(f=>f.Id==c.Id)))
                    throw new InvalidDataException("청구 또는 재고가 변경됐습니다. 다시 조회하세요.");
                if(e.Qty<=0 || Decimal.Round(e.Qty,6)!=e.Qty || (!late && e.Qty>Room(c,row,back)) ||
                    (c.Unit.Equals("EA",StringComparison.OrdinalIgnoreCase) && e.Qty!=Math.Truncate(e.Qty)))
                    throw new InvalidDataException(c.Code+" · 수량 또는 단위를 확인하세요.");
                var last=row.FieldLog.LastOrDefault(f=>f.Id==c.Id);
                if(last==null && LegacyDebit(row,order))
                    throw new InvalidDataException("이미 기존 납품 차감이 적용된 수주입니다. 중복 처리를 보류합니다.");
                if(!late && (!c.PartsSent.HasValue || (last!=null && (last.Ordered!=c.Ordered||last.Requirement!=c.Qty||
                    last.InitialSent+last.Used!=c.PartsSent.Value || opening))))
                    throw new InvalidDataException("납품·청구 변동 또는 기존 불출 이력을 확인하세요.");
                var issueRow=Entry(c,late?"사후 불출":back?"반납":opening?"기존 불출 등록":"불출",worker.Trim(),back?-e.Qty:e.Qty,
                    last?.InitialSent??(late?0:c.PartsSent.Value),last?.Used??0,now);
                if(window!=null && window.Unshipped){
                    if(e.Debit!=0 || issueRow.InitialSent+issueRow.Used!=c.PartsSent.Value)
                        throw new InvalidDataException("납품분을 먼저 확인하세요.");
                    issueRow.Later=last?.Later??0;
                }else if(window!=null){
                    var reason=LateLimit(c,row,out var limit,out var due);
                    if(reason!=null)throw new InvalidDataException(reason);
                    issueRow.InitialSent=c.PartsSent.Value-due-issueRow.Used;
                    var end=c.AtDelivered(c.BeforeRange+c.InRange).Value;
                    var covered=(last?.InitialSent??0)+(last?.Used??0)-(last?.Later??0);
                    issueRow.Later=Math.Max(0,c.PartsSent.Value-Math.Max(covered,end));
                }
                add.Add(Tuple.Create(row,issueRow));
            }
            foreach(var g in add.GroupBy(a=>a.Item1)){
                if(!back && g.Sum(x=>x.Item2.Change)>g.Key.InWarehouse)throw new InvalidDataException(g.Key.Item.Code+" · 합산 수량이 창고재고를 초과합니다.");
                g.Key.FieldLog.AddRange(g.Select(x=>x.Item2));
            }
            if(late){
                foreach(var e in edits.Where(x=>x.Debit>0)){
                    var c=e.Claim;
                    var row=rows[Key(Site.Alpha.Code,c.ItemId)];
                    var issue=row.FieldLog.Last(f=>f.Id==c.Id);
                    var warehouse=row.InWarehouse;
                    var posted=Entry(c,"납품 (사후)","ERP",-e.Debit,issue.InitialSent,issue.Used+e.Debit,now);
                    posted.Later=issue.Later;
                    row.FieldLog.Add(posted);
                    row.History.Add(new Movement(order,c.RangeDay??c.DeliveredOn,e.Debit,now));
                    if(row.InWarehouse!=warehouse || row.Here(c.Id)<0)throw new InvalidDataException("사후 불출 수량을 확인하세요.");
                }
            }
            return true;
        }));
    }
    // Only a movement on this exact requisition line can supply its delivery.
    // Re-read cumulative quantities. Retrying a poll cannot post the same quantity twice.
    private void SyncField(IClaims source,string site,Dictionary<string,CountRecord> rows,DateTime now,HashSet<string> active,DeliveryState state){
        var tracked=rows.Values.Where(r=>r.Site.Code==site).ToArray();
        var known=tracked.SelectMany(r=>r.FieldLog.Select(f=>f.Order)).Distinct(StringComparer.OrdinalIgnoreCase).ToArray();
        var batches=(source is ErpDatabase sql?sql.ManyClaims(known):known.SelectMany(source.ClaimsFor)).ToLookup(c=>c.Order,StringComparer.OrdinalIgnoreCase);
        foreach(var order in known){
            var current=batches[order].ToDictionary(c=>c.Id);
            var matched=new HashSet<string>();
            foreach(var r in tracked){
                foreach(var g in r.FieldLog.Where(f=>f.Order==order).GroupBy(f=>f.Id).ToArray()){
                    var last=g.Last();
                    matched.Add(g.Key);
                    if(!current.TryGetValue(g.Key,out var c)||!String.Equals(c.ItemId,r.Item.Id,StringComparison.OrdinalIgnoreCase)||last.Requirement!=c.Qty||last.Ordered!=c.Ordered||
                       !c.PartsSent.HasValue || c.PartsSent.Value<last.InitialSent || (c.Delivered>0 && String.IsNullOrEmpty(c.DeliveredOn))){
                        review.Add(order+" · "+r.Item.Code+" · 청구 변경 또는 납품 소요량 확인");continue;
                    }
                    decimal expected=c.PartsSent.Value-last.InitialSent;
                    decimal difference=expected-last.Used;
                    if(difference==0)continue;
                    // A reduction could belong to the later, out-of-range shipments.
                    // Do not invent a field return when the ERP total alone cannot identify it.
                    if(difference<0 && last.Later>0){
                        review.Add(order+" · "+r.Item.Code+" · 기간 밖 납품과 취소 내역 확인");continue;
                    }
                    if(difference>g.Sum(f=>f.Change)){
                        review.Add(order+" · "+r.Item.Code+" · 현장 잔량 부족, 초과분 확인");
                        difference=g.Sum(f=>f.Change);
                        if(difference==0)continue;
                    // A reduction could belong to the later, out-of-range shipments.
                    // Do not invent a field return when the ERP total alone cannot identify it.
                    if(difference<0 && last.Later>0){
                        review.Add(order+" · "+r.Item.Code+" · 기간 밖 납품과 취소 내역 확인");continue;
                    }
                        expected=last.Used+difference;
                    }
                    c.Project=last.Project;
                    r.FieldLog.Add(Entry(c,difference>0?"납품":"납품 취소","ERP", -difference,last.InitialSent,expected,now));
                    string date=c.DeliveredOn;
                    if(String.IsNullOrEmpty(date))date=now.ToLocalTime().ToString("yyyyMMdd");
                    r.History.Add(new Movement(order,date,difference,now));
                }
            }
            foreach(var c in current.Values.Where(c=>c.Delivered>0 && !matched.Contains(c.Id) && rows.ContainsKey(Key(site,c.ItemId))))
                review.Add(order+" · "+c.Code+" · 해당 청구 불출 기록 없음 · 차감 제외");
            state.Pending.Remove(order);
        }
        foreach(var id in state.Pending.Keys.ToArray()){
            if(!active.Contains(id))state.Pending.Remove(id);
        }
    }
 }
}
