"""Exercise the ERP inspection form without relying on a secondary tab caption."""
from dataclasses import replace
from types import SimpleNamespace as NS
import unittest
from unittest.mock import patch
import bridge,inspection

def array(names):
    return NS(Length=len(names),GetElement=lambda i:NS(CurrentName=names[i]))

def control(title,kind="Text"):
    return NS(element_info=NS(control_type=kind),window_text=lambda:title,is_visible=lambda:True)

class Form(unittest.TestCase):
    def setUp(self):
        self.job=replace(inspection.br_demos()[-1],unit='T',registered=True)
        self.d=inspection.make(self.job,inspection.Choices(),[])
        self.cols=['검사항목구분','항목명','기준치','단위','측정값1','비고']
        self.values={(i,1):name for i,name in enumerate(self.d.names)}
        self.values[0,2]='N/A'
        self.table=control('','DataGrid')
        self.table.iface_grid=NS(CurrentRowCount=len(self.d.names),CurrentColumnCount=6,GetItem=self.cell)
        self.table.iface_table=NS(GetCurrentColumnHeaders=lambda:array(self.cols))
        self.controls=[control('검사성적서 등록 및 조회'),control(self.job.product),control(self.job.serial),self.table]
        self.grid=object.__new__(bridge.PrimeGrid)
        self.grid.win=NS(descendants=lambda:self.controls)
        self.grid.hwnd=101
        self.grid.row_map=None
        for stub in (patch.object(bridge,'foreground',return_value=101),
                     patch.object(bridge,'wrap_cell',side_effect=lambda x:x),
                     patch.object(bridge.ctypes,'windll',NS(user32=NS(GetAsyncKeyState=lambda key:0)),create=True),
                     patch.object(bridge.time,'sleep')):
            stub.start()
            self.addCleanup(stub.stop)
    def cell(self,i,k):
        val=NS(CurrentValue=self.values.get((i,k),''),CurrentIsReadOnly=False,
               SetValue=lambda x:self.values.__setitem__((i,k),x))
        return NS(iface_value=val,iface_table_item=NS(GetCurrentColumnHeaderItems=lambda:array([self.cols[k]])))
    def run_write(self):
        d=self.d
        return bridge.write_cells(self.grid,self.job,d.names,d.std,d.notes,lambda:False,d.proposal({3:'355'}))
    def test_no_child_label(self):
        before=self.values.copy()
        self.grid.verify(self.job,self.d.names)
        self.assertEqual(self.values,before)
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.values[3,4],'355')
        self.assertEqual(self.run_write()[0],0)
        self.assertNotIn(self.job.product,str(self.grid.info))
        self.assertNotIn(self.job.serial,str(self.grid.info))
    def test_different_child_and_cell_headers(self):
        self.controls.append(control('검사 데이터','TabItem'))
        self.cols[4]='측정값'
        del self.table.iface_table
        self.run_write()
        self.assertEqual(self.values[3,4],'355')
    def test_no_grid_or_wrong_headers(self):
        before=self.values.copy()
        self.controls.pop()
        with self.assertRaisesRegex(ValueError,'열을 읽지'):self.run_write()
        self.controls.append(self.table)
        for invalid in ('측정값2','단위','비고'):
            self.cols[4]=invalid
            with self.assertRaisesRegex(ValueError,'열을 읽지'):self.run_write()
        self.assertEqual(self.values,before)
    def test_wrong_form_product_or_serial(self):
        before=self.values.copy()
        for i,other in enumerate(('청구현황',inspection.demos()[1].product,'OTHER')):
            old=self.controls[i]
            self.controls[i]=control(other)
            with self.assertRaises(ValueError):self.run_write()
            self.controls[i]=old
        self.assertEqual(self.values,before)
    def test_unexpected_rows(self):
        self.values[3,1]='다른 항목'
        before=self.values.copy()
        with self.assertRaisesRegex(ValueError,'4행'):self.run_write()
        self.assertEqual(self.values,before)
    def test_two_grids(self):
        self.controls.append(self.table)
        before=self.values.copy()
        with self.assertRaisesRegex(ValueError,'여러 개'):self.run_write()
        self.assertEqual(self.values,before)
