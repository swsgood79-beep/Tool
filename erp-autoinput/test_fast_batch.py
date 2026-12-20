"""Synthetic two-table run, edited values are never sent twice."""
import unittest
import bridge,inspection
import test_existing_header as jobs
import test_grid_commit as editor
from test_inspection_screen import control

class FastBatch(unittest.TestCase):
    def setUp(self):
        sim=editor.IgnoredActions()
        sim.setUp()
        self.addCleanup(sim.doCleanups)
        sim.case.editor.iface_value.CurrentValue=''
        self.case=sim.case
        self.p=p=sim.pair
        f=jobs.ExistingHeader()
        f.setUp()
        self.job=f.job
        p.controls[1:3]=[control(self.job.product),control(self.job.serial)]
        p.values.update({(2,2):'80',(4,2):'±100'})
        self.calls=[]
        def query(control_type=None):
            self.calls.append(control_type)
            return [x for x in p.controls if not control_type or x.element_info.control_type==control_type]
        p.grid.win.descendants=query

    def fill(self,progress=None,**readings):
        d=inspection.make(self.job,inspection.Choices(**readings),[])
        vals=d.proposal({i:x for i,x in enumerate(d.result) if x})
        return bridge.write_cells(self.p.grid,self.job,d.names,d.std,d.notes,lambda:False,vals,progress)

    def test_batch_and_resume(self):
        self.assertEqual(self.fill(),(17,2))
        self.assertEqual(self.calls.count(None),2)
        self.assertEqual(self.calls.count('Table'),17)
        first=self.p.grid.first_send
        previous=self.p.values.copy()
        for row in (2,4,7,12,13):self.assertNotIn((row,4),previous)
        self.assertEqual(self.fill(noise='73',accuracy='81',parallel='7'),(3,19))
        self.assertGreater(self.p.grid.first_send,first)
        self.assertEqual([self.p.values[i,4] for i in (2,4,7)],['73','±81','±7'])
        self.assertTrue(all(self.p.values[k]==v for k,v in previous.items()))
        self.assertEqual(self.p.other_values,self.p.before)
        self.assertEqual(len(self.case.writes),20)

    def test_serial_changed(self):
        def progress(n,total):
            if n==1:self.p.controls[2].window_text=lambda:'OTHER'
        with self.assertRaisesRegex(ValueError,'시리얼'):self.fill(progress)
        self.assertEqual(len(self.case.writes),1)

    def test_row_changed(self):
        def progress(n,total):
            if n==1:self.p.values[1,1]='OTHER'
        with self.assertRaisesRegex(ValueError,'항목'):self.fill(progress)
        self.assertEqual(len(self.case.writes),1)

    def test_moved_column(self):
        def progress(n,total):
            if n==1:self.p.primary.data[1,2].window_text=lambda:'비고 행 1'
        with self.assertRaisesRegex(ValueError,'열이 변경'):self.fill(progress)
        self.assertEqual(len(self.case.writes),1)

    def test_change_detected_in_final_read(self):
        def progress(n,total):
            if n==total:del self.p.values[0,4]
        with self.assertRaisesRegex(ValueError,'최종 확인'):self.fill(progress)
        self.assertEqual(len(self.case.writes),17)

    def test_confirmed_preview_exact_and_wait_budget(self):
        d=inspection.make(self.job,inspection.Choices(),[])
        values=[d.preview_value(i) for i in (2,4,7)]
        self.assertEqual(values,['74','±82','±8'])
        bridge.time.sleep.reset_mock()
        self.assertEqual(self.fill(noise=values[0],accuracy=values[1],parallel=values[2]),(20,2))
        self.assertEqual([self.p.values[i,4] for i in (2,4,7)],values)
        self.assertEqual(self.calls.count(None),2)
        self.assertLess(sum(c.args[0] for c in bridge.time.sleep.call_args_list),.5)
        self.assertEqual(self.p.values[4,2],'±100')
        self.assertEqual(self.p.other_values,self.p.before)

    def test_existing_measurement_preserved(self):
        self.p.values[2,4]='72.5'
        self.assertEqual(self.fill(noise='74',accuracy='82',parallel='±8'),(19,3))
        self.assertEqual(self.p.values[2,4],'72.5')
        self.assertNotIn((2,4),self.case.writes)
