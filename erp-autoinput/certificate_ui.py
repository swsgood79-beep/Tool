"""Windows UI Automation routing for PrimeERP's normal certificate form."""
import re
import time
import bridge, cell_grid, certificate_tabs
from engine import norm
from bridge import require

LIST=certificate_tabs.LIST
DATA=certificate_tabs.DATA
FORM='검사성적서등록및조회'
PAGE_ID={LIST:'xtratabpage1',DATA:'xtratabpage2'}

def label(el):
    return norm(el.window_text() or '').replace('&','').replace('데이터','데이타')

def value(el):
    try:return (cell_grid.value_pattern(el).CurrentValue or '').strip().upper()
    except Exception:return ''

def selected(el):
    try:
        if el.iface_selection_item.CurrentIsSelected:return True
    except Exception:pass
    try:return bool(cell_grid.legacy(el).CurrentState&2)
    except Exception:return False

def child_layout(hwnd):
    """Cheap native change detector. Never use it to decide what to enter."""
    import win32gui as win
    ids=set()
    def visit(child,_):
        if win.IsWindowVisible(child):ids.add((child,win.GetParent(child)))
        return True
    win.EnumChildWindows(hwnd,visit,None)
    if not ids:raise LookupError("No native layout")
    return frozenset(ids)


class Navigation:
    """Per-run, single COM thread. Remember where to look, never report values."""
    def __init__(self,grid):
        self.hwnd=grid.hwnd
        self.win=grid.win
        self.reader=grid.reader
        self.element_info=self.win.element_info
        self.views={}
        self.index=RowIndex()
        self.form=None
        self.available=True

    def descendants(self,*a,**kw):
        return self.win.descendants(*a,**kw)

    def controls(self):
        if not self.available:return None,None
        try:
            key=child_layout(self.hwnd)
            if key in self.views:
                tables,labels,handles=self.views[key]
                if all(t.is_visible() and t.element_info.handle==handle and
                       norm(t.element_info.automation_id)==ident
                       for t,(handle,ident) in zip(tables,handles)):
                    return tables,labels
                self.views.pop(key)
            # A single filtered traversal replaces independent searches for
            # Table, DataGrid, the report labels and the outer form.
            nodes=self.reader.navigation(self.element_info.element,FORM)
            tables=[]
            labels=[]
            for raw in nodes:
                el=bridge.wrap_cell(raw)
                if el.element_info.control_type in ('Table','DataGrid'):
                    if el.is_visible():tables.append(el)
                elif norm(el.element_info.automation_id) in ('labelcnt_sn','labelcnt_pn'):
                    labels.append(el)
                elif el.is_visible() and FORM in label(el):
                    self.form=el
            handles=[(t.element_info.handle,norm(t.element_info.automation_id)) for t in tables]
            if (tables and any(ident in ('gridcontrol1','gridcontrol2') for h,ident in handles)
                    and all(h and any(h==child for child,_ in key) for h,ident in handles)
                    and key==child_layout(self.hwnd)):
                if len(self.views)>=4:self.views.clear()
                self.views[key]=(tables,labels,handles)
            if tables:return tables,labels
        except Exception:
            self.views.clear()
            self.available=False
        return None,None

    def report(self):
        _,labels=self.controls()
        if labels:
            try:
                if sorted(norm(x.element_info.automation_id) for x in labels)==['labelcnt_pn','labelcnt_sn'] and all(
                        x.is_visible() for x in labels):return labels
            except Exception:pass
            self.views.clear()
        return report_labels(self.win)


class RowIndex:
    """Only unique numbered pairs in one live list. Never store click positions."""
    def __init__(self):
        self.table=None
        self.entries={}
        self.visible_pair=None
        self.unsupported=None

    def build(self,table,reader):
        self.unsupported=table
        self.table=None
        self.entries.clear()
        self.visible_pair=None
        products={}
        serials={}
        for cell in reader.list_cells(table.element_info.element):
            field,row=column(cell.window_text())
            if not field:continue
            if not hasattr(cell,'iface_value'):raise LookupError('No cell value')
            if row is None:
                rect=cell.rectangle()
                if rect.bottom<=rect.top:raise LookupError('No row position')
                row=('y',rect.top)
            text=cell.iface_value.CurrentValue.strip().upper()
            if field=='serialno':
                if not text:raise LookupError('Missing serial value')
                serials[text]=None if text in serials else (row,cell.raw)
            else:
                products[row]=None if row in products else (text,cell.raw)
        for sn,pair in serials.items():
            if not pair:continue
            product=products.get(pair[0])
            if product:self.entries[sn]=(product[0],pair[1],product[1])
        if self.entries:
            # Live named columns also identify the list without enumerating
            # all descendants to locate nested column headers.
            _,sn,pn=next(iter(self.entries.values()))
            self.visible_pair=bridge.wrap_cell(sn),bridge.wrap_cell(pn)
            self.unsupported=None
            self.table=table

    def confirms_list(self,table):
        if self.table is not table or not self.visible_pair:return False
        try:
            serial,product=self.visible_pair
            if serial.is_visible() and product.is_visible():
                a,row=column(serial.window_text())
                b,other=column(product.window_text())
                return a=='serialno' and b in ('품번','로봇품번') and row==other and row is not None
        except Exception:pass
        return False

    def get(self,table,reader,job):
        if table is self.unsupported:raise LookupError('Use standard search')
        if table is not self.table:self.build(table,reader)
        item=self.entries.get(job.serial.strip().upper())
        if not item or item[0]!=job.product.strip().upper():raise LookupError('No unique pair')
        serial,product=map(bridge.wrap_cell,item[1:])
        same_cells(serial,product,job)
        self.visible_pair=serial,product
        return table,serial,product


def prepare_navigation(holder,cancel):
    """Read-only warmup while the user reviews the confirmation message."""
    try:
        from screen_reader import windows
        if cancel.is_set():return
        hwnd=bridge.automatic_target(windows()[0])
        grid=bridge.PrimeGrid(hwnd,background=True)
        if not grid.reader or cancel.is_set():return
        view=Navigation(grid)
        tables,_=view.controls()
        if not tables or cancel.is_set():return
        holder.append((grid.owner,view))
        lists=[t for t in tables if norm(t.element_info.automation_id)=='gridcontrol1']
        if len(lists)==1 and not cancel.is_set():view.index.build(lists[0],view.reader)
    except Exception:pass


def report_labels(win):
    """PG15S3300 fills these two labels from the focused gridView1 row."""
    if isinstance(win,Navigation):return win.report()
    try:
        from pywinauto.uia_defines import IUIA
        api=IUIA()
        prop=api.UIA_dll.UIA_AutomationIdPropertyId
        condition=api.iuia.CreateOrCondition(*[
            api.iuia.CreatePropertyCondition(prop,key) for key in ('labelCnt_SN','labelCnt_PN')])
        raw=win.element_info.element.FindAll(api.tree_scope['descendants'],condition)
        if raw.Length:
            return [bridge.wrap_cell(raw.GetElement(i)) for i in range(raw.Length)]
    except Exception:pass
    return win.descendants(control_type='Text')

def preview_issue(win,job):
    labels=report_labels(win)
    fields=[(norm(el.element_info.automation_id),el) for el in labels]
    for key,expected,title in (('labelcnt_sn',job.serial,'시리얼'),('labelcnt_pn',job.product,'품번')):
        targets=[el for k,el in fields if k==key]
        if len(targets)>1:return f'우측 보고서 {title} 표시가 여러 개입니다.'
        expected=expected.strip().upper()
        if targets:
            el=targets[0]
            if not el.is_visible():return f'우측 보고서 {title} 칸이 안 보입니다. ERP 창을 최대화하세요.'
            actual=(el.window_text() or '').strip().upper() or value(el)
            if not actual:return f'우측 보고서 {title} 값이 비어 있습니다.'
            if actual!=expected:return f'우측 보고서 {title} 불일치 · 표시 {actual[:56]}'
        else:
            # Providers without AutomationId must expose separate report text
            # to the right of the active grid. Never use the list or search box.
            left=[t.rectangle().right for t in visible_tables(win) if table_page(t)]
            if len(left)!=1 or not any(el.is_visible() and el.element_info.control_type=='Text'
                    and (el.window_text() or '').strip().upper()==expected and el.rectangle().left>=left[0]
                    for k,el in fields if k not in ('labelcnt_pn','labelcnt_sn')):
                return f'우측 보고서 {title} 칸을 읽지 못했습니다. ERP 창을 최대화하세요.'
    return ''

def preview_matches(win,job):
    return not preview_issue(win,job)

def action(el,select=False,tab=False):
    if select:
        try:return el.iface_selection_item.Select
        except Exception:pass
        if not tab:
            try:pattern=cell_grid.legacy(el)
            except Exception:pattern=None
            if pattern is not None and pattern.CurrentRole==0x1d:
                return lambda:pattern.Select(3) # take focus and selection
            raise ValueError("시리얼 셀 선택 기능을 찾지 못했습니다.")
    try:return el.iface_invoke.Invoke
    except Exception:pass
    try:
        legacy=cell_grid.legacy(el)
        if legacy.CurrentDefaultAction:return legacy.DoDefaultAction
        if tab and legacy.CurrentRole==0x25:return lambda:legacy.Select(3)
    except Exception:pass
    raise ValueError("ERP에서 해당 버튼 또는 탭의 실행 기능을 제공하지 않습니다.")

def column(name):
    n=norm(name).replace('_','').replace('.','')
    pattern=r'(serialno|품번|로봇품번)'
    m=re.fullmatch(pattern+r'[,:-]?(?:행|row)[:#]?(\d+)',n)
    if m:return m[1],m[2]
    m=re.fullmatch(r'(?:행|row)[:#]?(\d+)[,:-]?'+pattern,n)
    if m:return m[2],m[1]
    m=re.fullmatch(pattern+r'(?:\((?:row|행)([0-9]+)\)|[,:-]([0-9]+)행)',n)
    if m:return m[1],m[2] or m[3]
    if re.fullmatch(pattern,n):return n,None
    return None,None

def visible_tables(win):
    if isinstance(win,Navigation):
        tables,_=win.controls()
        if tables is not None:return tables
    return [el for kind in ('Table','DataGrid') for el in win.descendants(control_type=kind)
            if el.is_visible()]

def table_page(table,reader=None):
    """Use visible headers or named cells within one table, never the filter bar or report."""
    meta=getattr(table,'element_info',None)
    identity=norm(getattr(meta,'automation_id',''))
    if identity=='gridcontrol3':return None
    if reader is not None:
        try:headers=reader.headers(meta.element)
        except Exception:headers=()
        page=classify_labels(headers,identity)
        if page:return page
    try:
        grid=table.iface_grid
        headers=bridge.read_headers(table,grid,grid.CurrentColumnCount)
    except Exception:pass
    else:
        page=classify_labels(headers,identity)
        if page:return page
    if reader is not None:
        try:cells=reader.children(meta.element,True)
        except Exception:cells=[]
        if cells:
            page=classify_cells(cells,identity)
            if page:return page
    # Custom and Edit cells are omitted by the fast Header/DataItem reader.
    return classify_cells(table.descendants(),identity)

def classify_cells(cells,identity):
    return classify_labels((cell.window_text() or '' for cell in cells
        if cell.element_info.control_type in ('Header','HeaderItem','DataItem','Custom','Text','Edit')
        and cell.is_visible()),identity)

def classify_labels(names,identity):
    fields=set()
    for name in names:
        field,_=column(name)
        if field:fields.add(field)
        title=cell_grid.title(name)
        key=cell_grid.named_cell(title)
        fields.add(key[0] if key else title)
        if 'serialno' in fields and fields.intersection(('품번','로봇품번')):
            if identity!='gridcontrol2':return LIST
        if identity!='gridcontrol1' and set(cell_grid.COLUMNS)<=fields:return DATA
        if identity=='gridcontrol2' and set(cell_grid.COLUMNS)<=set(cell_grid.headers(fields)):return DATA
    return None

def current_page(win,table,reader):
    if (isinstance(win,Navigation) and norm(table.element_info.automation_id)=='gridcontrol1'
            and win.index.confirms_list(table)):
        return LIST
    return table_page(table,reader)

def visible_page(win,reader=None):
    pages=[page for t in visible_tables(win) if (page:=current_page(win,t,reader))]
    require(len(pages)<=1,'검사성적서 목록 또는 입력 표가 여러 개입니다. 대상 화면 하나만 열어 주세요.')
    return pages[0] if pages else None

class MissingSerial(ValueError):
    """An absent serial is retryable. Never scroll past ambiguous matches."""


def in_list_view(table,cell):
    if not cell.is_visible():return False
    try:
        r=cell.rectangle()
        box=table.rectangle()
    except AttributeError:return True
    return min(r.bottom,box.bottom)-max(r.top,box.top)>=6


def wheel_step(hwnd,table,direction,guard):
    # A few DevExpress providers omit both ScrollPattern and ScrollItem.
    # Deliver a wheel tick only to the verified grid. No focus/cursor movement.
    import ctypes as ct
    import ctypes.wintypes as wt
    import win32gui as win,win32process
    r=table.rectangle()
    point=((r.left+r.right)//2,(r.top+r.bottom)//2)
    grid=physical_window(win,point)
    require(grid and grid==table.element_info.handle and win.IsChild(hwnd,grid)
            and win.IsWindowEnabled(grid) and win.IsWindowVisible(grid)
            and win32process.GetWindowThreadProcessId(grid)[1]==win32process.GetWindowThreadProcessId(hwnd)[1]
            and certificate_tabs.metadata(grid)[0]=='gridcontrol1',
            'ERP 목록이 가려졌습니다. 목록을 보이게 한 뒤 다시 확인하세요.')
    send=ct.WinDLL('user32').SendMessageTimeoutW
    send.argtypes=[wt.HWND,wt.UINT,wt.WPARAM,wt.LPARAM,wt.UINT,wt.UINT,ct.POINTER(ct.c_size_t)]
    send.restype=wt.LPARAM
    guard()
    x,y=point
    require(physical_window(win,point)==grid and
            send(grid,0x020A,((-direction*120)&0xffff)<<16,(x&0xffff)|((y&0xffff)<<16),
                 0x22,400,ct.byref(ct.c_size_t())),
            '목록 스크롤 응답이 없습니다. 해당 행을 직접 표시하세요.')


def step_list(hwnd,table,direction,guard):
    try:
        scroll=table.iface_scroll
        enabled=scroll.CurrentVerticallyScrollable
    except Exception:enabled=False
    if enabled:
        guard()
        # UIA ScrollAmount_NoAmount / SmallIncrement or SmallDecrement.
        try:scroll.Scroll(2,4 if direction>0 else 1)
        except Exception:pass
        else:return
    try:wheel_step(hwnd,table,direction,guard)
    except ValueError:raise
    except Exception as exc:
        raise ValueError('목록 자동 스크롤을 사용할 수 없습니다. 해당 시리얼을 화면에 표시하세요.') from exc


def page_signature(table,reader):
    # Recycled row numbers are not useful on their own. Compare visible
    # SERIAL_NO values and their current positions, never saved click targets.
    if reader is not None:
        try:
            parts=[(cell.window_text(),cell.iface_value.CurrentValue,cell.rectangle())
                   for cell in reader.list_cells(table.element_info.element)
                   if column(cell.window_text())[0]=='serialno']
            bounds=table.rectangle()
            live=tuple((n,v,r.top) for n,v,r in parts if v and r.bottom>bounds.top and r.top<bounds.bottom)
            if live:return tuple(sorted(live,key=lambda item:item[2]))
        except Exception:pass
    return tuple((el.window_text(),value(el)) for el in table.descendants()
                 if column(el.window_text())[0]=='serialno' and in_list_view(table,el))


def serials_on_page(table,reader):
    # UIA can recycle row numbers and jitter coordinates without scrolling.
    return tuple(v.strip().upper() for _,v,*_ in page_signature(table,reader) if v.strip())


def serial_hint(page,target):
    """Signed distance from the nearest edge, only a hint, never an identity."""
    rows=[re.fullmatch(r'(.*?)([0-9]{1,24})',v) for v in (*page,target)]
    if len(page)<2 or not all(rows) or len({v[1] for v in rows})!=1:return 0
    *numbers,goal=[int(v[2]) for v in rows]
    sign=1 if numbers[-1]>numbers[0] else -1
    if any((b-a)*sign!=1 for a,b in zip(numbers,numbers[1:])):return 0
    return min(0,(goal-numbers[0])*sign)+max(0,(goal-numbers[-1])*sign)


def jump_in_list(table,distance,count,guard):
    # A contiguous serial run can estimate a distant viewport. Sorted-by-model
    # lists can break the run, so always continue searching both ways on miss.
    if abs(distance)<count or count<2:return False
    try:
        scroll=table.iface_scroll
        if not scroll.CurrentVerticallyScrollable:return False
        pos=float(scroll.CurrentVerticalScrollPercent)
        view=float(scroll.CurrentVerticalViewSize)
        if not (0<=pos<=100 and 0<view<100):return False
        per_row=100*view/((100-view)*count)
        delta=distance+(1 if distance>0 else -1)*(count-1)/2
        dest=max(0.,min(100.,pos+delta*per_row))
        if abs(dest-pos)<.01:return False
    except Exception:return False
    guard()
    try:scroll.SetScrollPercent(-1.,dest)
    except Exception:return False
    return True


def page_stride(before,after,direction):
    """Measure how far a single command moved. Retain an overlapping row."""
    if direction<0:before,after=after,before
    size=min(len(before),len(after))
    if size<3 or len(set(before))!=len(before):return 1
    for n in range(size-1,0,-1):
        if before[-n:]==after[:n]:
            return min(16,max(1,(size-1)//(len(before)-n)))
    return 1


def row_cells(tables,job,reader=None):
    if reader is not None:
        try:
            table,serial,product=match_cells(tables,job,reader)
            serial,product=bridge.wrap_cell(serial.raw),bridge.wrap_cell(product.raw)
        except LookupError:pass
        except ValueError:raise
        except Exception:pass
        else:
            same_cells(serial,product,job)
            return table,serial,product
    return match_cells(tables,job,None)

def match_cells(tables,job,reader):
    matches=[]
    for table in tables:
        cells=[]
        if norm(getattr(getattr(table,'element_info',None),'automation_id','')) in ('gridcontrol2','gridcontrol3'):continue
        elements=reader.list_cells(table.element_info.element) if reader else table.descendants()
        for el in elements:
            if el.element_info.control_type not in ('DataItem','Custom','Edit','Text'):continue
            field,row=column(el.window_text())
            if field:cells.append((field,row,el))
        for field,row,el in cells:
            if field!='serialno':continue
            if reader and not hasattr(el,'iface_value'):raise LookupError('No cached serial')
            current=el.iface_value.CurrentValue.strip().upper() if reader else value(el)
            if current!=job.serial.strip().upper():continue
            products=[other for key,k,other in cells if key in ('품번','로봇품번') and
                      ((row is not None and k==row) or (row is None and
                       el.rectangle().top==other.rectangle().top and el.rectangle().height()>0))]
            if reader and (not products or not hasattr(products[0],'iface_value')):
                raise LookupError('No cached product')
            require(len(products)==1 and value(products[0])==job.product.strip().upper(),
                    "시리얼 행에서 같은 품번을 확인하지 못했습니다.")
            matches.append((table,el,products[0]))
    if reader and not matches:raise LookupError("No cached match")
    if not matches:raise MissingSerial("목록에서 SERIAL_NO 일치 0건 · 조회 기간과 표시 열을 확인하세요.")
    require(len(matches)==1,f"품번과 SERIAL_NO가 같은 행이 {len(matches)}건입니다. ERP 중복 행을 확인하세요.")
    return matches[0]

def find_row(tables,job):
    return row_cells(tables,job)[1]

def same_cells(serial,product,job):
    field,row=column(serial.window_text())
    other,index=column(product.window_text())
    require(field=='serialno' and other in ('품번','로봇품번') and row==index and
            value(serial)==job.serial.strip().upper() and value(product)==job.product.strip().upper(),
            '행 이동 직전에 품번 또는 시리얼이 바뀌었습니다.')
    if row is None:
        require(serial.rectangle().top==product.rectangle().top,'시리얼과 품번의 행 위치가 바뀌었습니다.')

def serial_point(table,cell):
    grid=table.rectangle()
    box=cell.rectangle()
    left,right=max(grid.left,box.left),min(grid.right,box.right)
    top,bottom=max(grid.top,box.top),min(grid.bottom,box.bottom)
    if not cell.is_visible() or bottom-top<6 or top>box.top+1 or bottom<box.bottom-1:
        raise SerialObscured('SERIAL_NO 행이 목록 밖으로 이동했습니다.')
    require(cell.is_enabled() and right-left>=10,
            'SERIAL_NO 칸이 가려졌습니다. ERP 목록의 가로 스크롤을 확인하세요.')
    return (left+right)//2,(top+bottom)//2

def native_parent(info):
    # Virtual grid cells can have no own HWND. Stop at the first native parent.
    for _ in range(5):
        if info is None:break
        if getattr(info,'handle',0):return info.handle
        info=getattr(info,'parent',None)
    return 0

class ListPositionChanged(ValueError):
    """Only raised before dispatch. A lookup can be repeated, never a click."""


class SerialObscured(ListPositionChanged):
    """A clipped cell or a non-cell hit inside the list, before dispatch."""


def physical_window(win,point):
    # UIA rectangles are physical even when the ERP and helper use different DPI.
    import ctypes as ct
    from ctypes import wintypes as wt
    if not hasattr(ct,'WinDLL'):return win.WindowFromPoint(point)
    try:at=ct.WinDLL('user32').WindowFromPhysicalPoint
    except AttributeError:return win.WindowFromPoint(point)
    at.argtypes=[wt.POINT]
    at.restype=wt.HWND
    return at(wt.POINT(*point))


def list_client_point(win,grid,point):
    import ctypes as ct
    from ctypes import wintypes as wt
    def local(pt):
        x,y=win.ScreenToClient(grid,pt)
        _,_,width,height=win.GetClientRect(grid)
        require(0<=x<min(width,32768) and 0<=y<min(height,32768)
                and win.ClientToScreen(grid,(x,y))==pt,'SERIAL_NO 좌표가 목록 밖으로 이동했습니다.')
        return x,y
    if not hasattr(ct,'WinDLL'):return local(point)
    user=ct.WinDLL('user32')
    try:
        change=user.SetThreadDpiAwarenessContext
        context=user.GetWindowDpiAwarenessContext
        convert=user.PhysicalToLogicalPointForPerMonitorDPI
    except AttributeError:return local(point)
    change.argtypes=[ct.c_void_p]
    change.restype=ct.c_void_p
    context.argtypes=[wt.HWND]
    context.restype=ct.c_void_p
    convert.argtypes=[wt.HWND,ct.POINTER(wt.POINT)]
    convert.restype=wt.BOOL
    old=change(context(grid))
    require(old,'ERP 목록 화면 배율을 확인하지 못했습니다.')
    try:
        pt=wt.POINT(*point)
        require(convert(grid,ct.byref(pt)),'SERIAL_NO 좌표의 화면 배율 변환 실패')
        return local((pt.x,pt.y))
    finally:change(old)


def click_serial(hwnd,table,serial,product,job,guard):
    """Only dispatch to the verified list, never to an overlay or editor."""
    import win32gui as win,win32process
    from pywinauto.uia_element_info import UIAElementInfo
    guard()
    same_cells(serial,product,job)
    point=serial_point(table,serial)
    pid=win32process.GetWindowThreadProcessId(hwnd)[1]
    def locate():
        at=physical_window(win,point)
        require(at and win.IsChild(hwnd,at) and win.IsWindowEnabled(at) and
                win32process.GetWindowThreadProcessId(at)[1]==pid,'ERP 목록 위에 다른 창이 있습니다.')
        handle=native_parent(table.element_info)
        identity=norm(getattr(table.element_info,'automation_id',''))
        native,_=certificate_tabs.metadata(at)
        if any(x.startswith('gridcontrol') and x!='gridcontrol1' for x in (identity,native)):
            raise ValueError('SERIAL_NO 위치에 다른 ERP 표가 있습니다.')
        if handle==at or (not table.element_info.handle and native=='gridcontrol1'):
            return at,at
        # WinForms can expose a child HWND inside the grid. Require both the
        # named parent and a live, exact UIA cell hit before using the parent.
        if (identity=='gridcontrol1' and handle and win.IsChild(hwnd,handle)
                and win.IsChild(handle,at) and win.IsWindowEnabled(handle)
                and win.IsWindowVisible(handle) and win32process.GetWindowThreadProcessId(handle)[1]==pid
                and certificate_tabs.metadata(handle)[0]=='gridcontrol1'):
            return handle,at
        raise ListPositionChanged('SERIAL_NO 위치와 품번 목록이 다릅니다. 목록 가림 및 화면 배율을 확인하세요.')
    grid,at=locate()
    def confirm_hit():
        hit=UIAElementInfo.from_point(*point)
        field,row=column(hit.name or '')
        if hit.control_type in ('Header','HeaderItem','ScrollBar','Thumb'):
            raise SerialObscured('SERIAL_NO 행이 목록 머리글이나 스크롤 막대에 가려졌습니다.')
        if field:
            require(field=='serialno' and row==column(serial.window_text())[1] and
                    value(bridge.wrap_cell(hit.element))==job.serial.strip().upper(),
                    'SERIAL_NO 위치에서 다른 셀이 감지되었습니다.')
            if grid!=at:
                if hit.control_type not in ('DataItem','Custom','Text') or native_parent(hit) not in (grid,at):
                    raise SerialObscured('SERIAL_NO 위치가 목록의 다른 컨트롤과 겹칩니다.')
        else:
            if not (at==grid and hit.control_type in ('Table','DataGrid','Pane','Custom') and native_parent(hit)==grid
                    and (hit.handle==grid or not hit.name or re.fullmatch(r'(행|row)[:#]?\d+',norm(hit.name)))):
                raise SerialObscured('SERIAL_NO 위치가 다른 컨트롤과 겹칩니다.')
    confirm_hit()
    x,y=list_client_point(win,grid,point)
    same_cells(serial,product,job)
    if serial_point(table,serial)!=point or locate()!=(grid,at) or list_client_point(win,grid,point)!=(x,y):
        raise ListPositionChanged('SERIAL_NO 칸이 이동했습니다.')
    confirm_hit()
    guard()
    certificate_tabs.press(grid,x,y)

def save_button(buttons):
    candidates=[b for b in buttons if b.is_visible() and
                label(b) in ('저장','저장[f3]','저장(f3)','저장f3')]
    exact=[b for b in candidates if norm(b.element_info.automation_id)=='tsbupdate']
    if exact:candidates=exact
    require(len(candidates)==1 and candidates[0].is_enabled(),
            "활성화된 상단 저장 버튼을 하나로 식별할 수 없습니다.")
    return candidates[0]

class CertificateUI:
    def __init__(self,stop,prepared=None):
        self.stop=stop
        self.route=None
        self.search_status=None
        self.metrics={'시리얼':0.,'탭':0.}
        self.first_delays=[]
        self.first_parts=[]
        self.hwnd=bridge.activate_erp()
        self.grid=bridge.PrimeGrid(self.hwnd)
        self.win=self.grid.win
        self.guard()
        self.reader=getattr(self.grid,'reader',None)
        self.bar_routes=set()
        if self.reader is not None and hasattr(self.reader,'navigation'):
            ready=prepared[0] if prepared else None
            if ready and ready[0]==self.grid.owner and ready[1].hwnd==self.hwnd:
                self.win=ready[1]
            else:self.win=Navigation(self.grid)
            if self.win.controls()[0] is None:self.win=self.grid.win
        named=[]
        if isinstance(self.win,Navigation) and self.win.form is not None:
            try:
                if self.win.form.is_visible() and FORM in label(self.win.form):named=[self.win.form]
            except Exception:pass
        if not named:named=self.named([FORM])
        require(any(x.is_visible() and FORM in label(x) for x in named) or
                any(FORM in label(x) for x in self.win.descendants() if x.is_visible()),
                "검사성적서등록및조회 창을 여세요.")
        require(visible_page(self.win,self.reader) in (LIST,DATA) or self.active(LIST) or self.active(DATA),
                "검사성적서등록및조회에서 같은 수주를 검색하세요. 품번·시리얼 목록과 일반 입력표를 모두 인식하지 못했습니다.")

    def named(self,names,ids=()):
        if self.reader is None:return []
        try:
            raw=self.reader.named(self.win.element_info.element,names,ids)
            return [bridge.wrap_cell(x) for x in raw]
        except Exception:return []

    def guard(self):
        require(not self.stop(),"사용자가 중지했습니다.")
        if not self.grid.same_foreground():
            issue=getattr(self.grid,'window_issue','') or '팝업과 저장 상태를 확인하세요.'
            raise ValueError("ERP 창이 변경됐습니다. "+issue)

    def active(self,name):
        # The form title and actual grids identify the page even without TabItems.
        page=visible_page(self.win,getattr(self.grid,'reader',None))
        if page is not None:return page==name
        tabs=[x for x in self.win.descendants(control_type='TabItem')
              if x.is_visible() and label(x)==name and x.is_enabled()]
        return len(tabs)==1 and selected(tabs[0])

    def until(self,condition,message,timeout=6):
        deadline=time.monotonic()+timeout
        while True:
            self.guard()
            if condition():return
            if time.monotonic()>=deadline:raise ValueError(message)
            time.sleep(.025 if timeout<=6 else .1)

    def page_action(self,name):
        # An inactive DevExpress page may be exposed as a legacy control or Pane.
        # Never treat the outer form, a product tab or the DESKTOP page as a target.
        tabs=self.win.descendants(control_type='TabItem')
        for group in (tabs,None):
            candidates=[]
            if group is None:
                named=self.named([name,name.replace('데이타','데이터')],
                                 ['xtraTabPage1' if name==LIST else 'xtraTabPage2'])
                group=named or self.win.descendants()
            for el in group:
                ident=norm(getattr(el.element_info,'automation_id',''))
                caption=label(el)
                if caption!=name and ident!=PAGE_ID[name]:continue
                if not el.is_visible() or not el.is_enabled():continue
                if ident in PAGE_ID.values() and ident!=PAGE_ID[name]:continue
                if ident=='xtratabpage3':continue
                if caption!=name:
                    # These page IDs are generic. Require the certificate tab container
                    # and a named sibling to bind an unlabeled page to this viewer.
                    try:
                        parent=el.parent()
                        if norm(parent.element_info.automation_id)!='xtratabcontrol1':continue
                        other=LIST if name==DATA else DATA
                        if not any(label(x)==other for x in parent.children()):continue
                        if caption not in ('',ident):continue
                    except Exception:continue
                try:candidates.append(action(el,True,True))
                except ValueError:continue
            if len(candidates)==1:return candidates[0]
            if candidates:break
        return None

    def switch(self,name):
        started=time.perf_counter()
        try:return self._switch(name)
        finally:self.metrics['탭']+=time.perf_counter()-started

    def _switch(self,name):
        self.guard()
        # On the known WinForms control, use its verified local tab strip
        # without searching every cell for a selectable tab first.
        if isinstance(self.win,Navigation):
            current=[(t,p) for t in visible_tables(self.win) if (p:=current_page(self.win,t,self.reader))]
            require(len(current)<=1,'검사성적서 표가 여러 개입니다.')
            if current:
                table,page=current[0]
                if page==name:return
                idx=1 if page==LIST else 2
                if norm(table.element_info.automation_id)==f'gridcontrol{idx}':
                    if self.move_tab(table,page,name):return
        # Standard UIA fallback for providers without a verified native tab strip.
        direct=name in self.bar_routes
        if not direct and self.active(name):return
        invoke=None if direct else self.page_action(name)
        self.guard()
        if invoke is not None:
            try:invoke()
            except Exception:pass  # Some providers advertise an unsupported action.
            deadline=time.monotonic()+.35
            while True:
                self.guard()
                if self.active(name):return
                if time.monotonic()>=deadline:break
                time.sleep(.025)
        # Some XtraTabControl versions expose only the active container to UIA.
        # Never dispatch into a different window, the right report or a grid.
        source=DATA if name==LIST else LIST
        reader=getattr(self.grid,'reader',None)
        pages=[(t,page) for t in visible_tables(self.win) if (page:=table_page(t,reader))]
        require(len(pages)==1,'검사성적서등록및조회에서 전환할 표를 하나로 확인하지 못했습니다.')
        table,page=pages[0]
        if page==name:return
        require(page==source,'ERP 검사 화면이 변경되었습니다.')
        if not self.move_tab(table,source,name):
            route='목록 → 일반 입력표' if name==DATA else '일반 입력표 → 목록'
            raise ValueError(f'{route} · 검사표와 성적서 탭 위치를 대조할 수 없어 이동을 중지했습니다.')

    def move_tab(self,table,source,name):
        reader=self.reader
        route='목록 → 일반 입력표' if name==DATA else '일반 입력표 → 목록'
        try:sent=certificate_tabs.change(self.hwnd,table,source,1 if source==LIST else 2,self.guard)
        except ValueError as ex:raise ValueError(f'{route} · {ex}') from ex
        if sent:
            self.until(lambda:visible_page(self.win,reader)==name,
                       f'{route} · ERP 표 전환을 확인하지 못해 중지했습니다.')
            self.guard()
            self.bar_routes.add(name)
            return True
        return False

    def return_to_list(self):
        self.switch(LIST)

    def wait_report(self,job,seconds):
        end=time.monotonic()+seconds
        while True:
            self.guard()
            issue=preview_issue(self.win,job)
            if not issue or time.monotonic()>=end:return issue
            time.sleep(.025)

    def lookup_row(self,job):
        tables=visible_tables(self.win)
        if isinstance(self.win,Navigation):
            candidates=[t for t in tables if norm(t.element_info.automation_id) not in ('gridcontrol2','gridcontrol3')]
            if len(candidates)==1 and norm(candidates[0].element_info.automation_id)=='gridcontrol1':
                try:return self.win.index.get(candidates[0],self.reader,job)
                except Exception:
                    # Reordered, recycled, unnumbered or inaccessible row.
                    # Run the original duplicate-aware search with fresh data.
                    self.win.index.table=None
        return row_cells(tables,job,self.reader)

    def select_serial(self,job):
        started=time.perf_counter()
        try:return self._select_serial(job)
        finally:self.metrics['시리얼']+=time.perf_counter()-started

    def list_for_search(self,handle=None):
        self.guard()
        tables=[t for t in visible_tables(self.win)
                if norm(getattr(t.element_info,'automation_id','')) not in ('gridcontrol2','gridcontrol3')]
        require(len(tables)==1 and norm(tables[0].element_info.automation_id)=='gridcontrol1'
                and (handle is None or tables[0].element_info.handle==handle)
                and tables[0].is_enabled() and current_page(self.win,tables[0],self.reader)==LIST,
                'ERP 품번·SERIAL_NO 목록이 바뀌었거나 여러 개입니다. 목록 하나만 열어 주세요.')
        return tables[0]

    def search_pages(self,job,handle=None):
        # Only reached on a miss. Give a freshly opened tab a chance to settle.
        table=self.list_for_search(handle)
        handle=table.element_info.handle
        wanted=job.serial.strip().upper()
        def progress(message):
            if self.search_status:self.search_status(job,message)
        def read():
            self.guard()
            if isinstance(self.win,Navigation):self.win.index=RowIndex()
            t=self.list_for_search(handle)
            try:pair=row_cells([t],job,self.reader)
            except MissingSerial:return t,None
            if not in_list_view(t,pair[1]):return t,None
            same_cells(pair[1],pair[2],job)
            self.guard()
            return t,pair

        def after_move(previous):
            for wait in (.028,.065,.12,.20):
                time.sleep(wait)
                t=self.list_for_search(handle)
                page=serials_on_page(t,self.reader)
                if wanted in page:
                    t,pair=read()
                    if pair:return t,page,pair
                    # A sliver can be reported before the row is selectable.
                    # Keep moving rather than mistaking it for the end.
                    if page!=previous:return t,page,None
                    continue
                if page and page!=previous:return t,page,None
            return t,previous,None

        time.sleep(.06)
        table,pair=read()
        if pair:return pair
        previous=serials_on_page(table,self.reader)
        require(previous,'SERIAL_NO 값을 읽지 못했습니다. 목록의 표시 열과 조회 결과를 확인하세요.')
        moved=False
        hint=serial_hint(previous,wanted)
        if abs(hint)>=len(previous):progress('시리얼 위치 찾는 중')
        if jump_in_list(table,hint,len(previous),self.guard):
            table,current,pair=after_move(previous)
            if pair:return pair
            moved=current!=previous
            previous=current
            hint=serial_hint(previous,wanted)

        # Bound stalled and cyclic providers by actual page contents rather
        # than elapsed time. A slow but progressing list must not time out.
        first=-1 if hint<0 else 1
        gap=False
        for sweep,direction in enumerate((first,-first,first)):
            if sweep==2 and not gap:break
            seen={previous}
            stride=1
            for page_no in range(1024):
                if page_no%5==0:
                    arrow='아래' if direction>0 else '위'
                    progress(f'시리얼 탐색 · {arrow}로 · {page_no+1}번째 화면')
                distance=serial_hint(previous,wanted)*direction
                count=min(stride,distance) if distance>0 else stride
                if wanted in previous:count=1
                for _ in range(count):
                    self.guard()
                    require(table.element_info.handle==handle and table.is_visible() and table.is_enabled(),
                            'ERP 품번 목록이 변경되었습니다.')
                    step_list(self.hwnd,table,direction,self.guard)
                table,current,pair=after_move(previous)
                if pair:return pair
                if current in seen:break
                if count>1 and not set(previous).intersection(current):
                    # Unexpected acceleration. Recheck in single steps, even
                    # if the jump happened during the second sweep.
                    gap=True
                if gap:stride=1
                elif count==1:stride=page_stride(previous,current,direction)
                seen.add(current)
                moved=True
                previous=current
            else:raise ValueError('목록 이동 한도 초과 · 조회 기간 및 필터를 확인하세요.')
        table,pair=read()
        if pair:return pair
        if not moved:
            raise MissingSerial('SERIAL_NO 일치 0건 · 목록이 이동하지 않았습니다. 해당 행을 직접 표시하고 조회 조건을 확인하세요.')
        raise MissingSerial('탐색한 목록에서 SERIAL_NO 일치 0건 · 수주, 조회 기간 및 필터를 확인하세요.')

    def fresh_serial(self,job,handle):
        self.guard()
        if isinstance(self.win,Navigation):
            self.win.views.clear()
            self.win.index=RowIndex()
        table=self.list_for_search(handle)
        try:pair=row_cells([table],job,self.reader)
        except MissingSerial:return self.search_pages(job,handle)
        same_cells(pair[1],pair[2],job)
        if not in_list_view(table,pair[1]):return self.search_pages(job,handle)
        return pair

    def uncover_serial(self,job,table,cell):
        # The grid rectangle may include frozen headers and scroll bars.
        # Scroll away from the nearest edge and discard the entire old row.
        handle=table.element_info.handle
        bounds=table.rectangle()
        rect=cell.rectangle()
        direction=1 if rect.top+rect.bottom>=bounds.top+bounds.bottom else -1
        before=page_signature(table,self.reader)
        self.guard()
        table=self.list_for_search(handle)
        step_list(self.hwnd,table,direction,self.guard)
        for wait in (.035,.07,.12):
            time.sleep(wait)
            self.guard()
            current=page_signature(self.list_for_search(handle),self.reader)
            if current and current!=before:break
        return self.fresh_serial(job,handle)

    def _select_serial(self,job):
        try:table,el,product=self.lookup_row(job)
        except MissingSerial:
            table,el,product=self.search_pages(job)
        if not in_list_view(table,el):
            self.guard()
            try:el.iface_scroll_item.ScrollIntoView()
            except Exception:pass
            for wait in (0,.045,.12):
                if wait:time.sleep(wait)
                self.guard()
                try:table,el,product=self.lookup_row(job)
                except MissingSerial:continue
                if in_list_view(table,el):break
            else:table,el,product=self.search_pages(job)
        self.guard()
        same_cells(el,product,job)
        if preview_matches(self.win,job):return
        self.guard()
        fast=isinstance(self.win,Navigation) and norm(table.element_info.automation_id)=='gridcontrol1'
        # Learn the successful method only, not the position, page or value.
        # A local click is never repeated, even on delayed responses.
        if not fast or self.route not in ('focus','click'):
            try:select=action(el,True)
            except ValueError:select=None
            if select:
                self.guard()
                try:select()
                except Exception:pass
                if not self.wait_report(job,.075):return
        if not fast or self.route!='click':
            self.guard()
            try:same_cells(el,product,job)
            except ValueError:raise
            except Exception:
                table,el,product=self.lookup_row(job)
                same_cells(el,product,job)
            self.guard()
            try:legacy=cell_grid.legacy(el)
            except Exception:legacy=None
            self.guard()
            try:
                if legacy is not None and legacy.CurrentRole==0x1d:legacy.Select(3)
                else:el.element_info.element.SetFocus()
            except Exception:pass
            if not self.wait_report(job,.10):
                if fast:self.route='focus'
                return
        self.guard()
        handle=getattr(getattr(table,"element_info",None),"handle",None)
        try:table,el,product=self.lookup_row(job)
        except MissingSerial:table,el,product=self.search_pages(job,handle)
        # Retry only failures that predate the click. Never repeat a press
        # if the report takes time to change or the save is delayed.
        refreshed=False
        nudges=0
        while True:
            self.guard()
            require((handle is None or table.element_info.handle==handle) and current_page(self.win,table,self.reader)==LIST,
                    'ERP 목록이 바뀌었습니다. 시리얼 이동을 중지했습니다.')
            if preview_matches(self.win,job):return
            try:
                click_serial(self.hwnd,table,el,product,job,self.guard)
                break
            except ListPositionChanged as exc:
                if not refreshed:
                    refreshed=True
                    time.sleep(.075)
                    table,el,product=self.fresh_serial(job,handle)
                elif isinstance(exc,SerialObscured) and nudges<3:
                    nudges+=1
                    table,el,product=self.uncover_serial(job,table,el)
                else:raise
        issue=self.wait_report(job,6)
        require(not issue,'시리얼 행 이동 후 '+issue)
        if fast:self.route='click'

    def open(self,job,d):
        self.switch(LIST)
        self.guard()
        self.select_serial(job)
        self.guard()
        self.switch(DATA)
        entered=time.monotonic()
        self.guard()
        issue=self.wait_report(job,2)
        require(not issue,'일반 입력표 전환 후 '+issue)
        grid=PreviewGrid(self.hwnd)
        grid.entered=entered
        grid.report_window=self.win
        self.job=job
        # Do not rely on the previous list selection for edit authorization.
        # The caller re-identifies the serial and product on the edit page.
        return grid

    def preflight(self,grid):
        self.guard()
        if getattr(grid,'buttons',None):
            try:
                button=save_button([bridge.wrap_cell(raw) for raw in grid.buttons])
                action(button)  # resolve only, never invoke here
            except Exception:pass
            else:
                require(self.active(DATA),"일반 성적서 입력 탭을 확인하세요.")
                return
        self.action()

    def action(self):
        self.guard()
        require(self.active(DATA),"일반 성적서 입력 탭을 확인하세요.")
        return self.save_control()

    def save_control(self):
        # Resolve the live control while the read-only proof request runs.
        # save() verifies the actual page and right-hand labels at dispatch.
        self.guard()
        button=save_button(self.win.descendants(control_type='Button'))
        return button,action(button)

    def save(self,command):
        button,invoke=command
        require(self.active(DATA) and button.is_visible() and button.is_enabled()
                and save_button([button]) is button,"저장 직전 탭 또는 저장 버튼이 변경되었습니다.")
        require(preview_matches(self.grid.win,self.job),"저장 직전 우측 시리얼 불일치")
        self.guard()
        invoke()
        self.guard()

class PreviewGrid(bridge.PrimeGrid):
    def begin_planning(self):
        """Request extra UIA properties only for this axis's first batch scan."""
        self.planning=True
        self.initial={}
        self.buttons=[]
        self.editor_possible=None
        if self.reader is not None:
            self.reader.planning=True
            self.reader.one_pass=True
            self.reader.native_layout=lambda hwnd=self.hwnd:child_layout(hwnd)
            if hasattr(self.reader,'enable_runtime_ids'):self.reader.enable_runtime_ids()

    def collect_initial(self,table,controls):
        # Called while the correctly scoped input table still has its fresh
        # snapshot cells. The right-hand report may have the same row names.
        self.scan_nodes=controls
        self.buttons=[c.raw for c in controls if c.element_info.control_type=='Button'
                      and label(c) in ('저장','저장[f3]','저장(f3)','저장f3')]
        self.initial={(i,col):node.obj for i,row in enumerate(table.rows)
                      for col,node in row.items()}

    def end_planning(self):
        self.planning=False
        self.scan_nodes=()
        if self.reader is not None:self.reader.planning=False
        self.initial={}
        self.buttons=[]

    def initial_cell(self,i,col):
        if not getattr(self,'planning',False) or not getattr(self,'fast_batch',False):return None
        if col!='항목명' and self.row_map is not None:i=self.row_map[i]
        return self.initial.get((i,col))

    def read(self,i,col):
        cell=self.initial_cell(i,col)
        if cell is not None:
            val=getattr(cell,'plan_value',None)
            if isinstance(val,str) and (col!='항목명' or val.strip()):return val
        return super().read(i,col)

    def writable(self,i,col):
        cell=self.initial_cell(i,col)
        if cell is not None and getattr(cell,'plan_writable',None) is True:return True
        return super().writable(i,col)

    def matching_edit(self,i,col,val):
        if getattr(self,'planning',False):
            if self.editor_possible is None:
                try:
                    kind=bridge.active_editor.focused_control().element_info.control_type
                    self.editor_possible=not kind or kind=='Edit'
                except Exception:self.editor_possible=True
            if not self.editor_possible:return False
        return super().matching_edit(i,col,val)

    def final_cells(self,job,items,fields):
        """Fresh bulk read after the last edit. No values from preparation."""
        if not (self.fast_batch and self.reader and self.structure):return None
        require(bridge.foreground()==self.hwnd and self.same_foreground(),"ERP 창이 바뀌었습니다.")
        try:
            controls=self.reader.children(self.win.element_info.element)
            if not self.same_layout(job,controls):return None
            table=cell_grid.find_cells(controls,[x.window_text() or '' for x in controls],[])
            if not table or table.CurrentRowCount!=len(self.item_names):return None
            rows=[]
            for i,row in enumerate(table.rows):
                for col in ('항목명',*fields):
                    if row[col].name!=self.table.rows[i][col].name:return None
                actual=row['항목명'].obj.iface_value.CurrentValue
                if not actual:return None
                require(actual==self.item_names[i],"검사 항목이 변경됐습니다.")
                rows.append(tuple(row[col].obj.iface_value.CurrentValue.strip() for col in fields))
        except ValueError:raise
        except Exception:return None
        # same_layout verifies live product and serial above. save() also
        # checks both report fields independently immediately before Invoke.
        require(self.same_foreground(),"ERP 창이 바뀌었습니다.")
        return tuple(rows)

    def verify(self,job,items):
        native=None
        if self.reader is not None:
            self.reader.scoped=None
            if getattr(self,'planning',False):
                try:native=self.reader.native_layout()
                except Exception:pass
        super().verify(job,items)
        if getattr(self,'planning',False) and self.reader and self.fast_batch and self.structure:
            try:
                if native and native==self.reader.native_layout():
                    self.reader.bind_tables(self.scan_nodes,self.structure,native)
            except Exception:self.reader.scoped=None
        require(preview_matches(getattr(self,"report_window",self.win),job),"우측 성적서 품번·시리얼 불일치")
        # The same fast path as single-axis preparation. Each recheck still
        # takes a fresh snapshot and verifies the live identity and row map.
        if self.fast_batch and getattr(self,'structure',None):self.prepared=True
        if getattr(self,'planning',False):self.table_ready=time.monotonic()

