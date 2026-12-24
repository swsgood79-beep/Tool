"""Synthetic completed reports, virtualized ERP rows and nested list windows."""
import unittest
from types import SimpleNamespace as NS
from unittest.mock import patch,Mock
import batch_ui,order_batch,certificate_ui as ui
import test_batch44,test_batch48,test_release54
from test_order_batch import fixture

class Selection(unittest.TestCase):
    def setUp(self):
        f=self.f=test_release54.Correction()
        f.setUp()
        v=self.v=object.__new__(batch_ui.Dialog)
        v.app=NS(busy=False)
        v.display_rows=lambda:[0]
        v.plans={0:(f.d,f.old)}
        v.jobs=[f.job]
        v.finished=set()
        v.held=set()
        v.completed={0}
        v.current=0
        v.replace_readings=True
        v.dirty=lambda i:False
        v.actual={}
        v.edits={}
        v.redrawn={}
        v.drive_changes={}
        v.examples={0:{}}
        v.details_note=v.status=Mock()
        v.refresh=v.show=Mock()

    def test_all_revises_completed_without_extra_redraw(self):
        self.v.all(False)
        d,issues=self.v.draft(0)
        self.assertFalse(issues)
        self.assertEqual(set(d.assigned),{2,4,7})
        self.assertEqual(d.corrections,self.v.draft(0)[0].corrections)
        self.f.execute(d)
        saved=self.f.ui.db[self.f.job.serial]
        for i,row in enumerate(self.f.old.values):
            if i in d.assigned:
                self.assertNotEqual(saved.values[i][1],row[1])
                self.assertEqual(saved.values[i][2],row[2])
            else:self.assertEqual(saved.values[i],row)

    def test_ready_and_opt_out_keep_completed(self):
        self.v.all(True)
        self.assertFalse(self.v.draft(0)[0].corrections)
        self.v.replace_readings=False
        self.v.all(False)
        self.assertFalse(self.v.draft(0)[0].corrections)

    def test_user_measurement_wins(self):
        self.v.actual={0:{2:'66.5'}}
        self.v.all(False)
        p,_=self.v.draft(0)
        self.assertEqual(p.result[2],'66.5')
        self.assertNotIn(2,p.assigned)
        self.assertEqual(set(p.assigned),{4,7})

class NestedList(unittest.TestCase):
    setUp=test_batch44.CellTarget.setUp
    move=test_batch44.CellTarget.move
    def test_child_only_routes_to_identified_parent(self):
        self.win.WindowFromPoint.return_value=33
        self.win.IsChild.side_effect=lambda root,h:(root,h) in [(1,33),(1,8),(8,33)]
        self.hit.handle=33
        self.move()
        self.press.assert_called_once_with(8,345,105)

    def test_unrelated_overlay(self):
        self.win.WindowFromPoint.return_value=33
        self.win.IsChild.side_effect=lambda root,h:root==1
        with self.assertRaises(ui.ListPositionChanged):self.move()
        self.press.assert_not_called()

    def test_different_grid(self):
        with patch('certificate_tabs.metadata',return_value=('gridcontrol2','')):
            with self.assertRaisesRegex(ValueError,'다른 ERP 표'):self.move()
        self.press.assert_not_called()

    def test_physical_to_client_mapping(self):
        with patch.object(ui,'physical_window',return_value=8),patch.object(ui,'list_client_point',return_value=(230,70)):
            self.move()
        self.press.assert_called_once_with(8,230,70)

class SavedThenNext(unittest.TestCase):
    def test_refresh_after_save_before_dispatch_only(self):
        f=test_batch48.NavigationCases()
        f.setUp()
        self.addCleanup(f.doCleanups)
        c=ui.CertificateUI(lambda:False)
        c.open(*fixture(1))
        c.save(c.action())
        sent=[]
        def dispatch(*args):
            if f.click.call_count==2:raise ui.ListPositionChanged('moved')
            f.move(*args)
            sent.append(f.visible)
        f.click.side_effect=dispatch
        c.open(*fixture(2))
        self.assertEqual(sent,['SAMPLE-2'])
        self.assertEqual(f.save.call_count,1)
        self.assertGreaterEqual(f.read.call_count,2)
