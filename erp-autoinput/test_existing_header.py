"""Existing header and empty/mixed cells. All records are synthetic."""
from dataclasses import replace
import unittest
import bridge, inspection, lookup
from test_app import Grid

class ExistingHeader(unittest.TestCase):
    def setUp(self):
        common=dict(unit='T',ord='TEST',line='1',product=inspection.br_demos()[-1].product)
        order=dict(common,kind='job',serial='DEMO-001',otherSerial='DEMO-001',
                   registered='1',cmdDate='D',cmdNo='N',cmdSeq='1')
        parts=[dict(common,kind='part',reqDate='D',reqNo='A',reqSeq=str(n),
                    partName=name,partCode=code,qty='1',spec='') for n,(name,code) in enumerate([
                    ('SENSOR','PM-L25'),('SLIDE TABLE','TEST-V3#M'),('COUPLING','TEST-64C-19K6-22K6')])]
        self.job,=lookup.group([order,*parts],'TEST')
        self.d=inspection.make(self.job,inspection.Choices(motor='사급품 없음',reducer=True),[])
        self.g=Grid()
        self.g.values.update({(2,'기준치'):'80',(4,'기준치'):'±100'})
        self.assertTrue(self.job.registered)
    def fill(self):
        d=self.d
        vals=d.proposal({i:x for i,x in enumerate(d.result) if x})
        return bridge.write_cells(self.g,self.job,d.names,d.std,d.notes,lambda:False,vals)

    def test_header_and_blank_results(self):
        self.assertFalse(self.job.input_blocker())
        self.assertGreater(self.fill()[0],0)
        self.assertEqual(self.g.read(3,'측정값1'),'355')
        self.assertEqual(self.g.read(8,'비고'),'PM-L25')
        self.assertEqual(self.g.read(8,'측정값1'),'외장포토')
        for row in (2,4,7):self.assertEqual(self.g.read(row,'측정값1'),'')
        before=dict(self.g.values)
        self.assertEqual(self.fill()[0],0)
        self.assertEqual(self.g.values,before)

    def test_mixed(self):
        self.g.values.update({(3,'측정값1'):'0',(3,'기준치'):'350',(8,'비고'):'OLD',(8,'측정값1'):'내장표준'})
        before=dict(self.g.values)
        self.assertGreater(self.fill()[0],0)
        for k,v in before.items():self.assertEqual(self.g.values[k],v)
        self.assertEqual(self.g.read(9,'측정값1'),'비표준')

    def test_conflict_with_pending_measurement(self):
        self.g.values[8,'비고']='OTHER'
        before=dict(self.g.values)
        with self.assertRaisesRegex(ValueError,'9행 비고'):self.fill()
        self.assertEqual(self.g.values,before)

    def test_changed_during_entry(self):
        verify=self.g.verify
        def changed(job,items):
            verify(job,items)
            if (1,'기준치') in self.g.values:self.g.values[1,'측정값1']='OLD'
        self.g.verify=changed
        with self.assertRaisesRegex(ValueError,'값이 바뀌었습니다'):self.fill()
        self.assertEqual(self.g.read(1,'측정값1'),'OLD')

    def test_header_cannot_bypass_other_guards(self):
        j=self.job
        before=dict(self.g.values)
        for changes in [dict(conflict=True),dict(serial=''),dict(unit='TEST'),dict(key=''),dict(parts=())]:
            self.job=replace(j,**changes)
            with self.assertRaises(ValueError):self.fill()
        self.assertEqual(self.g.values,before)
