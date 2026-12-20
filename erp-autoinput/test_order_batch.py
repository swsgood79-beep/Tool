import unittest
from unittest.mock import patch
from types import SimpleNamespace as NS
from dataclasses import replace
import json
import inspection,lookup
import order_batch as b
import certificate_ui as ui
import batch_ui
from test_app import Grid
from test_connection import response

def fixture(n=1):
    j=replace(inspection.demos()[0],unit='T',key=f'T/D/N/{n}',serial=f'SAMPLE-{n}',seq='1')
    d=inspection.make(j,inspection.Choices(motor='미쯔비시',reducer=True),[])
    return j,d

def records(j,d,blank=False):
    return [dict(unit=j.unit,cmdDate='D',cmdNo='N',cmdSeq=j.key.split('/')[-1],product=j.product,
            ord=j.order,line=j.seq,serial=j.serial,otherSerial=j.serial,kind='proof',
            sheet='FORM',code=str(i),item=name,standard=d.std[i],measured='' if blank else d.result[i],
            note=d.notes[i]) for i,name in enumerate(d.names)]

class FakeUI:
    def __init__(self):
        self.opened=[]
        self.saved=[]
        self.db={}
        self.bad=False
        self.interrupted=False
    def open(self,j,d):
        self.job=j
        self.plan=d
        self.opened.append(j.serial)
        g=self.grid=Grid()
        g.values={}
        g.row_map=None
        g.item_names=d.names
        for i,row in enumerate(self.db[j.serial].values):
            for k,v in enumerate(row):g.values[i,b.FIELDS[k]]=v
        return g
    def action(self):return self.job.serial
    def save(self,serial):
        assert serial==self.job.serial
        self.saved.append(serial)
        if self.interrupted:raise RuntimeError('lost response')
        values=b.snapshot(self.grid,self.plan)
        if self.bad:values=values[:-1]+(('', '', ''),)
        self.db[serial]=replace(self.db[serial],values=values)
    def read(self,j,d):return self.db[j.serial]

class Batch(unittest.TestCase):
    def setUp(self):
        self.ui=FakeUI()
        self.tasks=[]
        self.events=[]
        for n in (1,2):
            j,d=fixture(n)
            old=b.record(j,{j.serial:records(j,d,True)},d.names)
            p,err=b.prepare(d,old,{2:str(65+n),4:'5',7:'6'})
            self.assertEqual(err,[])
            self.tasks.append((j,p,old))
            self.ui.db[j.serial]=old

    def run_jobs(self,stop=lambda:False,probe=False):
        b.run(self.tasks,self.ui,self.ui.read,stop,lambda j,msg:self.events.append((j.serial,msg)),probe)

    def test_order(self):
        self.run_jobs()
        self.assertEqual(self.ui.saved,['SAMPLE-1','SAMPLE-2'])
        self.assertEqual(self.ui.db['SAMPLE-2'].values[2][1],'67')
        self.assertLess(self.events.index(('SAMPLE-1','저장 확인 완료')),self.events.index(('SAMPLE-2','저장 내역 대조')))
        self.run_jobs()
        self.assertEqual(len(self.ui.saved),2)
    def test_esc(self):
        with self.assertRaises(ValueError):self.run_jobs(lambda:bool(self.ui.saved))
        self.assertEqual(len(self.ui.opened),1)
        self.run_jobs()
        self.assertEqual(len(self.ui.saved),2)
    def test_partial(self):
        self.ui.bad=True
        with patch('order_batch.time.sleep'),self.assertRaisesRegex(ValueError,'결과 불일치'):self.run_jobs()
        self.assertEqual(len(self.ui.saved),1)
        self.assertEqual(len(self.ui.opened),1)
    def test_uncertain_submit(self):
        self.ui.interrupted=True
        with self.assertRaises(RuntimeError):self.run_jobs()
        self.assertEqual(self.ui.saved,['SAMPLE-1'])
    def test_probe(self):
        self.run_jobs(probe=True)
        self.assertEqual(self.ui.opened,['SAMPLE-1'])
        self.assertFalse(self.ui.saved)
        self.assertFalse(any(v for (r,c),v in self.ui.grid.values.items() if c=='측정값1'))
    def test_ambiguous(self):
        self.tasks[1]=self.tasks[0]
        with self.assertRaisesRegex(ValueError,'중복'):self.run_jobs()
        self.assertFalse(self.ui.opened)
    def test_changed_db(self):
        j,d,old=self.tasks[0]
        vals=list(old.values)
        vals[2]=('75','68','')
        self.ui.db[j.serial]=replace(old,values=tuple(vals))
        with self.assertRaisesRegex(ValueError,'변경'):self.run_jobs()
        self.assertFalse(self.ui.opened)
    def test_stop_on_foreign_input(self):
        orig=self.ui.open
        def foreign(j,d):
            g=orig(j,d)
            g.values[2,'측정값1']='123'
            return g
        self.ui.open=foreign
        with self.assertRaisesRegex(ValueError,'불일치'):self.run_jobs()
        self.assertFalse(self.ui.saved)
    def test_existing(self):
        j,d,old=self.tasks[0]
        vals=list(old.values)
        vals[2]=('75','68','')
        prior=replace(old,values=tuple(vals))
        p,issues=b.prepare(d,prior,{2:'60'})
        self.assertFalse(issues)
        self.assertEqual(p.result[2],'68')
        self.assertEqual(p.std[2],'75')
    def test_readings(self):
        j,d=fixture()
        old=self.tasks[0][2]
        self.assertTrue(b.prepare(d,old,{})[1])
        self.assertTrue(b.prepare(d,old,{2:'OK',4:'4',7:'3'})[1])
        self.assertEqual(b.prepare(d,old,{2:'65',4:'4',7:'3'})[0].result[4],'±4')
    def test_paste(self):
        rows=batch_ui.pasted('시리얼\t소음\t반복\t평행\ns1\t68\t6\t7\n',{'S1':{2,4,7}})
        self.assertEqual(rows,{'S1':{2:'68',4:'±6',7:'±7'}})
        for text in ['A\t6\t2\t3','S1\t2\t3\t4\ns1\t3\t5\t6','S1\t2\t3','S1\t6\t2\t5']:
            with self.assertRaises(ValueError):batch_ui.pasted(text,{'S1':{2,4}})
    def test_lookup(self):
        j,d=fixture()
        rs=records(j,d)
        with patch.dict('os.environ',SystemRoot='TEST'),patch('lookup._run',return_value=response(0,*rs)):
            data=lookup.certificates(j.order,'',False,j.serial)
        self.assertEqual(b.record(j,data,d.names).names,tuple(d.names))
        for col in ('ord','cmdSeq','serial','unit','product','otherSerial','item'):
            with self.assertRaises(ValueError):b.record(j,{j.serial:[dict(rs[0],**{col:'bad'})]+rs[1:]},d.names)
        self.assertNotRegex(lookup.PROOF_SQL.upper(),r'\b(UPDATE|DELETE|INSERT|MERGE|EXEC)\b')
        self.assertLess(len(lookup.PROOF_PS)*8/3,30000)

class OrderSelections(unittest.TestCase):
    def setUp(self):
        self.j,self.d=fixture()
        self.old=b.record(self.j,{self.j.serial:records(self.j,self.d,True)},self.d.names)
        self.examples={2:('67','range'),4:('±8','range'),7:('±6','range')}

    def test_same_candidates_and_confirmed_save(self):
        p,errors=b.prepare(self.d,self.old,{},self.examples)
        self.assertFalse(errors)
        self.assertEqual(p.assigned,{2:'67',4:'±8',7:'±6'})
        self.assertEqual(self.d.result[2],'')
        mock=FakeUI()
        mock.db[self.j.serial]=self.old
        args=([(self.j,p,self.old)],mock,mock.read,lambda:False,lambda *a:None)
        with self.assertRaisesRegex(ValueError,'선정값 사용 확인'):b.run(*args)
        self.assertEqual(mock.opened,[])
        b.run(*args,approved=True)
        self.assertEqual(mock.saved,[self.j.serial])
        for i,v in p.assigned.items():self.assertEqual(mock.db[self.j.serial].values[i][1],v)

    def test_existing_actual_and_na_win(self):
        vals=list(self.old.values)
        vals[2]=('75','68','')
        self.d.result[7]='N/A'
        p,errors=b.prepare(self.d,replace(self.old,values=tuple(vals)),{4:'5.5'},self.examples)
        self.assertEqual([p.result[r] for r in b.READINGS],['68','±5.5','N/A'])
        self.assertFalse(p.assigned)
        self.assertFalse(errors)

    def test_invalid_actual_stays_blocked(self):
        p,errors=b.prepare(self.d,self.old,{2:'bad'},self.examples)
        self.assertTrue(errors)
        self.assertNotIn(2,p.assigned)

    def test_changed_selection_rejected(self):
        p,_=b.prepare(self.d,self.old,{},self.examples)
        p.result[4]='±7'
        mock=FakeUI()
        with self.assertRaisesRegex(ValueError,'검토한 선정값'):
            b.run([(self.j,p,self.old)],mock,mock.read,lambda:False,lambda *a:None,approved=True)
        self.assertFalse(mock.opened)

    def test_numeric_sort(self):
        serials=['A12','a3','A1','A2']
        self.assertEqual(sorted(serials,key=batch_ui.natural_key),['A1','A2','a3','A12'])
        products=['AR120-S1-1000','AR120-S1-200','AR90-S1-150']
        self.assertEqual(sorted(products,key=batch_ui.natural_key),list(reversed(products)))

class Selector(unittest.TestCase):
    def el(self,name,v='',kind='DataItem',auto=''):
        return NS(window_text=lambda:name,is_enabled=lambda:True,is_visible=lambda:True,
                  element_info=NS(control_type=kind,automation_id=auto),iface_value=NS(CurrentValue=v))
    def test_row(self):
        j,_=fixture()
        el=self.el('SERIAL_NO 행 3',j.serial)
        table=[self.el('품번 행 3',j.product),self.el('품번 행 2',j.product),self.el('SERIAL_NO 행 2',j.serial+'0'),el]
        t=NS(descendants=lambda:table)
        self.assertIs(ui.find_row([t],j),el)
        with self.assertRaises(ValueError):ui.find_row([t,t],j)
        table.pop(0)
        with self.assertRaises(ValueError):ui.find_row([t],j)
    def test_button(self):
        save=self.el('저장[F3]',kind='Button',auto='tsbUpdate')
        self.assertIs(ui.save_button([self.el('다른 이름으로 저장'),save]),save)
        with self.assertRaises(ValueError):ui.save_button([save,save])
        with self.assertRaises(ValueError):ui.save_button([self.el('저장 취소')])
    def test_preview_labels(self):
        j,_=fixture()
        labels=[self.el(j.product,kind='Text',auto='labelCnt_PN'),
                self.el(j.serial,kind='Text',auto='labelCnt_SN')]
        w=NS(descendants=lambda **kw:labels)
        self.assertTrue(ui.preview_matches(w,j))
        labels.append(self.el('WRONG',kind='Text',auto='labelCnt_SN'))
        self.assertFalse(ui.preview_matches(w,j))
