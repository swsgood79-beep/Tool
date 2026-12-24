"""Single-record drive clearing on synthetic ERP grids."""
import unittest

import bridge, inspection
from test_app import Grid
from test_order_batch import fixture


class IndividualBlanks(unittest.TestCase):
    def setUp(self):
        self.j,_=fixture()
        self.d=inspection.make(self.j,inspection.Choices(motor_blank=True,reducer_blank=True),[])
        self.g=Grid()
        for i in (12,13):
            self.g.values.update({(i,'기준치'):f'M{i}',(i,'측정값1'):'OK',(i,'비고'):'KEEP'})
        self.original=dict(self.g.values)

    def write(self,*rows,**opts):
        return bridge.write_cells(self.g,self.j,self.d.names,self.d.std,self.d.notes,
                                  lambda:False,clear_rows=rows,**opts)[0]

    def test_one_only_and_repeat(self):
        for r in (12,13):
            self.g.values=dict(self.original)
            self.assertEqual(self.write(r),2)
            expected=dict(self.original)
            expected[r,'기준치']=expected[r,'측정값1']=''
            self.assertEqual(self.g.values,expected)
            self.assertEqual(self.write(r),0)

    def test_mixed_existing_and_empty(self):
        self.g.values[12,'기준치']=''
        self.g.values[13,'측정값1']=''
        self.assertEqual(self.write(12,13),2)
        for r in (12,13):
            self.assertEqual(self.g.read(r,'비고'),'KEEP')
            self.assertFalse(self.g.read(r,'기준치') or self.g.read(r,'측정값1'))

    def test_nothing_cleared_by_default_or_trial(self):
        self.write()
        self.write(results=self.d.proposal({0:'N/A'}),first_only=True)
        for k,v in self.original.items():self.assertEqual(self.g.values[k],v)

    def test_mixed_normal_and_blank(self):
        self.d=inspection.make(self.j,inspection.Choices(motor="사급품 없음",reducer_blank=True),[])
        self.write(13,results=self.d.proposal({12:'N/A'}),selected_rows=(12,))
        for key in ('기준치','측정값1'):
            self.assertEqual(self.g.values[12,key],'N/A')
            self.assertEqual(self.g.values[13,key],'')
        for i in (12,13):self.assertEqual(self.g.values[i,'비고'],'KEEP')

    def test_invalid_rows_and_conflicts(self):
        for rows,params in [((5,),{}),((12,),dict(first_only=True)),((13,),dict(selected_rows=(13,)))]:
            with self.assertRaises(ValueError):self.write(*rows,**params)
        self.d.std[12]='NEW'
        with self.assertRaises(ValueError):self.write(12)
        self.assertEqual(self.g.values,self.original)

    def test_not_writable_or_ignored(self):
        self.g.writable=lambda r,c:c!='측정값1'
        with self.assertRaises(ValueError):self.write(12)
        self.assertEqual(self.g.values,self.original)
        self.g.writable=lambda *args:True
        self.g.set=lambda *args:None
        with self.assertRaises(ValueError):self.write(12)

    def test_change_after_read(self):
        def moved(*args):
            self.g.values[13,'기준치']='OTHER'
        self.g.verify_target=moved
        with self.assertRaisesRegex(ValueError,'바뀌'):self.write(13)
        self.assertEqual(self.g.values[13,'기준치'],'OTHER')
