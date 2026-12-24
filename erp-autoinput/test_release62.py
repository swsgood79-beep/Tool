"""Regression coverage for exact legacy suffixes on simulated certificates only."""
import json,os,tempfile,unittest
from unittest.mock import patch
from dataclasses import replace
import order_batch as b
import sample_values as sv
import test_release54

class NoteCleanup(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        env=patch.dict(os.environ,LOCALAPPDATA=self.tmp.name)
        env.start()
        self.addCleanup(env.stop)
        f=self.f=test_release54.Correction()
        f.setUp()
        self.j=f.job
        rows=list(f.old.values)
        for i,note in ((2,sv.LEGACY_NOTE),(4,'메모 123 · '+sv.LEGACY_NOTE),(7,'실측 확인'),(8,'PM-Y65D')):
            rows[i]=(*rows[i][:2],note)
        self.old=f.ui.db[f.job.serial]=replace(f.old,values=tuple(rows))

    def plan(self,selected=None):
        d,issues=b.correction_plan(self.f.d,self.old,{},selected=selected)
        self.assertFalse(issues)
        return b.clean_notes(d,self.old)

    def send(self,d,**kwargs):
        u=self.f.ui
        b.run([(self.j,d,self.old)],u,u.read,lambda:False,lambda *_:None,approved=True,review_notes=True,**kwargs)

    def test_cleanup_only(self):
        p=self.plan()
        self.assertEqual(set(b.old_labels(p,self.old)),{2,4})
        self.send(p)
        self.assertEqual(self.f.writes,[(2,'비고',''),(4,'비고','메모 123')])
        after=self.f.ui.db[self.j.serial]
        self.assertEqual([a[:2] for a in after.values],[a[:2] for a in self.old.values])
        self.assertEqual(after.values[8][2],'PM-Y65D')
        self.assertEqual(self.f.ui.saved,[self.j.serial])
        self.assertEqual(b.prior_unmeasured([self.j]),{(0,r,self.old.values[r][1]) for r in [2,4]})
        self.assertFalse(b.prior_unmeasured([replace(self.j,serial='other')]))
        self.assertEqual(json.loads(b.note_file(self.j).read_text(encoding='utf8'))['rows'][1]['previous'][2],self.old.values[4][2])
        self.old=after
        self.assertFalse(self.plan().corrections)

    def test_generated_numbers_and_old_memo(self):
        self.send(self.plan({2:'67',4:'±6',7:'±7'}))
        rows=self.f.ui.db[self.j.serial].values
        self.assertEqual(rows[2][1:],('67',''))
        self.assertEqual(rows[4][1:],('±6','메모 123'))
        self.assertEqual(rows[7][1:],('±7','실측 확인'))
        self.assertEqual(b.prior_unmeasured([self.j]),{(0,2,'67'),(0,4,'±6'),(0,7,'±7')})

    def test_require_authorization_and_unchanged_proposal(self):
        p=self.plan()
        with self.assertRaises(ValueError):self.f.execute(p)
        p.notes[4]=''
        with self.assertRaises(ValueError):self.send(p)
        self.assertFalse(self.f.writes)

    def test_preserve_unrelated(self):
        for note in ['규칙 선정','미실측',sv.LEGACY_NOTE+' 담당자 메모','담당자 '+sv.LEGACY_NOTE,'PM-Y65D']:
            self.assertEqual(sv.visible_note(2,note),note)
        self.assertEqual(sv.visible_note(8,sv.LEGACY_NOTE),sv.LEGACY_NOTE)

    def test_no_changes_if_backup_fails(self):
        with patch('order_batch.os.fsync',side_effect=OSError),self.assertRaisesRegex(ValueError,'보관'):
            self.send(self.plan())
        self.assertFalse(self.f.writes or self.f.ui.saved)

    def test_stale_note_stops(self):
        p=self.plan()
        rows=list(self.old.values)
        rows[2]=(*rows[2][:2],'new')
        self.f.ui.db[self.j.serial]=replace(self.old,values=tuple(rows))
        with self.assertRaisesRegex(ValueError,'변경'):self.send(p)
        self.assertFalse(self.f.writes or self.f.ui.saved)

    def test_partial(self):
        rows=list(self.old.values)
        rows[2]=('75','',sv.LEGACY_NOTE)
        rows[3]=('250','250','')
        self.old=self.f.ui.db[self.j.serial]=replace(self.old,values=tuple(rows))
        p,_=b.prepare(self.f.d,self.old,{2:'66'})
        p=b.clean_notes(p,self.old)
        self.send(p)
        self.assertEqual(self.f.ui.db[self.j.serial].values[2],('75','66',''))
