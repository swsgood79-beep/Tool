"""Synthetic tests for multi-axis editing and list/edit routing."""
from dataclasses import replace
from types import SimpleNamespace as NS
import unittest
import batch_editor as e
import certificate_ui as ui
import inspection as ins
import order_batch as b
from test_batch_editor import example, saved
import test_order_batch as fixtures


class SharedSpeed(unittest.TestCase):
    def setUp(self):
        jobs=[example(i) for i in range(12)]
        self.view=NS(jobs=jobs,plans={},finished={9},edits={})
        for i,j in enumerate(jobs):
            d=ins.make(j,ins.Choices(),[])
            rows=saved(j,d)
            if i==1:rows[3]['note']='kept'
            if i==2:rows[3]['measured']='560'
            if i==3:rows[3]['standard']='600'
            old=b.record(j,{j.serial:rows},d.names)
            self.view.plans[i]=(d,old)
        self.view.edits[4]={3:b.review(*self.view.plans[4],3,{1:'320'})}
        for i,suffix in enumerate(('#B','#M',''),5):
            j=jobs[i]
            jobs[i]=replace(j,product=j.product+suffix if suffix else j.product[:-1]+'2')
        jobs[8]=replace(jobs[8],order='OTHER')
        jobs[10]=replace(jobs[10],unit='OTHER')
        del self.view.plans[11]

    def test_product_scope_and_independent_sources(self):
        v=self.view
        self.assertEqual(e.speed_peers(v,0),([1,3],4))
        staged=e.copy_speed(v,0,[1,3],'425','450')
        self.assertEqual(staged[1][3].changes,('450','425',None))
        self.assertEqual(staged[1][3].source[2][2],'kept')
        self.assertEqual(staged[3][3].changes,(None,'425',None))
        self.assertTrue(staged[1][3].shared)
        self.assertEqual(set(v.edits),{4})
        v.edits.update(staged)
        self.assertEqual(e.copy_speed(v,0,[1,3],'430',None)[1][3].changes,('430','430',None))
        self.assertEqual(v.edits[4][3].changes[1],'320')

    def test_reject_changed_or_invalid_set(self):
        v=self.view
        for speed in ('','0','-1','100 m/s'):
            with self.assertRaises(ValueError):e.copy_speed(v,0,[1,3],speed,None)
        v.finished.add(1)
        with self.assertRaises(ValueError):e.copy_speed(v,0,[1,3],'425',None)
        self.assertEqual(set(v.edits),{4})


class TabDetection(unittest.TestCase):
    def table(self,*labels,auto='',visible=True):
        cells=[fixtures.Selector().el(x) for x in labels]
        return NS(is_visible=lambda:visible,descendants=lambda:cells,element_info=NS(automation_id=auto,element=None))

    def page(self,*tables):
        return ui.visible_page(NS(descendants=lambda control_type:tables if control_type=='Table' else []))

    def test_page_without_selection_bit(self):
        items=self.table('품번 행 0','SERIAL_NO 행 0')
        data=self.table('항목명','기준치','측정값1','비고')
        report=self.table('항목명','기준치','측정값1','비고',auto='gridControl3')
        self.assertEqual(self.page(items,report),ui.LIST)
        self.assertEqual(self.page(data,report),ui.DATA)
        self.assertEqual(self.page(self.table('항목명','기준치','측정값','비고',auto='gridControl2')),ui.DATA)
        self.assertIsNone(self.page(self.table('품번'),self.table('SERIAL_NO'),report))
        self.assertIsNone(self.page(self.table('품번','SERIAL_NO',visible=False)))
        with self.assertRaises(ValueError):self.page(items,data)
        with self.assertRaises(ValueError):self.page(items,items)
        self.assertEqual(ui.table_page(items,NS(children=lambda *_:[])),ui.LIST)
