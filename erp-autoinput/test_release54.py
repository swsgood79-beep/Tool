"""Direct corrections start from a saved snapshot and change only the specified fields."""
import unittest
from dataclasses import replace
import order_batch as b
from test_order_batch import fixture,records,FakeUI

class Correction(unittest.TestCase):
    def setUp(self):
        j,d=fixture()
        self.job,self.d=j,d
        items=records(j,d)
        for r,value in ((2,'68'),(4,'±7'),(7,'±6')):
            items[r]['measured']=value
        items[12].update(standard='M-OLD',measured='OK',note='KEEP')
        items[3]['standard']=''
        items[2]['standard']='75'
        items[4]['standard']='±20'
        items[7]['standard']='±10'
        self.old=b.record(j,{j.serial:items},d.names)
        self.assertTrue(self.old.complete())
        self.ui=FakeUI()
        self.ui.db[j.serial]=self.old
        self.base=self.ui.open
        self.writes=[]
        def opened(*args):
            grid=self.base(*args)
            write=grid.set
            def track(*item):
                self.writes.append(item)
                write(*item)
            grid.set=track
            return grid
        self.ui.open=opened

    def execute(self,p,approved=True):
        b.run([(self.job,p,self.old)],self.ui,self.ui.read,lambda:False,lambda *_:None,approved=approved)

    def test_only_direct_changes(self):
        d=replace(self.d,blank_rows={12},assigned={7:'±8'})
        p,issues=b.correction_plan(d,self.old,{2:'67.5',4:'8',7:'6'})
        self.assertFalse(issues)
        self.assertFalse(p.assigned or p.blank_rows or p.replace_readings)
        self.assertEqual(p.corrections,((2,1,'68','67.5'),(4,1,'±7','±8')))
        self.execute(p)
        self.assertEqual(self.writes,[(2,'측정값1','67.5'),(4,'측정값1','±8')])
        self.assertEqual(self.ui.saved,[self.job.serial])
        for r,values in enumerate(self.ui.db[self.job.serial].values):
            before=self.old.values[r]
            self.assertEqual(values,(before[0],{2:'67.5',4:'±8'}.get(r,before[1]),before[2]))

    def test_locked_by_default_and_noop(self):
        p,errors=b.correction_plan(self.d,self.old,{4:'7'})
        self.assertFalse(errors or p.corrections)
        self.execute(p)
        p,_=b.prepare(self.d,self.old,{2:'55'},replace_readings=True)
        self.execute(p)
        self.assertFalse(self.ui.opened or self.ui.saved)

    def test_approval_required(self):
        p,_=b.correction_plan(self.d,self.old,{2:'63'})
        with self.assertRaisesRegex(ValueError,'확인'):self.execute(p,False)
        self.assertFalse(self.ui.opened)

    def test_reject_changed_draft_and_generated_readings(self):
        for key in ('model','other','generated','changed'):
            p,_=b.correction_plan(self.d,self.old,{2:'64'})
            if key=='model':p.std[12]='NEW'
            if key=='other':p.result[7]='±7'
            if key=='generated':p.assigned[2]='64'
            if key=='changed':p.result[2]='65'
            with self.assertRaises(ValueError):self.execute(p)
        self.assertFalse(self.ui.opened)

    def test_non_readings_blank_and_limit(self):
        for changes in ({2:''},{4:'invalid'},{12:'123'},{2:'999'}):
            p,issues=b.correction_plan(self.d,self.old,changes)
            self.assertTrue(issues)
            if p.corrections:
                with self.assertRaises(ValueError):self.execute(p)
        self.assertFalse(self.ui.opened)

    def test_na_preserved(self):
        values=list(self.old.values)
        values[7]=('','N/A','')
        old=replace(self.old,values=tuple(values))
        p,issues=b.correction_plan(self.d,old,{7:'8'})
        self.assertTrue(issues)
        self.assertEqual(p.result[7],'N/A')

    def test_changed_erp_blocks_save(self):
        p,_=b.correction_plan(self.d,self.old,{2:'64'})
        values=list(self.old.values)
        values[2]=('75','67','')
        self.ui.db[self.job.serial]=replace(self.old,values=tuple(values))
        with self.assertRaisesRegex(ValueError,'변경'):self.execute(p)
        self.assertFalse(self.ui.opened)

    def test_changed_live_empty_standard_blocks(self):
        p,_=b.correction_plan(self.d,self.old,{2:'64'})
        def dirty(*args):
            g=self.base(*args)
            g.values[3,'기준치']='222'
            return g
        self.ui.open=dirty
        with self.assertRaisesRegex(ValueError,'다릅니다'):self.execute(p)
        self.assertFalse(self.ui.saved)
