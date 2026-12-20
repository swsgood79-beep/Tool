"""읽기 전용 품번 감지. ERP 입력을 위한 검증은 bridge.PrimeGrid에서 별도로 수행한다."""
import ctypes
from ctypes import wintypes as w
from dataclasses import dataclass
import json
import ntpath
import os
from pathlib import Path
import re
import subprocess
import sys
import time
import unicodedata

from engine import PRODUCT_RE, parse_product

@dataclass(frozen=True)
class Window:
    handle: int
    pid: int
    process: str
    title: str
    minimized: bool = False

    @property
    def prime(self):
        # 창 제목은 미리보기 대상으로만 인정한다. 타 프로그램에 쓰기 권한을 주지 않는다.
        if self.process.casefold() in ('primexar.exe', 'primeerp.exe'):
            return True
        title = re.sub(r'\s+', '', self.title).casefold()
        return bool(re.match(r'^(?:\[|\()?prime(?:erp|xar)', title)) and not any(
            x in title for x in ('chrome','edge','mozilla','firefox','notepad','explorer'))

    @property
    def inspection(self):
        return '검사성적서등록및조회' in re.sub(r'\s+', '', self.title)


def choose_window(windows,active,info):
    candidates = [x for x in windows if x.prime]
    open_windows = [x for x in candidates if not x.minimized]
    info.append(f"ERP 창 {len(candidates)}개 · 최소화 {len(candidates)-len(open_windows)}개")
    if not open_windows:
        if candidates:
            raise ValueError("ERP 창이 최소화돼 있어요. 복원 후 다시 눌러 주세요.")
        raise ValueError("열린 ERP 창을 찾지 못했어요. 검사성적서 화면에서 F7을 눌러 주세요.")
    for x in open_windows:
        if x.handle==active:
            info.append("선택 방식 · 활성 ERP 창")
            return x
    if len(open_windows)==1:
        info.append("선택 방식 · 단일 ERP 창")
        return open_windows[0]
    current=[x for x in open_windows if x.inspection]
    if len(current)==1:
        info.append("선택 방식 · 검사성적서 창")
        return current[0]
    raise ValueError("ERP 창이 여러 개예요. 원하는 검사성적서 창을 클릭한 뒤 F7을 누르세요.")


def windows():
    import win32gui,win32api,win32process
    active = win32gui.GetForegroundWindow()
    out=[]
    def one(hwnd,_):
        try:
            if not win32gui.IsWindowVisible(hwnd):return True
            pid=win32process.GetWindowThreadProcessId(hwnd)[1]
            if pid==os.getpid():return True
            title=win32gui.GetWindowText(hwnd)
            if not title:return True
            path=''
            try:
                proc=win32api.OpenProcess(0x1000,False,pid)
                try:
                    buf=ctypes.create_unicode_buffer(2048)
                    n=w.DWORD(len(buf))
                    if ctypes.windll.kernel32.QueryFullProcessImageNameW(
                            w.HANDLE(int(proc)),0,buf,ctypes.byref(n)):
                        path=ntpath.basename(buf.value)
                finally:proc.Close()
            except Exception:pass
            out.append(Window(hwnd,pid,path,title,bool(win32gui.IsIconic(hwnd))))
        except Exception:pass
        return True
    win32gui.EnumWindows(one,None)
    return out,active


FIND=re.compile(r'(?<![A-Z0-9#-])'+PRODUCT_RE.pattern+r'(?![A-Z0-9#-])')
def codes(text):
    text=unicodedata.normalize("NFKC",text or "").upper()
    text=re.sub(r'[ \t]*[-‐‑‒–—−][ \t]*','-',text)
    return {v for v in FIND.findall(text) if parse_product(v)}


def read_win32(hwnd,info):
    import win32gui,win32con
    fn=ctypes.windll.user32.SendMessageTimeoutW
    fn.argtypes=[w.HWND,w.UINT,w.WPARAM,ctypes.c_void_p,w.UINT,w.UINT,ctypes.POINTER(ctypes.c_size_t)]
    fn.restype=w.LPARAM
    labels=[win32gui.GetWindowText(hwnd)]
    deadline=time.monotonic()+2.5
    def collect(handle,_):
        if time.monotonic()>deadline:return True
        try:
            if not win32gui.IsWindowVisible(handle):return True
            buf=ctypes.create_unicode_buffer(2048)
            res=ctypes.c_size_t()
            if fn(handle,win32con.WM_GETTEXT,len(buf),buf,2,80,ctypes.byref(res)) and buf.value:
                labels.append(buf.value)
        except Exception:pass
        return True
    win32gui.EnumChildWindows(hwnd,collect,None)
    result=set().union(*(codes(t) for t in labels))
    info.append(f"Win32 텍스트 {len(labels)}개 · 품번 {len(result)}개")
    return result


def uia_data(hwnd):
    # 별도 프로세스로 실행해 특정 ERP 버전의 응답 지연이 입력기에 전파되지 않게 한다.
    import pythoncom
    pythoncom.CoInitialize()
    from pywinauto import Desktop
    window=Desktop(backend='uia').window(handle=hwnd).wrapper_object()
    tabs=set()
    selected=set()
    found=set()
    try:
        elements=window.descendants(control_type="TabItem")
    except Exception:elements=[]
    for el in elements:
        try:
            hits=codes(el.window_text())
            if not hits:continue
            if el.is_selected():selected.update(hits)
            if el.is_visible():tabs.update(hits)
        except Exception:
            try:
                if el.is_visible():tabs.update(codes(el.window_text()))
            except Exception:pass
    if not (selected or tabs):
        for el in window.descendants()[:4000]:
            try:
                if not el.is_visible():continue
                found.update(codes(el.window_text()))
                if el.element_info.control_type in ('Edit','Text','DataItem'):
                    found.update(codes(el.iface_value.CurrentValue))
            except Exception:continue
    return [sorted(selected),sorted(tabs),sorted(found)]


def read_uia(hwnd,info):
    try:
        archive=getattr(__loader__,'archive',None)
        script=[archive,'--read-screen'] if archive else [str(Path(__file__).resolve())]
        res=subprocess.run([sys.executable,'-E','-s','-B',*script,str(hwnd)],
            stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,
            creationflags=subprocess.CREATE_NO_WINDOW,timeout=7)
        if res.returncode:raise RuntimeError
        values=json.loads(res.stdout.splitlines()[-1])
        selected,tabs,rest=map(set,values)
        info.append(f"UIA 선택 탭 {len(selected)}개 · 품번 탭 {len(tabs)}개 · 기타 {len(rest)}개")
        return selected,tabs,rest
    except subprocess.TimeoutExpired:info.append("UIA 시간 초과")
    except Exception as exc:info.append("UIA 사용 불가 · "+type(exc).__name__)
    return set(),set(),set()


def decide(native,selected,tabs,other,info):
    for source,hits in (("선택된 탭",selected),("제품 탭",tabs),("ERP 화면",native|other)):
        if not hits:continue
        if len(hits)>1:
            raise ValueError("여러 품번이 보여요. 해당 제품 탭을 선택하거나 품번을 복사해 ‘품번 붙여넣기’를 누르세요.")
        info.append("품번 인식 · "+source)
        return next(iter(hits))
    raise ValueError("ERP 창은 찾았지만 품번을 읽지 못했어요. 제품 탭에서 품번을 복사해 ‘품번 붙여넣기’를 누르세요.")


def probe(info):
    import win32gui,win32process
    target=choose_window(*windows(),info)
    hwnd=target.handle
    info.append("창 확인 · "+("실행 파일" if target.process.casefold() in ('primeerp.exe','primexar.exe') else "창 제목"))
    try:native=read_win32(hwnd,info)
    except Exception as exc:
        info.append('Win32 읽기 실패 · '+type(exc).__name__)
        native=set()
    uia=read_uia(hwnd,info)
    if (not win32gui.IsWindow(hwnd) or not win32gui.IsWindowVisible(hwnd)
            or win32process.GetWindowThreadProcessId(hwnd)[1]!=target.pid):
        raise ValueError("감지 중 ERP 창이 바뀌었어요. 다시 시도하세요.")
    return decide(native,*uia,info)


if __name__=="__main__":
    try:
        h=int(sys.argv[1])
        if not any(x.prime and x.handle==h for x in windows()[0]):sys.exit(2)
        print(json.dumps(uia_data(h)))
    except Exception:
        sys.exit(3)
