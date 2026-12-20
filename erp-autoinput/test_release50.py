"""Synthetic speed estimates and reviewed replacements. No live ERP connection."""
from dataclasses import replace
import unittest
from unittest.mock import Mock,patch
import inspection,order_batch as b,bridge
import test_order_batch as fixtures
import test_uia_batch as ui
from test_speed47 import axis,plan

class Speed(unittest.TestCase):
    def test_no_motor_and_longer_stroke(self):
        for motor in ('40B','99N','75N','XX'):
            for stroke,v in ((300,'250'),(800,'247'),(1000,'167'),(1400,'91')):
                j=axis(f'AR160-S1-{stroke}-{motor}-L-V3','BNK2005')
                d=plan(j)
                self.assertEqual((d.std[3],d.result[3]),(v,v))
                self.assertIn(f'{stroke} mm',d.hints[3])
                self.assertTrue(d.alternative_speed)
    def test_no_screw_row_and_mismatch(self):
        j=axis('AR160-S1-300-40B-L-V3','BNK2010')
        self.assertFalse(plan(j).result[3])
        parts=tuple(p for p in j.parts if p.name!='BALL SCREW')
        self.assertEqual(plan(replace(j,parts=parts)).result[3],'250')
        self.assertFalse(plan(replace(j,parts=(),raw=())).result[3])
    def test_same_part_two_serials(self):
        tasks=[]
        fake=fixtures.FakeUI()
        for n in (1,2):
            j=axis('AR160-S1-300-40B-L-V3','BNK2005',n)
            d=plan(j)
            rows=fixtures.records(j,d,True)
            rows[3]['standard']=''
            old=b.record(j,{j.serial:rows},d.names)
            draft,errors=b.prepare(d,old,{2:'67',4:'7',7:'6'},replace_readings=True)
            self.assertFalse(errors)
            fake.db[j.serial]=old
            tasks.append((j,draft,old))
        b.run(tasks,fake,fake.read,lambda:False,lambda *_:None,approved=True)
        self.assertEqual([fake.db[k].values[3] for k in fake.saved],[('250','250','')]*2)

class Replacement(unittest.TestCase):
    def setUp(self):
        self.j,self.d=fixtures.fixture()
        self.ui=fixtures.FakeUI()
        self.rows=fixtures.records(self.j,self.d,True)
        self.actual={2:'66',4:'7',7:'6'}
        self.open=self.ui.open
    def stage(self,enabled=True,examples=None):
        j=self.j
        self.old=b.record(j,{j.serial:self.rows},self.d.names)
        self.plan,issues=b.prepare(self.d,self.old,self.actual,examples,replace_readings=enabled)
        self.assertFalse(issues)
        self.ui.db[j.serial]=self.old
    def run_one(self,approved=True):
        b.run([(self.j,self.plan,self.old)],self.ui,self.ui.read,lambda:False,lambda *_:None,approved=approved)
    def test_only_numeric_results(self):
        for r,v in [(2,'65'),(4,'±8'),(7,'±8'),(3,'123')]:self.rows[r]['measured']=v
        self.stage()
        self.run_one()
        self.assertEqual(self.ui.saved,[self.j.serial])
        stored=self.ui.db[self.j.serial].values
        self.assertEqual([stored[i][1] for i in (2,4,7,3)],['66','±7','±6','123'])
        for i,row in enumerate(self.old.values):
            self.assertEqual((stored[i][0],stored[i][2]),(row[0],row[2]))
    def test_stable_screen_only(self):
        self.stage()
        def opened(j,d):
            g=self.open(j,d)
            g.values[7,'측정값1']='±8'
            return g
        self.ui.open=opened
        self.run_one()
        self.assertEqual(self.ui.db[self.j.serial].values[7][1],'±6')
    def test_numeric_change_during_screen_check(self):
        self.stage()
        def opened(j,d):
            g=self.open(j,d)
            def verify(*args):
                g.values[7,'측정값1']='±8' if (7,'측정값1') not in g.values or not g.values[7,'측정값1'] else '±7'
            g.verify=verify
            return g
        self.ui.open=opened
        with self.assertRaisesRegex(ValueError,'교체 대상'):self.run_one()
        self.assertFalse(self.ui.saved)

    def test_no_silent_write(self):
        self.rows[7]['measured']='±8'
        self.stage()
        with self.assertRaisesRegex(ValueError,'교체 확인'):self.run_one(False)
        self.assertFalse(self.ui.saved)
    def test_newer_value_blocks(self):
        self.rows[7]['measured']='±8'
        self.stage()
        def changed(j,d):
            g=self.open(j,d)
            g.values[7,'측정값1']='±9'
            return g
        self.ui.open=changed
        with self.assertRaisesRegex(ValueError,'변경'):self.run_one()
        self.assertFalse(self.ui.saved)
    def test_off_and_already_complete(self):
        self.rows[7]['measured']='±8'
        self.stage(False)
        self.assertEqual(self.plan.result[7],'±8')
        self.run_one()
        self.assertEqual(self.ui.db[self.j.serial].values[7][1],'±8')
        p,_=b.prepare(self.d,self.ui.db[self.j.serial],self.actual,replace_readings=True)
        self.assertFalse(p.replace_readings)
        self.assertEqual(p.result[7],'±8')
    def test_invalid_and_blank_never_clear(self):
        self.rows[7]['measured']='±8'
        self.actual.pop(7)
        self.stage()
        self.assertEqual(self.plan.result[7],'±8')
        self.rows[7]['measured']='N/A'
        self.stage()
        self.assertEqual(self.plan.result[7],'N/A')
    def test_measurement_reviewed_selection(self):
        self.rows[7]['measured']='±8'
        self.actual.pop(7)
        self.stage(examples={7:('±6','sample')})
        self.assertEqual(self.plan.assigned[7],'±6')
        self.run_one()
        self.assertEqual(self.ui.db[self.j.serial].values[7][1],'±6')
    def test_wrong_field(self):
        self.stage()
        def opened(j,d):
            g=self.open(j,d)
            g.values[3,'측정값1']='1111'
            return g
        self.ui.open=opened
        with self.assertRaisesRegex(ValueError,'불일치'):self.run_one()
        self.assertFalse(self.ui.saved)
    def test_changed_after_plan(self):
        self.rows[7]['measured']='±8'
        self.stage()
        def opened(j,d):
            g=self.open(j,d)
            old=g.set
            def change(*args):
                old(*args)
                g.values[7,'측정값1']='±9'
            g.set=change
            return g
        self.ui.open=opened
        with self.assertRaisesRegex(ValueError,'바뀌'):self.run_one()
        self.assertFalse(self.ui.saved)

class Editor(unittest.TestCase):
    def test_in_place(self):
        sim=ui.Batch()
        sim.setUp()
        self.addCleanup(sim.doCleanups)
        f=sim.f
        d=inspection.make(f.job,inspection.Choices(parallel='6'),[])
        f.p.values[7,4]='±8'
        f.case.focus=f.p.primary.data[0,1]
        cell=f.p.primary.data[7,4]
        action=cell.pattern.DoDefaultAction
        def begin():
            action()
            if f.case.focus is f.case.editor:f.case.editor.iface_value.CurrentValue='±8'
        cell.pattern.DoDefaultAction=begin
        bridge.write_cells(sim.g,f.job,d.names,d.std,d.notes,lambda:False,results=d.result,
            precheck=lambda:{},final_check=Mock(),replacements={(7,'측정값1'):'±8'})
        self.assertEqual(f.p.values[7,4],'±6')
        self.assertEqual(f.case.writes.count((7,4)),1)
        self.assertEqual(f.p.other_values,f.p.before)
