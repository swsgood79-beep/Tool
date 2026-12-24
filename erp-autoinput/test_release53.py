"""Redraw scenarios use in-memory fixtures, never an ERP connection."""
import random
import unittest
from unittest.mock import Mock
import engine, inspection, order_batch, sample_values
import test_batch42
from test_order_batch import FakeUI


class BatchRedraw(unittest.TestCase):
    def setUp(self):
        setup=test_batch42.Redraw()
        setup.setUp()
        v=self.view=setup.view
        v.current=0
        v.picked={0,3}
        v.replace_readings=True
        v.baseline={k:v.draft(0)[0].result[k] for k in order_batch.READINGS}
        v.entries={k:Mock() for k in v.baseline}
        for k,value in v.baseline.items():v.entries[k].get.return_value=value
        del v.dirty

    def test_pending_manual_input_only_protects_that_cell(self):
        v=self.view
        before=v.examples.copy()
        v.entries[2].get.return_value='66.25'
        v.redraw()
        self.assertEqual(v.draft(0)[0].result[2],'66.25')
        self.assertEqual(v.examples[0][2],before[0][2])
        for r in (4,7):self.assertNotEqual(v.examples[0][r],before[0][r])
        for r in (2,4,7):self.assertNotEqual(v.examples[3][r],before[3][r])
        self.assertIs(v.examples[2],before[2])
        self.assertIn('5칸 변경',v.details_note.config.call_args.kwargs['text'])

    def test_invalid_edit_only_skips_current(self):
        v=self.view
        old=v.examples.copy()
        v.entries[4].get.return_value='?'
        v.redraw()
        self.assertIs(v.examples[0],old[0])
        self.assertNotEqual(v.examples[3],old[3])
        v.show.assert_not_called()
        self.assertIn('입력 확인',v.status.config.call_args.kwargs['text'])

    def test_unchanged_direct_values(self):
        v=self.view
        v.picked={1}
        prev=v.examples.copy()
        v.redraw()
        self.assertEqual(v.examples,prev)
        self.assertIn('직접 입력',v.status.config.call_args.kwargs['text'])

    def test_actual_save_plan_uses_displayed_selection(self):
        v=self.view
        v.entries[2].get.return_value='66.25'
        v.redraw()
        ui=FakeUI()
        tasks=[]
        for i in (0,3):
            j=v.jobs[i]
            d,issues=v.draft(i)
            self.assertFalse(issues)
            ui.db[j.serial]=v.plans[i][1]
            tasks.append((j,d,ui.db[j.serial]))
        order_batch.run(tasks,ui,ui.read,lambda:False,lambda *_:None,approved=True)
        for j,d,old in tasks:
            for k in order_batch.READINGS:
                self.assertEqual(ui.db[j.serial].values[k][1],d.result[k])

    def test_every_supported_cell_changes_within_band(self):
        rng=random.Random(53)
        for j in inspection.demos()+inspection.br_demos():
            p=engine.parse_product(j.product)
            bands=sample_values.bands(p)
            prior=sample_values.draw(bands,rng=rng)
            for _ in range(40):
                fresh=sample_values.draw(bands,prior,rng,different_each=True)
                self.assertTrue(all(prior[k][0]!=fresh[k][0] for k in bands))
                sample_values.validate(p,{k:v[0] for k,v in fresh.items()})
                prior=fresh
