"""Synthetic ERP windows only. No running ERP instance or database required."""
from dataclasses import replace
import unittest
from unittest.mock import patch,Mock
from types import SimpleNamespace
import bridge
import inspection
from screen_reader import Window
from test_app import Grid

class AutoWrite(unittest.TestCase):
    def setUp(self):
        self.job=replace(inspection.br_demos()[1],unit='X')
        self.d=inspection.make(self.job,inspection.Choices(),[])
        self.erp=Window(123,11,'PrimeXAR.exe','PrimeERP')
        self.grid=Grid()
        self.events=[]
    def run_write(self,stop=lambda:False):
        d=self.d
        return bridge.write_cells(self.grid,self.job,d.names,d.std,d.notes,stop,d.result,
                                  lambda n,total:self.events.append((n,total)))
    def test_unique_process(self):
        other=replace(self.erp,handle=125,process='PrimeERP.EXE')
        fake=replace(self.erp,handle=126,process='Other.exe')
        self.assertEqual(bridge.automatic_target([fake,other]),125)
        for options in ([],[fake],[replace(self.erp,minimized=True)],[other,self.erp]):
            with self.assertRaises(ValueError):bridge.automatic_target(options)
    def test_activation(self):
        gui=Mock()
        gui.GetForegroundWindow.side_effect=[1,123,123]
        with patch.dict('sys.modules',win32gui=gui),patch('screen_reader.windows',return_value=([self.erp],1)):
            self.assertEqual(bridge.activate_erp(),123)
            gui.SetForegroundWindow.assert_called_once_with(123)
            gui.GetForegroundWindow.side_effect=[1]
            gui.SetForegroundWindow.side_effect=OSError()
            with self.assertRaisesRegex(ValueError,"F8"):bridge.activate_erp()
        with patch('bridge.foreground',return_value=999):
            with self.assertRaisesRegex(ValueError,"변경"):bridge.PrimeGrid(123)
    def test_progress_and_preservation(self):
        self.grid.values[1,"측정값1"]="OLD"
        n,skipped=self.run_write()
        self.assertGreater(n,5)
        self.assertEqual(skipped,1)
        self.assertEqual(self.events,[(i,n) for i in range(n+1)])
        self.assertEqual(self.grid.read(1,"측정값1"),"OLD")
        for i in (2,4,7):self.assertFalse(self.grid.read(i,"측정값1"))
        self.assertEqual(self.run_write(),(0,n+1))
    def test_stop_after_one(self):
        with self.assertRaisesRegex(ValueError,'1칸 확인됨'):
            self.run_write(lambda:len(self.events)>1)
        self.assertEqual(len(self.grid.values),3)
    def test_preflight(self):
        for names in [['측정값1','측정값1'],['측정값2'],['기준치','비고']]:
            self.grid.cols=names
            with self.assertRaisesRegex(ValueError,'측정값1'):self.run_write()
            self.assertEqual(len(self.grid.values),2)
        self.grid.cols=['측정값1']
        self.grid.writable=lambda i,col:i!=16
        with self.assertRaisesRegex(ValueError,'직접 입력'):self.run_write()
        self.assertEqual(len(self.grid.values),2)
    def test_uia_scan(self):
        class Control:
            def __init__(self,text,kind='Text'):
                self.element_info=SimpleNamespace(control_type=kind)
                self.text=text
            def window_text(self):return self.text
            def is_visible(self):return True
        controls=[Control(s) for s in ['검사성적서등록및조회','출하검사성적서데이터(일반)',self.job.product,self.job.serial]]
        table=Control('','DataGrid')
        cols=['항목명','기준치','단위','측정값','비고']
        table.iface_grid=SimpleNamespace(CurrentRowCount=len(self.d.names),CurrentColumnCount=len(cols))
        table.iface_table=SimpleNamespace(GetCurrentColumnHeaders=lambda:SimpleNamespace(
            Length=len(cols),GetElement=lambda i:SimpleNamespace(CurrentName=cols[i])))
        controls.append(table)
        g=object.__new__(bridge.PrimeGrid)
        g.win=SimpleNamespace(descendants=lambda:controls)
        g.scan(self.job)
        self.assertEqual(g.cols[3],'측정값1')
        cols[3]='측정값 1'
        g.scan(self.job)
        controls[3].text='WRONG'
        with self.assertRaisesRegex(ValueError,'시리얼'):g.scan(self.job)
        controls[3].text=self.job.serial
        cols.reverse()
        with self.assertRaisesRegex(ValueError,'열 구성'):g.scan(self.job)
        controls.append(table)
        with self.assertRaisesRegex(ValueError,'헤더'):g.scan(self.job)
