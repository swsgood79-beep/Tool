using System;
using System.Linq;
using System.Collections.Generic;
using System.Runtime.InteropServices;
using System.Windows.Automation;
using System.Text;
using System.Drawing;
using Accessibility;

class Win:Rules{
    public delegate bool Callback(IntPtr h,IntPtr data);
    [DllImport("user32.dll")] static extern bool EnumWindows(Callback cb,IntPtr data);
    [DllImport("user32.dll")] static extern bool EnumChildWindows(IntPtr h,Callback cb,IntPtr data);
    [DllImport("user32.dll")] static extern uint GetWindowThreadProcessId(IntPtr h,out uint pid);
    [DllImport("user32.dll")] public static extern bool IsWindowVisible(IntPtr h);
    [DllImport("user32.dll")] public static extern bool IsWindowEnabled(IntPtr h);
    [DllImport("user32.dll")] public static extern bool IsIconic(IntPtr h);
    [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
    [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
    [DllImport("user32.dll")] public static extern IntPtr GetAncestor(IntPtr h,int how);
    [DllImport("user32.dll")] public static extern IntPtr GetDlgItem(IntPtr h,int id);
    [DllImport("user32.dll")] public static extern bool ScreenToClient(IntPtr h,ref Point p);
    [DllImport("user32.dll")] public static extern IntPtr WindowFromPoint(Point p);
    [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetWindowText(IntPtr h,StringBuilder s,int n);
    [DllImport("user32.dll",CharSet=CharSet.Unicode)] static extern int GetClassName(IntPtr h,StringBuilder s,int n);
    [DllImport("user32.dll")] public static extern bool PostMessage(IntPtr h,uint msg,IntPtr w,IntPtr l);
    [DllImport("user32.dll")] public static extern short GetAsyncKeyState(int vk);
    [DllImport("user32.dll")] public static extern bool SetProcessDPIAware();
    [DllImport("user32.dll")] public static extern bool RegisterHotKey(IntPtr h,int id,uint mod,uint vk);
    [DllImport("user32.dll")] public static extern bool UnregisterHotKey(IntPtr h,int id);
    public static uint PID(IntPtr h){uint pid;GetWindowThreadProcessId(h,out pid);return pid;}
    public static string Title(IntPtr h){var s=new StringBuilder(500);GetWindowText(h,s,s.Capacity);return s.ToString();}
    public static string Class(IntPtr h){var s=new StringBuilder(200);GetClassName(h,s,s.Capacity);return s.ToString();}
    public static List<IntPtr> Windows(uint pid,IntPtr parent){
        List<IntPtr> items=new List<IntPtr>();
        Callback cb=(h,d)=>{if(PID(h)==pid&&IsWindowVisible(h))items.Add(h);return true;};
        if(parent==IntPtr.Zero)EnumWindows(cb,IntPtr.Zero);else EnumChildWindows(parent,cb,IntPtr.Zero);
        return items;
    }
    public static Dictionary<string,IntPtr> Controls(IntPtr owner){
        var result=new Dictionary<string,IntPtr>();
        foreach(var h in Windows(PID(owner),owner)){
            string id;
            try{id=AutomationElement.FromHandle(h).Current.AutomationId;}catch{continue;}
            if(id=="gridControl1"||id=="gridControl2"||id=="gridControl3"||id=="toolStrip1"){
                Need(!result.ContainsKey(id),"같은 이름의 표가 두 개입니다.");result.Add(id,h);
            }
        }
        return result;
    }
    [StructLayout(LayoutKind.Sequential)]
    struct MouseData {
        internal int dx,dy;
        internal uint data,flags,time;
        internal UIntPtr extra;
    }
    [StructLayout(LayoutKind.Sequential)]
    struct Input {
        internal uint type;
        internal MouseData mouse;
    }
    [StructLayout(LayoutKind.Sequential)]
    struct ThreadInfo {
        internal int size,flags;
        internal IntPtr active,focus,capture,menu,move,caret;
        internal Rectangle rect;
    }
    [DllImport("user32.dll")] static extern bool GetGUIThreadInfo(uint thread,ref ThreadInfo info);
    [DllImport("user32.dll")] static extern bool GetCursorPos(out Point point);
    [DllImport("user32.dll")] static extern bool SetCursorPos(int x,int y);
    [DllImport("user32.dll")] static extern uint SendInput(uint n,[In] Input[] inputs,int size);
    [DllImport("user32.dll")] static extern int GetSystemMetrics(int index);
    static void CheckTarget(IntPtr grid,IntPtr host,Point center){
        var info=new ThreadInfo{size=Marshal.SizeOf(typeof(ThreadInfo))};
        Need(GetGUIThreadInfo(0,ref info)&&info.active==host&&info.capture==IntPtr.Zero&&info.menu==IntPtr.Zero
            &&info.move==IntPtr.Zero&&GetAncestor(grid,2)==host&&IsWindowEnabled(host)&&IsWindowEnabled(grid)
            &&GetForegroundWindow()==host&&WindowFromPoint(center)==grid,"POP 체크칸이 가려졌거나 창이 바뀌었습니다.");
        Need(GetSystemMetrics(23)==0,"마우스 기본 단추가 왼쪽으로 설정돼 있어야 합니다.");
        foreach(int key in new[]{1,2,4,16,17,18,91,92})Need(GetAsyncKeyState(key)>=0,"마우스 단추와 보조 키에서 손을 떼세요.");
    }
    // Registration only. Resolve this row again after hover, then send a single paired click.
    public static Point AimCheck(IntPtr grid,IntPtr host,Cell target){
        var r=target.Bounds();
        Need(r.Width>=8&&r.Height>=8,"POP 체크칸이 화면에 보이지 않습니다.");
        var center=new Point(r.Left+r.Width/2,r.Top+r.Height/2);
        CheckTarget(grid,host,center);
        Need(SetCursorPos(center.X,center.Y),"마우스를 POP 체크칸으로 이동할 수 없습니다.");
        return center;
    }
    public static void ClickCheck(IntPtr grid,IntPtr host,Cell target,Point center,Action stop){
        var r=target.Bounds();
        Need(r.Width>=8&&r.Height>=8&&r.Left+r.Width/2==center.X&&r.Top+r.Height/2==center.Y
             &&!Flag(target.Value),"체크칸 위치 또는 값이 바뀌었습니다.");
        var pair=new[]{new Input{mouse=new MouseData{flags=2}},new Input{mouse=new MouseData{flags=4}}};
        int size=Marshal.SizeOf(typeof(Input));
        Need(size==(IntPtr.Size==4?28:40),"Windows 입력 형식 확인 필요");
        CheckTarget(grid,host,center);
        Point actual;
        stop();
        Need(GetCursorPos(out actual)&&actual==center&&GetForegroundWindow()==host&&WindowFromPoint(actual)==grid,
            "마우스 또는 POP 창이 이동했습니다. 입력을 중지합니다.");
        var sent=SendInput(2,pair,size);
        if(sent==1)SendInput(1,new[]{pair[1]},size);
        Need(sent==2,"Windows에서 클릭 전달을 확인하지 못했습니다. POP와 도우미 실행 권한 및 체크 상태를 확인하세요.");
    }
    public static void SendCell(IntPtr grid,IntPtr host,Cell cell,bool twice){
        var rect=cell.Bounds();
        Need(rect.Width>=6&&rect.Height>=6,"대상 셀이 가려져 있습니다. POP를 최대화하세요.");
        var p=new Point(rect.Left+rect.Width/2,rect.Top+rect.Height/2);
        Need(GetForegroundWindow()==host&&GetAncestor(grid,2)==host&&IsWindowEnabled(host)&&IsWindowEnabled(grid)&&
             WindowFromPoint(p)==grid&&ScreenToClient(grid,ref p)&&p.X>0&&p.Y>0&&p.X<32768&&p.Y<32768,
             "대상 셀이 화면에 보이지 않습니다. 창을 가리지 말고 POP를 최대화하세요.");
        var pt=new IntPtr((p.Y<<16)|p.X);
        // Post to the specific grid only. Never reposition the user's mouse or inject global input.
        foreach(uint m in twice?new uint[]{513,514,515,514}:new uint[]{513,514}){
            Need(PostMessage(grid,m,new IntPtr(m==514?0:1),pt),"POP 셀 요청을 전달하지 못했습니다.");
        }
    }
}
class Cell:Win {
    internal IAccessible a;
    internal int id;
    [DllImport("oleacc.dll")] static extern int AccessibleObjectFromWindow(IntPtr h,uint obj,ref Guid iid,[MarshalAs(UnmanagedType.Interface)] out IAccessible a);
    [DllImport("oleacc.dll")] static extern int AccessibleChildren(IAccessible parent,int start,int n,[Out,MarshalAs(UnmanagedType.LPArray,SizeParamIndex=2)]object[] children,out int taken);
    public static Cell Root(IntPtr h){
        Guid g=typeof(IAccessible).GUID;IAccessible a;
        Need(AccessibleObjectFromWindow(h,0xfffffffc,ref g,out a)==0&&a!=null,"POP 표를 읽지 못했습니다.");
        return new Cell{a=a};
    }
    public int Role{get{return Convert.ToInt32(a.get_accRole(id));}}
    public int Flags{get{return Convert.ToInt32(a.get_accState(id));}}
    public string Value{get{return (a.get_accValue(id)??"").Trim();}}
    public string Name{get{return (a.get_accName(id)??"").Trim();}}
    public Rectangle Bounds(){int x,y,w,h;a.accLocation(out x,out y,out w,out h,id);return new Rectangle(x,y,w,h);}
    public IEnumerable<Cell> Children(){
        if(id!=0)yield break;
        int n=a.accChildCount;if(n==0)yield break;
        Need(n>0&&n<=3000,"한 수주만 검색해 주세요.");
        object[] items=new object[n];int count;
        Need(AccessibleChildren(a,0,n,items,out count)>=0&&count==n,"POP 표 갱신 중");
        foreach(var item in items){
            if(item is IAccessible)yield return new Cell{a=(IAccessible)item};
            else if(item is int&&(int)item>0)yield return new Cell{a=a,id=(int)item};
        }
    }
}
class Row:Rules {
    public Cell Node;
    public int Kind;
    public bool Browse;
    public bool KnownProcess;
    List<Cell> cells;
    string[] values;
    public List<Cell> C {
        get{
            if(cells!=null)return cells;
            var all=Node.Children().ToList();
            // In the fixed POP preview layouts we know the column count and validate
            // the row values separately. Avoid a cross-process role call per cell.
            // For a validated fixed process layout we still read all seven
            // values and verify both actionable cells on each new row.
            if(KnownProcess&&Kind==3&&all.Count==7){
                Need(all[0].Role==29&&all[6].Role==29,"공정 체크 열이 바뀌었습니다.");
                return cells=all;
            }
            if(Browse&&Kind>=1&&Kind<=3&&all.Count==(Kind==1?14:7))return cells=all;
            if(!Browse&&(Kind==1||Kind==2)&&all.Count==(Kind==1?14:7)){
                var indices=Kind==1?new[]{1,4,7,8,9}:new[]{1,4,6};
                Need(indices.All(j=>all[j].Role==29),"목록 열 구성이 변경되었습니다.");
                return cells=all;
            }
            return cells=all.Where(k=>k.Role==29).ToList();
        }
    }
    // Resolve only the necessary columns of the production list and axis list.
    public string[] Live(){
        if(Kind!=1&&Kind!=2)return C.Select(k=>k.Value).ToArray();
        var v=new string[C.Count];
        Need(C.Count==(Kind==1?14:7),"표 열 개수 확인 필요");
        foreach(var j in Kind==1?new[]{1,4,7,8,9}:new[]{1,4,6})v[j]=C[j].Value;
        return v;
    }
    public string[] V {get{return values??(values=Live());}}
    public bool Marked{get{return (Node.Flags&6)!=0;}}
    public bool Selected{get{return Marked||C.Any(c=>(c.Flags&6)!=0);}}
    public bool PointsTo(int k,string key){
        Need(C.Count==(k==1?14:7),"표 열 개수 확인 필요");
        return C[k==1?1:6].Value==key;
    }
}
class Grid:Win {
    public readonly List<Row> Rows=new List<Row>();
    readonly List<Cell> headerCells=new List<Cell>();
    public bool DirectSelection {get;private set;}
    public IntPtr H;
    readonly int kind;
    Row chosen;
    readonly bool browse;
    // A layout hint consists only of the depth and size of a contiguous set
    // of sibling rows. Never carry an old value, row or COM object into a read.
    internal sealed class Layout {
        public int Depth,Count,Kind;
        public IntPtr Handle;
    }
    public Layout Shape{get;private set;}
    public bool Compact{get;private set;}
    int rowDepth=-1;
    bool simple=true;
    bool TryCompact(Cell root,Layout hint,bool selectionOnly){
        if(hint==null||hint.Handle!=H||hint.Kind!=kind||hint.Count<2)return false;
        if(!selectionOnly&&kind!=3)return false;
        var parent=root;
        for(int i=1;i<hint.Depth;i++){
            var children=parent.Children().Take(2).ToList();
            if(children.Count!=1||children[0].Role==28||children[0].Role==25)return false;
            parent=children[0];
        }
        var nodes=parent.Children().ToList();
        if(nodes.Count!=hint.Count)return false;
        if(selectionOnly){
            // Providers without accSelection: check every row's live selected
            // or focused state. Multi-selection, cell-only flags, or a missing
            // row use the full parser. Never guess the selected ordinal.
            var marked=nodes.Where(c=>(c.Flags&6)!=0).Take(2).ToList();
            if(marked.Count!=1||marked[0].Role!=28)return false;
            var selected=new Row{Node=marked[0],Kind=kind};
            if(selected.C.Count!=(kind==1?14:kind==4?2:7))return false;
            Rows.Add(selected);chosen=selected;
        }else{
            if((nodes.Count!=4&&nodes.Count!=5)||nodes.Any(c=>c.Role!=28))return false;
            foreach(var node in nodes)Rows.Add(new Row{Node=node,Kind=3,KnownProcess=true});
        }
        Shape=hint;
        Compact=true;
        return true;
    }
    public Grid(IntPtr h,int listKind=0,bool preview=false,bool selectionOnly=false,Layout hint=null){
        H=h;kind=listKind;browse=preview;
        var root=Cell.Root(h);
        // Accept one live selection from this grid, including a child ID or a
        // selected cell whose row also confirms selection. Ambiguity falls back.
        // Only accept an explicit selected row with the validated POP layout.
        if(selectionOnly&&(kind==1||kind==2||kind==4)){
            try{
                var selection=root.a.accSelection;
                if(selection is int&&((int)selection)>0)selection=root.a.get_accChild(selection);
                var item=selection as IAccessible;
                if(item!=null){
                    var node=new Cell{a=item};
                    int role=node.Role;
                    if(role==29&&(node.Flags&2)!=0){
                        var parent=item.accParent as IAccessible;
                        if(parent!=null){node=new Cell{a=parent};role=node.Role;}
                    }
                    if(role==28&&(node.Flags&2)!=0){
                        var row=new Row{Node=node,Kind=kind,Browse=false};
                        if(row.C.Count==(kind==1?14:kind==4?2:7)){
                            Rows.Add(row);chosen=row;DirectSelection=true;return;
                        }
                    }
                }
            }catch(Exception e)when(e is COMException||e is InvalidComObjectException||
                e is NotImplementedException||e is NotSupportedException||e is ArgumentException||e is Problem){}
        }
        if(hint!=null&&TryCompact(root,hint,selectionOnly))return;
        Walk(root,0);
        if(simple&&rowDepth>0&&Rows.Count>=2&&headerCells.Count==0)
            Shape=new Layout{Count=Rows.Count,Depth=rowDepth,Kind=kind,Handle=h};
    }
    void Walk(Cell c,int depth){
        Need(depth<=12,"POP 표 구조를 확인하세요.");
        int role=c.Role;
        if(role==28){
            if(rowDepth==-1)rowDepth=depth;
            if(depth!=rowDepth)simple=false;
            var row=new Row{Node=c,Kind=kind,Browse=browse};
            if(kind==1||kind==2||row.C.Count>0)Rows.Add(row);else simple=false;
            return;
        }
        if(role==25){headerCells.Add(c);return;}
        var children=c.Children().ToList();
        if(children.Count==0)simple=false;
        int start=Rows.Count;
        foreach(var ch in children)Walk(ch,depth+1);
        if(children.Count>1&&(rowDepth!=depth+1||Rows.Count-start!=children.Count))simple=false;
    }
    public Row Selected(){
        if(chosen!=null)return chosen;
        if(Rows.Count==1)return chosen=Rows[0];
        var list=Rows.Where(r=>r.Marked).Take(2).ToList();
        if(list.Count==0)list=Rows.Where(r=>r.Selected).Take(2).ToList();
        Need(list.Count==1,"선택된 행을 구분하지 못했습니다. POP에서 한 행을 선택하세요.");
        return chosen=list[0];
    }
    public int Column(string title,int fallback){
        string key=Clean(title).ToUpperInvariant();
        if(Rows.Count>0&&headerCells.Count==Rows[0].V.Length)
            for(int i=0;i<headerCells.Count;i++)if(Clean(headerCells[i].Name).ToUpperInvariant()==key)return i;
        return fallback;
    }
    public void SelectForRead(Row row){
        Need(Rows.Contains(row)&&row.C.Count>=2,"대상 행 확인 실패");
        // Some DevExpress versions expose selection only on cells or only on rows.
        foreach(var c in new[]{row.C[1],row.Node}){
            try{c.a.accSelect(2,c.id);return;}
            catch(COMException){}
            catch(NotImplementedException){}
            catch(ArgumentException){}
            catch(NotSupportedException){}
        }
        // The caller re-reads the selected ID and can fall back to grid navigation keys.
    }
    public void Focus(Row row,int col,IntPtr host){
        Need(Rows.Contains(row)&&col>=0&&col<row.C.Count,"행 위치가 변경되었습니다.");
        var cell=row.C[col];
        var rect=cell.Bounds();
        var p=new Point(rect.Left+rect.Width/2,rect.Top+rect.Height/2);
        if(rect.Width>5&&rect.Height>5&&WindowFromPoint(p)==H){SendCell(H,host,cell,false);return;}
        try{cell.a.accSelect(3,cell.id);}catch{throw new Problem("대상 행으로 이동하지 못했습니다. POP 표를 스크롤해 주세요.");}
    }
    public string Describe(int k){
        var summary="행 "+Rows.Count+" / 열 "+(Rows.Count==0?0:Rows[0].V.Length)+" / 제목 "+headerCells.Count+" / 선택 "+Rows.Count(r=>r.Selected);
        if(k==3)return summary+" / "+DescribeProcess(Rows.Select(r=>r.V).ToList());
        return summary;
    }
}
