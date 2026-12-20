"""Leave a WinForms editor by selecting the verified label on its own grid."""
import ctypes
from ctypes import wintypes as wt
import cell_grid
import uia_batch

def require(ok,message):
    if not ok:raise ValueError(message)

def center(r):
    return ((r.left+r.right)//2,(r.top+r.bottom)//2)

def cell_points(target,anchor):
    label,shown,a=uia_batch.observed(anchor,True)
    dest,visible,b=uia_batch.observed(target,True)
    require(shown and visible,"입력 칸이나 항목명이 보이지 않습니다.")
    key=cell_grid.named_cell(cell_grid.title(dest))
    name=cell_grid.named_cell(cell_grid.title(label))
    require(key and name and name[0]=='항목명' and key[1]==name[1] and
            cell_grid.headers([key[0]])[0] in ('기준치','비고','측정값1'),
            "입력 칸과 항목명의 행 번호를 대조할 수 없습니다.")
    require(a.right-a.left>=8 and a.bottom-a.top>=6 and b.right>b.left
            and abs(a.top-b.top)<=3 and abs(a.bottom-b.bottom)<=3
            and (a.right<=b.left+1 or b.right<=a.left+1),
            "입력 칸과 항목명의 위치가 일치하지 않습니다.")
    return center(a),center(b)

def label_point(target,anchor):
    return cell_points(target,anchor)[0]

def address(root,edit,pid,point):
    import win32gui as gui
    import win32process
    user=ctypes.windll.user32
    # UI Automation supplies physical coordinates. Identify the window in
    # physical pixels, then map the point to the recipient's client DPI.
    from_point=user.WindowFromPhysicalPoint
    from_point.argtypes=[wt.POINT]
    from_point.restype=wt.HWND
    grid=from_point(wt.POINT(*point))
    require(grid and gui.IsChild(root,grid) and gui.IsChild(grid,edit) and
            gui.IsWindowVisible(grid) and gui.IsWindowEnabled(grid) and
            all(win32process.GetWindowThreadProcessId(h)[1]==pid for h in (root,grid,edit)),
            "항목명이 가려졌거나 입력 표와 편집 상자의 소속이 다릅니다.")
    p=wt.POINT(*point)
    def api(name,args,result):
        fn=getattr(user,name)
        fn.argtypes=args
        fn.restype=result
        return fn
    change=api('SetThreadDpiAwarenessContext',[ctypes.c_void_p],ctypes.c_void_p)
    awareness=api('GetWindowDpiAwarenessContext',[wt.HWND],ctypes.c_void_p)
    convert=api('PhysicalToLogicalPointForPerMonitorDPI',[wt.HWND,ctypes.POINTER(wt.POINT)],wt.BOOL)
    old=change(awareness(grid))
    require(old,"ERP 화면 배율을 확인할 수 없습니다.")
    try:
        require(convert(grid,ctypes.byref(p)),"항목명 좌표를 변환하지 못했습니다.")
        x,y=gui.ScreenToClient(grid,(p.x,p.y))
        _,_,width,height=gui.GetClientRect(grid)
        require(0<=x<min(width,32768) and 0<=y<min(height,32768),"항목명이 입력 표 영역을 벗어났습니다.")
        return grid,x|(y<<16)
    finally:change(old)

def send_pair(grid,position):
    import win32gui as gui
    # Send only to this child control; never move the desktop cursor or send
    # a key. Always release the button even if the application is slow.
    try:
        gui.SendMessageTimeout(grid,0x201,1,position,0x22,1200)
    finally:
        if gui.IsWindow(grid):
            gui.SendMessageTimeout(grid,0x202,0,position,0x22,1200)

def select_label(target,anchor,root,edit,still_pending,trace):
    pid=target.element_info.process_id
    require(pid and pid==anchor.element_info.process_id,"항목명과 입력 칸의 소속이 다릅니다.")
    point=label_point(target,anchor)
    destination=address(root,edit,pid,point)
    if not still_pending():return False
    require(point==label_point(target,anchor) and address(root,edit,pid,point)==destination,
            "표 위치가 바뀌어 항목명 선택을 취소했습니다.")
    trace.append("입력 표의 동일 행 항목명에 클릭 전달")
    send_pair(*destination)
    return True

def select_input(target,anchor,root,edit,unchanged,trace):
    """Address the requested blank cell on the current editor's own grid."""
    pid=target.element_info.process_id
    require(pid and pid==anchor.element_info.process_id,"항목명과 입력 칸의 소속이 다릅니다.")
    def locate():
        label,point=cell_points(target,anchor)
        dest=address(root,edit,pid,point)
        require(address(root,edit,pid,label)[0]==dest[0],"항목명과 대상 칸의 표가 다릅니다.")
        return dest
    dest=locate()
    unchanged()
    require(dest==locate(),"이동 중 대상 칸의 위치가 변경됐습니다.")
    unchanged()
    trace.append("확인된 입력 표의 대상 빈칸 선택")
    send_pair(*dest)
