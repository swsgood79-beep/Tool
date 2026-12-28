"""Synthetic B-only requests. No ERP connection."""
from dataclasses import replace
from types import SimpleNamespace as NS
import unittest
import inspection as ins, order_batch as batch, batch_editor
from test_order_batch import fixture, records, FakeUI


def only_b(n=1,code='PM-Y65-D'):
    j,_=fixture(n)
    parts=tuple(replace(p,code=code) if p.name=='SENSOR B' else p for p in j.parts if p.name!='SENSOR A')
    return replace(j,parts=parts,raw=parts)


class BatchSensor(unittest.TestCase):
    def setUp(self):
        self.c=ins.Choices(motor='미쯔비시',reducer=True)

    def draft(self,j):
        return ins.make(j,self.c,[],auto_sensor_b=True)

    def test_individual_still_requests_confirmation(self):
        j=only_b()
        self.assertEqual(self.draft(j).result[8],'외장포토')
        self.assertFalse(self.c.sensor_b)
        separate=ins.make(j,self.c,[])
        self.assertFalse(separate.result[8] or separate.notes[8])
        self.assertIn('승인 대기',separate.hints[8])

    def test_precedence(self):
        j=only_b()
        for name in ('SENSOR A','SENSOR'):
            part=replace(ins.rows_for(j,'센서 B')[0],name=name,code='RS-PRIMARY')
            d=self.draft(replace(j,parts=j.parts+(part,)))
            self.assertEqual((d.result[8],d.notes[8]),('내장표준','RS-PRIMARY'))
            self.assertNotIn('자동 승인',d.hints[8])

    def test_missing_or_ambiguous_is_held(self):
        j=only_b()
        b=ins.rows_for(j,'센서 B')[0]
        others=tuple(p for p in j.parts if p!=b)
        for sensors in [(),(replace(b,qty=0),),(replace(b,code=''),),(replace(b,request=''),),
                        (b,replace(b,code='OTHER')),(b,replace(b,request='SECOND'))]:
            d=self.draft(replace(j,parts=others+sensors))
            self.assertFalse(d.result[8] or d.notes[8])
            self.assertNotIn('자동 승인',d.hints[8])
            self.assertTrue(batch.prepare(d,batch.Record((),(),()),{2:'65',4:'7',7:'6'})[1])

    def test_existing_note_not_overwritten(self):
        j=only_b()
        d=self.draft(j)
        rows=records(j,d,True)
        rows[8]['note']='기존 메모'
        old=batch.record(j,{j.serial:rows},d.names)
        plan,errors=batch.prepare(d,old,{2:'65',4:'7',7:'6'})
        self.assertTrue(errors)
        self.assertEqual(plan.notes[8],'기존 메모')

    def test_recalculate_and_save(self):
        jobs=[only_b(1),only_b(2,'RS-TEST'),only_b(3)]
        ui=FakeUI()
        view=NS(jobs=jobs,plans={},app=NS(batch_choices={},order_drive={}),order=jobs[0].order,
                current=0,finished=set(),rule_data=[])
        for k,j in enumerate(jobs):
            d=self.draft(j)
            old=batch.record(j,{j.serial:records(j,d,True)},d.names)
            view.plans[k]=(d,old)
            ui.db[j.serial]=old
        batch_editor.change_drives(view,dict(motor='미쯔비시',reducer=True),True)
        tasks=[]
        for k,j in enumerate(jobs):
            d,old=view.plans[k]
            self.assertIn('자동 승인',d.hints[8])
            self.assertFalse(view.app.batch_choices[k].sensor_b)
            p,errors=batch.prepare(d,old,{2:'65',4:'7',7:'6'})
            self.assertFalse(errors,errors)
            tasks.append((j,p,old))
        batch.run(tasks,ui,ui.read,lambda:False,lambda *_:None)
        self.assertEqual(len(ui.saved),3)
        self.assertEqual([ui.db[j.serial].values[8][1:] for j in jobs],
                         [('외장포토','PM-Y65D'),('내장표준','RS-TEST'),('외장포토','PM-Y65D')])
