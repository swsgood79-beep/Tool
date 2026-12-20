"""Synthetic tab strips, child windows and serials only."""
from types import SimpleNamespace as NS
from unittest import TestCase
from unittest.mock import patch,Mock
import certificate_tabs as tabs
import certificate_ui as ui
import test_batch42 as prior


def strip(scale):
    w,h=384*scale,24*scale
    data=bytearray([250,250,250,0])*(w*h)
    for start,n in ((12,7),(102,13),(255,10)):
        for k in range(n):
            for x in range((start+k*10)*scale,(start+k*10+8)*scale):
                for y in range(6*scale,18*scale):
                    at=(y*w+x)*4
                    data[at:at+3]=bytes([110,36,22])
    return data,w,h


class TabTarget(TestCase):
    def setUp(self):
        self.gui=Mock()
        self.gui.IsChild.return_value=self.gui.IsWindowVisible.return_value=True
        self.gui.IsWindowEnabled.return_value=True
        self.gui.GetParent.side_effect={11:12,12:13,13:14}.get
        self.gui.ClientToScreen.side_effect=lambda hwnd,p:(p[0]+300,p[1]+200)
        self.gui.GetWindowRect.return_value=(303,224,1197,767)
        self.gui.GetClientRect.return_value=(0,0,900,570)
        self.gui.WindowFromPoint.return_value=13
        proc=NS(GetWindowThreadProcessId=lambda hwnd:(100,1234))
        self.enterContext(patch.dict('sys.modules',win32gui=self.gui,win32process=proc))
        self.grid=NS(element_info=NS(handle=11),
                     rectangle=lambda:NS(left=303,right=1197,top=224,bottom=767))
        self.names={11:('gridcontrol1',''),12:('xtratabpage1',ui.LIST),13:('xtratabcontrol1','')}
        self.enterContext(patch.object(tabs,'metadata',side_effect=self.names.get))
        self.click=self.enterContext(patch.object(tabs,'press'))
        self.enterContext(patch.object(tabs,'capture',return_value=strip(1)[0]))

    def test_header_geometry(self):
        for scale in [1,2,3]:
            data,w,h=strip(scale)
            x,y=tabs.caption_centres(data,w,h)
            self.assertTrue(12*scale<x<82*scale and 102*scale<y<232*scale)
            self.assertIsNone(tabs.caption_centres(bytes(len(data)),w,h))

    def test_both_directions(self):
        self.assertTrue(tabs.change(10,self.grid,ui.LIST,1,Mock()))
        self.click.assert_called_once_with(13,165,12)
        self.names.update({11:('gridcontrol2',''),12:('xtratabpage2',ui.DATA)})
        self.assertTrue(tabs.change(10,self.grid,ui.DATA,2,Mock()))
        self.click.assert_called_with(13,45,12)

    def test_foreign_cover_wrong_panel_and_stop(self):
        self.gui.WindowFromPoint.return_value=14
        with self.assertRaisesRegex(ValueError,'가려졌'):tabs.change(10,self.grid,ui.LIST,1,Mock())
        self.gui.WindowFromPoint.return_value=13
        self.names[12]=('xtratabpage3','desktop')
        self.assertFalse(tabs.change(10,self.grid,ui.LIST,1,Mock()))
        self.names[12]=('xtratabpage1',ui.LIST)
        with self.assertRaises(ValueError):tabs.change(10,self.grid,ui.LIST,1,Mock(side_effect=[None,ValueError()]))
        self.click.assert_not_called()


class ReturnToList(TestCase):
    setUp=prior.NoTabItem.setUp
    elements=prior.NoTabItem.elements

    def test_start_on_general_and_return_after_axes(self):
        self.current=ui.DATA
        routes=[]
        def switch(hwnd,table,source,index,guard):
            self.assertEqual(source,self.current)
            routes.append(index)
            self.current=ui.DATA if index==1 else ui.LIST
            return True
        with patch.object(tabs,'change',side_effect=switch):
            c=ui.CertificateUI(lambda:False)
            for i in range(2):
                self.job,self.d=prior.fixtures.fixture(i+1)
                c.open(self.job,self.d)
                c.save(c.action())
            c.return_to_list()
        self.assertEqual(routes,[2,1,2,1,2])
        self.assertEqual(self.saves,[ui.DATA,ui.DATA])
        self.assertEqual(self.current,ui.LIST)

    def test_no_transition_no_save(self):
        self.current=ui.DATA
        c=ui.CertificateUI(lambda:False)
        with patch.object(tabs,'change',return_value=True),patch.object(ui.time,'monotonic',side_effect=[0,8]):
            with self.assertRaisesRegex(ValueError,'전환'):c.open(self.job,self.d)
        self.assertEqual(self.saves,[])
