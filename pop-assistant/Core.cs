using System;
using System.Collections.Generic;
using System.Linq;
using System.Text.RegularExpressions;


class Problem:Exception { public Problem(string s):base(s){} }
class Rules {
    public static void Need(bool ok,string msg){if(!ok)throw new Problem(msg);}
    public static string Clean(string s){return Regex.Replace(s??"",@"\s+","");}
    // DevExpress MSAA may expose CheckState rather than a CLR Boolean.
    static string Token(string raw){return (raw??"").Trim().ToLowerInvariant();}
    public static bool? CheckValue(string raw){
        switch(Token(raw)){
            case "true":case "checked":case "1":return true;
            case "false":case "unchecked":case "0":return false;
            default:return null;
        }
    }
    public static bool Flag(string value,string where="입력 직전"){
        var state=CheckValue(value);
        if(!state.HasValue)throw new StatusIssue(where+" 체크값 판독 불가 · 진단 복사를 눌러 주세요.");
        return state.Value;
    }
    public static string CheckLabel(string value){
        var t=Token(value);
        if(CheckValue(t).HasValue)return t;
        if(t=="")return "빈칸";
        if(t=="indeterminate"||t=="mixed"||t=="null")return "불확정";
        return "기타("+t.Length+"자)";
    }
    public static string DescribeProcess(List<string[]> rows){
        if(rows.Count!=4&&rows.Count!=5||rows.Any(r=>r.Length!=7))return "공정표 형식 불일치";
        return "공정별 시작/종료 · "+string.Join("  ",rows.Select((r,i)=>
            (i+1)+"행 "+CheckLabel(r[0])+"/"+CheckLabel(r[6])+
            " ["+(r[3]==""?"-":"작")+(Date(r[4])?"시":r[4]==""?"-":"?")+(Date(r[5])?"종":r[5]==""?"-":"?")+"]"));
    }
    public static bool Date(string s){return Regex.IsMatch(s,@"^20\d\d[-./ ]+\d{1,2}[-./ ]+\d{1,2}");}
    public static bool Box(string s){
        return Regex.IsMatch(Clean(s),@"^박스NO\[[a-zA-Z0-9_-]{1,60}\]를출력하시겠습니까[.?]+$");
    }
    public static string[] normal={"수입검사","기구부조립","출하검사","포장"};
    public static string[] combo={"수입검사","기구부조립","축조합조립","출하검사","포장"};
    public static bool Serial(string s){return Regex.IsMatch(s??"",@"^(?=.*\d)[A-Za-z0-9_-]{4,60}$");}
}
class Person:Rules {
    public string Name,Code;
    public Person(string value){
        var f=value.Trim().Split('/');
        Need(f.Length<=2&&!string.IsNullOrWhiteSpace(f[0]),"담당자를 선택하거나 이름을 입력하세요.");
        Name=f[0].Trim();Code=f.Length==2?f[1].Trim():"";
        Need(f.Length==1||Regex.IsMatch(Code,@"^\d+$"),"사원코드를 확인하세요.");
    }
    public int Find(List<string[]> rows){
        var hits=Enumerable.Range(0,rows.Count).Where(i=>rows[i].Length==2&&rows[i][1]==Name&&(Code==""||rows[i][0]==Code)).ToList();
        Need(hits.Count==1,"사원명 일치 결과가 1명이 아닙니다. 사원창 확인 후 이름/사번을 입력하세요.");
        var hit=rows[hits[0]];
        Need(Regex.IsMatch(hit[0],@"^\d+$")&&rows.Count(r=>r.Length==2&&r[0]==hit[0])==1,"사원코드를 구분할 수 없습니다.");
        Code=hit[0];return hits[0];
    }
}
class Crew {
    Person qc,assembly,combine;
    public Crew(string q,string a,string c){qc=new Person(q);assembly=new Person(a);combine=string.IsNullOrWhiteSpace(c)?assembly:new Person(c);}
    public Person For(string name){
        if(name=="수입검사"||name=="출하검사")return qc;
        if(name=="축조합조립")return combine;
        if(name=="기구부조립"||name=="포장")return assembly;
        throw new Problem("공정명 미확인");
    }
}
// Keep quantity faults outside normal UI retries. These must stop all writes.
sealed class QuantityIssue:Exception {public QuantityIssue(string message):base(message){}}
sealed class Totals {
    public readonly int Planned,Finished;
    public Totals(int planned,int finished){Planned=planned;Finished=finished;}
    static int Number(string raw){
        string value=(raw??"").Trim();
        int n;
        if(!Regex.IsMatch(value,@"^-?(?:[0-9]+|[0-9]{1,3}(?:,[0-9]{3})+)(?:[.]0+)?$")||
            !int.TryParse(value.Split('.')[0].Replace(",",""),out n))return int.MinValue;
        return n;
    }
    public static Totals Read(string planned,string finished){return new Totals(Number(planned),Number(finished));}
    public string Text{get{return Planned==int.MinValue||Finished==int.MinValue?"수량 판독 불가":"지시 "+Planned+" · 완료 "+Finished;}}
    public void Validate(){
        if(Planned<=0||Finished<0||Finished>Planned)throw new QuantityIssue("수량 범위 확인 필요 · "+Text);
    }
    public void Expect(Totals actual,int delta){
        Validate();actual.Validate();
        if(actual.Planned!=Planned||actual.Finished!=Finished+delta)
            throw new QuantityIssue("완료수량 불일치 · 예상 "+(Finished+delta)+" · "+actual.Text);
    }
}
class Axis {
    public Totals Qty;
    public string Order,Job,Id,Part,Serial;
    public string Preview="";
    public int JobIndex=-1,AxisIndex=-1;
    public bool NeedsReview=false,Interrupted=false,PendingPreview=false;
    public bool? Packed;
    public State Verified;
    public void Remember(State current){
        if(Verified==null){
            // A batch row has no preview sample. Keep the first verified
            // registration state as its baseline for Esc and resume.
            if(PendingPreview)Verified=current;
            return;
        }
        Verified.RequireConsistent(current);
        Verified=current;
    }
    public bool Selectable{get{return (Packed==false||PendingPreview&&!Packed.HasValue)&&!NeedsReview&&!Interrupted;}}
    public void Observe(State state){
        Interrupted=false;PendingPreview=false;
        Verified=state;
        Packed=state.Done;
        NeedsReview=false;
        Preview=state.Summary;
        Serial=state.Serial;
    }
    public string Key{get{return Order+"|"+Job+"|"+Id+"|"+Part;}}
}
sealed class StatusIssue:Problem {public StatusIssue(string message):base(message){}}
class State:Rules {
    public static void Verify(bool ok,string msg){if(!ok)throw new StatusIssue(msg);}
    public string[] Names,Workers;
    public new string Serial;
    public int Pos;
    public Totals Qty;
    public void CheckCount(){
        if(Qty==null)throw new QuantityIssue("완료수량 판독 불가");
        Qty.Validate();
        bool shipped=Pos>=(Array.IndexOf(Names,"출하검사")+1)*2;
        if(shipped?Qty.Finished==0:Qty.Finished==Qty.Planned)
            throw new QuantityIssue("출하검사 종료와 완료수량이 다릅니다 · "+Qty.Text);
    }
    public void CheckDelta(State after){
        CheckCount();after.CheckCount();
        Qty.Expect(after.Qty,Next=="출하검사 종료"?1:0);
    }
    public bool Done{get{return Pos==Names.Length*2;}}
    public string Kind{get{return Names.Length==5?"조합 5공정":"일반 4공정";}}
    public string Next{get{return Done?"완료":Names[Pos/2]+(Pos%2==0?" 시작":" 종료");}}
    public string Summary{get{return Kind+" · "+(Done?"기완료":Next+" 대기");}}
    public string Signature{get{return Names.Length+"|"+Pos+"|"+Serial+"|"+string.Join("|",Workers);}}
    public State(List<string[]> rows,string serial){
        Serial=serial;
        Need(rows.All(r=>r.Length==7),"공정표의 7개 열을 확인하세요.");
        Names=rows.Select(r=>Clean(r[2])).ToArray();
        Need(Names.SequenceEqual(normal)||Names.SequenceEqual(combo),"지원하는 일반·조합 공정 순서와 다릅니다.");
        Workers=rows.Select(r=>r[3]).ToArray();
        for(int i=0;i<rows.Count;i++){
            var r=rows[i];
            Need(r[1]==(i+1).ToString(),"공정 순번이 다릅니다.");
            bool a=Flag(r[0],Names[i]+" 시작"),b=Flag(r[6],Names[i]+" 종료");
            Verify(!b||a,"시작 없이 종료된 공정입니다.");
            Verify(!a||Pos==2*i,"공정 체크 순서가 일치하지 않습니다.");
            Verify(a?(r[3]!=""&&Date(r[4])):(r[3]==""&&r[4]==""),"시작 체크와 작업자·일자가 일치하지 않습니다.");
            Verify(b?Date(r[5]):r[5]=="","종료 체크와 일자가 일치하지 않습니다.");
            Pos+=(a?1:0)+(b?1:0);
        }
        Verify(Pos>=2?Rules.Serial(serial):serial=="","수입검사 완료 상태와 시리얼이 일치하지 않습니다.");
    }
    public void RequireConsistent(State next){
        Verify(Names.SequenceEqual(next.Names)&&next.Pos>=Pos,"확인했던 공정 체크가 사라졌거나 순서가 변경되었습니다.");
        Verify(string.IsNullOrEmpty(Serial)||Serial==next.Serial,"기존 시리얼과 일치하지 않습니다.");
        int started=(Pos+1)/2;
        Verify(Workers.Take(started).SequenceEqual(next.Workers.Take(started)),"이미 시작한 공정의 작업자가 변경되었습니다.");
    }
    public void CheckAdvance(State after,Person worker){
        Verify(Names.SequenceEqual(after.Names)&&after.Pos==Pos+1,"예상과 다른 공정이 변경되었습니다.");
        Verify(after.Workers[Pos/2]==worker.Name&&Workers.Take(Pos/2).SequenceEqual(after.Workers.Take(Pos/2)),"등록된 작업자가 다릅니다.");
        Verify(Serial==""||Serial==after.Serial,"작업 중 시리얼이 바뀌었습니다.");
    }
}
interface IPanel {
    State Read(Axis x,bool confirmPacking=false);
    State Act(Axis x,State s,Person p);
    State Reload(Axis x);
}
class Deferred:Problem { public Deferred():base("미시작 재확인 · 보류"){} }
sealed class EndReset:Problem { public EndReset():base("종료 후 체크 상태 변경"){} }
class NoChange:Problem { public NoChange():base("체크 응답 없음"){} }
class Runner:Rules {
    public static State Run(IPanel panel,Axis x,Crew crew,Action<string> report,Action stop){
        // Never refresh the search results in the normal path. A recovery that
        // itself fails must stop this axis, not initiate another search.
        bool recovering=false;
        Func<State> recover=()=>{
            stop();
            recovering=true;
            return panel.Reload(x);
        };
        try{return ProcessAxis(panel,x,crew,report,stop,recover,()=>recovering=false);}
        catch(Exception error)when(error is QuantityIssue||error is StatusIssue){
            stop();
            if(recovering)throw new Problem("재조회 중 "+error.Message+" · 등록 중지");
            report((error is QuantityIssue?"수량":"체크·시리얼")+" 이상 · 입력 중지 후 재조회");
            string result;
            try{
                var again=recover();
                again.CheckCount();
                result=again.Summary+" · "+again.Qty.Text;
            }
            catch(OperationCanceledException){throw;}
            catch(QuantityIssue ex){result=ex.Message;}
            catch(Exception){result="확인 불가 · POP에서 직접 검색하세요.";}
            throw new Problem(error.Message+" / 재조회 "+result+" · 등록 중지");
        }
    }
    static State ProcessAxis(IPanel panel,Axis x,Crew crew,Action<string> report,Action stop,Func<State> recover,Action recovered){
        stop();
        State s=panel.Read(x);
        s.CheckCount();
        State.Verify(string.IsNullOrEmpty(x.Serial)||x.Serial==s.Serial,"조회 후 시리얼이 변경되었습니다.");
        x.Remember(s);
        if(s.Done){report("기완료 · 건너뜀");return s;}
        while(!s.Done){
            stop();
            Person p=crew.For(s.Names[s.Pos/2]);
            Need(s.Pos%2==0||s.Workers[s.Pos/2]==p.Name,"진행 중인 공정의 작업자가 설정과 다릅니다.");
            report(s.Kind+" · "+s.Next);
            State after;
            int attempt=0;
            while(true){
                stop();
                try { after=panel.Act(x,s,p);break; }
                catch(EndReset){
                    stop();report("종료 체크 상태 이상 · POP 재조회");
                    after=recover();
                    Need(after.Pos==s.Pos+1,"종료 후 체크 상태가 일치하지 않습니다. 다시 클릭하지 않았습니다. POP에서 시리얼과 체크를 확인하세요.");
                    break;
                }
                catch(NoChange){
                    stop();report("미반응 · POP 재조회");
                    State seen=recover();
                    seen.CheckCount();
                    if(seen.Signature!=s.Signature){after=seen;break;}
                    s.Qty.Expect(seen.Qty,0);
                    // Only an unacknowledged start can be resent. End can issue a serial or packing number.
                    Need(s.Pos%2==0,"종료 응답 없음 · POP에서 직접 상태를 확인하세요.");
                    recovered();
                    if(++attempt>5)throw new Deferred();
                    report("미시작 재확인 · 재시도 "+attempt+"/5");
                }
            }
            s.CheckDelta(after);
            s.CheckAdvance(after,p);
            x.Remember(after);
            recovered();
            // Before the next click POP is sampled again and must match this
            // exact state, including the first inspection start and worker.
            s=after;
        }
        stop();report("현재 축 포장·시리얼 확인");
        var confirmed=panel.Read(x,true);
        confirmed.CheckCount();s.Qty.Expect(confirmed.Qty,0);
        State.Verify(confirmed.Done&&s.Signature==confirmed.Signature,"포장 후 체크·작업자·시리얼이 달라졌습니다.");
        report("현재 축 확인 완료");return confirmed;
    }
}
class Index:Rules {
    public static Axis Master(string[] v){
        Need(v.Length==14&&Regex.IsMatch(v[1],@"^XAR\d{6}-\d+$")&&Regex.IsMatch(v[4],@"^[a-zA-Z]?\d{6}-\d+$")&&!string.IsNullOrWhiteSpace(v[7]),"지시번호·수주번호·품번 열 확인 필요");
        return new Axis{Job=v[1],Order=v[4],Part=v[7],Qty=Totals.Read(v[8],v[9])};
    }
    public static Axis Detail(string[] v,Axis master){
        Need(v.Length==7&&Regex.IsMatch(v[6],"^"+Regex.Escape(master.Job)+@"-\d+$")&&!string.IsNullOrWhiteSpace(v[1]),"축 지시No와 생산지시번호 불일치");
        return new Axis{Job=master.Job,Order=master.Order,Id=v[6],Part=v[1],Serial=v[4],Qty=master.Qty};
    }
    public static void AddPage(List<string> seen,List<string> page){
        Need(page.Count>0&&page.Distinct().Count()==page.Count,"빈 페이지 또는 중복 번호입니다.");
        if(seen.Count>0){
            int overlap=seen.IndexOf(page[0]);
            Need(overlap!=-1,"스크롤한 목록의 연결을 확인하지 못했습니다.");
            Need(seen.Skip(overlap).SequenceEqual(page.Take(seen.Count-overlap)),"스크롤 중 순서가 변경되었습니다.");
            page=page.Skip(seen.Count-overlap).ToList();
        }
        Need(!seen.Intersect(page).Any(),"중복 지시번호입니다.");
        seen.AddRange(page);
    }
}

enum WindowStateKind { Main, Helper, Progress, Transition, Popup, Other, Closed, Hidden, Minimized, Disabled }
static class PopWindow {
    internal static WindowStateKind Identify(bool valid,bool visible,bool minimized,bool enabled,IntPtr main,IntPtr helper,IntPtr foreground,bool samePop,IntPtr progress=default(IntPtr)){
        if(!valid)return WindowStateKind.Closed;
        if(minimized)return WindowStateKind.Minimized;
        if(!visible)return WindowStateKind.Hidden;
        if(!enabled)return WindowStateKind.Disabled;
        if(foreground==IntPtr.Zero)return WindowStateKind.Transition;
        if(foreground==main)return WindowStateKind.Main;
        if(foreground==helper)return WindowStateKind.Helper;
        if(foreground==progress)return WindowStateKind.Progress;
        return samePop?WindowStateKind.Popup:WindowStateKind.Other;
    }
    internal static bool Allowed(WindowStateKind w,bool registration){
        return w==WindowStateKind.Main||(!registration&&w==WindowStateKind.Helper);
    }
    internal static string Explain(WindowStateKind w){
        switch(w){
            case WindowStateKind.Closed:return "POP가 종료되거나 다시 시작됐습니다. 수주를 다시 조회하세요.";
            case WindowStateKind.Hidden:return "POP 기본 창이 보이지 않습니다. POP 창을 열어 주세요.";
            case WindowStateKind.Minimized:return "POP가 최소화됐습니다. 창을 복원해 주세요.";
            case WindowStateKind.Disabled:return "POP 기본 창이 비활성화돼 있습니다. 열려 있는 팝업이나 처리 상태를 확인하세요.";
            case WindowStateKind.Popup:return "POP의 다른 창이 앞에 있습니다. 사원창이나 알림을 확인하세요.";
            case WindowStateKind.Other:return "다른 프로그램으로 전환되어 중지했습니다. POP와 도우미만 사용해 주세요.";
            default:return "POP가 앞으로 전환되지 않았습니다. POP 제목 표시줄을 클릭한 뒤 다시 시도하세요.";
        }
    }
}
