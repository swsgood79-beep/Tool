"""Run the complete two-table case starting in an unrelated in-place editor."""
import unittest
from unittest.mock import Mock
import bridge
import test_grid_commit as commit

class Moving(unittest.TestCase):
    def setUp(self):
        self.sim=sim=commit.IgnoredActions()
        sim.setUp()
        self.addCleanup(sim.doCleanups)
        self.c=c=sim.case
        self.p=p=sim.pair
        self.grid=sim.grid
        p.values[0,4]='N/A'
        self.moves=[]
        self.focus((1,4))
        self.sim.address.side_effect=self.address
        self.sim.send.side_effect=self.click
        self.open_on_click=True
        self.auto_label=False
    def focus(self,key):
        self.c.focus=self.c.editor
        self.c.active=key
        self.c.editor.bounds=self.p.primary.data[key].bounds
        self.c.editor.iface_value.CurrentValue=self.p.values.get(key,'')
    def address(self,root,edit,pid,pt):
        self.assertEqual((root,edit,pid),(101,555,15))
        return 222,pt
    def click(self,grid,pt):
        self.assertEqual(grid,222)
        col=pt[0]//80
        row=pt[1]//20-1
        if col==1:
            self.sim.select(grid,pt)
            if self.auto_label:self.focus((row,1))
        else:
            if self.auto_label and self.c.active in self.c.writes and self.c.active not in self.sim.clicks:
                self.sim.select(grid,pt)  # changing the selected cell commits the previous edit
            else:
                self.assertEqual(self.c.editor.iface_value.CurrentValue,self.p.values.get(self.c.active,''))
            self.moves.append((row,col))
            if self.open_on_click:self.focus((row,col))
            else:self.c.focus=self.p.primary.data[row,col]
    def run_all(self,stop=lambda:False):
        d=self.p.d
        return bridge.write_cells(self.grid,self.p.job,d.names,d.std,d.notes,stop,
                     d.proposal({i:x for i,x in enumerate(d.result) if x}))
    def verify_all(self):
        before=self.p.values.copy()
        n,_=self.run_all()
        self.assertGreater(n,12)
        self.assertEqual(self.c.writes[0],(1,2))
        self.assertEqual(self.c.writes[-1],(15,4))
        self.assertEqual(self.moves[0],(1,2))
        self.assertEqual(self.p.values[1,2],self.p.d.std[1])
        self.assertEqual(self.p.values[1,4],self.p.d.std[1])
        self.assertFalse(set(self.c.writes)&set(before))
        self.assertTrue(all(self.p.values[k]==v for k,v in before.items()))
        self.assertEqual(self.p.other_values,self.p.before)
        self.assertEqual(self.run_all()[0],0)
    def test_016_log_start_measurement(self):self.verify_all()
    def test_editor_on_pay_load(self):
        self.focus((0,4))
        self.p.d.result[0]=''
        self.verify_all()
    def test_start_in_existing_standard(self):
        self.focus((0,2))
        self.verify_all()
    def test_start_in_empty_note(self):
        self.focus((13,5))
        self.verify_all()
    def test_click_selects_before_edit(self):
        self.open_on_click=False
        self.verify_all()
    def test_every_label_reopens_editor(self):
        self.auto_label=True
        self.verify_all()
        self.assertEqual(self.c.writes,self.moves)
        self.assertEqual(self.c.writes,self.sim.clicks)
        self.assertEqual(self.sim.send.call_count,len(self.c.writes)+2)
    def test_advance_lost_value_stops_before_next_write(self):
        self.auto_label=True
        def lose(grid,pt):
            self.click(grid,pt)
            if len(self.moves)==3:self.p.values.pop(self.c.writes[1],None)
        self.sim.send.side_effect=lose
        with self.assertRaisesRegex(ValueError,'입력 후에도 빈칸'):self.run_all()
        self.assertEqual(len(self.c.writes),2)
    def test_advance_changed_destination_is_preserved(self):
        self.auto_label=True
        def change(grid,pt):
            self.click(grid,pt)
            if len(self.moves)==3:self.p.values[self.c.active]='USER'
        self.sim.send.side_effect=change
        with self.assertRaisesRegex(ValueError,'값이 바뀌'):self.run_all()
        self.assertEqual(len(self.c.writes),2)
        self.assertEqual(self.p.values[self.moves[-1]],'USER')
    def test_user_pending_text_preserved(self):
        self.c.editor.iface_value.CurrentValue='pending'
        with self.assertRaisesRegex(ValueError,'확정되지 않은'):self.run_all()
        self.assertFalse(self.c.writes)
        self.sim.send.assert_not_called()
        self.assertEqual(self.c.editor.iface_value.CurrentValue,'pending')
    def test_user_cleared_text_preserved(self):
        self.focus((0,2))
        self.c.editor.iface_value.CurrentValue=''
        with self.assertRaisesRegex(ValueError,'확정되지 않은'):self.run_all()
        self.sim.send.assert_not_called()
    def test_foreign_grid(self):
        self.c.editor.bounds=self.p.other.data[1,4].bounds
        with self.assertRaisesRegex(ValueError,'식별'):self.run_all()
        self.sim.send.assert_not_called()
    def test_new_value_before_click(self):
        def change(*args):
            self.p.values[1,2]='updated'
            return 222,args[-1]
        self.sim.address.side_effect=change
        with self.assertRaisesRegex(ValueError,'빈칸'):self.run_all()
        self.sim.send.assert_not_called()
        self.assertFalse(self.c.writes)
    def test_different_table_handles(self):
        self.sim.address.side_effect=[(222,12),(333,20)]
        with self.assertRaisesRegex(ValueError,'표가 다릅니다'):self.run_all()
        self.sim.send.assert_not_called()
    def test_wrong_destination(self):
        self.sim.send.side_effect=lambda *_:self.focus((3,2))
        with self.assertRaisesRegex(ValueError,'다른 편집 상자'):self.run_all()
        self.assertFalse(self.c.writes)
    def test_click_ignored(self):
        self.sim.send.side_effect=lambda *_:None
        with self.assertRaisesRegex(ValueError,'포커스가 남아'):self.run_all()
        self.assertFalse(self.c.writes)
    def test_cancel_while_moving(self):
        with self.assertRaisesRegex(ValueError,'사용자'):self.run_all(lambda:bool(self.sim.address.call_count))
        self.sim.send.assert_not_called()
