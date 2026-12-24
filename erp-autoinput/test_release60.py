"""Foreground transitions during a synthetic WinForms table write."""
import os
import unittest
from types import SimpleNamespace as NS
from unittest.mock import Mock,patch
import bridge
import test_fast_batch

class WindowTransitions(unittest.TestCase):
    def setUp(self):
        f=self.f=test_fast_batch.FastBatch()
        f.setUp()
        self.addCleanup(f.doCleanups)
        self.g=f.p.grid
        self.g.owner=(42,15)
        for key,obj in f.p.primary.data.items():
            obj.element_info.runtime_id=(17,*key)
        self.front=[]
        self.other=(12,64)
        self.gui=NS(GetForegroundWindow=lambda:self.front.pop(0) if self.front else 101,
                    IsWindowEnabled=lambda h:True,IsIconic=lambda h:False,
                    IsChild=lambda h,c:h==101 and c==555,
                    SetForegroundWindow=Mock(side_effect=AssertionError('focus stolen')))
        self.proc=NS(GetWindowThreadProcessId=lambda h:(42,15) if h==101 else self.other)
        context=patch.dict('sys.modules',win32gui=self.gui,win32process=self.proc)
        context.start()
        self.addCleanup(context.stop)
        bridge.time.sleep.reset_mock()

    def on_reducer(self,action):
        field=self.f.case.editor.iface_value
        original=field.SetValue.side_effect
        def write(x):
            original(x)
            if self.f.case.active==(13,4):action()
        field.SetValue.side_effect=write
        return self.f.fill(motor='사급품 없음',reducer=True,noise='73',accuracy='81',parallel='7')

    def test_null_after_reducer_write_no_replay(self):
        self.assertEqual(self.on_reducer(lambda:self.front.extend([0,0,101,101])),(24,2))
        self.assertEqual(self.f.case.writes.count((13,4)),1)
        self.assertTrue(any(a.args[0]==.012 for a in bridge.time.sleep.call_args_list))
        self.assertEqual(self.f.p.other_values,self.f.p.before)

    def test_foreign_after_send_never_replays(self):
        with self.assertRaisesRegex(ValueError,'19칸 확인됨.*14행 .*측정값1 · 입력 후 확인 중.*다른 프로그램'):
            self.on_reducer(lambda:self.front.extend([0,202,101]))
        self.assertEqual(self.f.case.writes[-1],(13,4))
        self.assertEqual(self.front,[101])

    def test_timeout_no_write(self):
        self.front=[101]+[0]*20
        with self.assertRaisesRegex(ValueError,'활성 창 미확인'):
            self.f.fill()
        self.assertFalse(self.f.case.writes)
        self.assertLessEqual(sum(c.args[0] for c in bridge.time.sleep.call_args_list),.325)

    def test_serial_changed_while_unfocused(self):
        def interrupt():
            self.front.extend([0,101,101])
            self.f.p.controls[2].window_text=lambda:'OTHER'
        with self.assertRaisesRegex(ValueError,'시리얼'):self.on_reducer(interrupt)
        self.assertEqual(self.f.case.writes[-1],(13,4))

    def test_disabled_minimized_reused_popup_or_helper(self):
        for handle,owner,enabled,minimized,reason in (
            (202,(42,15),True,False,'다른 창 또는 팝업'),
            (202,(51,os.getpid()),True,False,'도우미'),
            (101,(42,16),True,False,'실행 정보'),
            (101,(42,15),False,False,'입력 불가'),
            (101,(42,15),True,True,'최소화')):
            with self.subTest(reason=reason):
                self.front=[handle,101]
                self.proc.GetWindowThreadProcessId=lambda h:owner
                self.gui.IsWindowEnabled=lambda h:enabled
                self.gui.IsIconic=lambda h:minimized
                with self.assertRaisesRegex(ValueError,reason):
                    self.g.check_cell_window(None,None,13,'측정값1')
                self.assertEqual(self.front,[101])
        bridge.time.sleep.assert_not_called()

    def test_cancel_during_wait(self):
        self.front=[0,101,101]
        with self.assertRaisesRegex(ValueError,'사용자가 중지'):
            self.g.check_cell_window(None,None,13,'측정값1',lambda:True)
        self.assertFalse(self.f.case.writes)

    def test_new_cell_with_same_label_rejected(self):
        self.front=[0,101,101]
        self.g.item_names=['row']
        self.g.cell=lambda *args:NS(element_info=NS(runtime_id=(1,)))
        def verify(probe,*args):probe.cell=lambda *args:NS(element_info=NS(runtime_id=(2,)))
        with patch.object(bridge.PrimeGrid,'verify',verify):
            with self.assertRaisesRegex(ValueError,'대상 칸이 변경'):
                self.g.check_cell_window(None,None,13,'측정값1')

    def test_plain_check_does_not_wait_before_save(self):
        self.front=[0,101]
        self.assertFalse(self.g.same_foreground())
        bridge.time.sleep.assert_not_called()
        self.assertEqual(self.front,[101])
