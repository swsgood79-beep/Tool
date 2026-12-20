"""Synthetic review cases. Do not connect to ERP."""
from dataclasses import replace
from types import SimpleNamespace as NS
import unittest
import batch_editor as editor
import order_batch as b
import inspection as ins
from test_order_batch import FakeUI,records


def example(n):
    j=ins.demos()[1]
    parts=tuple(replace(p,code='BNK1510-TEST') if p.name=='BALL SCREW' else p for p in j.parts)
    return replace(j,unit='T',key=f'T/D/N/{n}',seq='1',serial=f'SAMPLE-{n}',
                   product='AR070-PL1-1300-10N-N-V3',parts=parts)


def saved(j,d):
    data=records(j,d,True)
    data[14]['standard']='80'
    data[14]['note']='ERP'
    data[2]['standard']='75'
    data[4]['standard']='±20'
    return data


class Review(unittest.TestCase):
    def setUp(self):
        self.j=example(1)
        self.d=ins.make(self.j,ins.Choices(motor=editor.MITS,reducer=True),[])
        self.old=b.record(self.j,{self.j.serial:saved(self.j,self.d)},self.d.names)
        self.real={2:'67',4:'8'}
        self.speed=b.review(self.d,self.old,3,{1:'425'})
        self.keep=b.review(self.d,self.old,14,{1:'80'},True)
        self.edits={3:self.speed,14:self.keep}
    def test_missing_speed(self):
        self.assertIn('허용 범위',self.d.hints[3])
        self.assertEqual(self.d.result[3],'')
        for text in ('','0','-1','1e2','NaN','88 mm/s','1\n0'):
            with self.assertRaises(ValueError):b.review(self.d,self.old,3,{1:text})
        plan,errors=b.prepare(self.d,self.old,self.real,edits=self.edits)
        self.assertFalse(errors)
        self.assertEqual((plan.std[3],plan.result[3]),('425','425'))
        self.assertEqual((self.d.std[3],self.d.result[3]),('',''))
    def test_erp_keep_explicit(self):
        with self.assertRaises(ValueError):b.review(self.d,self.old,14,{})
        with self.assertRaises(ValueError):b.review(self.d,self.old,14,{0:'90'},True)
        with self.assertRaises(ValueError):b.review(self.d,self.old,14,{2:'new'},True)
        self.assertTrue(b.prepare(self.d,self.old,self.real,edits={3:self.speed})[1])
        p,issues=b.prepare(self.d,self.old,self.real,edits=self.edits)
        self.assertFalse(issues)
        self.assertEqual((p.std[14],p.result[14],p.notes[14]),('80','80','ERP'))
    def test_review_lapses_on_change(self):
        old=self.old
        for values in [('90','','ERP'),('80','','other')]:
            updated=replace(old,values=old.values[:14]+(values,)+old.values[15:])
            plan,issues=b.prepare(self.d,updated,self.real,edits=self.edits)
            self.assertTrue(issues)
            self.assertEqual(plan.std[14],values[0])
            self.assertEqual(plan.result[14],'70')
        self.d.std[14]='101'
        self.assertTrue(b.prepare(self.d,old,self.real,edits=self.edits)[1])
    def test_no_saved_overwrite(self):
        updated=replace(self.old,values=self.old.values[:3]+(('400','390','X'),)+self.old.values[4:])
        plan,errors=b.prepare(self.d,updated,self.real,edits=self.edits)
        self.assertTrue(errors)
        self.assertEqual((plan.std[3],plan.result[3],plan.notes[3]),('400','390','X'))
        with self.assertRaises(ValueError):b.review(self.d,updated,3,{1:'420'})
    def test_old_limit_independent_of_measurement(self):
        updated=replace(self.old,values=self.old.values[:3]+(('500','',''),)+self.old.values[4:])
        p,_=b.prepare(self.d,updated,self.real,edits={3:b.review(self.d,updated,3,{1:'415'})})
        self.assertEqual((p.std[3],p.result[3]),('500','415'))
    def test_mock_write(self):
        p,errors=b.prepare(self.d,self.old,self.real,edits=self.edits)
        self.assertFalse(errors)
        ui=FakeUI()
        ui.db[self.j.serial]=self.old
        b.run([(self.j,p,self.old)],ui,ui.read,lambda:False,lambda *a:None)
        self.assertEqual(ui.saved,[self.j.serial])
        self.assertEqual(ui.db[self.j.serial].values[14],('80','80','ERP'))
        self.assertEqual(ui.db[self.j.serial].values[3],('425','425',''))
    def test_order(self):
        jobs=[self.j,replace(example(2),product='AR070-PL1-1300-20N-N-V3'),example(3)]
        view=NS(current=1,jobs=jobs,order=self.j.order,rule_data=[],finished={2},
                plans={i:(ins.make(j,ins.Choices(),[]),self.old) for i,j in enumerate(jobs)},
                app=NS(batch_choices={0:ins.Choices(sensor_b=True)},order_drive={}))
        changes=editor.settings(editor.MITS,'',editor.NONE,'')
        self.assertEqual(editor.change_drives(view,changes,True),2)
        self.assertEqual([view.plans[i][0].std[12] for i in range(3)],['HG-KR13','HG-KR23',''])
        self.assertTrue(view.app.batch_choices[0].sensor_b)
        self.assertEqual(view.plans[1][0].result[13],'N/A')
        self.assertEqual(view.app.order_drive[True,self.j.order],changes)
        settings=editor.settings(editor.UNCHANGED,'',editor.MODEL,'Test-ABC')
        editor.change_drives(view,settings,False)
        self.assertEqual(view.plans[1][0].std[13],'TEST-ABC')
        self.assertEqual(view.plans[1][0].std[12],'HG-KR23')
        self.assertEqual(view.plans[0][0].std[13],'N/A')
        view.jobs[1]=replace(view.jobs[1],order='OTHER')
        with self.assertRaises(ValueError):editor.change_drives(view,changes,True)
    def test_settings(self):
        for m,r in ((editor.UNCHANGED,editor.UNCHANGED),(editor.MODEL,editor.NONE),(editor.NONE,editor.MODEL)):
            with self.assertRaises(ValueError):editor.settings(m,'',r,'')
    def test_short_table(self):
        j=ins.br_demos()[0]
        d=ins.make(j,ins.Choices(),[])
        old=b.Record(tuple(d.names[:10]+d.names[11:]),(('', '', ''),)*11+(('ABC','',''),)+(('', '', ''),)*3,tuple(range(15)))
        self.assertEqual(b.row_source(d,old,12)[2][0],'ABC')
        with self.assertRaises(ValueError):b.review(d,old,12,{0:'X'})
