"""Synthetic process pipes, inspection grids and tab changes."""
import base64,io,json,os,unittest
from types import SimpleNamespace as NS
from unittest.mock import Mock,patch
import lookup,certificate_ui as ui
import test_order_batch as fixtures
import test_batch42 as tabs


class Session(unittest.TestCase):
    def setUp(self):
        self.session=lookup.CertificateSession('TEST','',False,lambda:False)
        self.p=Mock(stdin=io.BytesIO(),stdout=io.BytesIO())
        self.p.poll.return_value=None
        self.launch=self.enterContext(patch('lookup.subprocess.Popen',return_value=self.p))
        self.enterContext(patch.dict(os.environ,SystemRoot='TEST'))

    def test_cancel(self):
        self.session.warm()
        self.assertEqual(self.p.stdin.getvalue(),b'')
        self.session.close(True)
        self.p.kill.assert_called_once()
        self.assertTrue(self.p.stdout.closed)

    def test_reuse(self):
        stream=[]
        for n in [1,2]:
            stream.extend([dict(kind='proof',ord='TEST',serial='A',item=n),dict(kind='end',id=n)])
        self.p.stdout=io.BytesIO(b''.join(json.dumps(x).encode()+b'\n' for x in stream))
        self.session.warm()
        with self.session as s:
            self.assertEqual([s.read('A')['A'][0]['item'] for _ in range(2)],[1,2])
            self.assertEqual(len(self.p.stdin.getvalue().splitlines()),3)
        self.launch.assert_called_once()
        self.assertEqual(lookup.SESSION_PS.count('$conn.Open()'),1)
        self.assertLess(len(base64.b64encode(lookup.SESSION_PS.encode('utf-16le'))),30000)
        self.assertIn(lookup.PROOF_SQL,lookup.SESSION_PS)
        self.assertNotRegex(lookup.PROOF_SQL,r'(?i)\b(UPDATE|INSERT|DELETE|MERGE)\b')

    def test_broken_or_stale_stream(self):
        for line in [None,b'{"kind":"end","id":0}',b'{"kind":"proof","ord":"TEST","serial":"B"}',b'bad']:
            s=lookup.CertificateSession('TEST','',False,lambda:False)
            s.proc=self.p
            s.lines.put(line)
            with self.assertRaises(ValueError):s.read('A')
        self.session.stop=lambda:True
        self.session.proc=self.p
        with self.assertRaisesRegex(ValueError,'중지'):self.session.read('A')


class Batch(unittest.TestCase):
    def test_reads_and_commits(self):
        f=fixtures.Batch()
        f.setUp()
        f.ui.read=Mock(wraps=f.ui.read)
        f.run_jobs()
        self.assertEqual([c.args[0].serial for c in f.ui.read.call_args_list],['SAMPLE-1']*3+['SAMPLE-2']*3)
        self.assertEqual(f.ui.saved,['SAMPLE-1','SAMPLE-2'])

    def test_modified_before_save(self):
        f=fixtures.Batch()
        f.setUp()
        f.ui.read=Mock(side_effect=[f.tasks[0][2],object()])
        with self.assertRaisesRegex(ValueError,'저장값이 변경'):f.run_jobs()
        self.assertFalse(f.ui.saved)

    def test_long_list_live_match(self):
        el=fixtures.Selector().el
        job,_=fixtures.fixture()
        table=NS(element_info=NS(element=1,automation_id='gridControl1'),
                 descendants=Mock(side_effect=AssertionError))
        cells=[]
        for n in range(1,191):
            cells.extend([el(f'품번 행 {n}',job.product),el(f'SERIAL_NO 행 {n}',job.serial if n==190 else f'TEST-{n}')])
        for cell in cells:cell.raw=cell
        reader=NS(list_cells=lambda _:cells)
        with patch('bridge.wrap_cell',side_effect=lambda obj:obj) as wrap:
            self.assertIs(ui.row_cells([table],job,reader)[1],cells[-1])
            self.assertEqual(wrap.call_count,2)
        table.descendants.assert_not_called()
        with patch('bridge.wrap_cell',side_effect=[el('SERIAL_NO 행 190','OTHER'),cells[-2]]):
            with self.assertRaises(ValueError):ui.row_cells([table],job,reader)
        cells[1].iface_value.CurrentValue=job.serial
        with self.assertRaises(ValueError):ui.row_cells([table],job,reader)

    def test_route_requires_each_switch(self):
        t=tabs.NoTabItem()
        self.addCleanup(t.doCleanups)
        t.setUp()
        t.current=ui.DATA
        c=ui.CertificateUI(lambda:False)
        def change(hwnd,table,source,index,guard):
            self.assertEqual(t.current,source)
            t.current=ui.LIST if source==ui.DATA else ui.DATA
            return True
        with patch.object(c,'page_action',return_value=None) as seek,patch('certificate_tabs.change',side_effect=change) as switch:
            for page in [ui.LIST,ui.DATA,ui.LIST,ui.DATA]:
                c.switch(page)
                self.assertEqual(t.current,page)
            self.assertEqual(switch.call_count,4)
            self.assertEqual(seek.call_count,2)
