"""PrimeXAR / PrimeERP 화면만 대상으로 셀을 확인하며 입력한다. 저장 명령은 보내지 않는다."""
import os
import copy
import re
import time
import ctypes
import threading
import cell_grid
import active_editor
import uia_batch
import sample_values
from engine import norm,product_for,items_for,PRODUCT_RE

def require(test,message):
    if not test:
        raise ValueError(message)

def verify_identity(job,texts,info=None):
    # The form caption identifies the screen. Child tab names vary by ERP
    # version and may not be exposed by UIA. PrimeGrid verifies the grid itself.
    text=[x.strip().upper() for x in texts if x and x.strip()]
    form=any("검사성적서등록및조회" in norm(x) for x in text)
    products=set(z for x in text for z in re.findall('(?<![A-Z0-9#-])(?:'+PRODUCT_RE.pattern+')(?![A-Z0-9#-])',x))
    serial=job.serial.strip().upper()
    serial_ok=len(serial)>=4 and any(serial==x or
        (('SERIAL' in x or '제번' in x) and x.split()[-1]==serial) for x in text)
    if info is not None:
        info.extend([f"검사성적서 등록 및 조회 감지 {form}",f"품번 수 {len(products)}개 · 대상 일치 {products=={job.product.upper()}}",f"시리얼 일치 {serial_ok}"])
    require(form,"ERP ‘검사성적서 등록 및 조회’에서 해당 제품의 검사표를 열어 주세요.")
    require(products,"검사표에서 로봇품번을 읽지 못했습니다. 제품 품번이 보이도록 열어 주세요.")
    require(products=={job.product.upper()},"화면 품번이 불일치하거나 여러 개입니다.")
    require(serial_ok,"선택한 시리얼을 화면에서 확인할 수 없습니다.")

def validate_rows(actual,expected):
    require(len(actual)==len(expected),"검사 항목 수가 다릅니다.")
    for idx,(found,want) in enumerate(zip(actual,expected),1):
        require(norm(found)==norm(want),f"{idx}행 검사 항목이 다릅니다. ‘{want}’ 위치를 확인하세요.")

def br_layout(actual,items):
    """Only the verified optional slide-resistance row may be absent."""
    aliases={
        norm("Sound Level(80dB이내)"):norm("Sound Level"),
        norm("반복정밀도(100㎛이내)"):norm("반복정밀도"),
        norm("반복정밀도(100μm이내)"):norm("반복정밀도"),
        norm("반복정밀도(100µm이내)"):norm("반복정밀도"),
        norm("P-type Pulley belt 확인"):norm("P-Type Pulley, Belt 확인"),
        norm("P-type Power Lock 체결 Torpue"):norm("P-Type Power Lock 체결Torque"),
    }
    actual=[aliases.get(norm(x),x) for x in actual]
    if len(actual)==len(items)-1 and items[10]=="Slide 구름저항 측정":
        validate_rows(actual,items[:10]+items[11:])
        return tuple(range(10))+(None,)+tuple(range(10,len(actual)))
    validate_rows(actual,items)
    return tuple(range(len(items)))

def write_cells(grid,job,items,std,notes,stop,results=None,progress=None,first_only=False,*,assigned=None,precheck=None,final_check=None,replacements=None,approved_cells=(),selected_rows=(),clear_rows=(),legacy_notes=None):
    if hasattr(grid,"first_send"):del grid.first_send
    blocker=job.input_blocker()
    require(not blocker,blocker)
    require(product_for(job) is not None,"형번 확인 필요")
    require(len(items)==len(std)==len(notes) and items==items_for(product_for(job)),
            "입력 계획이 현재 제품과 일치하지 않습니다.")
    planning=precheck is not None and hasattr(grid,'begin_planning')
    if planning:grid.begin_planning()
    try:
        grid.verify(job,items)
        # Batch validation and pending-cell discovery share ONE fresh read. Every
        # actual edit still rechecks the live cell, target row, value and permission.
        checked=precheck() if precheck else {}
        replacements=dict(replacements or {})
        if replacements:
            require(precheck and final_check and not first_only and
                    set(replacements)<=({(i,'측정값1') for i in (2,4,7)} | set(approved_cells)),
                    '측정값 교체 범위를 확인하세요.')
        legacy_notes=legacy_notes or {}
        for i,before in legacy_notes.items():
            require(not first_only and precheck and final_check and i in (2,4,7)
                    and (i,'비고') in approved_cells and replacements.get((i,'비고'))==before
                    and before!=notes[i] and notes[i]==sample_values.visible_note(i,before),
                    '비고 정리 대상이 바뀌었습니다.')
        if results is None:results=['']*len(items)
        require(len(results)==len(items),"측정값 계획을 다시 확인하세요.")
        # Send the confirmed selection without changing the source draft.
        assigned={} if first_only else dict(assigned or {})
        if assigned:
            sample_values.validate(product_for(job),assigned)
            results=list(results)
            for i,number in assigned.items():
                require(not results[i] and (not notes[i] or i in legacy_notes),f"{i+1}행의 입력 계획이 중복됩니다.")
                results[i]=number
        # Apart from exact legacy notes, only drive blanks may delete. An absent
        # proposal, an unchecked item or the general overwrite option never does.
        clear_rows=set(clear_rows)
        if clear_rows:
            require(not first_only and not precheck and not final_check and not replacements
                    and not approved_cells and clear_rows<={12,13}
                    and all(type(i) is int and std[i]==results[i]==notes[i]=='' for i in clear_rows),
                    '모터·감속기 빈칸 지정 항목을 다시 확인하세요.')
            approved_cells={(i,col) for i in clear_rows for col in ('기준치','측정값1')}
        if (any(results) or clear_rows) and hasattr(grid,"cols"):
            require(grid.cols.count("측정값1")==1,"측정값1 열을 찾지 못해 입력을 중단합니다.")
        # Single-entry replacements require the operator's confirmed checked rows.
        selected_rows=set(selected_rows)
        require(not selected_rows or (not first_only and not precheck and not replacements
                and all(isinstance(r,int) and 0<=r<len(items) and results[r] for r in selected_rows)),
                '선택한 교체 항목이 변경됐습니다.')
        geared=product_for(job)["계열"] in ("BR","MR")
        def compatible(row,field,expected,current=None):
            if current is None:current=grid.read(row,field).strip()
            if geared and row==4 and field=="기준치" and expected=="100" and current=="±100":
                return True
            return current==expected
        if first_only:
            require(items[0]=="Pay Load" and results[0]=="N/A","첫 칸 확인은 Pay Load 측정값 N/A를 선택해야 합니다.")
        pending=[]
        skipped=0
        for i in range(1 if first_only else len(items)):
            if geared and i==10 and getattr(grid,'row_map',None) and grid.row_map[i] is None:
                # Some BR forms omit the slide rolling resistance row entirely.
                skipped+=sum(bool(v) for v in (std[i],notes[i],results[i]))
                continue
            # Only a new measurement needs a matching standard and note.
            row_values=checked.get(i,{})
            def initial(col):
                if col not in row_values:row_values[col]=grid.read(i,col).strip()
                return row_values[col]
            if i in clear_rows:
                for field in ('기준치','측정값1'):
                    if initial(field):replacements[i,field]=initial(field)
            elif clear_rows and not results[i]:
                # Clearing a drive alone must not fill other unchecked standards.
                continue
            if i in selected_rows:
                for field,val in (('기준치',std[i]),('비고',notes[i]),('측정값1',results[i])):
                    if val and initial(field) and not compatible(i,field,val,initial(field)):
                        replacements[i,field]=initial(field)
            if i in (2,4,7) and results[i] and i not in assigned and not initial("측정값1"):
                require(initial("비고")!=sample_values.ORIGIN,
                        f"{i+1}행에 이전 선정값 비고가 남아 있습니다. 실측값 입력 전 비고를 확인하세요.")
            if results[i] and not initial("측정값1"):
                for field,expected in (("기준치",std[i]),("비고",notes[i])):
                    if not expected:continue
                    existing=initial(field)
                    require(not existing or (i,field) in replacements or compatible(i,field,expected,existing),f"{i+1}행 {field}가 준비한 값과 다릅니다. ERP를 확인하세요.")
            for col,val in [('기준치',std[i]),('비고',notes[i]),('측정값1',results[i])]:
                if first_only and col!="측정값1":continue
                if not val:
                    if (i,col) not in replacements:continue
                    require((col=='비고' and i in legacy_notes) or
                            (i in (12,13) and col in ('기준치','측정값1') and (i,col) in approved_cells
                            and val=='' and not std[i] and not results[i]),'모터·감속기 빈칸 설정을 확인하세요.')
                existing=initial(col)
                resume=bool(existing==val and hasattr(grid,"matching_edit") and grid.matching_edit(i,col,val))
                if (i,col) in replacements:
                    require(existing and existing==replacements[i,col] and existing!=val,
                            '교체할 칸의 값이 변경됐습니다.')
                elif existing and not resume:
                    skipped+=1
                    continue
                require(grid.writable(i,col),f"{i+1}행 {col} 직접 입력을 지원하지 않습니다.")
                pending.append((i,col,val,resume))
    finally:
        if planning:grid.end_planning()
    count=0
    if planning:grid.plan_ready=time.monotonic()
    if progress:progress(0,len(pending))
    try:
        for index,(i,col,val,resume) in enumerate(pending):
            require(not stop(),"사용자가 중지했습니다.")
            if hasattr(grid,"verify_target"):grid.verify_target(job,items,i,col)
            else:grid.verify(job,items)
            original=replacements.get((i,col),'')
            # For named PrimeERP cells, set_checked reads the current value
            # and write permission together immediately before editing.
            if not (getattr(grid,"checks_live_value",False) and grid.fast_batch):
                require(grid.read(i,col).strip()==(val if resume else original),"입력할 칸의 값이 바뀌었습니다.")
            if col=="측정값1":
                for field,expected in (("기준치",std[i]),("비고",notes[i])):
                    if expected:require(compatible(i,field,expected),"기준치 또는 비고가 바뀌었습니다.")
            require(not stop(),"사용자가 중지했습니다.")
            if hasattr(grid,"set_checked"):
                if getattr(grid,"fast_batch",False):
                    following=pending[index+1] if index+1<len(pending) else None
                    grid.next_cell=following[:2] if following and not following[3] else None
                grid.set_checked(i,col,val,job,items,stop,resume,original=original)
            else:
                grid.set(i,col,val)
                require(grid.read(i,col).strip()==val,f"{i+1}행 입력 결과를 확인하세요.")
            count+=1
            if progress:progress(count,len(pending))
        if final_check is not None:
            # The batch checks every value, including existing cells, before
            # committing. Individual entry retains the normal final readback.
            final_check()
        elif clear_rows or (count and (selected_rows or getattr(grid,'fast_batch',False))):
            require(not stop(),"사용자가 중지했습니다.")
            grid.verify(job,items)
            for i in clear_rows:
                require(not grid.read(i,'기준치').strip() and not grid.read(i,'측정값1').strip(),
                        f'{i+1}행 빈칸 처리 결과를 확인하세요.')
            for i,col,val,_ in pending:
                require(not stop(),"사용자가 중지했습니다.")
                require(grid.read(i,col).strip()==val,f"최종 확인 중 {i+1}행 {col} 값이 달라졌습니다.")
    except Exception as exc:
        raise ValueError(f"중지 · {count}칸 확인됨. 저장 전 ERP를 확인하세요. {exc}") from exc
    return count,skipped

def automatic_target(windows):
    # Unlike read-only detection, never accept a title-only match.
    opened=[x for x in windows if not x.minimized and
            x.process.casefold() in ('primexar.exe','primeerp.exe')]
    require(opened,"ERP 검사성적서 창을 열고 최소화를 해제한 뒤 다시 시도하세요.")
    require(len(opened)==1,"ERP 창이 여러 개입니다. ‘F8 대기’를 선택하고 대상 검사표에서 F8을 누르세요.")
    return opened[0].handle

def activate_erp():
    import win32gui
    from screen_reader import windows
    hwnd=automatic_target(windows()[0])
    error="ERP 창으로 전환할 수 없습니다. ‘F8 대기’를 선택하고 대상 검사표에서 F8을 누르세요."
    if win32gui.GetForegroundWindow()!=hwnd:
        try:win32gui.SetForegroundWindow(hwnd)
        except Exception as exc:raise ValueError(error) from exc
        deadline=time.monotonic()+1.0
        while win32gui.GetForegroundWindow()!=hwnd and time.monotonic()<deadline:
            time.sleep(.01)
    require(win32gui.GetForegroundWindow()==hwnd,error)
    return hwnd

grid_headers=cell_grid.headers
REQUIRED_HEADERS=cell_grid.COLUMNS

def wrap_cell(raw):
    from pywinauto.uia_element_info import UIAElementInfo
    from pywinauto.controls.uiawrapper import UIAWrapper
    return UIAWrapper(UIAElementInfo(raw))

def read_headers(el,grid,cols):
    try:
        arr=el.iface_table.GetCurrentColumnHeaders()
        if arr.Length==cols:
            return grid_headers(arr.GetElement(i).CurrentName for i in range(cols))
    except Exception:
        pass
    # Some grids expose headers only through the cells' TableItem pattern.
    # Require a unique, explicit header per column; never infer from position.
    names=[]
    for i in range(cols):
        cell=wrap_cell(grid.GetItem(0,i))
        headers=cell.iface_table_item.GetCurrentColumnHeaderItems()
        require(headers.Length==1,"열 제목을 하나로 확인할 수 없습니다.")
        names.append(headers.GetElement(0).CurrentName)
    return grid_headers(names)

def foreground():
    import win32gui,win32process,win32api
    return checked_window(win32gui.GetForegroundWindow())

def checked_window(hwnd):
    import win32process,win32api
    pid=win32process.GetWindowThreadProcessId(hwnd)[1]
    handle=win32api.OpenProcess(0x1000,False,pid)
    try:
        size=ctypes.c_ulong(1024)
        buf=ctypes.create_unicode_buffer(1024)
        ok=ctypes.windll.kernel32.QueryFullProcessImageNameW(ctypes.c_void_p(int(handle)),0,buf,ctypes.byref(size))
        require(ok and os.path.basename(buf.value).lower() in ("primexar.exe","primeerp.exe"),"검사표 확인은 PrimeXAR 또는 PrimeERP의 검사성적서 창에서 실행하세요.")
    finally:
        handle.Close()
    return hwnd

def table_ids(tables):
    ids=[]
    for obj in tables:
        key=getattr(obj.element_info,'runtime_id',(id(obj),))
        if not key:return ()
        ids.append(tuple(key))
    return sorted(ids) if len(set(ids))==len(ids) else ()

_prepared=threading.local()

def prepare_table(token,job):
    """Read only on the automation thread. No focus, editing or key events."""
    _prepared.entry=None
    try:
        from screen_reader import windows
        hwnd=automatic_target(windows()[0])
        grid=PrimeGrid(hwnd,background=True)
        if grid.reader is None:return
        controls=grid.reader.children(grid.win.element_info.element)
        grid._recognize(job,controls,True)
        if not grid.structure:return
        _prepared.entry=(token,time.monotonic(),grid)
    except Exception:
        # Best effort only. Normal discovery still runs after approval.
        _prepared.entry=None

def take_table(token,target):
    entry=getattr(_prepared,'entry',None)
    _prepared.entry=None
    if not entry or token is not entry[0] or time.monotonic()-entry[1]>15:return None
    grid=entry[2]
    if grid.hwnd!=target or not grid.same_foreground():return None
    grid.prepared=True
    return grid

class PrimeGrid:
    checks_live_value=True

    def __init__(self,target=None,background=False):
        self.hwnd=checked_window(target) if background else foreground()
        require(target is None or target==self.hwnd,"선택한 ERP 창이 변경됐습니다. 다시 확인하세요.")
        try:
            from pywinauto.uia_defines import IUIA
            self.win=wrap_cell(IUIA().iuia.ElementFromHandle(self.hwnd))
            try:self.reader=uia_batch.Reader(IUIA())
            except Exception:self.reader=None
        except Exception as exc:
            raise ValueError("Windows UI 자동화를 시작하지 못했어요.") from exc
        import win32process
        self.owner=win32process.GetWindowThreadProcessId(self.hwnd)
        self.row_map=None
        self.table=None
        self.info=[]
    def scan(self,job):
        if getattr(self,'reader',None) is not None:
            try:
                controls=self.reader.children(self.win.element_info.element)
                if getattr(self,"prepared",False):
                    self.prepared=False
                    # A fresh whole-form snapshot still checks product uniqueness,
                    # serial and layout. Only reuse the per-table cell handles.
                    if self.same_layout(job,controls):
                        self.info.append("확인창에서 준비한 표 대조 완료")
                        return
                self._recognize(job,controls,True)
                self.info.append("화면 속성 일괄 조회")
                return
            except Exception:
                # Discovery is read-only. Retry it with the standard provider
                # when the bulk request is unsupported or incomplete.
                if getattr(self,'planning',False):
                    self.initial={}
                    self.buttons=[]
                self.reader=None
        self._recognize(job,[x for x in self.win.descendants() if x.is_visible()],False)

    def same_layout(self,job,controls):
        texts=[]
        shape=[]
        for x in controls:
            kind=x.element_info.control_type
            texts.append(x.window_text())
            if hasattr(x,'iface_value'):texts.append(x.iface_value.CurrentValue)
            if kind in ('Table','DataGrid','Header','HeaderItem'):
                shape.append((kind,tuple(getattr(x.element_info,"runtime_id",None) or x.raw.GetRuntimeId()),x.window_text()))
        if sorted(shape)!=self.structure:return False
        if [x.window_text() for x in controls if x.element_info.control_type=='DataItem']!=self.cell_names:return False
        verify_identity(job,texts)
        verify_identity(job,[x.iface_value.CurrentValue if v else x.window_text()
                             for x,v in self.sources if x.is_visible()])
        return True
    def _recognize(self,job,controls,bulk):
        names=[x.window_text() or "" for x in controls]
        texts=list(names)
        sources=[(x,False) for x in controls]
        types=[x.element_info.control_type for x in controls]
        for x,kind in zip(controls,types):
            if kind in ('Edit','Text','DataItem'):
                try:
                    texts.append(x.iface_value.CurrentValue)
                    sources.append((x,True))
                except Exception:pass
        self.info=[f"보이는 요소 {len(controls)}개"]
        tables=[]
        for el,kind in zip(controls,types):
            # A cell or a column heading cannot be the parent inspection grid.
            if kind in ('DataItem','Header','HeaderItem','Text','Edit'):continue
            try:
                g=el.iface_grid
                rows,cols=g.CurrentRowCount,g.CurrentColumnCount
            except Exception:continue
            self.info.append(f"표 {rows}행 {cols}열")
            if rows<10 or cols<len(REQUIRED_HEADERS):continue
            try:headers=read_headers(el,g,cols)
            except Exception as ex:
                self.info.append("열 제목 확인 실패 · "+type(ex).__name__)
                continue
            self.info.append('인식한 열 '+', '.join(h for h in headers if h in REQUIRED_HEADERS or h=='단위'))
            if cols==len(headers) and all(headers.count(k)==1 for k in REQUIRED_HEADERS):
                tables.append((g,headers))
        self.info.append(f"표 전체로 인식 {len(tables)}개")
        verify_identity(job,texts,self.info)
        if not tables:
            cells=cell_grid.find_cells(controls,names,self.info)
            if cells:
                self.info.append(f"개별 셀로 인식 {cells.CurrentRowCount}행")
                tables.append((cells,list(REQUIRED_HEADERS)))
        self.info.append(f"검사표 후보 {len(tables)}개")
        if not tables:cell_grid.capabilities(controls,self.info)
        require(tables,"ERP와 제품은 확인됐으나 검사표 열을 읽지 못했습니다. ‘진단 복사’로 결과를 확인하세요.")
        require(len(tables)==1,"같은 헤더의 검사표가 여러 개입니다. 대상 검사표 하나만 열어 주세요.")
        table,cols=tables[0]
        require(not hasattr(self,'cols') or cols==self.cols,"ERP 검사표의 열 구성이 바뀌었습니다.")
        separate=isinstance(table,cell_grid.Cells)
        require(getattr(self,"separate",separate)==separate,"입력 중 검사표의 인식 방식이 바뀌었습니다.")
        keys=()
        refs=[]
        self.structure=None
        if separate and all(cell_grid.named_cell(node.name) for row in table.rows for node in row.values()):
            roots=[x for x,kind in zip(controls,types) if kind in ('Table','DataGrid')]
            if roots and all(x.element_info.control_type=='Table' for x in roots):
                keys=table_ids(roots)
        if bulk and not keys:raise LookupError("No stable named table")
        if keys:
            def live(x):return x.live if bulk else x
            heads=[(live(x),n) for x,n,kind in zip(controls,names,types)
                   if kind in ('Header','HeaderItem') and cell_grid.title(n) in cell_grid.KNOWN]
            refs=[(live(x),value) for (x,value),t in zip(sources,texts) if t and
                  ('검사성적서등록및조회' in norm(t) or job.product.upper() in t.upper()
                   or job.serial.strip().upper() in t.upper())]
            if bulk:
                self.cell_names=[n for n,kind in zip(names,types) if kind=='DataItem']
                # Only the batch planner may retain these until it has built
                # the pending list. Before writing, read identity,
                # row labels, cell values and editability from live controls.
                verify_identity(job,[x.iface_value.CurrentValue if v else x.window_text()
                                     for x,v in refs if x.is_visible()])
                if getattr(self,'planning',False):self.collect_initial(table,controls)
                for row in table.rows:
                    for node in row.values():node.obj=live(node.obj)
                try:
                    self.structure=sorted((kind,tuple(getattr(x.element_info,"runtime_id",None) or x.raw.GetRuntimeId()),n)
                        for x,kind,n in zip(controls,types,names)
                        if kind in ('Table','DataGrid','Header','HeaderItem'))
                except Exception:self.structure=None
            self.headings,self.sources,self.table_keys=heads,refs,keys
        self.fast_batch=bool(keys and refs)
        self.separate=separate
        self.table,self.cols=table,cols
    def verify_target(self,job,items,i,col,after=False):
        if not self.fast_batch:return self.verify(job,items)
        self.check_cell_window(job,items,i,col)
        physical=self.row_map[i] if self.row_map is not None else i
        try:
            if not after and self.structure:
                try:
                    current=self.reader.structure(self.win.element_info.element)
                except Exception:self.structure=None
                else:
                    if current!=self.structure:raise RuntimeError("Refresh table layout")
            if not after and not self.structure:
                try:roots=self.win.descendants(control_type="Table")
                except TypeError:
                    roots=[x for x in self.win.descendants() if x.element_info.control_type=="Table"]
                if table_ids(x for x in roots if x.is_visible())!=self.table_keys:
                    raise RuntimeError("Refresh table membership")
                require(all(x.is_visible() and x.window_text()==name for x,name in self.headings),
                        "검사표 열 제목이 변경됐습니다.")
            live=[]
            for obj,use_value in self.sources:
                if use_value:
                    if obj.is_visible():live.append(obj.iface_value.CurrentValue)
                else:
                    title,visible,_=uia_batch.observed(obj)
                    if visible:live.append(title)
            verify_identity(job,live)
            for name in ("항목명",col):
                node=self.table.rows[physical][name]
                title,visible,_=uia_batch.observed(node.obj)
                require(visible and cell_grid.title(title)==node.name,
                        "입력 표의 행 또는 열이 변경됐습니다.")
            require(self.read(physical,"항목명")==self.item_names[physical],"검사 항목이 변경됐습니다.")
        except ValueError:raise
        except Exception:
            # A provider may recreate accessible elements when editing stops.
            self.verify(job,items)
    def cell(self,i,col):
        if col!="항목명" and self.row_map is not None:
            i=self.row_map[i]
            require(i is not None,"ERP 화면에 해당 항목이 없어 입력을 중단했습니다.")
        if self.separate:return self.table.cell(i,col)
        return wrap_cell(self.table.GetItem(i,self.cols.index(col)))
    def read(self,i,col):
        obj=self.cell(i,col)
        try:value=cell_grid.value_pattern(obj).CurrentValue
        except Exception:value=None
        if col=="항목명" and not value:return obj.window_text()
        require(isinstance(value,str),f"{i+1}행 {col}의 현재 값을 읽지 못했습니다.")
        if self.separate and col!="항목명" and not value.strip():
            name=cell_grid.title(obj.window_text())
            key=cell_grid.named_cell(name)
            require(not name or cell_grid.headers([key[0] if key else name])[0]==col,
                    f"{i+1}행 {col}의 표시 내용과 빈칸 여부가 일치하지 않습니다.")
        return value
    def writable(self,i,col):
        try:return not cell_grid.value_pattern(self.cell(i,col)).CurrentIsReadOnly
        except Exception:return False
    def diagnose(self):
        row_count=self.table.CurrentRowCount
        stats={}
        for col in REQUIRED_HEADERS[1:]:
            seen=editable=0
            for i in range(row_count):
                if self.row_map is not None:i=self.row_map.index(i)
                try:self.read(i,col)
                except Exception:continue
                seen+=1
                editable+=int(self.writable(i,col))
            self.info.append(f"{col} {row_count}칸 중 읽기 {seen} · 편집 {editable}")
            stats[col]=(seen,editable)
        seen,editable=stats["측정값1"]
        require(seen==row_count,"검사표는 감지했으나 일부 측정값을 읽을 수 없습니다.")
        require(editable,"검사표는 감지했으나 측정값 직접 편집을 확인할 수 없습니다.")
    def verify(self,job,items):
        require(foreground()==self.hwnd and (not hasattr(self,"owner") or self.same_foreground()),"ERP 창이 바뀌었습니다.")
        self.scan(job)
        n=self.table.CurrentRowCount
        require(n in (len(items),len(items)-1),"ERP 검사 항목 수가 다릅니다.")
        actual=[self.read(i,"항목명") for i in range(n)]
        self.item_names=actual
        recognized=sum(cell_grid.title(x) in cell_grid.ITEMS for x in actual)
        self.info.append(f"선택 표 항목명 값 인식 {recognized}/{n}행")
        if product_for(job)["계열"] in ("BR","MR"):
            mapping=br_layout(actual,items)
            require(self.row_map is None or self.row_map==mapping,"검사 항목 구성이 변경되었습니다.")
            self.row_map=mapping
            return
        require(self.table.CurrentRowCount==len(items),"ERP 검사 항목 수가 다릅니다.")
        validate_rows(actual,items)
    def matching_edit(self,i,col,val):
        return self.separate and active_editor.matching_edit(self.cell(i,col),self.hwnd,val)
    def same_foreground(self):
        # No retries here: navigation and Save always require immediate ownership.
        self.window_issue=''
        if not hasattr(self,'owner'):return foreground()==self.hwnd
        import win32gui,win32process
        hwnd=win32gui.GetForegroundWindow()
        if not hwnd:
            self.window_issue='활성 창 미확인'
            return False
        try:
            owner=win32process.GetWindowThreadProcessId(hwnd)
            if hwnd==self.hwnd:
                if owner!=self.owner:self.window_issue='ERP 실행 정보 변경'
                elif not win32gui.IsWindowEnabled(hwnd):self.window_issue='ERP 입력 불가 · 팝업 확인'
                elif win32gui.IsIconic(hwnd):self.window_issue='ERP 최소화'
                else:return True
            elif owner[1]==self.owner[1]:self.window_issue='ERP의 다른 창 또는 팝업'
            elif owner[1]==os.getpid():self.window_issue='도우미 창 활성화'
            else:self.window_issue='다른 프로그램 활성화'
        except Exception:
            self.window_issue='활성 창 정보 확인 실패'
        return False

    def check_cell_window(self,job,items,i,col,stop=None):
        if self.same_foreground():return
        # Windows may report NULL while switching focus. Only wait on NULL,
        # never activate another window or replay a click, SetValue or Save.
        if getattr(self,'window_issue','')=='활성 창 미확인':
            stable=0
            for delay in (.012,.016,.024,.032,.04,.05,.05,.05,.05):
                time.sleep(delay)
                if stop:require(not stop(),'사용자가 중지했습니다.')
                if not self.same_foreground():
                    if self.window_issue!='활성 창 미확인':break
                    stable=0
                    continue
                stable+=1
                if stable<2:continue
                # Keep the in-flight editor's references. A separate live scan
                # must identify the same serial, rows and UIA cell before use.
                probe=copy.copy(self)
                probe.prepared=False
                probe.verify(job,items)
                require(probe.row_map==self.row_map and probe.item_names==self.item_names,
                        '창 복귀 후 검사표가 변경됐습니다.')
                def identity(obj):
                    info=obj.element_info
                    raw=getattr(info,'element',None)
                    rid=raw.GetRuntimeId() if raw is not None else getattr(info,'runtime_id',None)
                    require(rid is not None and len(rid),'창 복귀 후 입력 칸을 확인하지 못했습니다.')
                    return tuple(rid)
                require(identity(self.cell(i,col))==identity(probe.cell(i,col)),
                        '창 복귀 후 대상 칸이 변경됐습니다.')
                if stop:require(not stop(),'사용자가 중지했습니다.')
                if not self.same_foreground():break
                self.info.append('활성 창 복귀 · 시리얼 및 대상 칸 재확인')
                return
        reason=getattr(self,'window_issue','') or '원래 창 복귀 미확인'
        raise ValueError('ERP 창이 바뀌었습니다. '+reason)

    def following_blank(self):
        if not self.fast_batch or not getattr(self,'next_cell',None):return None
        row,col=self.next_cell
        physical=self.row_map[row] if self.row_map is not None else row
        anchor=self.cell(physical,"항목명")
        dest=self.cell(row,col)
        title,visible,_=uia_batch.observed(dest)
        if not visible or not anchor.is_visible():return None
        if self.read(physical,"항목명")!=self.item_names[physical]:return None
        if cell_grid.title(title)!=self.table.rows[physical][col].name:return None
        if self.read(row,col).strip() or not self.writable(row,col):return None
        return dest,anchor
    def set_checked(self,i,col,val,job,items,stop,resume=False,*,original=""):
        def guard():
            require(not stop(),"사용자가 중지했습니다.")
            self.check_cell_window(job,items,i,col,stop)
            require(not (ctypes.windll.user32.GetAsyncKeyState(0x1b)&0x8001),"Esc로 중지")
        physical=self.row_map[i] if self.row_map is not None else i
        label=f"{physical+1}행 {items[i]} · {col}"
        self.trace=[label]
        obj=self.cell(i,col)
        try:
            guard()
            cell=cell_grid.value_pattern(obj)
            require(cell.CurrentValue.strip()==(val if resume else original),"입력할 칸의 값이 바뀌었습니다.")
            require(not cell.CurrentIsReadOnly,"셀 편집 권한이 변경됐습니다.")
            edited=(self.separate and active_editor.edit_cell(
                obj,self.cell(physical,"항목명"),self.hwnd,val,guard,self.trace,resume_only=resume,session=self,original=original))
            if not edited:
                require(not resume,"기존 편집 상자가 변경됐습니다.")
                guard()
                require(not cell.CurrentIsReadOnly and cell.CurrentValue.strip()==original,"입력 직전에 칸의 값이 바뀌었습니다.")
                self.trace.append("셀 직접 입력 1회")
                if not hasattr(self,"first_send"):self.first_send=time.monotonic()
                cell.SetValue(val)
            # Read CurrentValue after leaving the editor, re-scan if delayed.
            delays=(0,.06,.24,.4,.67) if self.fast_batch else (.006,.12,.24,.40,.60)
            for attempt,delay in enumerate(delays,1):
                if delay:time.sleep(delay)
                guard()
                if attempt==1:self.verify_target(job,items,i,col,after=True)
                else:self.verify(job,items)
                guard()
                saved=self.read(i,col).strip()
                if saved==val:
                    self.trace.append(f"표 다시 읽기 {attempt}회 · 일치")
                    return
                if saved and saved!=original:
                    self.trace.append("표 다시 읽기 · 다른 값")
                    raise ValueError("다른 값이 표시됩니다. 추가로 입력하지 않습니다.")
                self.trace.append(f"표 다시 읽기 {attempt}회 · "+("교체 대기" if original else "빈칸"))
            if original:raise ValueError("교체 결과를 확인하지 못했습니다. 다시 보내지 않았습니다.")
            raise ValueError("입력 후에도 빈칸입니다. 같은 값을 다시 보내지 않았습니다.")
        except ValueError as ex:
            step=''
            if 'ERP 창이 바뀌었습니다' in str(ex):
                sent=any(x in self.trace for x in ('편집 상자 입력 1회','셀 직접 입력 1회'))
                step='입력 후 확인 중 · ' if sent else '입력 전 · '
            raise ValueError(f"{label} · {step}{ex}") from ex
        except Exception as ex:
            raise ValueError(f"{label} · 편집 확인 중지({type(ex).__name__}). 현재 칸을 확인하세요.") from ex

def hotkeys(send,keys):
    import ctypes.wintypes as wt
    user=ctypes.windll.user32
    for key,vk in keys.items():
        if not user.RegisterHotKey(None,key,0x4000,vk):
            send('error',f"F{key} 등록 실패 · 다른 프로그램의 단축키를 확인하세요.")
    msg=wt.MSG()
    while user.GetMessageW(ctypes.byref(msg),None,0,0)>0:
        if msg.message==0x0312: send('key',msg.wParam)

