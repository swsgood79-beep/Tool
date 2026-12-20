"""In-memory WinForms navigation. No keyboard, ERP or external processes."""
import unittest,threading
from unittest.mock import Mock,patch
from types import SimpleNamespace as NS
import certificate_ui as ui
from test_order_batch import fixture
import test_order_batch as fixtures

class NavigationCases(unittest.TestCase):
    def setUp(self):
        self.job,self.d=fixture(1)
        self.page=ui.LIST
        self.el=fixtures.Selector().el
        self.serial=self.el('SN',kind='Text',auto='labelCnt_SN')
        self.serial.window_text=lambda:self.visible
        self.visible='NONE'
        self.product=self.el(self.job.product,kind='Text',auto='labelCnt_PN')
        self.form=self.el(ui.FORM,kind='TabItem')
        self.cells=[]
        self.select=Mock()
        for k in range(1,191):
            sn=self.el(f'SERIAL_NO 행 {k}',f'SAMPLE-{k}')
            sn.iface_selection_item=NS(Select=self.select)
            pn=self.el(f'품번 행 {k}',self.job.product)
            for el in (sn,pn):el.raw=el
            self.cells.extend((sn,pn))
        self.list=self.el('',kind='Table',auto='gridControl1')
        self.data=self.el('',kind='Table',auto='gridControl2')
        for k,t in enumerate((self.list,self.data),1):
            t.element_info.handle=10+k
            t.element_info.element=k
            t.is_visible=lambda k=k:self.page==(ui.LIST if k==1 else ui.DATA)
        self.save=Mock()
        self.button=self.el('저장',kind='Button',auto='tsbUpdate')
        self.button.iface_invoke=NS(Invoke=self.save)
        self.root=NS(element_info=NS(element=1),descendants=self.elements)
        self.scan=Mock(side_effect=lambda *_:[self.form,self.list,self.data,self.serial,self.product])
        self.read=Mock(side_effect=lambda *_:self.cells)
        reader=NS(navigation=self.scan,list_cells=self.read,headers=lambda n:
                  ['품번','SERIAL_NO'] if n==1 else ['항목명','기준치','측정값1','비고'])
        self.grid=NS(hWnd=1,hwnd=1,owner=(42,55),win=self.root,reader=reader,same_foreground=lambda:True)
        self.enterContext(patch('screen_reader.windows',return_value=([],0)))
        self.enterContext(patch('bridge.automatic_target',return_value=1))
        self.enterContext(patch('bridge.activate_erp',return_value=1))
        self.enterContext(patch('bridge.PrimeGrid',return_value=self.grid))
        self.enterContext(patch('certificate_ui.PreviewGrid'))
        self.enterContext(patch('bridge.wrap_cell',side_effect=lambda x:x))
        self.enterContext(patch('certificate_ui.child_layout',side_effect=lambda h:
            frozenset({(11,1) if self.page==ui.LIST else (12,1)})))
        self.enterContext(patch('certificate_ui.time.monotonic',side_effect=range(0,500,10)))
        self.focus=self.enterContext(patch('cell_grid.legacy',return_value=Mock(CurrentRole=0x1d)))
        self.change=self.enterContext(patch('certificate_tabs.change',side_effect=self.toggle))
        self.click=self.enterContext(patch('certificate_ui.click_serial',side_effect=self.move))

    def elements(self,control_type=None):
        if control_type=='Text':return [self.serial,self.product]
        if control_type=='Button':return [self.button]
        if control_type=='Table':return [self.list,self.data]
        if control_type=='DataGrid':return []
        if control_type=='TabItem':return []
        return [self.form]

    def toggle(self,h,t,source,index,guard):
        self.assertEqual(source,self.page)
        guard()
        self.page=ui.DATA if self.page==ui.LIST else ui.LIST
        return True

    def move(self,h,t,s,p,j,g):
        g()
        ui.same_cells(s,p,j)
        self.visible=s.iface_value.CurrentValue

    def test_190_rows_three_serials(self):
        holder=[]
        ui.prepare_navigation(holder,threading.Event())
        self.assertEqual(len(holder),1)
        self.assertEqual((self.click.call_count,self.save.call_count,self.change.call_count),(0,0,0))
        c=ui.CertificateUI(lambda:False,holder)
        for i in (190,42,1):
            self.job,self.d=fixture(i)
            c.open(self.job,self.d)
            self.assertEqual(self.visible,self.job.serial)
            c.save(c.action())
        c.return_to_list()
        self.assertEqual(self.page,ui.LIST)
        self.assertEqual((self.scan.call_count,self.read.call_count),(2,1))
        self.assertEqual((self.click.call_count,self.save.call_count,self.change.call_count),(3,3,6))
        self.assertEqual(self.select.call_count,1)
        self.assertEqual(self.focus.return_value.Select.call_count,1)

    def test_cancel_before_preparation(self):
        cancel=threading.Event()
        cancel.set()
        ui.prepare_navigation([],cancel)
        self.scan.assert_not_called()
        self.read.assert_not_called()

    def test_stale_index_refresh(self):
        c=ui.CertificateUI(lambda:False)
        c.lookup_row(self.job)
        a,b=self.cells[0],self.cells[2]
        a.iface_value.CurrentValue,b.iface_value.CurrentValue='SAMPLE-2','SAMPLE-1'
        self.assertIs(c.lookup_row(self.job)[1],b)
        self.assertEqual(self.read.call_count,2)
        self.save.assert_not_called()

    def test_duplicate_refused(self):
        self.cells[2].iface_value.CurrentValue=self.job.serial
        c=ui.CertificateUI(lambda:False)
        with self.assertRaises(ValueError):c.open(self.job,self.d)
        self.click.assert_not_called()
        self.save.assert_not_called()

    def test_stale_report_prevents_save(self):
        c=ui.CertificateUI(lambda:False)
        c.open(self.job,self.d)
        command=c.action()
        self.visible='OTHER'
        with self.assertRaisesRegex(ValueError,'시리얼'):c.save(command)
        self.save.assert_not_called()

    def test_stale_click_not_repeated(self):
        c=ui.CertificateUI(lambda:False)
        c.open(self.job,self.d)
        self.click.side_effect=None
        with self.assertRaisesRegex(ValueError,'불일치'):c.open(*fixture(2))
        self.assertEqual(self.click.call_count,2)
        self.save.assert_not_called()

    def test_recreated_grid_uses_new_controls(self):
        c=ui.CertificateUI(lambda:False)
        c.lookup_row(self.job)
        self.list.element_info.handle=21
        with patch('certificate_ui.child_layout',return_value=frozenset({(21,1)})):
            self.list=self.el('',kind='Table',auto='gridControl1')
            self.list.element_info.handle=21
            self.list.element_info.element=1
            c.lookup_row(self.job)
        self.assertEqual(self.read.call_count,2)
        self.assertEqual(self.scan.call_count,2)

    def test_lazy_scroll_and_new_report(self):
        c=ui.CertificateUI(lambda:False)
        sn=self.cells[-2]
        active=[]
        sn.is_visible=lambda:bool(active)
        sn.iface_scroll_item=NS(ScrollIntoView=lambda:active.append(1))
        c.open(*fixture(190))
        self.assertEqual(active,[1])
        self.assertEqual(self.visible,'SAMPLE-190')
        self.assertEqual(self.read.call_count,1)

    def test_readonly_warmup_discarded_on_window_change(self):
        holder=[]
        ui.prepare_navigation(holder,threading.Event())
        self.grid.owner=(42,99)
        c=ui.CertificateUI(lambda:False,holder)
        self.assertIsNot(c.win,holder[0][1])
        self.save.assert_not_called()
        self.click.assert_not_called()

    def test_guard_prevents_input_and_save_on_escape(self):
        stopped=[]
        c=ui.CertificateUI(lambda:bool(stopped))
        stopped.append(True)
        with self.assertRaisesRegex(ValueError,'중지'):c.open(self.job,self.d)
        self.click.assert_not_called()
        self.save.assert_not_called()


class SaveCases(unittest.TestCase):
    def test_prefetch_has_one_matching_request(self):
        import io,lookup
        s=lookup.CertificateSession('TEST','',False,lambda:False)
        s.proc=NS(stdin=io.BytesIO())
        s.begin_read('ONE')
        with self.assertRaises(ValueError):s.begin_read('TWO')
        with self.assertRaises(ValueError):s.read('TWO')
        s.lines.put(b'{"kind":"end","id":1}')
        self.assertEqual(s.read('ONE'),{'ONE':[]})
        self.assertEqual(len(s.proc.stdin.getvalue().splitlines()),1)

    def test_fresh_bulk_read_two_grids(self):
        import test_uia_batch,order_batch as batch
        t=test_uia_batch.Batch()
        t.setUp()
        self.addCleanup(t.doCleanups)
        job=t.f.job
        g=t.g
        import inspection
        d=inspection.make(job,inspection.Choices(),[])
        g.verify(job,d.names)
        t.f.p.values[3,4]='987'
        t.f.p.other_values[3,4]='OTHER'
        with patch('certificate_ui.preview_matches',return_value=True):
            rows=ui.PreviewGrid.final_cells(g,job,d.names,batch.FIELDS)
            self.assertIsNotNone(rows)
            self.assertEqual(rows[3][1],'987')
            self.assertEqual(rows,batch.snapshot(g,d))
            t.f.p.values[3,1]='OTHER'
            with self.assertRaisesRegex(ValueError,'검사 항목'):ui.PreviewGrid.final_cells(g,job,d.names,batch.FIELDS)

    def test_final_read_once_and_save_order(self):
        import order_batch as b
        f=fixtures.Batch()
        f.setUp()
        log=[]
        def opened(j,d):
            g=fixtures.FakeUI.open(f.ui,j,d)
            g.fast_batch=True
            g.verify_target=Mock()
            g.verify=Mock()
            def final(*args):
                log.append('screen')
                return b.snapshot(g,d)
            g.final_cells=final
            return g
        f.ui.open=opened
        def read(j,d):
            log.append('read')
            return f.ui.read(j,d)
        def submit(serial):
            log.append('save')
            fixtures.FakeUI.save(f.ui,serial)
        f.ui.save=submit
        with patch('order_batch.time.sleep',side_effect=AssertionError):
            b.run(f.tasks[:1],f.ui,read,lambda:False,lambda *_:None,begin_read=lambda s:log.append('request'))
        self.assertEqual(log,['read','request','screen','read','save','read'])
        self.assertEqual(f.ui.grid.verify.call_count,1)
        self.assertEqual(len(f.ui.saved),1)

    def test_changed_final_value_blocks_save(self):
        import order_batch as b
        f=fixtures.Batch()
        f.setUp()
        def request(serial):
            f.ui.grid.values[0,'측정값1']='changed'
        with self.assertRaisesRegex(ValueError,'불일치'):
            b.run(f.tasks,f.ui,f.ui.read,lambda:False,lambda *_:None,begin_read=request)
        self.assertFalse(f.ui.saved)
