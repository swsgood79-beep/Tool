"""Exercise WinForms in-place editing against a synthetic, non-persistent grid."""
import sys
import unittest
from types import SimpleNamespace as NS
from unittest.mock import patch,Mock
import bridge,active_editor,cell_grid
import test_two_tables as tables
from test_cell_grid import node

class Editing(unittest.TestCase):
    def stub(self,p):
        self.addCleanup(p.stop)
        return p.start()
    def setUp(self):
        self.pair=p=tables.TablePair()
        p.setUp()
        self.addCleanup(p.doCleanups)
        self.grid=p.grid
        self.row=p.primary.data[0,1]
        self.target=p.primary.data[0,4]
        self.target.element_info.process_id=15
        self.row.element_info.process_id=15
        self.editor=editor=node('',0,4,'Edit')
        editor.element_info.handle=555
        editor.element_info.process_id=15
        editor.has_keyboard_focus=lambda:self.focus is editor
        editor.is_enabled=lambda:True
        editor.iface_value=NS(CurrentIsReadOnly=False,CurrentValue='',SetValue=Mock(side_effect=self.type_value))
        self.focus=editor
        self.target.pattern=NS(CurrentRole=29,CurrentState=0,CurrentDefaultAction='편집',
            Select=Mock(side_effect=lambda flags:setattr(self,'focus',self.target)),
            DoDefaultAction=Mock(side_effect=lambda:setattr(self,'focus',editor)))
        self.row.pattern=NS(CurrentRole=29,Select=Mock(side_effect=self.commit))
        self.stub(patch.object(cell_grid,'legacy',side_effect=lambda x:x.pattern))
        self.stub(patch.object(active_editor,'focused_control',side_effect=lambda:self.focus))
        self.stub(patch.dict(sys.modules,win32gui=NS(IsChild=lambda hwnd,child:hwnd==101 and child==555)))
        self.target.iface_value.SetValue=Mock()
    def type_value(self,v):
        self.editor.iface_value.CurrentValue=v
    def commit(self,flags):
        self.assertEqual(flags,3)
        self.pair.values[0,4]=self.editor.iface_value.CurrentValue
        self.focus=self.row
    def send(self,stop=lambda:False):
        p=self.pair
        d=p.d
        return bridge.write_cells(self.grid,p.job,d.names,d.std,d.notes,stop,
                        d.proposal({0:'N/A',3:'355'}),first_only=True)
    def test_existing_editor_and_repeat(self):
        self.assertEqual(self.send(),(1,0))
        self.assertEqual(self.pair.values,{**self.pair.before,(0,4):'N/A'})
        self.assertEqual(self.pair.other_values,self.pair.before)
        self.assertEqual(self.send(),(0,1))
        self.target.pattern.DoDefaultAction.assert_called_once()
        self.target.iface_value.SetValue.assert_not_called()
        self.editor.iface_value.SetValue.assert_called_once_with('N/A')
        self.row.pattern.Select.assert_called_once_with(3)
    def test_activate_editor(self):
        self.focus=self.row
        self.assertEqual(self.send(),(1,0))
        self.target.pattern.Select.assert_called_once_with(3)
        self.assertEqual(self.target.pattern.DoDefaultAction.call_count,2)
    def test_active_editor_not_empty(self):
        self.editor.iface_value.CurrentValue='pending'
        with self.assertRaisesRegex(ValueError,'비어 있지'):self.send()
        self.editor.iface_value.SetValue.assert_not_called()
        self.row.pattern.Select.assert_not_called()
    def test_different_column(self):
        self.editor.bounds.left+=80
        self.editor.bounds.right+=80
        with self.assertRaisesRegex(ValueError,'다른 칸'):self.send()
        self.editor.iface_value.SetValue.assert_not_called()
    def test_another_process(self):
        self.editor.element_info.process_id=88
        with self.assertRaisesRegex(ValueError,'소속'):self.send()
        self.editor.iface_value.SetValue.assert_not_called()
    def test_editor_not_reflected(self):
        self.editor.iface_value.SetValue.side_effect=None
        with self.assertRaisesRegex(ValueError,'편집 상자가 값을 반영하지'):self.send()
        self.editor.iface_value.SetValue.assert_called_once()
        self.row.pattern.Select.assert_not_called()
        self.assertEqual(self.pair.values,self.pair.before)
    def test_committed_but_grid_stays_empty(self):
        self.row.pattern.Select.side_effect=lambda flags:setattr(self,'focus',self.row)
        with self.assertRaisesRegex(ValueError,'입력 후에도 빈칸'):self.send()
        self.editor.iface_value.SetValue.assert_called_once()
        self.target.iface_value.SetValue.assert_not_called()
        self.assertEqual(len([x for x in self.grid.trace if '빈칸' in x]),5)
    def test_commit_returns_other_value(self):
        def rejected(flags):
            self.commit(flags)
            self.pair.values[0,4]='changed'
        self.row.pattern.Select.side_effect=rejected
        with self.assertRaisesRegex(ValueError,'다른 값'):self.send()
        self.editor.iface_value.SetValue.assert_called_once()
        self.assertNotIn('changed',str(self.grid.trace))
    def test_delayed_refresh(self):
        self.row.pattern.Select.side_effect=lambda flags:setattr(self,'focus',self.row)
        old=self.grid.verify
        def refresh(job,items):
            if any('빈칸' in x for x in getattr(self.grid,'trace',[])):self.pair.values[0,4]='N/A'
            old(job,items)
        self.grid.verify=refresh
        self.assertEqual(self.send(),(1,0))
        self.assertIn("표 다시 읽기 2회 · 일치",self.grid.trace)
        self.editor.iface_value.SetValue.assert_called_once()
    def test_cancel_while_editing(self):
        with self.assertRaisesRegex(ValueError,'사용자'):self.send(lambda:bool(self.editor.iface_value.CurrentValue))
        self.row.pattern.Select.assert_not_called()
        self.assertEqual(self.pair.values,self.pair.before)
    def test_no_implicit_second_cell(self):
        self.pair.values[0,4]='previous'
        self.assertEqual(self.send(),(0,1))
        self.assertNotIn((1,2),self.pair.values)
        self.editor.iface_value.SetValue.assert_not_called()
    def test_pay_load_must_be_selected(self):
        p=self.pair
        d=p.d
        with self.assertRaisesRegex(ValueError,'Pay Load'):
            bridge.write_cells(self.grid,p.job,d.names,d.std,d.notes,lambda:False,d.proposal({3:'355'}),first_only=True)
        self.assertEqual(self.pair.values,self.pair.before)
    def winforms(self):
        self.row.pattern.Select.side_effect=lambda flags:None
        def toggle():
            if self.focus is self.editor:self.commit(3)
            else:self.focus=self.editor
        self.target.pattern.DoDefaultAction.side_effect=toggle
    def test_end_edit_before_anchor(self):
        self.winforms()
        self.focus=self.row
        self.assertEqual(self.send(),(1,0))
        self.row.pattern.Select.assert_not_called()
        self.assertEqual(self.pair.values[0,4],'N/A')
        self.assertEqual(self.target.pattern.DoDefaultAction.call_count,2)
        self.editor.iface_value.SetValue.assert_called_once_with('N/A')
    def test_pending_014_resume_and_repeat(self):
        self.winforms()
        self.editor.iface_value.CurrentValue='N/A'
        self.assertEqual(self.send(),(1,0))
        self.assertEqual(self.pair.values[0,4],'N/A')
        self.assertEqual(self.send(),(0,1))
        self.editor.iface_value.SetValue.assert_not_called()
        self.target.pattern.DoDefaultAction.assert_called_once()
    def test_pending_visible_in_grid(self):
        self.winforms()
        self.editor.iface_value.CurrentValue='N/A'
        self.pair.values[0,4]='N/A'
        self.assertEqual(self.send(),(1,0))
        self.editor.iface_value.SetValue.assert_not_called()
        self.target.pattern.DoDefaultAction.assert_called_once()
    def test_refused_end_does_not_resend(self):
        self.row.pattern.Select.side_effect=lambda flags:None
        with self.assertRaisesRegex(ValueError,'편집이 끝나지'):self.send()
        self.editor.iface_value.SetValue.assert_called_once()
        self.target.pattern.DoDefaultAction.assert_called_once()
        self.assertEqual(self.pair.values,self.pair.before)
    def test_full_run_from_pending_first_cell(self):
        self.winforms()
        self.editor.iface_value.CurrentValue='N/A'
        p=self.pair
        d=p.d
        outputs=d.proposal({i:x for i,x in enumerate(d.result) if x})
        n,_=bridge.write_cells(self.grid,p.job,d.names,d.std,d.notes,lambda:False,outputs)
        self.assertGreater(n,12)
        self.assertEqual(p.values[0,4],'N/A')
        self.assertEqual(p.values[3,4],'355')
        self.assertEqual(p.values[15,4],outputs[15])
        self.editor.iface_value.SetValue.assert_not_called()
        self.assertEqual(p.other_values,p.before)
    def all_editors(self):
        self.writes=[]
        self.active=(0,4)
        def enter(key,cell):
            self.focus=cell
        def toggle(key,cell):
            if self.focus is self.editor:
                self.assertEqual(self.active,key)
                self.pair.values[key]=self.editor.iface_value.CurrentValue
                self.focus=cell
            else:
                self.assertIs(self.focus,cell)
                self.active=key
                self.editor.bounds=cell.bounds
                self.editor.iface_value.CurrentValue=''
                self.focus=self.editor
        for key,cell in self.pair.primary.data.items():
            cell.element_info.process_id=15
            cell.pattern=NS(CurrentRole=29,CurrentState=0,CurrentDefaultAction='편집',
                Select=lambda flags,k=key,c=cell:enter(k,c),
                DoDefaultAction=lambda k=key,c=cell:toggle(k,c))
            cell.iface_value.SetValue=Mock(side_effect=AssertionError('direct write'))
        def type_once(value):
            self.assertNotIn(self.active,self.writes)
            self.writes.append(self.active)
            self.type_value(value)
        self.editor.iface_value.SetValue.side_effect=type_once
        self.editor.iface_value.CurrentValue='N/A'
    def test_all_rows_one_action_reused_editor(self):
        self.all_editors()
        p=self.pair
        d=p.d
        outputs=d.proposal({i:x for i,x in enumerate(d.result) if x})
        for i in (2,4,7):self.assertFalse(outputs[i])
        def run():return bridge.write_cells(self.grid,p.job,d.names,d.std,d.notes,lambda:False,outputs)
        n,_=run()
        self.assertEqual(n,len(self.writes)+1)
        self.assertNotIn((0,4),self.writes)
        self.assertEqual(p.values[0,4],'N/A')
        for col,expected in [(2,d.std),(5,d.notes),(4,outputs)]:
            for i,v in enumerate(expected):
                if v:self.assertEqual(p.values[i,col],v)
        self.assertEqual(run()[0],0)
        self.assertEqual(p.other_values,p.before)
