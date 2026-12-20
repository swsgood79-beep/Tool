"""Rule-based results fill blank values without adding notes."""
import unittest
from dataclasses import replace
import bridge
import engine
import inspection
import sample_values as values
from test_app import Grid
import test_existing_header as fixture


class Selected(unittest.TestCase):
    def setUp(self):
        f=fixture.ExistingHeader()
        f.setUp()
        self.job=f.job
        self.grid=f.g
        self.d=inspection.make(self.job,inspection.Choices(),[])
        self.chosen={2:'74',4:'±82',7:'±8'}

    def send(self,**options):
        d=self.d
        return bridge.write_cells(self.grid,self.job,d.names,d.std,d.notes,lambda:False,
                                  results=d.result,assigned=self.chosen,**options)

    def test_only_three_holes(self):
        expected=self.chosen.copy()
        self.chosen={}
        self.send()
        previous=self.grid.values.copy()
        self.chosen=expected
        self.assertEqual(self.send()[0],3)
        for i,v in expected.items():
            self.assertEqual(self.grid.read(i,'측정값1'),v)
            self.assertFalse(self.grid.read(i,'비고'))
            self.assertFalse(self.d.notes[i] or self.d.result[i])
        self.assertTrue(all(self.grid.values[k]==v for k,v in previous.items()))
        self.assertEqual(self.send()[0],0)

    def test_existing_results_never_relabeled(self):
        self.grid.values[2,'측정값1']='73'
        self.grid.values[4,'측정값1']='±82'
        self.grid.values[4,'비고']='기존'
        self.send()
        self.assertFalse(self.grid.read(2,'비고'))
        self.assertEqual(self.grid.read(4,'비고'),'기존')
        self.assertEqual(self.grid.read(2,'측정값1'),'73')

    def test_invalid_and_overlapping(self):
        before=self.grid.values.copy()
        for proposed in ({2:'±73'},{4:'82'},{7:'±9'},{8:'PM-L25'}):
            self.chosen=proposed
            with self.assertRaises(ValueError):self.send()
            self.assertEqual(self.grid.values,before)
        self.chosen={2:'72'}
        self.d.result[2]='73'
        with self.assertRaisesRegex(ValueError,'중복'):self.send()
        self.assertEqual(self.grid.values,before)

    def test_deselected_or_manual(self):
        self.chosen={7:'±8'}
        self.d.result[2]='72.5'
        self.send()
        self.assertEqual(self.grid.read(2,'측정값1'),'72.5')
        self.assertFalse(self.grid.read(2,'비고'))
        self.assertFalse(self.grid.read(4,'비고') or self.grid.read(4,'측정값1'))

    def test_preserves_existing_note_when_value_is_empty(self):
        self.grid.values[4,'비고']='기존'
        self.send()
        self.assertEqual(self.grid.read(4,'비고'),'기존')
        self.assertEqual(self.grid.read(4,'측정값1'),self.chosen[4])

    def test_trial_only(self):
        self.assertEqual(self.send(first_only=True),(1,0))
        self.assertFalse(any(self.grid.read(i,'비고') or self.grid.read(i,'측정값1') for i in self.chosen))

    def test_all_models(self):
        for family,sizes in [('AR',inspection.SIZES),('BR',values.br_rules.BANDS)]:
            for size in sizes:
                for typ in ('S1','PL'):
                    self.job=replace(self.job,product=f'{family}{size:03}-{typ}-600-75B-R05-V3')
                    product=engine.parse_product(self.job.product)
                    self.d=inspection.make(self.job,inspection.Choices(),[])
                    self.grid=Grid()
                    self.chosen={i:v for i,(v,_) in values.draw(values.bands(product)).items()}
                    self.send()
                    for i in (2,4,7):
                        self.assertEqual(self.grid.read(i,'측정값1'),self.chosen.get(i,'N/A'))
                        self.assertFalse(self.grid.read(i,'비고'))

    def test_ignores_readonly_selection_notes(self):
        self.grid.writable=lambda i,col: (i,col)!=(7,'비고')
        self.send()
        self.assertFalse(self.grid.read(7,'비고'))
        self.assertEqual(self.grid.read(7,'측정값1'),self.chosen[7])
