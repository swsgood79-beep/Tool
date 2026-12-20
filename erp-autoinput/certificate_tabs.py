"""WinForms fallback for the two known pages in PrimeERP PG15S3300.
Only send local events to the verified child tab control. Never move the cursor.
"""
from engine import norm
from bridge import require

LIST='출하검사성적서'
DATA='출하검사성적서데이타(일반)'


def caption_centres(bits,width,height):
    """Locate the first two caption runs in the live tab strip, at the current DPI."""
    if not 14<=height<=80 or len(bits)!=width*height*4:return None
    ink=[0]*width
    margin=max(2,height//7)
    for y in range(margin,height-margin):
        line=bits[4*y*width:4*(y+1)*width]
        # Exclude frame edges. Blue and black text both have dark green and red.
        xs=[x for x in range(width) if line[x*4+1]<130 and line[x*4+2]<140]
        if len(xs)>width*.65:continue
        for x in xs:ink[x]+=1
    return split_captions(ink,width,height,2,height-2*margin)


def split_captions(ink,width,height,minimum,maximum):
    groups=[]
    for x,count in enumerate(ink):
        if not minimum<=count<maximum:continue
        if not groups or x-groups[-1][1]>max(5,round(height*.32)):
            groups.append([x,x])
        else:groups[-1][1]=x
    groups=[(a,b) for a,b in groups if b-a>=height*.65]
    if len(groups)<2:return None
    (a,b),(c,d)=groups[:2]
    # First caption is seven Hangul characters, next is the longer normal data page.
    if not (a<1.1*height and 1.85*height<b-a<4.8*height and
            .32*height<c-b<1.9*height and 1.42<(d-c)/(b-a)<2.32 and d<width-2):
        return None
    return (a+b)//2,(c+d)//2


def contrast_centres(bits,width,height):
    """Separate glyphs from thin vertical frames, including light ink on a dark theme."""
    if not 14<=height<=80 or len(bits)!=width*height*4:return None
    margin=max(2,height//7)
    rows=height-2*margin
    level=[(bits[j]+2*bits[j+1]+bits[j+2])//4
           for j in range(4*width*margin,4*width*(height-margin),4)]
    # Vertical changes survive themes, font smoothing and a solid tab divider.
    for threshold in (40,22):
        counts=[]
        for x in range(width):
            line=level[x::width]
            counts.append(sum(abs(a-b)>threshold for a,b in zip(line,line[1:])))
        pair=split_captions(counts,width,height,2,rows)
        if pair:return pair
    return None


def accessible_point(bar,width,height,target):
    """A named header can have a bounding box even when it has no Select action."""
    from pywinauto.uia_defines import IUIA
    import win32gui as win
    api=IUIA()
    root=api.iuia.ElementFromHandle(bar)
    origin=win.ClientToScreen(bar,(0,0))
    matches=set()
    for title in dict.fromkeys([target,target.replace('데이타','데이터')]):
        # Do not enumerate the grid nested under each tab just to find its title.
        found=root.FindAll(api.tree_scope.get('children',api.tree_scope['descendants']),api.build_condition(title=title))
        for i in range(found.Length):
            item=found.GetElement(i)
            if item.CurrentIsOffscreen or not item.CurrentIsEnabled:continue
            rc=item.CurrentBoundingRectangle
            x=(rc.left+rc.right)//2-origin[0]
            y=(rc.top+rc.bottom)//2-origin[1]
            if (0<x<width and 0<y<height and 0<rc.bottom-rc.top<=height*1.3 and
                    height<rc.right-rc.left<width):
                matches.add((x,y))
    return next(iter(matches)) if len(matches)==1 else None


def window_dpi(bar):
    import ctypes as ct
    try:
        read=ct.WinDLL('user32').GetDpiForWindow
        read.argtypes=[ct.c_void_p]
        read.restype=ct.c_uint
        return read(bar)
    except (OSError,AttributeError):return 0


def layout_point(width,height,index,dpi):
    """PG15S3300 has a fixed page order. Limit navigation to the verified header.
    The logical height of the supplied ERP layout is 24 px. Blend actual height
    and window scale so that larger fonts and DPI virtualization do not add twice.
    """
    if index not in (1,2) or not 14<=height<=80 or width<10*height:return None
    nominal=24*dpi/96 if dpi else height
    if not .62<=nominal/height<=1.62:return None
    unit=(height+nominal)/2
    # Return to the short first tab or open the longer second tab. No table cells.
    x=round(unit*(1.65 if index==2 else 6.35))
    if not 0<x<width-height:return None
    return x,height//2


def header_point(bar,width,height,index):
    destination=DATA if index==1 else LIST
    try:point=accessible_point(bar,width,height,destination)
    except Exception:point=None
    if point:return point
    try:bits=capture(bar,width,height)
    except OSError:bits=b''
    centres=caption_centres(bits,width,height) or contrast_centres(bits,width,height)
    if centres:return centres[2-index],height//2
    # Even if the painted titles are not separable, the WinForms page and
    # client bounds have already been authenticated by locate(). The caller
    # verifies the new grid, serial and product before any entry can start.
    dpi=window_dpi(bar)
    point=layout_point(width,height,index,dpi)
    require(point,f'성적서 탭 배치 확인 불가 · 탭 높이 {height} px · DPI {dpi} · 화면 이동 중지')
    return point


def capture(bar,width,height):
    # Copy only the header into a temporary, top-down 32-bit DIB. Nothing is saved.
    import ctypes as ct
    import struct,win32gui as win,win32con
    gdi=ct.WinDLL('gdi32',use_last_error=True)
    dib=gdi.CreateDIBSection
    dib.restype=ct.c_void_p
    dib.argtypes=[ct.c_void_p,ct.c_void_p,ct.c_uint,ct.POINTER(ct.c_void_p),ct.c_void_p,ct.c_uint]
    header=ct.create_string_buffer(struct.pack('<IiiHHIIiiII',40,width,-height,1,32,0,0,0,0,0,0))
    data=ct.c_void_p()
    dc=win.GetDC(bar)
    try:
        mem=win.CreateCompatibleDC(dc)
        try:
            bitmap=dib(int(dc),header,0,ct.byref(data),None,0)
            if not bitmap:raise OSError('DIB unavailable')
            try:
                old=win.SelectObject(mem,bitmap)
                try:
                    blit=gdi.BitBlt
                    blit.argtypes=[ct.c_void_p,*([ct.c_int]*4),ct.c_void_p,ct.c_int,ct.c_int,ct.c_ulong]
                    if not blit(int(mem),0,0,width,height,int(dc),0,0,win32con.SRCCOPY):
                        raise OSError('Tab strip unavailable')
                    gdi.GdiFlush()
                    return ct.string_at(data,width*height*4)
                finally:win.SelectObject(mem,old)
            finally:win.DeleteObject(bitmap)
        finally:win.DeleteDC(mem)
    finally:win.ReleaseDC(bar,dc)


def metadata(hwnd):
    from pywinauto.uia_defines import IUIA
    el=IUIA().iuia.ElementFromHandle(hwnd)
    ident=norm(el.CurrentAutomationId or '')
    title=norm(el.CurrentName or '')
    if not title and not ident:
        import ctypes as ct
        import ctypes.wintypes as w
        send=ct.WinDLL('user32').SendMessageTimeoutW
        send.argtypes=[w.HWND,w.UINT,w.WPARAM,ct.c_void_p,w.UINT,w.UINT,ct.POINTER(ct.c_size_t)]
        send.restype=w.LPARAM
        text=ct.create_unicode_buffer(96)
        count=ct.c_size_t()
        if send(hwnd,0x000D,len(text),text,0x22,100,ct.byref(count)):
            title=norm(text.value)
    return ident,title.replace('데이터','데이타')


def locate(root,table,caption,index):
    """Bind the grid to its page and the page to its own tab strip, not the main menu."""
    import win32gui as win,win32process
    rect=table.rectangle()
    point=((rect.left+rect.right)//2,(rect.top+rect.bottom)//2)
    hwnd=getattr(table.element_info,'handle',0) or win.WindowFromPoint(point)
    pid=win32process.GetWindowThreadProcessId(root)[1]
    chain=[]
    for _ in range(8):
        if not hwnd or not win.IsChild(root,hwnd) or not win.IsWindowVisible(hwnd):break
        if win32process.GetWindowThreadProcessId(hwnd)[1]!=pid:break
        ident,title=metadata(hwnd)
        if not title:title=norm(win.GetWindowText(hwnd)).replace('데이터','데이타')
        chain.append((hwnd,ident,title))
        if len(chain)>=3:
            (grid,gid,_),(page,pageid,ptitle),(bar,barid,_)=chain[-3:]
            named=(pageid==f'xtratabpage{index}' or ptitle==caption or
                   (barid=='xtratabcontrol1' and gid==f'gridcontrol{index}'))
            if named and (gid==f'gridcontrol{index}' or barid=='xtratabcontrol1' or ptitle==caption):
                if gid.startswith('gridcontrol') and gid!=f'gridcontrol{index}':return None
                if pageid.startswith('xtratabpage') and pageid!=f'xtratabpage{index}':return None
                if barid.startswith('xtratabcontrol') and barid!='xtratabcontrol1':return None
                if 'desktop' in ptitle or not win.IsWindowEnabled(bar):return None
                ox,oy=win.ClientToScreen(bar,(0,0))
                _,_,width,h=win.GetClientRect(bar)
                left,top,right,bottom=win.GetWindowRect(page)
                header=top-oy
                if not (14<=header<=80 and width>=10*header and abs(left-ox)<header
                        and abs(right-ox-width)<header and abs(bottom-oy-h)<header
                        and left<=point[0]<right and top<=point[1]<bottom):return None
                return bar,min(width,header*16),header
        hwnd=win.GetParent(hwnd)
    return None


def press(bar,x,y):
    import ctypes
    import ctypes.wintypes as w
    send=ctypes.WinDLL('user32',use_last_error=True).SendMessageTimeoutW
    send.argtypes=[w.HWND,w.UINT,w.WPARAM,w.LPARAM,w.UINT,w.UINT,ctypes.POINTER(ctypes.c_size_t)]
    send.restype=w.LPARAM
    result=ctypes.c_size_t()
    pos=(y<<16)|x
    # Send exactly one balanced click to this HWND, including the release if busy.
    try:down=send(bar,0x0201,1,pos,0x22,1800,ctypes.byref(result))
    finally:up=send(bar,0x0202,0,pos,0x22,1800,ctypes.byref(result))
    require(down and up,'ERP 화면 이동 응답 지연 · 입력하지 않고 중지했습니다.')


def change(root,table,caption,index,guard):
    guard()
    step='성적서 탭 연결'
    try:
        import win32gui as win
        target=locate(root,table,caption,index)
        if not target:return False
        bar,width,h=target
        step='탭 표시줄 판독'
        require((caption,index) in ((LIST,1),(DATA,2)),'성적서 페이지와 표시된 표가 다릅니다.')
        x,y=header_point(bar,width,h,index)
        step='탭 위치 재확인'
        if locate(root,table,caption,index)!=target:return False
        if win.WindowFromPoint(win.ClientToScreen(bar,(x,y)))!=bar:
            raise ValueError('ERP 탭 표시줄이 가려졌거나 위치가 변경됐습니다.')
    except ValueError:raise
    except Exception as ex:
        raise ValueError(f'{step} 실패 · {type(ex).__name__}') from ex
    guard()
    press(bar,x,y)
    return True
