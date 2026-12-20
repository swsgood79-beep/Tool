"""No GridPattern. Visible WinForms-style UIA elements and MSAA cells only."""
from types import SimpleNamespace as NS
from unittest import TestCase
from unittest.mock import patch
import cell_grid as cg
import test_inspection_screen as fixture

class Value:
    def __init__(self,values,key,ro=False):
        self.values,self.key=values,key
        self.CurrentIsReadOnly=ro
        self.CurrentState=0x40 if ro else 0
        self.CurrentRole=0x1d
    @property
    def CurrentValue(self):
        return self.values.get(self.key,'')
    def SetValue(self,new):
        assert not self.CurrentIsReadOnly and not self.CurrentValue
        self.values[self.key]=new

def node(text,row,col,kind='Custom'):
    el=fixture.control(text,kind)
    el.element_info.class_name='WindowsForms10.TEST'
    el.bounds=NS(left=col*80,top=(row+1)*20,right=col*80+80,bottom=(row+2)*20)
    el.rectangle=lambda:el.bounds
    return el

class Separate(TestCase):
    cell=fixture.Form.cell
    def setUp(self):
        fixture.Form.setUp(self)
        self.controls.pop()
        self.nodes={}
        self.headers=[]
        for col in (1,2,4,5):
            self.headers.append(node(self.cols[col],-1,col,'HeaderItem'))
            for row in range(len(self.d.names)):
                cell=node('',row,col)
                cell.iface_value=Value(self.values,(row,col),col==1)
                self.nodes[row,col]=cell
        self.controls.extend(self.headers)
        self.controls.extend(reversed(list(self.nodes.values())))
        self.controls.extend(fixture.control('') for _ in range(405-len(self.controls)))
        self.before=self.values.copy()
    run_write=fixture.Form.run_write
    def check_no_write(self):
        with self.assertRaises(ValueError):self.run_write()
        self.assertEqual(self.before,self.values)
    def named(self):
        for (i,c),cell in self.nodes.items():
            cell.window_text=lambda i=i,c=c:f'{self.cols[c]} 행 {i}'
        for n in self.headers:self.controls.remove(n)
    def test_no_grid_405(self):
        self.values[1,4]='EXISTING'
        self.grid.verify(self.job,self.d.names)
        self.grid.diagnose()
        self.assertEqual(len(self.values),len(self.before)+1)
        self.assertEqual(self.grid.info[0],'보이는 요소 405개')
        self.assertIn('표 전체로 인식 0개', self.grid.info)
        self.assertIn('개별 셀로 인식 16행', self.grid.info)
        self.assertNotIn('EXISTING',str(self.grid.info))
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.values[1,4],'EXISTING')
        self.assertEqual(self.values[3,4],'355')
        self.assertEqual(self.run_write()[0],0)
    def test_named_no_headers(self):
        self.named()
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.values[3,4],'355')
    def test_legacy_cells(self):
        for cell in self.nodes.values():
            cell.pattern=cell.iface_value
            del cell.iface_value
        with patch.object(cg,'legacy',side_effect=lambda el:el.pattern):
            self.assertGreater(self.run_write()[0],0)
            self.assertEqual(self.values[3,4],'355')
    def test_noncell_legacy(self):
        el=self.nodes[3,4]
        p=el.iface_value
        del el.iface_value
        p.CurrentRole=0x1c
        with patch.object(cg,'legacy',return_value=p):self.check_no_write()
    def test_duplicate_or_missing_object(self):
        self.controls.append(self.nodes[3,4])
        self.check_no_write()
        self.controls.pop()
        self.controls.remove(self.nodes[3,4])
        self.check_no_write()
    def test_moved_cell(self):
        self.nodes[3,4].bounds.left+=22
        self.check_no_write()
    def test_bad_label(self):
        self.headers[2].window_text=lambda:'측정값2'
        self.check_no_write()
    def test_grid_disagrees_with_label(self):
        self.nodes[3,4].window_text=lambda:'비고 행 3'
        self.check_no_write()
    def test_hidden_existing_value(self):
        self.nodes[3,4].window_text=lambda:'123'
        self.check_no_write()
    def test_read_only_or_unknown(self):
        self.nodes[3,4].iface_value.CurrentIsReadOnly=True
        self.check_no_write()
        del self.nodes[3,4].iface_value
        self.check_no_write()
    def test_wrong_item(self):
        self.values[2,1]='bad item'
        self.before=self.values.copy()
        self.check_no_write()
    def test_mixed_named_grid(self):
        self.named()
        self.controls.append(node('Row 3, 측정값1',3,4))
        self.check_no_write()
    def test_unexposed_cells(self):
        self.controls[:]=self.controls[:3]+self.headers
        self.check_no_write()
        self.assertIn('검사표 후보 0개',self.grid.info)
    def test_invalid_state(self):
        p=self.nodes[3,4].iface_value
        for state in (1,0x40,0x8000,0x10000):
            p.CurrentState=state
            with self.assertRaises(ValueError):cg.LegacyValue(p).SetValue('1')
        self.assertEqual(self.before,self.values)
