"""Test PG15S3300 header navigation without a live ERP."""
from types import SimpleNamespace as NS
from unittest import TestCase
from unittest.mock import patch,Mock
import certificate_tabs as tabs
import certificate_ui as ui
import test_batch43 as prior
import test_batch42 as base


class Header(TestCase):
    def test_low_contrast_and_light_text(self):
        raw,w,h=prior.strip(1)
        for fg,bg in [(166,236),(237,44)]:
            bits=bytearray(raw)
            for i in range(0,len(bits),4):
                level=fg if bits[i]==110 else bg
                bits[i:i+3]=bytes([level])*3
            self.assertIsNone(tabs.caption_centres(bits,w,h))
            self.assertEqual(tabs.contrast_centres(bits,w,h),(45,165))

    def test_named_header_without_selection_action(self):
        origin=(210,185)
        item=NS(CurrentIsOffscreen=False,CurrentIsEnabled=True,
                CurrentBoundingRectangle=NS(left=304,top=187,right=452,bottom=210))
        found=NS(Length=1,GetElement=lambda i:item)
        el=NS(FindAll=lambda *args:found)
        api=NS(iuia=NS(ElementFromHandle=lambda hwnd:el),tree_scope={'descendants':4},
               build_condition=lambda **kwargs:kwargs)
        modules={'pywinauto':NS(),'pywinauto.uia_defines':NS(IUIA=lambda:api),
                 'win32gui':NS(ClientToScreen=lambda *args:origin)}
        with patch.dict('sys.modules',modules),patch.object(tabs,'capture') as image:
            self.assertEqual(tabs.header_point(13,384,25,1),(168,13))
            image.assert_not_called()
            item.CurrentBoundingRectangle.bottom=620
            self.assertIsNone(tabs.accessible_point(13,384,25,tabs.DATA))

    def test_layout_limits(self):
        for h,dpi in [(24,96),(30,120),(36,144),(48,192),(24,0)]:
            self.assertTrue(4*h<tabs.layout_point(16*h,h,1,dpi)[0]<9*h)
            self.assertTrue(0<tabs.layout_point(16*h,h,2,dpi)[0]<3*h)
        for args in [(90,24,1,96),(384,24,3,96),(384,16,1,288),(384,10,2,96)]:
            self.assertIsNone(tabs.layout_point(*args))


class NoCaption(TestCase):
    setUp=prior.TabTarget.setUp

    def test_blank_capture_confined_to_verified_header(self):
        with patch.object(tabs,'capture',return_value=bytes(384*24*4)), \
             patch.object(tabs,'window_dpi',return_value=96), \
             patch.object(tabs,'accessible_point',return_value=None):
            self.assertTrue(tabs.change(10,self.grid,ui.LIST,1,Mock()))
            self.click.assert_called_once_with(13,152,12)
            self.names.update({11:('gridcontrol2',''),12:('xtratabpage2',ui.DATA)})
            self.assertTrue(tabs.change(10,self.grid,ui.DATA,2,Mock()))
            self.click.assert_called_with(13,40,12)
            self.gui.WindowFromPoint.return_value=90
            with self.assertRaisesRegex(ValueError,'가려졌'):
                tabs.change(10,self.grid,ui.DATA,2,Mock())
            self.assertEqual(self.click.call_count,2)


class Transitions(TestCase):
    setUp=base.NoTabItem.setUp
    elements=base.NoTabItem.elements
    def test_failed_toggle_reports_direction_before_entry(self):
        c=ui.CertificateUI(lambda:False)
        with patch.object(tabs,'change',side_effect=ValueError('표시줄 확인 불가')):
            with self.assertRaisesRegex(ValueError,'목록 → 일반 입력표') as error:
                c.open(self.job,self.d)
            self.assertNotIn('최대화',str(error.exception))
            self.assertEqual(self.saves,[])
            self.assertEqual(self.current,ui.LIST)
            self.current=ui.DATA
            with self.assertRaisesRegex(ValueError,'일반 입력표 → 목록'):c.return_to_list()
