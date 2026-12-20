import tkinter as tk
from dataclasses import replace
from erp_auto_input import App
import inspection
w=tk.Tk()
a=App(w)
w.update()
assert len(a.preview.get_children())==16 and len(a.parts.get_children())==6
def dialog(fn):
    fn()
    w.update()
    popup=w.grab_current()
    assert popup is not None
    popup.destroy()
    w.update()
for num,j in enumerate(inspection.demos()):
    a.pick.current(num)
    a.select()
    w.update()
    assert len(a.preview.get_children())==[16,17,16][num]
    assert not a.can_arm()
    assert a.plan.std[3]==['304','1000','326'][num]
    assert a.choice==inspection.Choices()
    a.mits.invoke()
    assert a.plan.std[12]==['HG-KR43','HG-KR73B','HG-SR102'][num]
    dialog(a.arm)
    dialog(a.speed_table)
dialog(a.connect)
a.order.set("ORD")
assert not a.jobs and a.armed is None and not a.preview.get_children()
jobs=[replace(j,unit="T",order="ORD") for j in inspection.demos()]
a.post('load',(a.changed,(jobs,'')))
a.poll()
assert not a.job and not a.can_arm()
a.pick.current(1)
a.select()
assert a.can_arm() and a.plan.std[3]=='1000'
for _ in range(10):
    previous=a.examples.copy()
    a.sample_button.invoke()
    w.update()
    assert not w.grab_current() and a.examples!=previous
    for i,(number,_) in a.examples.items():
        assert not a.plan.result[i]
        assert a.preview.set(a.preview.get_children()[i],"3")==number
        assert a.preview.set(a.preview.get_children()[i],"4")==""
preview=a.examples.copy()
dialog(a.arm)
assert a.examples==preview
a.armed=(a.job,a.plan,a.stamp,0,[])
a.none.invoke()
assert a.armed is None and a.plan.std[12]=='N/A'
header=replace(jobs[1],registered=True)
a.loaded([header],True)
assert a.can_arm() and a.action['text']=='ERP 자동 입력' and a.action['state']=='normal'
assert '빈칸만 입력' in a.mode['text'] and '기존 값 유지' in a.notice['text']
dialog(a.arm)
a.loaded([replace(header,conflict=True)],True)
assert not a.can_arm() and a.action['state']=='disabled' and '시리얼' in a.notice['text']
a.loaded([header,replace(header,key="other")],True)
a.pick.current(0)
a.select()
assert not a.can_arm() and a.action['state']=='disabled'
a.order.set("OTHER")
assert not a.job and not a.plan
a.demo()
w.clipboard_clear()
w.clipboard_append("AR160-PR1-250-75B-H-V3")
a.paste_product()
assert a.job.unit=="SCREEN" and not a.can_arm() and not a.plan.std[3]
assert len(a.preview.get_children())==17
a.post("probe",("AR300-S1-1700-EL-V1-S",""))
a.stop.clear()
a.busy=True
a.poll()
assert a.job.unit=="SCREEN" and not a.can_arm()
assert not a.busy and len(a.preview.get_children())==16
w.destroy()
print("GUI OK")
