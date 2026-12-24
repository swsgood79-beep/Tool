"""Slow virtualized ERP grids with recycled row IDs, synthetic identifiers only."""
from dataclasses import replace
from unittest.mock import patch
import unittest
import certificate_ui as ui
import test_release58
from test_order_batch import fixture


class DistantRows(unittest.TestCase):
    def setUp(self):
        test_release58.VirtualList.setUp(self)
        self.start=92
        self.clock=0.
        self.enterContext(patch.object(ui.time,'perf_counter',side_effect=lambda:self.clock))
        self.normal=self.sim.list.iface_scroll.Scroll
        self.sim.list.iface_scroll.Scroll=self.slow_step
        self.product=self.sim.job.product
        self.sim.product.window_text=lambda:self.product

    def slow_step(self,h,amount):
        self.normal(h,amount)
        self.clock+=.35

    def test_distant_serial_after_product_switch(self):
        self.rows[96][1].iface_value.CurrentValue='MODEL-B'
        self.product='MODEL-B'
        self.c.open(replace(fixture(97)[0],product=self.product),fixture(97)[1])
        self.c.save(self.c.action())
        def switch(*args):
            self.product=self.sim.job.product
            self.sim.move(*args)
        self.sim.click.side_effect=switch
        self.c.open(*fixture(7))
        self.c.save(self.c.action())
        self.assertEqual(self.sim.visible,'SAMPLE-7')
        self.assertEqual(self.sim.save.call_count,2)
        self.assertEqual(self.moves[0],1)
        self.assertGreater(self.clock,24)
        self.assertLess(self.sim.read.call_count,50)

    def percent(self,callback):
        ctrl=self.sim.list.iface_scroll
        ctrl.CurrentVerticalScrollPercent=100*self.start/92
        ctrl.CurrentVerticalViewSize=500/97
        ctrl.SetScrollPercent=callback

    def test_percent_jump_rechecks_both_fields(self):
        jumps=[]
        def jump(x,y):
            self.assertEqual(x,-1)
            jumps.append(y)
            self.start=round(92*y/100)
        self.percent(jump)
        self.c.open(*fixture(7))
        self.assertEqual(len(jumps),1)
        self.assertFalse(self.moves)
        self.assertEqual(self.sim.visible,'SAMPLE-7')
        self.sim.click.assert_called_once()
        self.sim.save.assert_not_called()

    def test_percent_unsupported(self):
        def unsupported(*args):raise RuntimeError('unsupported')
        self.percent(unsupported)
        self.c.open(*fixture(7))
        self.assertEqual(self.sim.visible,'SAMPLE-7')

    def test_wrong_jump_and_shuffled_rows(self):
        self.rows[6],self.rows[85]=self.rows[85],self.rows[6]
        self.percent(lambda x,y:setattr(self,'start',18))
        self.c.open(*fixture(7))
        self.assertEqual(self.sim.visible,'SAMPLE-7')
        self.sim.click.assert_called_once()
        self.assertIn(1,self.moves)
        self.assertIn(4,self.moves)

    def test_wrong_product_at_jump(self):
        self.rows[6][1].iface_value.CurrentValue='OTHER'
        self.percent(lambda x,y:setattr(self,'start',4))
        with self.assertRaisesRegex(ValueError,'품번'):self.c.open(*fixture(7))
        self.sim.click.assert_not_called()
        self.sim.save.assert_not_called()

    def test_reverse_sorted(self):
        self.start=0
        self.rows.reverse()
        updates=[]
        self.c.search_status=lambda j,msg:updates.append(msg)
        self.c.open(*fixture(7))
        self.assertIn('아래로',' '.join(updates))
        self.assertEqual(self.moves[0],4)
        self.assertEqual(self.sim.visible,'SAMPLE-7')

    def test_cancel_inside_batch(self):
        self.c.stop=lambda:len(self.moves)>=3
        with self.assertRaisesRegex(ValueError,'사용자'):self.c.open(*fixture(7))
        self.assertEqual(len(self.moves),3)
        self.sim.click.assert_not_called()

    def test_duplicate_after_jump(self):
        self.rows[7][0].iface_value.CurrentValue='SAMPLE-7'
        self.percent(lambda x,y:setattr(self,'start',4))
        with self.assertRaisesRegex(ValueError,'2건'):self.c.open(*fixture(7))
        self.sim.click.assert_not_called()

    def test_looping_provider_stops(self):
        def cycle(x,y):
            self.moves.append(y)
            self.start=90 if self.start==92 else 92
        self.sim.list.iface_scroll.Scroll=cycle
        with self.assertRaises(ui.MissingSerial):self.c.open(*fixture(7))
        self.assertLessEqual(len(self.moves),8)
        self.sim.click.assert_not_called()

    def test_long_alternating_order(self):
        ui.time.monotonic.side_effect=range(0,50000,10)
        targets=[i for a in range(1,49) for i in (98-a,a)]+[49]
        def jump(x,y):self.start=round(92*y/100)
        self.percent(jump)
        for n in targets:
            self.sim.list.iface_scroll.CurrentVerticalScrollPercent=100*self.start/92
            self.c.open(*fixture(n))
            self.assertEqual(self.sim.visible,f'SAMPLE-{n}')
            self.c.save(self.c.action())
        self.assertEqual(self.sim.save.call_count,97)
        self.assertEqual(self.sim.click.call_count,97)
