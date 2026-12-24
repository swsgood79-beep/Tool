"""Completed reports can be revised, selected and saved again using synthetic grids."""
import unittest
import test_release54
import order_batch as b
import sample_values,inspection,engine
from dataclasses import replace

class Completed(unittest.TestCase):
    def setUp(self):
        self.f=test_release54.Correction()
        self.f.setUp()
        self.d,self.old=self.f.d,self.f.old
        self.bands=sample_values.bands(engine.parse_product(self.f.job.product))

    def choose(self,old):
        prev={r:(old.values[r][1],'') for r in self.bands}
        return {k:v[0] for k,v in sample_values.draw(self.bands,prev,different_each=True).items()}

    def test_round_trip_twice(self):
        proof=[]
        for n in (1,2):
            old=proof[-1] if proof else self.old
            selected=self.choose(old)
            p,issues=b.correction_plan(self.d,old,{},selected=selected)
            self.assertFalse(issues)
            self.assertEqual(p.assigned,selected)
            b.run([(self.f.job,p,old)],self.f.ui,self.f.ui.read,lambda:False,lambda *_:None,
                  approved=True,on_saved=lambda j,record:proof.append(record))
            self.assertEqual(len(proof),n)
            for k,v in selected.items():
                self.assertNotEqual(old.values[k][1],v)
                self.assertEqual(proof[-1].values[k][1],v)
                self.assertEqual(proof[-1].values[k][2],old.values[k][2])
                self.assertNotIn((k,'비고'),p.overwrite)
        self.assertEqual(len(self.f.ui.saved),2)

    def test_drive_and_item(self):
        d=inspection.make(self.f.job,inspection.Choices(motor_blank=True,reducer_model='SAMPLE-1'),[])
        edits={r:b.review(d,self.old,r,changes,allow_existing=True)
               for r,changes in [(3,{0:'410',1:'400'}),(5,{1:'Check2',2:'TEST'})]}
        p,issues=b.correction_plan(d,self.old,{},edits=edits,drives=(12,13))
        self.assertFalse(issues)
        self.f.execute(p)
        saved=self.f.ui.db[self.f.job.serial].values
        self.assertEqual(saved[3],('410','400',''))
        self.assertEqual(saved[12],('','','KEEP'))
        self.assertEqual(saved[13],('SAMPLE-1','OK',''))
        self.assertEqual(saved[5][1:],('Check2','TEST'))
        self.assertEqual(saved[2],self.old.values[2])

    def test_mixed_manual_selected_preserves_notes(self):
        rows=list(self.old.values)
        rows[4]=('±20','±7','PREVIOUS')
        old=self.f.old=replace(self.old,values=tuple(rows))
        self.f.ui.db[self.f.job.serial]=old
        p,issues=b.correction_plan(self.d,old,{2:'66.4'},selected=self.choose(old))
        self.assertFalse(issues)
        self.assertNotIn(2,p.assigned)
        self.f.execute(p)
        saved=self.f.ui.db[self.f.job.serial].values
        self.assertEqual(saved[2],('75','66.4',''))
        self.assertEqual(saved[4][2],'PREVIOUS')

    def test_existing_remark_never_rewritten_by_reading_change(self):
        rows=list(self.old.values)
        rows[2]=('75','64','기존 · 규칙 선정(미실측)')
        rows[8]=(*rows[8][:2],'PM-Y65D')
        old=self.f.old=replace(self.old,values=tuple(rows))
        self.f.ui.db[self.f.job.serial]=old
        p,issues=b.correction_plan(self.d,old,{2:'66.4'},selected=self.choose(old))
        self.assertFalse(issues)
        self.f.execute(p)
        saved=self.f.ui.db[self.f.job.serial].values
        self.assertEqual(saved[2][1],'66.4')
        self.assertEqual([v[2] for v in saved],[v[2] for v in old.values])
        self.assertTrue(all(k==1 for r,k,_,_ in p.corrections))

    def test_unapproved_draw_and_modified_target(self):
        p,issues=b.correction_plan(self.d,self.old,{},selected=self.choose(self.old))
        self.assertFalse(issues)
        with self.assertRaises(ValueError):self.f.execute(p,False)
        p.notes[4]='UNEXPECTED'
        with self.assertRaises(ValueError):self.f.execute(p)
        self.assertFalse(self.f.ui.opened)

    def test_redraw_does_not_apply_inherited_defaults(self):
        d=inspection.make(self.f.job,inspection.Choices(motor_blank=True,reducer_blank=True),[])
        p,issues=b.correction_plan(d,self.old,{},selected=self.choose(self.old))
        self.assertFalse(issues)
        self.assertEqual(p.std[12],self.old.values[12][0])
        self.assertFalse(p.blank_rows)

    def test_repeated_redraw_avoids_stored_and_visible_numbers(self):
        for high,expected in [(8,'±8'),(7,'±6')]:
            ranges={4:((6,high),6,'±','㎛')}
            fresh=sample_values.draw(ranges,{4:('±7','')},different_each=True,stored={4:'±6'})
            self.assertEqual(fresh[4][0],expected)
