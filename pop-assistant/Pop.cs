using System;
using System.Collections.Generic;
using System.Linq;
using System.Diagnostics;

using System.Threading;
using System.Runtime.InteropServices;
using System.Windows.Automation;

class Pop:Win,IPanel {
    readonly uint pid;
    readonly IntPtr main;
    readonly Dictionary<string,IntPtr> ctl;
    public volatile string Stage="POP 연결";
    public Action Stop;
    public Action<string> Log;
    public Pop(Action stop,Action<string> log){
        Stop=stop;Log=log;
        var procs=Process.GetProcessesByName("ALPHAPOP");
        Need(procs.Length==1,"ALPHAPOP를 한 개만 실행한 뒤 수주를 검색하세요.");
        pid=(uint)procs[0].Id;
        var forms=Windows(pid,IntPtr.Zero).Where(h=>Title(h).IndexOf("Alpharobotics POP System",StringComparison.OrdinalIgnoreCase)>=0).ToList();
        Need(forms.Count==1,"POP 기본 화면을 찾지 못했습니다.");
        main=forms[0];ctl=Controls(main);
        Need(Enumerable.Range(1,3).All(n=>ctl.ContainsKey("gridControl"+n)),"POP 표 3개를 찾지 못했습니다. 최대화한 뒤 다시 시도하세요.");
    }
    IntPtr helper,progress;
    string preparation="";
    bool registration;
    Action<IntPtr> frontRequest;
    bool triedFront;
    public string WindowNote="연결 전";
    WindowStateKind Window(){
        Stop();
        var fg=GetForegroundWindow();
        var w=PopWindow.Identify(PID(main)==pid,IsWindowVisible(main),IsIconic(main),IsWindowEnabled(main),
            main,helper,fg,fg!=IntPtr.Zero&&PID(fg)==pid,progress);
        WindowNote=(registration?"등록":"조회")+" / "+w+preparation;
        return w;
    }
    public void Prepare(IntPtr owner,bool write,Action<IntPtr> requestFront,IntPtr indicator=default(IntPtr),Action showProgress=null){
        helper=owner;frontRequest=requestFront;progress=indicator;
        registration=write;
        Stage=write?"등록 창 준비":"목록 창 준비";
        if(!write){Ready();return;}
        // The progress window may briefly own foreground on some Windows desktops.
        // Never admit it as the registration target. Only a stable POP main window can proceed.
        bool shown=false,stable=false;
        var requested=new HashSet<WindowStateKind>();
        var timer=Stopwatch.StartNew();
        var trail=new List<WindowStateKind>();
        for(int attempt=0;attempt<150&&timer.ElapsedMilliseconds<15000;attempt++){
            var w=Window();
            if(trail.Count<8&&(trail.Count==0||trail.Last()!=w)){
                trail.Add(w);
                preparation=" · 준비 "+string.Join(" → ",trail);
                WindowNote="등록 / "+w+preparation;
            }
            bool own=w==WindowStateKind.Helper||w==WindowStateKind.Progress;
            if(!own&&w!=WindowStateKind.Transition&&w!=WindowStateKind.Other&&w!=WindowStateKind.Main)
                throw new Problem(PopWindow.Explain(w));
            if(own&&requested.Add(w)){
                Stop();
                requestFront(main);
            }
            if(!shown){
                shown=true;
                if(showProgress!=null)showProgress();
                continue;
            }
            if(w==WindowStateKind.Main){
                if(stable){Ready();return;}
                stable=true;Stage="POP 기본 창 확인 중";
            }else{
                stable=false;
                Stage="POP 제목 표시줄을 클릭하세요 · "+Math.Max(1,15-(int)timer.Elapsed.TotalSeconds)+"초 남음";
                if(attempt==1)Log("POP 전환 대기 중 · 15초 안에 POP 기본 창의 제목 표시줄을 클릭하세요. 아직 체크하지 않았습니다.");
            }
            Wait(100);
        }
        throw new Problem("15초 안에 POP 기본 창을 확인하지 못했습니다. POP 창을 확인하고 등록을 다시 눌러 주세요.");
    }
    void ReadFallback(){
        if(registration||triedFront||Window()!=WindowStateKind.Helper)return;
        triedFront=true;
        Log("표의 선택 행을 확인하기 위해 POP를 앞으로 전환합니다.");
        frontRequest(main);
        Wait(400);Ready();
    }
    void Ready(){
        var w=Window();
        for(int i=0;w==WindowStateKind.Transition&&i<10;i++){Wait(100);w=Window();}
        Need(PopWindow.Allowed(w,registration),PopWindow.Explain(w));
    }
    void RequireRegistration(){
        Need(registration,"조회 중에는 공정 등록을 할 수 없습니다.");
        Ready();
    }
    void Wait(int ms){for(int i=0;i<ms;i+=40){Stop();Thread.Sleep(Math.Min(40,ms-i));}Stop();}
    readonly Grid.Layout[] layouts=new Grid.Layout[4];
    int compactLists,compactProcesses;
    Grid observedMaster,observedDetail;
    int liveResults,liveMisses;
    long liveElapsed;
    void ResetLayout(){Array.Clear(layouts,0,layouts.Length);observedMaster=observedDetail=lastAim=null;aimAxis="";}
    Grid Table(int k,bool selectionOnly=false){
        var h=ctl["gridControl"+k];
        Need(GetAncestor(h,2)==main&&PID(h)==pid,"POP가 다시 시작되었습니다. 다시 불러오세요.");
        bool reuse=registration&&(selectionOnly||k==3);
        var grid=new Grid(h,k,!registration,selectionOnly,reuse?layouts[k]:null);
        if(reuse)layouts[k]=grid.Shape;
        if(registration&&selectionOnly){
            if(k==1)observedMaster=grid;
            if(k==2)observedDetail=grid;
        }
        if(grid.Compact&&k==3)compactProcesses++;
        if(selectionOnly){
            if(grid.DirectSelection)directReads++;else if(grid.Compact)compactLists++;else scanReads++;
        }
        return grid;
    }
    // Only observe the response to an already sent click using the live MSAA
    // cells located immediately before that click. Never authorize an input
    // from this path. The next click and final confirmation require fresh grids.
    State ReadResponse(Axis x,State prior,Person worker,out Grid g){
        if(lastAim!=null&&aimAxis==x.Key&&observedMaster!=null&&observedDetail!=null){
            var timer=Stopwatch.StartNew();
            try{
                Ready();
                var grids=new[]{observedMaster,observedDetail,lastAim};
                for(int i=0;i<grids.Length;i++){
                    var h=grids[i].H;
                    Need(h==ctl["gridControl"+(i+1)]&&GetAncestor(h,2)==main&&PID(h)==pid&&IsWindowEnabled(h),"표 변경");
                }
                // Selected() identifies the former row; Selected and Live()
                // on that row query the provider again, including quantities.
                var mr=observedMaster.Selected();
                var dr=observedDetail.Selected();
                Need(mr.Selected&&dr.Selected,"선택 행 변경");
                var actual=Index.Detail(dr.Live(),Index.Master(mr.Live()));
                Need(actual.Key==x.Key,"축 변경");
                long lookup=timer.ElapsedMilliseconds;
                Stop();
                var values=lastAim.Rows.Select(r=>r.Live()).ToList();
                var next=new State(values,actual.Serial){Qty=actual.Qty};
                prior.CheckDelta(next);
                prior.CheckAdvance(next,worker);
                Ready();
                LastProcess=DescribeProcess(values);
                long elapsed=timer.ElapsedMilliseconds;
                listTime+=lookup;processTime+=elapsed-lookup;
                readMs+=elapsed;snapshots++;liveResults++;
                g=lastAim;
                return next;
            }catch(Exception e)when(e is Problem||e is QuantityIssue||e is COMException||
                e is InvalidComObjectException||e is ArgumentException||e is NotSupportedException){
                liveMisses++;
            }finally{liveElapsed+=timer.ElapsedMilliseconds;}
        }
        return Snapshot(x,out g);
    }
    public string Diagnostic(IntPtr owner){
        helper=owner;
        var lines=new List<string>{"POP 공정 도우미 "+UpdateFeed.Display(UpdateFeed.Current)+" · 화면 구조"};
        Window();lines.Add("창 확인 · "+WindowNote);
        for(int i=1;i<=3;i++)try{lines.Add("표 "+i+" · "+Table(i).Describe(i));}catch{lines.Add("표 "+i+" 읽기 실패");}
        try{lines.Add("재조회 · "+(SearchButton()!=null?"검색 단추":BarcodeEmpty()?"F5 사용 가능":"생산지시번호 칸 또는 검색 단추 확인 필요"));}catch{lines.Add("재조회 경로 미확인");}
        return string.Join("\r\n",lines);
    }
    T Retry<T>(Func<T> f,int attempts=5,bool popupRead=false){
        for(int i=1;;i++){
            Stop();
            try{return f();}
            catch(Exception e)when((e is COMException||e is Problem||e is InvalidComObjectException)&&i<attempts){
                Wait(popupRead?Math.Min(8<<(i-1),250):registration?Math.Min(i*180,800):Math.Min(i*60,300));
            }
        }
    }
    static string Id(Row r,int k){Need(r.V.Length==(k==1?14:7),"표 열 개수 확인 필요");return r.V[k==1?1:6];}
    // Read-only navigation hints never supply stored values for a status or a write.
    readonly Dictionary<int,Grid> hints=new Dictionary<int,Grid>();
    Grid Stable(int k){
        return Retry(()=>{
            Ready();var a=Table(k);
            Need(a.Rows.Count>0,"목록 갱신 중이거나 빈 목록입니다.");
            if(!registration&&a.Rows.Count>1&&!triedFront&&Window()==WindowStateKind.Helper){
                try{a.Selected();}catch(Problem){ReadFallback();throw;}
            }
            string selected=Id(a.Selected(),k);
            if(!registration){
                hints[k]=a;
                return a;
            }
            var ids=a.Rows.Select(r=>Id(r,k)).ToList();
            Wait(60);var b=Table(k);
            Need(b.Rows.Count>0&&ids.SequenceEqual(b.Rows.Select(r=>Id(r,k)))&&selected==Id(b.Selected(),k),"목록 갱신 중이거나 빈 목록입니다.");
            return b;
        });
    }
    bool HintMove(int k,string target){
        Grid g;
        if(registration||!hints.TryGetValue(k,out g))return false;
        Ready();
        try{
            var row=g.Rows.FirstOrDefault(r=>Id(r,k)==target);
            if(row==null||!row.PointsTo(k,target))return false;
            if(!row.Selected){
                Navigate(g,row);
                // POP populates detail data synchronously in FocusedRowChanged.
                // Give a delayed selection a chance only when it is not visible yet.
                if(!row.Selected)Wait(20);
            }
            return row.Selected&&row.PointsTo(k,target);
        }catch(COMException){return false;}
        catch(InvalidComObjectException){return false;}
        catch(Problem){return false;}
    }
    void Key(Grid g,int vk){
        Ready();
        Need(GetAncestor(g.H,2)==main&&PID(g.H)==pid&&IsWindowEnabled(g.H),"대상 표가 변경되었습니다.");
        if(!registration)Need((g.H==ctl["gridControl1"]||g.H==ctl["gridControl2"])&&(vk==33||vk==34||vk==38||vk==40),"조회 모드에서 허용되지 않은 이동입니다.");
        Need(PostMessage(g.H,256,(IntPtr)vk,(IntPtr)1)&&PostMessage(g.H,257,(IntPtr)vk,(IntPtr)unchecked((int)0xc0000001)),"행 이동 실패");
        Wait(registration?(vk==116?40:vk==40?22:45):30);
    }
    // Page up only before visiting the first row. Once scanning, never seek
    // backwards. A virtual page must overlap and continue at the next ID.
    Row activeJob,activeAxis;
    Row ReadNext(Grid g,Row row,int k,string previous,string target){
        Stop();
        try{
            if(row.PointsTo(k,target)){
                Navigate(g,row);
                bool selected=row.Selected;
                if(!selected){Wait(20);selected=row.Selected;}
                if(selected&&row.PointsTo(k,target))return row;
            }
        }catch(COMException){}catch(InvalidComObjectException){}
        // MSAA selection may be unsupported or the table may have been rebuilt.
        var live=Stable(k);
        if(Id(live.Selected(),k)==previous){
            int next=live.Rows.IndexOf(live.Selected())+1;
            Need(next<live.Rows.Count&&Id(live.Rows[next],k)==target,"조회 중 목록 순서가 변경되었습니다.");
            Key(live,40);
            live=Stable(k);
            if(Id(live.Selected(),k)==previous){Wait(60);live=Stable(k);}
        }
        Need(Id(live.Selected(),k)==target,"다음 행의 번호가 일치하지 않습니다. 다시 조회하세요.");
        return live.Selected();
    }
    void ScanRows(int k,string job,int expected,Action<string[]> visit,Func<Grid,bool> batch=null){
        Need(!registration,"조회 모드에서만 목록을 불러옵니다.");
        Stage=k==1?"지시 목록 조회":"축 목록 조회";
        Grid g=Stable(k);
        if(k==2){
            for(int n=0;n<6&&g.Rows.Any(r=>!Id(r,k).StartsWith(job+"-",StringComparison.Ordinal));n++){
                Wait(30*(n+1));g=Stable(k);
            }
            Need(g.Rows.All(r=>Id(r,k).StartsWith(job+"-",StringComparison.Ordinal)),"지시 이동 후 축 목록이 바뀌지 않았습니다.");
        }
        bool complete=k==2&&expected==g.Rows.Count;
        if(complete&&batch!=null&&g.Rows.Any(r=>string.IsNullOrEmpty(r.V[4]))){
            if(batch(g))return;
            // An optional batch may have navigated before falling back.
            g=Stable(k);
            Need(g.Rows.Count==expected&&g.Rows.All(r=>Id(r,k).StartsWith(job+"-",StringComparison.Ordinal)),"축 목록 변경");
        }
        if(g.Rows.Count>1&&(!complete||g.Selected()!=g.Rows[0])){
            for(int i=0;;i++){
                Need(i<400,"첫 행 확인 실패");
                string before=Id(g.Selected(),k);
                Key(g,33);g=Stable(k);
                if(before==Id(g.Selected(),k)||complete&&g.Selected()==g.Rows[0]){
                    Need(g.Selected()==g.Rows[0],"표의 첫 행으로 이동하지 못했습니다.");break;
                }
            }
        }
        var seen=new List<string>();
        for(int page=0;page<3000;page++){
            Stop();
            var keys=g.Rows.Select(r=>Id(r,k)).ToList();
            int old=seen.Count;
            Index.AddPage(seen,keys);
            int start=keys.Count-(seen.Count-old);
            Need(start<keys.Count&&g.Selected()==g.Rows[start],"스크롤 경계에서 다음 행을 확인하지 못했습니다.");
            if(k==1)Need(g.Rows.Select(r=>Index.Master(r.V).Order).Distinct().Count()==1,"POP에서 먼저 수주 한 건만 검색해 주세요.");
            for(int i=start;i<keys.Count;i++){
                Stop();
                Row row=i==start?g.Selected():ReadNext(g,g.Rows[i],k,keys[i-1],keys[i]);
                if(k==1)activeJob=row;else activeAxis=row;
                visit(row.V);
            }
            if(g.Rows.Count==1||k==2&&seen.Count==expected)return;
            Key(g,40);g=Stable(k);
            if(Id(g.Selected(),k)==keys.Last()){
                Wait(80);g=Stable(k);
                if(Id(g.Selected(),k)==keys.Last()){
                    Need(Id(g.Rows.Last(),k)==keys.Last(),"끝 행을 확인하지 못했습니다.");return;
                }
            }
        }
        throw new Problem("페이지 범위를 확인하세요.");
    }
    void Navigate(Grid g,Row row){
        Ready();
        Need((g.H==ctl["gridControl1"]||g.H==ctl["gridControl2"])&&GetAncestor(g.H,2)==main&&PID(g.H)==pid&&IsWindowEnabled(g.H),"목록이 변경되었습니다.");
        if(!registration){
            // Select a data row through MSAA. No screen coordinates or clicks while reading.
            g.SelectForRead(row);
        }else{
            try{g.Focus(row,1,main);}catch(Problem){Ready();}
        }
    }
    void Move(int k,string target,bool useHint=true){
        Stage=k==1?"생산지시 이동":"축 이동";
        if(useHint&&HintMove(k,target))return;
        var g=Stable(k);
        for(int i=0;i<450;i++){
            string current=Id(g.Selected(),k);if(current==target)return;
            var row=g.Rows.SingleOrDefault(r=>Id(r,k)==target);
            if(row!=null){
                Navigate(g,row);
                Wait(registration?55:35);g=Stable(k);if(Id(g.Selected(),k)==target)return;
                row=g.Rows.SingleOrDefault(r=>Id(r,k)==target);
                if(row!=null){
                    int distance=g.Rows.IndexOf(row)-g.Rows.IndexOf(g.Selected());
                    Key(g,distance<0?38:40);
                }else continue;
            }else{
                // Locate a virtualized target from the first row, advancing by one page.
                if(i==0){for(int j=0;j<400;j++){var old=Id(g.Selected(),k);Key(g,33);g=Stable(k);if(Id(g.Selected(),k)==old)break;}continue;}
                Key(g,34);
            }
            g=Stable(k);
            if(Id(g.Selected(),k)==current&&!registration&&!triedFront&&Window()==WindowStateKind.Helper){
                ReadFallback();g=Stable(k);continue;
            }
            Need(Id(g.Selected(),k)!=current,"대상 번호로 이동하지 못했습니다. POP 목록을 확인하세요.");
        }
        throw new Problem("지시번호 이동 한도 초과");
    }
    public string PreviewIssue="";
    State PreviewSample(string serial){
        Ready();
        var rows=Table(3).Rows.Select(r=>r.V).ToList();
        LastProcess=DescribeProcess(rows);
        return new State(rows,serial);
    }
    Axis PreviewSelection(Axis m,Axis x){
        try{
            var row=activeAxis;
            if(row!=null&&row.Selected){
                var live=Index.Detail(row.Live(),m);
                if(live.Key==x.Key&&live.Serial==x.Serial)return live;
            }
        }catch(COMException){}catch(InvalidComObjectException){}catch(Problem){}
        return Index.Detail(Table(2).Selected().V,m);
    }
    void PreviewAxis(Axis m,Axis x){
        LastProcess="";
        Stage="축 상태 자동 확인";
        try{
            var s=Retry(()=>{
                var sample=PreviewSample(x.Serial);
                var live=PreviewSelection(m,x);
                Need(live.Key==x.Key,"선택된 축이 변경되었습니다.");
                Need(live.Serial==sample.Serial,"시리얼 갱신 중");
                VerifyPreviewJob(m);
                sample.Qty=m.Qty;
                return sample;
            },2);
            s.CheckCount();
            x.Observe(s);
        }catch(QuantityIssue q){
            x.NeedsReview=true;x.Preview="확인 필요 · "+q.Message;
            if(PreviewIssue=="")PreviewIssue=x.Preview;
        }catch(Exception e)when(e is Problem||e is COMException||e is InvalidComObjectException){
            Ready();
            var live=Index.Detail(Table(2).Selected().V,m);
            Need(live.Key==x.Key,"축 번호 또는 품번이 변경되었습니다. 수주를 다시 불러오세요.");
            VerifyPreviewJob(m);
            x.NeedsReview=true;
            x.Preview="확인 필요 · "+(e is Problem?e.Message:"공정표 읽기 실패");
            if(PreviewIssue=="")PreviewIssue=x.Preview+"\r\n"+LastProcess;
        }
    }
    void VerifyPreviewJob(Axis m){
        Ready();
        try{
            var row=activeJob;
            if(row!=null&&row.Selected&&Index.Master(row.Live()).Key==m.Key)return;
        }catch(COMException){}catch(InvalidComObjectException){}catch(Problem){}
        var current=Index.Master(Table(1).Selected().V);
        Need(current.Key==m.Key,"수주·생산지시 또는 품번이 변경되었습니다. 다시 불러오세요.");
    }
    public string LoadTiming="";
    // A complete detail page already contains the part, serial and axis ID.
    // Only open process sheets here for axes that might already be packed.
    // An uninspected axis has no inferred process flags and must pass Read().
    List<Axis> BatchPreview(Grid page,Axis m){
        if(m.Qty.Planned!=page.Rows.Count||m.Qty.Finished<0||m.Qty.Finished>m.Qty.Planned)return null;
        var group=page.Rows.Select(r=>Index.Detail(r.V,m)).ToList();
        Need(group.Select(x=>x.Id).Distinct().Count()==group.Count,"중복 축이 있습니다.");
        if(group.Any(x=>!string.IsNullOrEmpty(x.Serial)&&!Rules.Serial(x.Serial))||
           group.Count(x=>Rules.Serial(x.Serial))<m.Qty.Finished)return null;
        if(group.All(x=>Rules.Serial(x.Serial)))return null;
        VerifyPreviewJob(m);
        for(int i=0;i<group.Count;i++){
            Stop();
            var x=group[i];
            if(string.IsNullOrEmpty(x.Serial)){
                x.PendingPreview=true;
                x.Preview="일괄 조회 · 등록 시 공정 확인";
                continue;
            }
            // Existing serials can include both partially processed and packed axes.
            activeAxis=page.Rows[i];
            if(!HintMove(2,x.Id)||!activeAxis.Selected||!activeAxis.PointsTo(2,x.Id))return null;
            PreviewAxis(m,x);
        }
        VerifyPreviewJob(m);
        return group;
    }
    public List<Axis> LoadOrder(Action<Axis> append=null,bool quick=false){
        Need(!registration,"조회 모드에서만 목록을 불러옵니다.");
        var watch=Stopwatch.StartNew();
        long first=0;
        var result=new List<Axis>();
        var ids=new HashSet<string>();
        var jobs=new HashSet<string>();
        string order=null;int batches=0;
        PreviewIssue="";
        ScanRows(1,null,0,master=>{
            var m=Index.Master(master);
            if(order==null)order=m.Order;
            Need(order==m.Order,"POP에서 먼저 수주 한 건만 검색해 주세요.");
            Need(jobs.Add(m.Job),"생산지시 중복");
            int before=result.Count;
            Action<Axis> add=x=>{
                x.JobIndex=jobs.Count-1;x.AxisIndex=result.Count-before;
                Need(ids.Add(x.Id),"중복 축이 있습니다.");
                Stop();
                result.Add(x);
                if(result.Count==1)first=watch.ElapsedMilliseconds;
                if(append!=null)append(x);
            };
            Func<Grid,bool> batch=page=>{
                var group=BatchPreview(page,m);
                if(group==null)return false;
                batches++;
                foreach(var x in group)add(x);
                return true;
            };
            ScanRows(2,m.Job,m.Qty.Planned,detail=>{
                var x=Index.Detail(detail,m);
                PreviewAxis(m,x);
                add(x);
            },quick?batch:null);
            Need(result.Count>before&&(m.Qty.Planned<=0||result.Count-before==m.Qty.Planned),"지시수량과 조회된 축 수가 다릅니다. POP 목록을 확인하세요.");
        });
        Stop();
        LoadTiming=(quick?"빠른 조회 ":"상세 조회 ")+jobs.Count+"건 / "+result.Count+"축 · 일괄 "+batches+"건 / "+result.Count(x=>x.PendingPreview)+"축 · 첫 축 "+first+"ms · 전체 "+watch.ElapsedMilliseconds+"ms";
        return result;
    }
    // The ordinal is only a hint. Resolve the live ID before navigating,
    // and require fresh full-axis verification before any process click.
    // Hint only for adjacent rows on the same job. Never use cached quantities,
    // workers, serials or process flags in a registration decision.
    Grid previousPage;
    Grid jobPage;
    Row jobRow;
    Axis entering;
    int quickStarts,navigationSamples,packingReads,entrances;
    long packingReadMs,enterMs;
    void RememberPosition(int k,Grid g,Row row){
        if(k==1){jobPage=g;jobRow=row;}
        else{previousPage=g;previousIndex=g.Rows.IndexOf(row);}
    }
    bool CheckPosition(int k,Grid g,string target){
        var row=g.Selected();
        if(Id(row,k)!=target)return false;
        RememberPosition(k,g,row);
        return true;
    }
    // Reuse only the row addresses from navigation for the initial sample.
    // Resolve both live selections and all business fields. Before any click
    // CheckOnce always acquires another independent snapshot after aiming.
    Axis ReadPosition(Axis x){
        if(jobRow==null||jobPage==null||previousPage==null||
           previousIndex<0||previousIndex>=previousPage.Rows.Count)return null;
        RequireRegistration();
        try{
            var detail=previousPage.Rows[previousIndex];
            if(jobPage.H!=ctl["gridControl1"]||previousPage.H!=ctl["gridControl2"])return null;
            foreach(var grid in new[]{jobPage,previousPage})
                if(GetAncestor(grid.H,2)!=main||PID(grid.H)!=pid||!IsWindowEnabled(grid.H))return null;
            if(!jobRow.Selected||!detail.Selected)return null;
            var current=Index.Detail(detail.Live(),Index.Master(jobRow.Live()));
            if(current.Key!=x.Key||current.Serial!=(x.Serial??""))return null;
            current.Qty.Validate();
            navigationSamples++;
            return current;
        }catch(Exception e)when(e is COMException||e is InvalidComObjectException||e is Problem||
            e is ArgumentException||e is NotSupportedException||e is QuantityIssue){return null;}
    }
    public void GoForRun(Axis x){
        RequireRegistration();
        entering=null;
        var move=Stopwatch.StartNew();
        // Refresh the navigation hints from the most recent fully confirmed
        // table. accSelection sometimes returns only one row: keep the page
        // from Locate in that case, subject to live ID checks in AdvanceOnPage.
        if(lastLocated!=null&&lastLocated.Order==x.Order&&lastLocated.Job==x.Job){
            if(observedMaster!=null)RememberPosition(1,observedMaster,observedMaster.Selected());
            if(observedDetail!=null&&observedDetail.Rows.Count>1)
                RememberPosition(2,observedDetail,observedDetail.Selected());
        }else{jobPage=null;jobRow=null;}
        Go(x);
        enterMs+=move.ElapsedMilliseconds;entrances++;
        entering=x;
        firstClickTimer=Stopwatch.StartNew();
    }
    int previousIndex;
    bool AdvanceOnPage(Axis x){
        var page=previousPage;
        previousPage=null;
        if(page==null||lastLocated==null||lastLocated.Order!=x.Order||lastLocated.Job!=x.Job||
           x.AxisIndex!=lastLocated.AxisIndex+1||previousIndex<0||previousIndex+1>=page.Rows.Count)return false;
        try{
            var current=page.Rows[previousIndex];
            var next=page.Rows[previousIndex+1];
            if(!current.Selected||!current.PointsTo(2,lastLocated.Id)||!next.PointsTo(2,x.Id))return false;
            RequireRegistration();
            Need(page.H==ctl["gridControl2"]&&GetAncestor(page.H,2)==main&&PID(page.H)==pid&&IsWindowEnabled(page.H),"축 목록 갱신 중");
            // Selection only; never send a positional click through a reused handle.
            // Some POP installations ignore MSAA selection. If this occurs,
            // use one Down on the next verified adjacent transition. Never
            // issue both requests for the same move or use old coordinates.
            if(usePageKey)Key(page,40);
            else page.SelectForRead(next);
            bool moved=next.Selected;
            if(!moved){Wait(8);moved=next.Selected;}
            if(!moved&&!usePageKey){Wait(16);moved=next.Selected;}
            if(!moved){
                if(current.Selected&&current.PointsTo(2,lastLocated.Id))usePageKey=!usePageKey;
                return false;
            }
            if(!next.PointsTo(2,x.Id)||current.Selected)return false;
            previousPage=page;
            previousIndex++;
            pageMoves++;
            return true;
        }catch(COMException){}catch(InvalidComObjectException){}catch(Problem){}
        return false;
    }
    int pageMoves;
    bool usePageKey;
    Axis lastLocated;
    long moveMs;
    bool Locate(int k,Axis x,Grid initial=null){
        RequireRegistration();
        string target=k==1?x.Job:x.Id;
        int ordinal=k==1?x.JobIndex:x.AxisIndex;
        try{
            var g=initial??Table(k);
            var selected=g.Selected();
            string current=Id(selected,k);
            if(current==target){
                RememberPosition(k,g,selected);
                return true;
            }
            int next=g.Rows.IndexOf(selected)+1;
            var row=ordinal>=0&&ordinal<g.Rows.Count?g.Rows[ordinal]:null;
            if(row==null||!row.PointsTo(k,target)){
                row=next<g.Rows.Count?g.Rows[next]:null;
                if(row==null||!row.PointsTo(k,target)){
                    bool adjacent=lastLocated!=null&&lastLocated.Order==x.Order&&ordinal>0&&
                        (k==1?current==lastLocated.Job&&ordinal==lastLocated.JobIndex+1:
                        current==lastLocated.Id&&x.Job==lastLocated.Job&&ordinal==lastLocated.AxisIndex+1);
                    if(next==g.Rows.Count&&adjacent){
                        // Cross a virtual page boundary with one Down instead of rewinding.
                        Key(g,40);
                        return CheckPosition(k,Table(k),target);
                    }
                    row=g.Rows.FirstOrDefault(r=>r.PointsTo(k,target));
                }
            }
            if(row==null||Id(row,k)!=target)return false;
            Navigate(g,row);
            if(row.Selected&&row.PointsTo(k,target)){
                RememberPosition(k,g,row);
                return true;
            }
            Wait(8);
            var live=Table(k);
            if(Id(live.Selected(),k)==current){Wait(35);live=Table(k);}
            return CheckPosition(k,live,target);
        }catch(COMException){return false;}
        catch(InvalidComObjectException){return false;}
        catch(Problem){Ready();return false;}
    }
    string previousJob="";
    Axis firstRead;
    public void Go(Axis x){
        ResetLayout();
        LastProcess="";firstRead=null;
        if(registration){
            RequireRegistration();
            var moving=Stopwatch.StartNew();
            // Reuse the order check for navigation. For successive axes on
            // the same job, the detail ID proves whether navigation is needed.
            Stage="축 이동";
            if(AdvanceOnPage(x)){
                lastLocated=x;moveMs+=moving.ElapsedMilliseconds;return;
            }
            bool same=lastLocated!=null&&lastLocated.Job==x.Job&&lastLocated.Order==x.Order;
            Grid detail=null;
            if(same){
                detail=Table(2);
                same=Id(detail.Selected(),2).StartsWith(x.Job+"-",StringComparison.Ordinal);
            }
            if(!same){
                Stage="생산지시 이동";
                detail=null;
                var master=Table(1);
                Need(Index.Master(master.Selected().V).Order==x.Order,"POP 수주가 변경되었습니다. 수주를 다시 불러오세요.");
                if(!Locate(1,x,master))Move(1,x.Job);
            }
            Stage="축 이동";
            if(!Locate(2,x,detail))Move(2,x.Id);
            lastLocated=x;moveMs+=moving.ElapsedMilliseconds;
            // Never register from a navigation result alone.
            return;
        }
        Move(1,x.Job);
        if(previousJob!=x.Job)hints.Remove(2);
        previousJob=x.Job;
        Move(2,x.Id);
        try{firstRead=Match(x);}
        catch(Problem){Ready();Move(1,x.Job,false);Move(2,x.Id,false);firstRead=Match(x);}
    }
    // Only read the interrupted axis. Never run a search or use process
    // controls, even when the selected job moved before cancellation.
    public State Recheck(Axis x){
        Need(!registration&&x.Interrupted,"정지한 축만 조회할 수 있습니다.");
        Ready();
        var m=Index.Master(Table(1).Selected().V);
        Need(m.Order==x.Order,"POP 수주번호가 다릅니다.");
        if(m.Job!=x.Job)Move(1,x.Job);
        Ready();
        var detail=Retry(()=>{
            var g=Table(2);
            Need(Id(g.Selected(),2).StartsWith(x.Job+"-",StringComparison.Ordinal),"선택한 지시의 축 목록이 갱신 중입니다.");
            return g;
        });
        if(Id(detail.Selected(),2)!=x.Id)Move(2,x.Id);
        firstRead=null;
        // An already-sent check may still be settling. Accept forward progress
        // only, and require two matching readings from this exact axis.
        State last=x.Verified;
        for(int n=0;n<6;n++){
            var current=Retry(()=>{Grid grid;return Snapshot(x,out grid);});
            current.CheckCount();
            Need(string.IsNullOrEmpty(x.Serial)||current.Serial==x.Serial,"기존 시리얼과 일치하지 않습니다.");
            if(last!=null)last.RequireConsistent(current);
            if(n>0&&last.Signature==current.Signature){
                last.Qty.Expect(current.Qty,0);
                Stop();
                return current;
            }
            last=current;
            Wait(90);
        }
        throw new Problem("정지한 축의 상태가 아직 갱신 중입니다.");
    }
    Axis Match(Axis target){
        Ready();var m=Index.Master(Table(1,true).Selected().V);
        var a=Index.Detail(Table(2,true).Selected().V,m);
        Need(a.Key==target.Key,"수주·축 번호 또는 품번이 변경되었습니다.");return a;
    }
    public string LastProcess="";
    Grid lastAim;
    string aimAxis="";
    long readMs,listTime,processTime;
    int snapshots;
    State Snapshot(Axis x,out Grid g,bool usePosition=false){
        // Only the optional first sample can use the live navigation rows.
        var watchRead=Stopwatch.StartNew();
        var prior=firstRead;firstRead=null;
        var a=usePosition?ReadPosition(x):null;
        if(a==null)a=!registration&&prior!=null&&prior.Key==x.Key?prior:Match(x);
        if(registration)a.Qty.Validate();
        long lookup=watchRead.ElapsedMilliseconds;
        Ready();g=Table(3);
        if(registration){lastAim=g;aimAxis=x.Key;}
        var rows=g.Rows.Select(r=>r.V).ToList();
        LastProcess=DescribeProcess(rows);
        var state=new State(rows,a.Serial){Qty=a.Qty};
        long elapsed=watchRead.ElapsedMilliseconds;
        listTime+=lookup;processTime+=elapsed-lookup;
        readMs+=elapsed;
        snapshots++;
        return state;
    }
    public State Read(Axis x,bool confirmPacking=false){
        Stage=confirmPacking?"포장 완료 재확인":"공정표 판독";
        bool initial=registration&&!confirmPacking&&ReferenceEquals(entering,x);
        entering=null;
        var confirm=confirmPacking?Stopwatch.StartNew():null;
        return Retry(()=>{
            Grid g;
            var interval=Stopwatch.StartNew();
            bool first=initial;
            initial=false;
            var s=Snapshot(x,out g,first);
            // The runner already has a complete post-click sample. It compares
            // that sample to this fresh one before advancing to the next axis.
            if(confirmPacking&&registration){
                packingReadMs+=confirm.ElapsedMilliseconds;packingReads++;
                return s;
            }
            int remaining=(registration?24:40)-(int)interval.ElapsedMilliseconds;
            if(remaining>0)Wait(remaining);
            // A new, untouched axis gets its second verification immediately
            // before the click. Completed axes, resumed work and recovery
            // still require two matching samples here.
            if(first&&s.Pos==0&&string.IsNullOrEmpty(x.Serial)&&!x.NeedsReview&&!x.Interrupted&&
               (x.Verified==null||x.Verified.Pos==0)&&x.Packed!=true){
                s.CheckCount();
                quickStarts++;
                return s;
            }
            var t=Snapshot(x,out g);
            if(registration)s.Qty.Expect(t.Qty,0);
            State.Verify(s.Signature==t.Signature,"공정표 갱신 중");return t;});
    }
    IntPtr barcodeField;
    bool BarcodeEmpty(){
        if(!ctl.ContainsKey("toolStrip1"))return false;
        // Only reuse a validated handle, never the contents of the search field.
        AutomationElement field=null;
        if(barcodeField!=IntPtr.Zero&&PID(barcodeField)==pid&&GetAncestor(barcodeField,2)==main&&IsWindowVisible(barcodeField)){
            try{
                var candidate=AutomationElement.FromHandle(barcodeField);
                if(candidate.Current.AutomationId=="tbPdtCmd_No")field=candidate;
            }catch(ElementNotAvailableException){}
        }
        if(field==null){
            var fields=Windows(pid,main).Where(h=>{try{return AutomationElement.FromHandle(h).Current.AutomationId=="tbPdtCmd_No";}catch{return false;}}).ToList();
            if(fields.Count!=1)return false;
            barcodeField=fields[0];
            field=AutomationElement.FromHandle(barcodeField);
        }
        object value;
        if(!field.TryGetCurrentPattern(ValuePattern.Pattern,out value)){
            var edits=field.FindAll(TreeScope.Descendants,new PropertyCondition(AutomationElement.ControlTypeProperty,ControlType.Edit));
            if(edits.Count!=1||!edits[0].TryGetCurrentPattern(ValuePattern.Pattern,out value))return false;
        }
        return string.IsNullOrWhiteSpace(((ValuePattern)value).Current.Value);
    }
    AutomationElement SearchButton(){
        if(!ctl.ContainsKey("toolStrip1"))return null;
        var items=AutomationElement.FromHandle(ctl["toolStrip1"]).FindAll(TreeScope.Descendants,
            new PropertyCondition(AutomationElement.ControlTypeProperty,ControlType.Button));
        var hits=items.Cast<AutomationElement>().Where(b=>Clean(b.Current.Name)=="검색"&&b.Current.IsEnabled&&!b.Current.IsOffscreen).ToList();
        return hits.Count==1?hits[0]:null;
    }
    int directReads,scanReads;
    public long ReloadMs,SlowestMs;
    public int Searches{get;private set;}
    public string SlowestStep="";
    public string Timing{get{return "지시·축 이동 합계 "+moveMs+"ms · 전체 재검색 "+Searches+"회 · 합계 "+ReloadMs+"ms · 가장 오래 걸린 체크 "+(SlowestStep==""?"없음":SlowestStep+" "+SlowestMs+"ms")+
        "\r\n체크 "+requestsSent+"회 · 추가 간격 "+PauseMs+"ms (대기 합계 "+pauseTotal+"ms) · 사원 선택 "+employeeMs+"ms"+
        "\r\n공정 판독 "+snapshots+"회 / "+readMs+"ms · 선택 행 직접 확인 "+directReads+"회 / 목록 판독 "+scanReads+"회 · 인접 축 이동 "+pageMoves+"회"+
        "\r\n평균 · 클릭 준비 "+Mean(beforeClickMs,requestsSent)+" · 체크→사원창 "+Mean(openMs,opened)+
        " · 사원 선택 "+Mean(employeeMs,chosen)+" · 선택→반영 확인 "+Mean(appliedMs,applied)+" · 종료 반영 "+Mean(endMs,ended)+
        "\r\n사원 처리 합계 · 표 찾기 "+lookupMs+"ms · 명단 확인 "+rosterMs+"ms · 선택 확인 "+confirmMs+
        "ms · 선택 행 직접 확인 "+directEmployees+"회 / 선택 표시 확인 "+compactEmployees+"회 / 명단 재조회 "+fullEmployees+"회"+
        "\r\n목록 판독 "+listTime+"ms · 공정표 판독 "+processTime+"ms · 목록 선택 표시 확인 "+compactLists+"회 · 공정표 간소화 "+compactProcesses+"회"+
        "\r\n체크 응답 · 현재 셀 확인 "+liveResults+"회 / 전체 판독 전환 "+liveMisses+"회 · 현재 셀 조회 합계 "+liveElapsed+"ms"+
        "\r\n축 전환 평균 · 출력창 표시 "+Mean(packBoxMs,packBoxes)+" · 포장 최종 확인 "+Mean(packingReadMs,packingReads)+
        " · 축 찾기 "+Mean(enterMs,entrances)+" · 축 이동 후 첫 클릭 "+Mean(startClickMs,startClicks)+
        "\r\n첫 판독 · 이동 행 활용 "+navigationSamples+"회 · 미시작 축 중복 조회 생략 "+quickStarts+"회";}}
    public State Reload(Axis x){
        ResetLayout();
        var watch=Stopwatch.StartNew();
        Stage="이상 감지 · POP 재조회";RequireRegistration();
        Match(x);
        var button=SearchButton();
        if(button!=null){
            object p;
            Need(button.TryGetCurrentPattern(InvokePattern.Pattern,out p),"검색 버튼 실행 불가");
            RequireRegistration();Searches++;((InvokePattern)p).Invoke();
        }else{
            // The POP main form handles F5. It clears the barcode search field.
            Need(BarcodeEmpty(),"POP 검색 단추를 찾지 못했습니다. 생산지시번호 칸을 비워 주세요.");
            var grid=Table(1);RequireRegistration();Searches++;Key(grid,116);
        }
        Wait(300);Go(x);
        var state=Read(x);
        ReloadMs+=watch.ElapsedMilliseconds;
        return state;
    }
    public Action<string[]> Found;
    static string[] Roster(Grid grid){
        return grid.Rows.Where(r=>r.V.Length==2&&System.Text.RegularExpressions.Regex.IsMatch(r.V[0],@"^\d+$")&&r.V[1]!="")
               .Select(r=>r.V[1]+"/"+r.V[0]).Distinct().ToArray();
    }
    public string[] People(){
        var windows=Windows(pid,IntPtr.Zero).Where(w=>Title(w).Contains("PG01F1100")).ToList();
        Need(windows.Count==1&&!IsWindowEnabled(main),"사원창이 필요합니다.");
        var names=Roster(new Grid(Controls(windows[0])["gridControl1"]));
        Need(names.Length>0,"사원 정보가 없습니다.");return names;
    }
    string[] lastRoster;
    string employeeClass;
    int directEmployees,fullEmployees,compactEmployees;
    long lookupMs,rosterMs,confirmMs;
    void WorkerWindow(IntPtr popup,IntPtr grid){
        Stop();
        Need(registration&&PID(popup)==pid&&!IsWindowEnabled(main)&&GetForegroundWindow()==popup&&
            Title(popup).Contains("PG01F1100"),"사원창 확인 필요");
        if(grid!=IntPtr.Zero)Need(PID(grid)==pid&&GetAncestor(grid,2)==popup&&IsWindowVisible(grid)&&
            IsWindowEnabled(grid),"사원 목록 갱신 중");
    }
    IntPtr EmployeeGrid(IntPtr popup){
        WorkerWindow(popup,IntPtr.Zero);
        // Only the native class is a hint. Resolve the current HWND and automation
        // ID on every popup. A descendant UIA query also walks all virtual cells.
        string hint=employeeClass??Class(ctl["gridControl1"]);
        var candidates=Windows(pid,popup).Where(w=>Class(w)==hint).Take(2).ToList();
        if(hint!=""&&candidates.Count==1){
            var candidate=candidates[0];
            try{
                if(AutomationElement.FromHandle(candidate).Current.AutomationId=="gridControl1"){
                    WorkerWindow(popup,candidate);
                    return candidate;
                }
            }catch(Exception e)when(e is ElementNotAvailableException||e is InvalidOperationException||
                e is COMException||e is NotSupportedException||e is ArgumentException){}
        }
        IntPtr h;
        Need(Controls(popup).TryGetValue("gridControl1",out h),"사원 표가 없습니다.");
        WorkerWindow(popup,h);
        employeeClass=Class(h);
        return h;
    }
    void Employee(IntPtr popup,Person worker){
        Stage="사원 표 찾기";
        var timer=Stopwatch.StartNew();
        var h=Retry(()=>EmployeeGrid(popup),8,true);
        lookupMs+=timer.ElapsedMilliseconds;
        timer.Restart();
        Stage="사원명 · 사번 확인";
        int index=-1;
        var a=Retry(()=>{
            WorkerWindow(popup,h);
            var grid=new Grid(h,4);
            // Always resolve the person against this popup's complete live list.
            // This also rejects ambiguous names and duplicate employee codes.
            Need(grid.Rows.Count>0&&grid.Rows.All(r=>r.V.Length==2),"사원 목록 갱신 중");
            index=worker.Find(grid.Rows.Select(r=>r.V).ToList());
            return grid;
        },10,true);
        rosterMs+=timer.ElapsedMilliseconds;
        timer.Restart();
        Stage="사원 선택";
        var row=a.Rows[index];
        bool focus=a.Rows.Count>1&&!row.Selected;
        WorkerWindow(popup,h);
        if(focus)a.Focus(row,1,popup);
        var selected=Retry(()=>{
            WorkerWindow(popup,h);
            // The original row may move after focus. Read the live unique
            // selection and verify BOTH values, never reuse the old row index.
            var fresh=new Grid(h,4,false,true,a.Shape);
            var current=fresh.Selected();
            if(!fresh.DirectSelection&&!fresh.Compact){
                Need(fresh.Rows.All(r=>r.V.Length==2),"사원 목록 갱신 중");
                int found=worker.Find(fresh.Rows.Select(r=>r.V).ToList());
                Need(current==fresh.Rows[found],"사원 선택을 확인하지 못했습니다.");
            }
            var values=current.V;
            Need(values.Length==2&&values[0]==worker.Code&&values[1]==worker.Name,
                "선택된 사원명 또는 사번이 다릅니다.");
            if(fresh.DirectSelection)directEmployees++;else if(fresh.Compact)compactEmployees++;else fullEmployees++;
            return current.C[1];
        },8,true);
        WorkerWindow(popup,h);
        SendCell(h,popup,selected,true);
        confirmMs+=timer.ElapsedMilliseconds;
        // Update the helper's suggestions only after sending the confirmed choice.
        if(Found!=null){
            var names=Roster(a);
            if(lastRoster==null||!lastRoster.SequenceEqual(names)){Found(names);lastRoster=names;}
        }
    }
    void CancelBox(IntPtr popup){
        Need(registration,"조회 중에는 출력 질문에 응답하지 않습니다.");Stage="박스 출력 취소";
        var button=Retry(()=>{
            Need(GetForegroundWindow()==popup&&PID(popup)==pid&&!IsWindowEnabled(main),"박스 라벨 창 확인 필요");
            var body=Windows(pid,popup).Where(h=>Class(h)=="Static").Select(Title).Where(Box).ToList();
            var cancel=GetDlgItem(popup,2);
            Need(body.Count==1&&Title(popup)=="도움말"&&PID(cancel)==pid&&Class(cancel)=="Button"&&
                (Title(cancel)=="취소"||Title(cancel)=="Cancel")&&IsWindowEnabled(cancel)&&IsWindowVisible(cancel),"박스 라벨 질문이 맞는지 직접 확인해 주세요.");
            return cancel;
        },6,true);
        Stop();Need(GetForegroundWindow()==popup&&GetDlgItem(popup,2)==button&&PostMessage(button,245,IntPtr.Zero,IntPtr.Zero),"박스 출력 취소 요청 실패");
    }
    public int PauseMs;
    Stopwatch firstClickTimer;
    long startClickMs,packBoxMs;
    int startClicks,packBoxes;
    bool expectBox;
    long pauseTotal,employeeMs;
    long beforeClickMs,openMs,appliedMs,endMs;
    int opened,chosen,applied,ended;
    static string Mean(long total,int n){return n==0?"—":(total/(double)n).ToString("0.0")+"ms ("+n+"회)";}
    public string RequestNote="이번 등록에서 공정 체크 요청을 보내지 않았습니다.";
    int requestsSent;
    public string ActionTrace="";
    void Trace(string text){
        ActionTrace+=text+"\r\n";
        if(ActionTrace.Length>1400)ActionTrace=ActionTrace.Substring(ActionTrace.IndexOf('\n')+1);
    }
    public void RecordVerification(string text){Trace(text);}
    public State Act(Axis x,State s,Person p){
        Need(PauseMs>=0&&PauseMs<=2000,"체크 간격 설정을 확인하세요.");
        if(requestsSent>0&&PauseMs>0){
            Stage="체크 간격 대기 · "+PauseMs+"ms";
            var paused=Stopwatch.StartNew();
            Wait(PauseMs);
            pauseTotal+=paused.ElapsedMilliseconds;
        }
        var watch=Stopwatch.StartNew();
        try{return CheckOnce(x,s,p);}
        finally{
            long ms=watch.ElapsedMilliseconds;
            if(ms>SlowestMs){SlowestMs=ms;SlowestStep=s.Next;}
            Trace(s.Next+" · "+ms+"ms");
        }
    }
    State CheckOnce(Axis x,State s,Person p){
        var preparationTimer=Stopwatch.StartNew();
        RequireRegistration();Stage=s.Kind+" "+s.Next;
        bool start=s.Pos%2==0;
        // Reuse a verified layout for pointer movement only. No click until
        // the fresh snapshot below confirms axis, worker, state and location.
        Grid g=aimAxis==x.Key?lastAim:null;
        lastAim=null;
        if(g==null){
            var now=Snapshot(x,out g);
            Need(now.Signature==s.Signature,"입력 직전 공정 상태가 바뀌었습니다.");
        }
        var cells=g.Rows[s.Pos/2].C;
        int col=start?0:6;
        var left=cells[0].Bounds();var right=cells[6].Bounds();
        Need(left.Left<cells[2].Bounds().Left&&right.Left>cells[5].Bounds().Left&&left.Width>0&&right.Width>0&&
             !Flag(cells[col].Value),"시작·종료 칸의 위치 또는 값이 다릅니다.");
        RequireRegistration();
        Stage=s.Next+" · 체크칸 위치 확인";
        var pt=AimCheck(g.H,main,cells[col]);
        // Reading the selected axis and live cells also gives POP time to
        // process pointer movement. Only wait out the remaining settling time.
        var hover=Stopwatch.StartNew();
        Grid fresh;
        var before=Snapshot(x,out fresh);
        before.CheckCount();s.Qty.Expect(before.Qty,0);
        Need(g.H==fresh.H,"클릭 전에 공정표가 변경되었습니다.");
        State.Verify(before.Signature==s.Signature,"클릭 전에 공정 상태 또는 시리얼이 변경되었습니다.");
        var current=fresh.Rows[s.Pos/2].C;
        Need(current[0].Bounds().Left<current[2].Bounds().Left&&current[6].Bounds().Left>current[5].Bounds().Left,
             "공정표의 시작·종료 열이 바뀌었습니다.");
        var target=current[col];
        int remaining=5-(int)hover.ElapsedMilliseconds;
        if(remaining>0)Wait(remaining);
        RequireRegistration();
        RequestNote="클릭 전달 여부 확인 필요 · "+s.Next+" (앞서 전송 "+requestsSent+"회)";
        ClickCheck(fresh.H,main,target,pt,Stop);
        requestsSent++;beforeClickMs+=preparationTimer.ElapsedMilliseconds;
        if(firstClickTimer!=null){
            startClickMs+=firstClickTimer.ElapsedMilliseconds;startClicks++;
            firstClickTimer=null;
        }
        RequestNote="Windows 클릭 전송 "+requestsSent+"회 · 마지막 "+s.Next+" · POP 저장 여부를 확인하세요.";
        Trace(s.Next+" · Windows 클릭 전송");
        Stage=s.Next+(start?" · 사원창 대기":" · POP 응답 대기");
        var watch=Stopwatch.StartNew();bool emp=false,box=false;
        string note="반응을 확인하지 못했습니다.";
        int poll=0;long choiceAt=0;bool checkLive=true;
        while(watch.ElapsedMilliseconds<18000){
            // Respond promptly to a ready popup. Back off for a slow POP without
            // sending any additional mouse or keyboard input.
            if(poll==0&&(!IsWindowEnabled(main)||emp||box))Stop();
            else if(!IsWindowEnabled(main)||start&&!emp){
                // Waiting for a modal or its dismissal needs only window handles.
                // Do not add a 100 ms tail to every slow worker popup.
                Wait(poll==0?3:poll<12?8:poll<110?15:poll<180?35:80);
            }else Wait(poll==0?3:poll<5?8:poll<12?20:poll<40?40:100);
            poll++;
            if(!IsWindowEnabled(main)){
                var popup=GetForegroundWindow();
                if(popup==main||popup==IntPtr.Zero)continue;
                Need(PID(popup)==pid,"다른 창으로 전환되었습니다.");
                if(watch.ElapsedMilliseconds<450&&Title(popup)=="")continue;
                if(start&&Title(popup).Contains("PG01F1100")){
                    if(!emp){
                        long arrived=watch.ElapsedMilliseconds;
                        openMs+=arrived;opened++;
                        Employee(popup,p);
                        choiceAt=watch.ElapsedMilliseconds;
                        employeeMs+=choiceAt-arrived;chosen++;
                        emp=true;poll=0;Trace("사원창 "+arrived+"ms · 사원 선택 "+(choiceAt-arrived)+"ms");
                        Stage=s.Next+" · 작업자 반영 대기";
                    }
                }else if(!start&&s.Next=="포장 종료"&&Class(popup)=="#32770"){
                    if(!box){
                        packBoxMs+=watch.ElapsedMilliseconds;packBoxes++;
                        CancelBox(popup);box=true;poll=0;
                        Stage="포장 종료 반영 대기";
                    }
                }else throw new Problem("예상하지 못한 POP 알림입니다. 창을 직접 확인하세요.");
                continue;
            }
            if(GetForegroundWindow()!=main){if(watch.ElapsedMilliseconds<1200)continue;Ready();}
            // The start action opens a modal. Avoid walking three remote
            // tables while the popup is taking focus.
            if(start&&!emp){
                // Give a slow modal a chance to appear without blocking its UI
                // thread on continuous accessibility reads. Still check for
                // unexpected changes if the modal never arrives.
                if(watch.ElapsedMilliseconds<350||poll%12!=0)continue;
            }
            // A label dialog may be about to open. Avoid a blocking full scan
            // while the checkbox is still clear and the modal takes focus.
            if(expectBox&&!start&&!box&&s.Next=="포장 종료"&&poll<=5&&watch.ElapsedMilliseconds<70){
                try{if(CheckValue(target.Value)==false)continue;}
                catch(COMException){}catch(InvalidComObjectException){}
            }
            State next;
            try{
                bool probe=checkLive&&(emp||!start);
                checkLive=false;
                next=probe?ReadResponse(x,s,p,out g):Snapshot(x,out g);
            }
            catch(StatusIssue ex){
                // A check and its serial may become visible on separate paints.
                if(watch.ElapsedMilliseconds>=2500)throw;
                note=ex.Message;continue;
            }
            catch(Problem ex){note=ex.Message;continue;}
            catch(COMException){continue;}
            if(next.Signature==s.Signature){s.Qty.Expect(next.Qty,0);continue;}
            next.CheckCount();
            Need(!start||emp,"사원 선택을 검증하지 못했습니다.");
            Trace(s.Next+" · 화면 판독 "+s.Pos+" → "+next.Pos+" · 시리얼 "+(Rules.Serial(next.Serial)?"있음":"없음"));
            if(!start&&next.Pos<s.Pos&&s.Names.SequenceEqual(next.Names)){
                // Never repeat an end click. The runner checks this axis
                // once after a search, then validates the expected transition.
                Wait(300);
                throw new EndReset();
            }
            if(s.Next=="포장 종료")expectBox=box;
            if(emp){appliedMs+=watch.ElapsedMilliseconds-choiceAt;applied++;}
            else{endMs+=watch.ElapsedMilliseconds;ended++;}
            // Runner verifies progress, worker, serial and quantity before proceeding.
            return next;
        }
        Ready();
        if(!emp&&!box&&note=="반응을 확인하지 못했습니다."){
            var check=Read(x);
            if(check.Signature==s.Signature){s.Qty.Expect(check.Qty,0);throw new NoChange();}
        }
        throw new StatusIssue(note+" 같은 칸을 다시 누르지 않습니다.");
    }
}
