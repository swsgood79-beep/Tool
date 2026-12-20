"""The two accessibility actions are ignored. Use only the verified input table."""
import unittest
from unittest.mock import patch,Mock
import bridge,grid_commit
import test_active_editor as base

class IgnoredActions(unittest.TestCase):
    def setUp(self):
        self.case=c=base.Editing()
        c.setUp()
        self.addCleanup(c.doCleanups)
        c.all_editors()
        self.clicks=[]
        self.pair=p=c.pair
        self.grid=c.grid
        for key,obj in p.primary.data.items():
            orig=obj.pattern.DoDefaultAction
            obj.pattern.DoDefaultAction=lambda old=orig:None if c.focus==c.editor else old()
            if key[1]==1:obj.pattern.Select=Mock()
        self.address=c.stub(patch.object(grid_commit,'address',side_effect=self.resolve))
        self.send=c.stub(patch.object(grid_commit,'send_pair',side_effect=self.select))
    def resolve(self,root,edit,pid,pt):
        self.assertEqual((root,edit,pid),(101,555,15))
        self.assertEqual(pt,(120,30+20*self.case.active[0]))
        return 222,pt
    def select(self,grid,pt):
        c=self.case
        self.assertEqual(grid,222)
        self.assertIs(c.focus,c.editor)
        self.assertNotIn(c.active,self.clicks)
        self.clicks.append(c.active)
        self.pair.values[c.active]=c.editor.iface_value.CurrentValue
        c.focus=self.pair.primary.data[c.active[0],1]
    def test_previous_pending(self):
        self.assertEqual(self.case.send(),(1,0))
        self.assertEqual(self.clicks,[(0,4)])
        self.assertFalse(self.case.writes)
        self.assertEqual(self.pair.values[0,4],'N/A')
        self.assertTrue(self.grid.use_label)
        self.assertEqual(self.case.send(),(0,1))
        self.assertEqual(self.send.call_count,1)
    def test_same_as_015_and_all_subsequent_cells(self):
        c=self.case
        c.editor.iface_value.CurrentValue=''
        p=self.pair
        d=p.d
        approved=d.proposal({i:x for i,x in enumerate(d.result) if x})
        def run():return bridge.write_cells(self.grid,p.job,d.names,d.std,d.notes,lambda:False,approved)
        n,_=run()
        self.assertEqual(len(self.clicks),n)
        self.assertEqual(c.writes,self.clicks)
        self.assertEqual(self.clicks[0],(0,4))
        self.assertEqual(self.clicks[-1],(15,4))
        self.assertEqual(p.values[0,4],'N/A')
        self.assertEqual(p.values[3,4],'355')
        self.assertEqual(p.other_values,p.before)
        self.assertEqual(run()[0],0)
        self.assertEqual(self.send.call_count,n)
    def test_grid_moved(self):
        self.address.side_effect=[(222,333),(222,444)]
        with self.assertRaisesRegex(ValueError,'표 위치'):self.case.send()
        self.send.assert_not_called()
        self.assertEqual(self.pair.values,self.pair.before)
    def test_wrong_row(self):
        c=self.case
        anchor=self.pair.primary.data[1,1]
        with self.assertRaisesRegex(ValueError,'행 번호'):
            grid_commit.select_label(c.target,anchor,101,555,lambda:True,[])
        self.send.assert_not_called()
    def test_focus_changed(self):
        def switch(*args):
            self.case.editor.iface_value.CurrentValue='changed'
            return 222,333
        self.address.side_effect=switch
        with self.assertRaisesRegex(ValueError,'변경'):self.case.send()
        self.send.assert_not_called()
    def test_stop_before_click(self):
        with self.assertRaisesRegex(ValueError,'사용자'):self.case.send(lambda:bool(self.address.call_count))
        self.send.assert_not_called()
    def test_ignored_click(self):
        self.send.side_effect=lambda *_:None
        self.case.editor.iface_value.CurrentValue=''
        with self.assertRaisesRegex(ValueError,'편집이 끝나지'):self.case.send()
        self.assertEqual(self.send.call_count,1)
        self.assertEqual(self.case.writes,[(0,4)])
        self.assertEqual(self.pair.values,self.pair.before)
    def test_blank_after_click_not_success(self):
        self.send.side_effect=lambda *_:setattr(self.case,'focus',self.case.row)
        with self.assertRaisesRegex(ValueError,'빈칸'):self.case.send()
        self.assertEqual(self.send.call_count,1)
        self.assertFalse(self.case.writes)
