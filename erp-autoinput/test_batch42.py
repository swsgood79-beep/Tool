"""Synthetic batch cases. No live ERP or input devices."""
import unittest
from types import SimpleNamespace as NS
from unittest.mock import Mock,patch
import batch_ui,engine,order_batch as batch,sample_values
import certificate_ui as ui
import test_order_batch as fixtures


class Redraw(unittest.TestCase):
    def setUp(self):
        v=self.view=object.__new__(batch_ui.Dialog)
        v.app=NS(busy=False)
        v.jobs=[]
        v.plans={}
        v.examples={}
        v.edits={}
        v.actual={0:{2:'65.5'},1:{2:'69',4:'6',7:'7'}}
        v.current=2
        v.picked={0,1,3,4,5}
        v.finished={4}
        v.status=Mock()
        v.details_note=Mock()
        v.show=Mock()
        v.refresh=Mock()
        v.display_rows=lambda:[5,1,0,4,2,3]
        v.dirty=lambda i:False
        for i in range(6):
            j,d=fixtures.fixture(i)
            v.jobs.append(j)
            if i==5:continue
            rows=fixtures.records(j,d,True)
            if i==0:rows[4]['measured']='±7'
            v.plans[i]=(d,batch.record(j,{j.serial:rows},d.names))
            v.examples[i]=sample_values.draw(sample_values.bands(engine.parse_product(j.product)))
        self.original=v.examples.copy()

    def test_scope_and_existing_measurements(self):
        v=self.view
        v.redraw()
        self.assertEqual(v.picked,{0,1,3,4,5})
        self.assertEqual([c.args[0] for c in v.refresh.call_args_list],[0,3])
        v.show.assert_not_called()
        for i in (1,2,4):self.assertIs(self.original[i],v.examples[i])
        for i in (0,3):self.assertNotEqual(self.original[i],v.examples[i])
        self.assertEqual(v.examples[0][2],self.original[0][2])
        self.assertEqual(v.examples[0][4],self.original[0][4])
        plan,_=v.draft(0)
        self.assertEqual((plan.result[2],plan.result[4]),('65.5','±7'))
        self.assertEqual(set(plan.assigned),{7})

    def test_empty_busy_and_unapplied(self):
        v=self.view
        v.picked.clear()
        v.redraw()
        v.picked={2}
        v.app.busy=True
        v.redraw()
        v.app.busy=False
        v.capture=Mock(side_effect=ValueError('입력 확인'))
        v.dirty=lambda i:True
        v.redraw()
        self.assertEqual(v.examples,self.original)
        v.refresh.assert_not_called()
        v.dirty=lambda i:False
        v.redraw()
        v.show.assert_called_once()
        v.refresh.assert_called_once_with(2)


class NoTabItem(unittest.TestCase):
    def setUp(self):
        self.el=fixtures.Selector().el
        self.job,self.d=fixtures.fixture()
        self.current=ui.LIST
        self.form=ui.FORM
        self.controls=[]
        self.saves=[]
        self.grid=NS(same_foreground=lambda:True,win=NS(descendants=self.elements))
        self.enterContext(patch('bridge.activate_erp',return_value=1))
        self.enterContext(patch('bridge.PrimeGrid',return_value=self.grid))
        self.enterContext(patch('certificate_ui.PreviewGrid'))

    def elements(self,control_type=None):
        if control_type is None:return [self.el(self.form,kind='TabItem'),*self.controls]
        if control_type=='Table':
            if self.current==ui.LIST:
                cells=[self.el('품번 (행 1)',self.job.product),self.el('SERIAL_NO, 1행',self.job.serial)]
            else:cells=[self.el(x+' 행 1') for x in ('항목명','기준치','측정값1','비고')]
            return [NS(is_visible=lambda:True,descendants=lambda:cells)]
        if control_type=='Text':
            return [self.el(self.job.product,kind='Text',auto='labelCnt_PN'),
                    self.el(self.job.serial,kind='Text',auto='labelCnt_SN')]
        if control_type=='Button':
            b=self.el('저장',kind='Button',auto='tsbUpdate')
            b.iface_invoke=NS(Invoke=lambda:self.saves.append(self.current))
            return [b]
        return []

    def test_no_inner_tab_and_form_guard(self):
        c=ui.CertificateUI(lambda:False)
        self.assertTrue(c.active(ui.LIST))
        self.assertIsNone(c.page_action(ui.DATA))
        self.form='다른 화면'
        with self.assertRaisesRegex(ValueError,ui.FORM):ui.CertificateUI(lambda:False)

    def test_custom_page_actions_without_tabitems(self):
        for name in (ui.LIST,ui.DATA):
            item=self.el(name,kind='Custom')
            item.iface_invoke=NS(Invoke=lambda n=name:setattr(self,'current',n))
            self.controls.append(item)
        c=ui.CertificateUI(lambda:False)
        c.open(self.job,self.d)
        self.assertEqual(self.current,ui.DATA)
        command=c.action()
        c.switch(ui.LIST)
        with self.assertRaises(ValueError):c.save(command)
        self.assertEqual(self.saves,[])
        c.open(self.job,self.d)
        c.save(c.action())
        self.assertEqual(self.saves,[ui.DATA])

    def test_unidentified_tab_stops_without_saving(self):
        c=ui.CertificateUI(lambda:False)
        with patch('certificate_tabs.change',return_value=False):
            with self.assertRaisesRegex(ValueError,'위치'):c.open(self.job,self.d)
        self.assertEqual(self.saves,[])
