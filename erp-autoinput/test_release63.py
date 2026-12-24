"""Only simulated ERP viewports. No actual clicks or report data."""
import unittest
from types import SimpleNamespace as NS
from unittest.mock import patch
import certificate_ui as ui
import test_batch44,test_release58
from test_order_batch import fixture

class HitTests(unittest.TestCase):
    setUp=test_batch44.CellTarget.setUp
    move=test_batch44.CellTarget.move

    def test_bar_or_footer_does_not_receive_click(self):
        for kind in ('ScrollBar','Thumb','HeaderItem','Button'):
            self.hit.name='footer'
            self.hit.control_type=kind
            with self.assertRaises(ui.SerialObscured):self.move()
        self.press.assert_not_called()

    def test_partly_visible_no_click(self):
        self.serial.rectangle=lambda:NS(left=600,top=640,right=690,bottom=660)
        with self.assertRaises(ui.SerialObscured):self.move()
        self.press.assert_not_called()

class Scrolled(unittest.TestCase):
    setUp=test_release58.VirtualList.setUp
    def cover(self,blocked):
        self.sent=[]
        def preflight(h,t,s,p,j,g):
            if blocked(s.rectangle()):raise ui.SerialObscured('covered')
            self.sim.move(h,t,s,p,j,g)
            self.sent.append(self.sim.visible)
        self.sim.click.side_effect=preflight

    def test_repeated_after_save(self):
        ui.time.monotonic.side_effect=range(0,50000,10)
        self.cover(lambda r:r.bottom==100 and self.start<92)
        for n in range(1,98):
            self.c.open(*fixture(n))
            self.c.save(self.c.action())
        self.assertEqual(self.sent,[fixture(n)[0].serial for n in range(1,98)])
        self.assertEqual(self.sim.save.call_count,97)
        self.assertEqual(self.start,92)

    def test_upward(self):
        self.start=20
        self.cover(lambda r:r.top==0)
        self.c.open(*fixture(21))
        self.assertEqual(self.moves,[1])
        self.assertEqual(self.sent,['SAMPLE-21'])

    def test_blocked(self):
        self.cover(lambda r:True)
        with self.assertRaises(ui.SerialObscured):self.c.open(*fixture(5))
        self.assertEqual(len(self.moves),3)
        self.assertFalse(self.sent)
        self.sim.save.assert_not_called()

    def test_identity_changed(self):
        self.cover(lambda r:r.bottom==100)
        scroll=self.sim.list.iface_scroll.Scroll
        def changed(*a):
            scroll(*a)
            self.rows[4][1].iface_value.CurrentValue='other'
        self.sim.list.iface_scroll.Scroll=changed
        with self.assertRaisesRegex(ValueError,'품번'):self.c.open(*fixture(5))
        self.assertFalse(self.sent)
        self.sim.save.assert_not_called()

    def test_stop_while_repositioning(self):
        self.cover(lambda r:r.bottom==100)
        self.c.stop=lambda:bool(self.moves)
        with self.assertRaisesRegex(ValueError,'사용자'):self.c.open(*fixture(5))
        self.assertFalse(self.sent)

    def test_recycled_page_before_retry(self):
        self.cover(lambda r:False)
        original=self.sim.click.side_effect
        def changed(*a):
            if self.sim.click.call_count==1:
                self.start=10
                raise ui.ListPositionChanged('changed')
            original(*a)
        self.sim.click.side_effect=changed
        self.c.open(*fixture(5))
        self.assertEqual(self.sent,['SAMPLE-5'])
