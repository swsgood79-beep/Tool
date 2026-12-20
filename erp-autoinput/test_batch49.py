"""First-edit planning, using synthetic controls only."""
import unittest
from types import SimpleNamespace as NS
from unittest.mock import Mock,patch
import bridge,certificate_ui as ui,inspection,order_batch as batch
import test_order_batch as orders
import test_uia_batch as st

class Ready(Exception):pass

class Planning(unittest.TestCase):
    def setUp(self):
        sim=st.Batch()
        sim.setUp()
        self.addCleanup(sim.doCleanups)
        self.f=sim.f
        self.g=g=sim.g
        g.__class__=ui.PreviewGrid
        self.job=self.f.job
        self.d=inspection.make(self.job,inspection.Choices(noise='73',accuracy='81',parallel='7'),[])
        self.f.case.focus=self.f.p.primary.data[0,1]
        for i,val in enumerate(self.d.std):
            if val:self.f.p.values.setdefault((i,2),val)
        self.enterContext(patch.object(ui,'preview_matches',return_value=True))
        self.mode='value'
        orig=st.Element.GetCachedPropertyValue
        def get(x,k):
            if k=='UIA_RuntimeIdPropertyId':return (id(x.obj),)
            if self.mode=='missing':return orig(x,k)
            if k=='UIA_IsValuePatternAvailablePropertyId':return self.mode=='value'
            if k=='UIA_ValueIsReadOnlyPropertyId':return x.obj.iface_value.CurrentIsReadOnly
            if k=='UIA_LegacyIAccessibleRolePropertyId':return 29
            if k=='UIA_LegacyIAccessibleStatePropertyId':return x.obj.iface_value.CurrentState
            return orig(x,k)
        self.enterContext(patch.object(st.Element,'GetCachedPropertyValue',get))

    def prepare(self):
        return {r:dict(zip(batch.FIELDS,vals)) for r,vals in enumerate(batch.snapshot(self.g,self.d))}

    def fill(self,progress=None):
        d=self.d
        return bridge.write_cells(self.g,self.job,d.names,d.std,d.notes,lambda:False,
                                  results=d.result,precheck=self.prepare,progress=progress)

    def ready(self,n,total):
        self.assertEqual((n,total),(0,15))
        self.assertFalse(self.g.initial or self.g.planning or self.g.reader.planning)
        raise Ready

    def check_bulk(self):
        with patch.object(bridge.PrimeGrid,'read',side_effect=AssertionError('extra read')), \
             patch.object(bridge.PrimeGrid,'writable',side_effect=AssertionError('extra check')), \
             self.assertRaises(Ready):
            self.fill(self.ready)
        self.assertFalse(self.f.case.writes)
    def test_value(self):self.check_bulk()
    def test_legacy(self):
        self.mode='legacy'
        self.check_bulk()
    def test_individual_fallback(self):
        self.mode='missing'
        with self.assertRaises(Ready):self.fill(self.ready)
    def test_discard_on_error(self):
        self.prepare=Mock(side_effect=ValueError('abort'))
        with self.assertRaisesRegex(ValueError,'abort'):self.fill()
        self.assertFalse(self.g.initial or self.g.planning or self.g.reader.planning)
        self.assertFalse(self.f.case.writes)
    def test_changed_before_first_write(self):
        def change(n,total):self.f.p.values[0,4]='OTHER'
        with self.assertRaisesRegex(ValueError,'값이 바뀌'):self.fill(change)
        self.assertFalse(self.f.case.writes)
        self.assertEqual(self.f.p.values[0,4],'OTHER')
    def test_serial_before_first_write(self):
        def change(n,total):self.f.p.controls[2].window_text=lambda:'OTHER'
        with self.assertRaisesRegex(ValueError,'시리얼'):self.fill(change)
        self.assertFalse(self.f.case.writes)
    def test_permission_before_first_write(self):
        def change(n,total):self.f.p.primary.data[0,4].iface_value.CurrentIsReadOnly=True
        with self.assertRaisesRegex(ValueError,'권한'):self.fill(change)
        self.assertFalse(self.f.case.writes)
    def test_entire_form(self):
        self.assertEqual(self.fill()[0],15)
        self.assertEqual(len(self.f.case.writes),15)
        self.assertEqual(self.f.p.other_values,self.f.p.before)
        self.assertEqual(self.f.p.values[4,4],'±81')

class Preflight(unittest.TestCase):
    def test_resolve_without_press(self):
        c=object.__new__(ui.CertificateUI)
        c.guard=Mock()
        c.active=Mock(return_value=True)
        c.action=Mock()
        btn=orders.Selector().el('저장',kind='Button',auto='tsbUpdate')
        btn.iface_invoke=Mock()
        with patch('bridge.wrap_cell',side_effect=lambda raw:raw):c.preflight(NS(buttons=[btn]))
        c.action.assert_not_called()
        c.active.assert_called_once_with(ui.DATA)
        btn.iface_invoke.Invoke.assert_not_called()
        c.preflight(NS(buttons=[]))
        c.action.assert_called_once()
    def test_interval_excludes_already_saved(self):
        f=orders.Batch()
        f.setUp()
        f.ui.first_delays=[]
        original=f.ui.open
        def opened(j,d):
            grid=original(j,d)
            grid.entered=10
            send=grid.set
            def write(*args):
                if not hasattr(grid,'first_send'):grid.first_send=10.25
                send(*args)
            grid.set=write
            return grid
        f.ui.open=opened
        f.run_jobs()
        f.run_jobs()
        self.assertEqual(f.ui.first_delays,[.25,.25])
