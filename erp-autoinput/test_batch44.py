"""Synthetic DevExpress cases. No screen input or ERP connection."""
import unittest
from types import SimpleNamespace as NS
from unittest.mock import Mock,patch
import certificate_ui as ui
import test_batch42 as prior
import test_order_batch as fixtures


class FocusedRow(unittest.TestCase):
    setUp=prior.NoTabItem.setUp
    def elements(self,control_type=None):
        if control_type=='Text':
            return [self.el(self.job.product,kind='Text',auto='labelCnt_PN'),
                    self.el(self.visible,kind='Text',auto='labelCnt_SN')]
        if control_type=='Table' and self.current==ui.LIST:
            self.serial=self.el('SERIAL_NO 행 7',self.job.serial)
            self.serial.iface_selection_item=NS(Select=self.select)
            cells=[self.serial,self.el('품번 행 7',self.job.product)]
            return [NS(is_visible=lambda:True,descendants=lambda:cells)]
        return prior.NoTabItem.elements(self,control_type)

    def start(self):
        self.visible='OTHER'
        self.select=Mock()
        self.focus=Mock(CurrentRole=0x1d)
        self.enterContext(patch('cell_grid.legacy',return_value=self.focus))
        self.click=self.enterContext(patch('certificate_ui.click_serial'))
        self.enterContext(patch('certificate_ui.time.sleep'))
        self.enterContext(patch('certificate_ui.time.monotonic',side_effect=range(0,400,10)))
        self.clicked=[]
        def change(*args):
            self.clicked.append(args[2].iface_value.CurrentValue)
            self.visible=self.clicked[-1]
        self.click.side_effect=change
        for name in (ui.LIST,ui.DATA):
            tab=self.el(name,kind='Custom')
            tab.iface_invoke=NS(Invoke=lambda n=name:setattr(self,'current',n))
            self.controls.append(tab)
        return ui.CertificateUI(lambda:False)

    def test_same_product_different_serial_selected_but_not_focused(self):
        c=self.start()
        for i in (2,3):
            self.job,self.d=fixtures.fixture(i)
            c.open(self.job,self.d)
            c.save(c.action())
        self.assertEqual(self.clicked,['SAMPLE-2','SAMPLE-3'])
        self.assertEqual(self.saves,[ui.DATA,ui.DATA])
        self.assertEqual(self.select.call_count,2)
        self.assertEqual(self.focus.Select.call_count,2)

    def test_legacy_focus_prevents_duplicate_click(self):
        c=self.start()
        self.focus.Select.side_effect=lambda flags:setattr(self,'visible',self.job.serial)
        c.open(self.job,self.d)
        self.focus.Select.assert_called_once_with(3)
        self.click.assert_not_called()

    def test_no_second_click_or_save_if_preview_stays_old(self):
        c=self.start()
        self.click.side_effect=None
        with self.assertRaisesRegex(ValueError,'시리얼 불일치'):c.open(self.job,self.d)
        self.assertEqual(self.click.call_count,1)
        self.assertEqual(self.current,ui.LIST)
        self.assertEqual(self.saves,[])

    def test_changed_during_tab_switch(self):
        c=self.start()
        def switch():
            self.current=ui.DATA
            self.visible='OTHER'
        self.controls[1].iface_invoke.Invoke=switch
        with self.assertRaisesRegex(ValueError,'일반 입력표 전환 후'):c.open(self.job,self.d)
        self.assertEqual(self.saves,[])


class CellTarget(unittest.TestCase):
    def setUp(self):
        self.job,_=fixtures.fixture()
        cell=fixtures.Selector().el
        self.serial=cell('SERIAL_NO 행 4',self.job.serial)
        self.product=cell('품번 행 4',self.job.product)
        self.serial.rectangle=lambda:NS(left=600,top=350,right=690,bottom=370)
        self.grid=NS(element_info=NS(handle=8,automation_id='gridControl1'),
                     rectangle=lambda:NS(left=300,top=255,right=950,bottom=650))
        self.win=Mock()
        self.win.WindowFromPoint.return_value=8
        self.win.IsChild.return_value=True
        self.win.IsWindowEnabled.return_value=True
        self.win.ScreenToClient.return_value=(345,105)
        self.win.ClientToScreen.return_value=(645,360)
        self.win.GetClientRect.return_value=(0,0,650,395)
        self.hit=NS(name='SERIAL_NO 행 4',element=1,control_type='DataItem')
        proc=NS(GetWindowThreadProcessId=lambda h:(1,9))
        hit=NS(UIAElementInfo=NS(from_point=lambda *pt:self.hit))
        self.enterContext(patch.dict('sys.modules',{'win32gui':self.win,'win32process':proc,
                          'pywinauto':NS(),'pywinauto.uia_element_info':hit}))
        self.enterContext(patch('bridge.wrap_cell',return_value=self.serial))
        self.enterContext(patch('certificate_tabs.metadata',return_value=('gridcontrol1','')))
        self.press=self.enterContext(patch('certificate_tabs.press'))
        self.guard=Mock()

    def move(self):
        ui.click_serial(1,self.grid,self.serial,self.product,self.job,self.guard)

    def test_only_read_only_serial_cell(self):
        self.move()
        self.press.assert_called_once_with(8,345,105)

    def test_wrong_column_overlay_change_or_stop(self):
        self.hit.name='품번 행 4'
        with self.assertRaises(ValueError):self.move()
        self.hit.name='SERIAL_NO 행 4'
        self.win.WindowFromPoint.side_effect=[8,77]
        with self.assertRaises(ValueError):self.move()
        self.win.WindowFromPoint.side_effect=None
        self.guard.side_effect=[None,ValueError('stop')]
        with self.assertRaises(ValueError):self.move()
        self.press.assert_not_called()

    def test_reorder_changes_serial(self):
        def resort(*args):
            self.serial.iface_value.CurrentValue='SAMPLE-4'
            return (345,105)
        self.win.ScreenToClient.side_effect=resort
        with self.assertRaisesRegex(ValueError,'바뀌었습니다'):self.move()
        self.press.assert_not_called()
