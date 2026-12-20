"""Windows Forms DataGridView cell editing. No global input or Save."""
import time
import cell_grid
import grid_commit
import uia_batch

def check(ok,message):
    if not ok:raise ValueError(message)

def focused_control():
    from pywinauto.uia_defines import IUIA
    from pywinauto.uia_element_info import UIAElementInfo
    from pywinauto.controls.uiawrapper import UIAWrapper
    cached=uia_batch.focus(IUIA())
    if cached is not None:return cached
    return UIAWrapper(UIAElementInfo(IUIA().get_focused_element()))

def inside(editor,cell):
    # Compare UI Automation rectangles before addressing the editor.
    return contained(editor.rectangle(),cell.rectangle())

def contained(a,b):
    w,h=a.right-a.left,a.bottom-a.top
    return (w>0 and h>0 and b.left-2<=a.left and a.right<=b.right+2
            and b.top-2<=a.top and a.bottom<=b.bottom+2
            and w*2>=b.right-b.left and h*2>=b.bottom-b.top)

def focused_editor(cell,hwnd):
    import win32gui
    obj=focused_control()
    info=obj.element_info
    if info.control_type!='Edit':return
    handle=info.handle
    check(handle and win32gui.IsChild(hwnd,handle) and
          info.process_id==cell.element_info.process_id and
          obj.has_keyboard_focus() and obj.is_visible() and obj.is_enabled(),
          "ERP 편집 상자의 소속과 포커스를 확인할 수 없습니다.")
    return obj

def editor_for(cell,hwnd):
    obj=focused_editor(cell,hwnd)
    if obj is None:return
    check(inside(obj,cell),"다른 칸의 편집 상자가 열려 있습니다. 편집을 마친 뒤 다시 확인하세요.")
    return obj

EDIT_ACTIONS=('편집','셀편집','편집시작','edit','editcell','beginedit')

def matching_edit(target,hwnd,value):
    """Only resume a still-focused cell with the exact approved contents."""
    if getattr(getattr(target,'element_info',None),'control_type',None)!='DataItem':return False
    try:
        if cell_grid.legacy(target).CurrentRole!=0x1d:return False
        editor=editor_for(target,hwnd)
        return editor is not None and editor.iface_value.CurrentValue==value
    except Exception:return False

def finish_edit(target,anchor,access,hwnd,value,editor,guard,trace,session):
    handle=editor.element_info.handle
    def pending():
        guard()
        current=editor_for(target,hwnd)
        if current is None:return False
        check(current.element_info.handle==handle and current.iface_value.CurrentValue==value,
              "편집 중 대상 또는 내용이 변경됐습니다.")
        return True
    def closed(delays,destination=anchor):
        for delay in delays:
            if delay:time.sleep(delay)
            guard()
            current=focused_control()
            if current.element_info.control_type!='Edit':return True
            # A DataGridView can reuse the HWND for a different column.
            if not inside(current,target):
                check(inside(current,destination),"다른 칸으로 포커스가 이동했습니다. 표를 확인하세요.")
                if destination is anchor and session is not None:session.label_edit=True
                return True
            check(current.element_info.handle==handle and current.iface_value.CurrentValue==value,
                  "편집 중 대상 또는 내용이 변경됐습니다.")
        return False

    def native_commit():
        if not pending():return
        # If selecting a label reopens the editor, commit by selecting the
        # next planned blank directly. Do not type into it until the previous
        # value has been read back and all product and cell checks run again.
        if getattr(session,'label_edit',False) and getattr(session,'use_label',False):
            pair=session.following_blank()
            if pair:
                dest,label=pair
                def before_move():
                    check(pending(),"이동 전 편집 상태가 변경됐습니다.")
                    field=cell_grid.value_pattern(dest)
                    check(not field.CurrentIsReadOnly and not field.CurrentValue.strip(),
                          "다음 빈칸의 값이나 권한이 변경됐습니다.")
                grid_commit.select_input(dest,label,hwnd,handle,before_move,trace)
                check(closed((0,.005,.045,.10,.20,.35,.50),dest),
                      "다음 칸으로 이동하지 못했습니다. 현재 값을 확인하세요.")
                trace.append("다음 빈칸 선택으로 편집 종료")
                return
        try:
            sent=grid_commit.select_label(target,anchor,hwnd,handle,pending,trace)
        except ValueError:raise
        except Exception as ex:
            raise ValueError(f"편집이 끝나지 않았습니다. 표 선택 오류({type(ex).__name__})") from ex
        if not sent:return
        check(closed((0,.005,.045,.10,.20,.35,.50)),
              "편집이 끝나지 않았습니다. ERP에 표시된 값을 확인하세요.")
        trace.append("항목명 클릭 후 대상 칸 편집 종료 확인")
        if session is not None:session.use_label=True

    # On named WinForms tables a verified label click is available when
    # accessibility actions are ignored. Recheck focus before each fallback.
    quick=getattr(session,"fast_batch",False)
    if getattr(session,"use_label",False):
        native_commit()
        return
    # WinForms DataGridViewCellAccessibleObject.DoDefaultAction toggles
    # BeginEdit/EndEdit. Invoke it exactly once, only on the active editor.
    if cell_grid.title(access.CurrentDefaultAction) in EDIT_ACTIONS:
        if not pending():return
        trace.append("현재 셀 편집 종료 요청")
        access.DoDefaultAction()
        if closed((0,.004,.008) if quick else (0,.04,.08,.15,.22)):
            trace.append("대상 칸 편집 종료 확인")
            return
    # Some providers ignore the action. Never toggle twice or send text again.
    if not pending():return
    other=cell_grid.legacy(anchor)
    check(other.CurrentRole==0x1d,"같은 행의 항목명 셀을 찾지 못했습니다.")
    if not pending():return
    trace.append("같은 행의 항목명 선택 요청")
    other.Select(3)
    if closed((0,.004,.008) if quick else (0,.05,.10,.20)):
        trace.append("대상 칸 편집 종료 확인")
        return
    trace.append("편집 상태 유지 · 입력 표 직접 선택으로 전환")
    native_commit()

def _origin(session,editor,trace):
    # Use the verified input table only. The report on the right can have
    # identical item names and row numbers.
    rows=getattr(getattr(session,'table',None),'rows',())
    rect=editor.rectangle()
    sources=[(i,col,node.obj) for i,row in enumerate(rows)
             for col,node in row.items() if contained(rect,node) and inside(editor,node.obj)]
    if not sources:
        sources=[(i,col,node.obj) for i,row in enumerate(rows)
                 for col,node in row.items() if contained(rect,node.obj.rectangle())]
    check(len(sources)==1,"다른 칸의 편집 상자를 입력 표에서 식별하지 못했습니다. 항목명을 선택하세요.")
    i,col,source=sources[0]
    trace.append(f"이전 편집 위치 · {i+1}행 {col}")
    check(getattr(source.element_info,'process_id',None)==editor.element_info.process_id,
          "다른 칸과 편집 상자의 소속이 다릅니다.")
    return i,col,source

def navigate(target,anchor,hwnd,guard,trace,session,expected_before=""):
    """Move away only from a positively identified, unmodified grid editor."""
    old=focused_editor(target,hwnd)
    if old is None or inside(old,target):return old,False
    i,col,source=_origin(session,old,trace)
    handle=old.element_info.handle
    original=cell_grid.value_pattern(source).CurrentValue
    check(isinstance(original,str) and old.iface_value.CurrentValue==original,
          f"{i+1}행 {col}에 확정되지 않은 변경이 있습니다. 직접 확인하세요.")
    trace.append("이전 편집 내용과 표 값 일치")
    def unchanged():
        guard()
        active=focused_editor(target,hwnd)
        check(active is not None and active.element_info.handle==handle and inside(active,source)
              and active.iface_value.CurrentValue==original
              and cell_grid.value_pattern(source).CurrentValue==original,
              "이동 직전에 이전 칸의 내용이나 위치가 변경됐습니다.")
        check(cell_grid.value_pattern(target).CurrentValue.strip()==expected_before and
              not cell_grid.value_pattern(target).CurrentIsReadOnly,"이동할 칸의 상태가 변경됐습니다." if expected_before else "이동할 빈칸의 상태가 변경됐습니다.")
    # select_input checks the original contents again before the click.
    grid_commit.select_input(target,anchor,hwnd,handle,unchanged,trace)
    for delay in (0,.005,.035,.08,.16,.25,.35):
        if delay:time.sleep(delay)
        guard()
        active=focused_editor(target,hwnd)
        if active is None or inside(active,target):break
        check(inside(active,source) and active.iface_value.CurrentValue==original,
              "이동 중 다른 편집 상자가 열렸습니다.")
    else:raise ValueError("이전 칸에 포커스가 남아 있습니다. 항목명을 클릭해 편집을 마치세요.")
    check(cell_grid.value_pattern(source).CurrentValue==original,"이동 후 이전 칸의 값이 달라졌습니다.")
    check(cell_grid.value_pattern(target).CurrentValue.strip()==expected_before,"이동한 칸의 값이 바뀌었습니다.")
    trace.append("대상 칸 이동 · 이전 값 유지 확인")
    return active,True

def edit_cell(target,anchor,hwnd,value,guard,trace,resume_only=False,session=None,original=""):
    """Return False only before sending text, for direct value providers."""
    if getattr(getattr(target,'element_info',None),'control_type',None)!='DataItem':return False
    try:access=cell_grid.legacy(target)
    except Exception:return False
    if access.CurrentRole!=0x1d:return False
    check(not (access.CurrentState & cell_grid.INVALID_STATE),"셀을 편집할 수 없습니다.")
    guard()
    if resume_only:
        editor,moved=editor_for(target,hwnd),False
    else:
        editor,moved=navigate(target,anchor,hwnd,guard,trace,session,original)
    if editor is not None:
        trace.append("대상 칸에 열린 편집 상자 확인")
        if not original and editor.iface_value.CurrentValue==value:
            check(cell_grid.value_pattern(target).CurrentValue.strip() in ('',value),
                  "표의 기존 값과 편집 내용이 다릅니다.")
            trace.append("기존 편집 내용 일치 · 텍스트 재입력 없음")
            finish_edit(target,anchor,access,hwnd,value,editor,guard,trace,session)
            return True
    check(not resume_only,"기존 편집 상태가 변경됐습니다. 다시 확인하세요.")
    if editor is None:
        if not moved:
            trace.append("대상 셀 선택")
            selecting=time.monotonic()
            access.Select(3)
            guard()
            editor,moved=navigate(target,anchor,hwnd,guard,trace,session,original)
            if editor is None and not moved:
                # Allow an asynchronous BeginEdit to arrive before toggling.
                remaining=.008-(time.monotonic()-selecting)
                if remaining>0 and not getattr(session,'explicit_edit',False):
                    time.sleep(remaining)
                guard()
                editor,moved=navigate(target,anchor,hwnd,guard,trace,session,original)
        if editor is None:
            if cell_grid.title(access.CurrentDefaultAction) not in EDIT_ACTIONS:
                trace.append("셀 편집 동작 미지원 · 선택 후 직접 입력")
                return False
            check(cell_grid.value_pattern(target).CurrentValue.strip()==original,"선택한 셀의 값이 바뀌었습니다.")
            trace.append("셀 편집 시작")
            access.DoDefaultAction()
            for delay in (0,.005,.035,.08,.12,.20,.30):
                if delay:time.sleep(delay)
                guard()
                editor=editor_for(target,hwnd)
                if editor is not None:break
            check(editor is not None,"대상 칸의 편집 상자를 찾지 못했습니다. 해당 빈칸에 커서를 놓고 다시 확인하세요.")
            if getattr(session,'fast_batch',False):session.explicit_edit=True
    edit_handle=editor.element_info.handle
    field=editor.iface_value
    check(not field.CurrentIsReadOnly and field.CurrentValue==original,"편집 상자의 교체 전 값 또는 권한이 변경됐습니다." if original else "편집 상자가 비어 있지 않거나 읽기 전용입니다.")
    guard()
    current=editor_for(target,hwnd)
    check(current is not None and current.element_info.handle==edit_handle,
          "대상 편집 상자가 변경되었습니다.")
    check(cell_grid.value_pattern(target).CurrentValue.strip()==original and field.CurrentValue==original
          and not field.CurrentIsReadOnly,
          "입력 직전에 칸의 값이 바뀌었습니다.")
    trace.append("편집 상자 입력 1회")
    if session is not None and not hasattr(session,"first_send"):
        session.first_send=time.monotonic()
    field.SetValue(value)
    for delay in (0,.02,.05,.1,.2):
        if delay:time.sleep(delay)
        guard()
        written=field.CurrentValue
        if written==value:break
        check(not written or written==original,"편집 상자 값이 다릅니다. ERP에서 확인하세요.")
    check(written==value,"편집 상자가 값을 반영하지 않았습니다.")
    trace.append("편집 상자 값 일치")
    finish_edit(target,anchor,access,hwnd,value,editor,guard,trace,session)
    return True
