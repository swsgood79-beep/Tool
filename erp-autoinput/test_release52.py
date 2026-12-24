"""Synthetic ERP rows and controls only."""
import unittest
from dataclasses import replace
from unittest.mock import patch
import batch_editor as editor
import inspection, order_batch as b, bridge
from test_order_batch import fixture, records, FakeUI
from test_app import Grid

class SelectedCells(unittest.TestCase):
    def setUp(self):
        self.j,base=fixture()
        self.data=records(self.j,base,True)
        for row in (12,13):
            self.data[row].update(standard='OLD'+str(row),measured='OLD',note='KEEP')
        self.ui=FakeUI()

    def stage(self,motor=editor.BLANK,gear=editor.UNCHANGED,edit=None):
        c=inspection.Choices(**editor.settings(motor,'DEMO-M',gear,'DEMO-R'))
        d=inspection.make(self.j,c,[])
        self.old=b.record(self.j,{self.j.serial:self.data},d.names)
        self.ui.db[self.j.serial]=self.old
        edits={}
        if edit:
            row,changes=edit
            edits[row]=b.review(d,self.old,row,changes,allow_existing=True)
        self.p,errors=b.prepare(d,self.old,{2:'66',4:'7',7:'6'},edits=edits)
        self.assertEqual(errors,[])

    def save(self,approved=True):
        b.run([(self.j,self.p,self.old)],self.ui,self.ui.read,lambda:False,lambda *_:None,approved=approved)
        return self.ui.db[self.j.serial].values

    def test_clear_only_motor(self):
        self.stage()
        values=self.save()
        self.assertEqual(values[12],('','','KEEP'))
        self.assertEqual(values[13],('OLD13','OLD','KEEP'))

    def test_model_and_blank(self):
        self.stage(editor.MODEL,editor.BLANK)
        values=self.save()
        self.assertEqual(values[12],('DEMO-M','OK','KEEP'))
        self.assertEqual(values[13],('','','KEEP'))

    def test_none_and_model(self):
        self.data[12]['measured']=''
        self.stage(editor.NONE,editor.MODEL)
        values=self.save()
        self.assertEqual(values[12],('N/A','N/A','KEEP'))
        self.assertEqual(values[13],('DEMO-R','OK','KEEP'))

    def test_blank_both_on_new_form(self):
        for row in (12,13):self.data[row].update(standard='',measured='')
        self.stage(editor.BLANK,editor.BLANK)
        self.assertEqual(self.save()[12:14],(('','','KEEP'),)*2)

    def test_must_approve(self):
        self.stage()
        with self.assertRaisesRegex(ValueError,'교체 확인'):self.save(False)
        self.assertFalse(self.ui.saved)

    def test_manual_replacements(self):
        self.data[3].update(standard='123',measured='111',note='old note')
        self.stage(edit=(3,{0:'400',1:'395',2:'new note'}))
        self.assertEqual(self.save()[3],('400','395','new note'))

    def test_direct_result_only(self):
        self.data[5].update(measured='X',note='old note')
        self.stage(edit=(5,{1:'Check'}))
        self.assertEqual(self.save()[5][1:],('Check','old note'))

    def test_change_after_preview_stops(self):
        self.stage()
        base=self.ui.open
        def opened(j,d):
            g=base(j,d)
            g.values[12,'기준치']='CHANGED'
            return g
        self.ui.open=opened
        with self.assertRaisesRegex(ValueError,'변경'):self.save()
        self.assertFalse(self.ui.saved)

    def test_screen_only_clear(self):
        self.data[12].update(standard='',measured='')
        self.stage()
        base=self.ui.open
        def opened(j,d):
            g=base(j,d)
            g.values[12,'기준치']='SCREEN'
            g.values[12,'측정값1']='OK'
            return g
        self.ui.open=opened
        self.assertEqual(self.save()[12],('','','KEEP'))

    def test_clear_rejected_by_erp(self):
        self.stage()
        base=self.ui.open
        def opened(j,d):
            g=base(j,d)
            write=g.set
            g.set=lambda r,k,val:write(r,k,val) if val else None
            return g
        self.ui.open=opened
        with self.assertRaisesRegex(ValueError,'입력 결과'):self.save()
        self.assertFalse(self.ui.saved)

    def test_already_complete(self):
        for row in self.data:
            if not row['measured']:row['measured']='1'
        self.stage()
        self.assertFalse(self.p.overwrite)
        self.assertFalse(self.p.blank_rows)
        self.assertEqual(self.save(),self.old.values)
        self.assertFalse(self.ui.saved)

    def test_single_checked(self):
        j,d=fixture()
        g=Grid()
        g.values={(12,'기준치'):'M',(12,'측정값1'):'NG',(13,'측정값1'):'KEEP'}
        bridge.write_cells(g,j,d.names,d.std,d.notes,lambda:False,
                           results=d.proposal({12:d.result[12]}),selected_rows=(12,))
        self.assertEqual(g.values[12,'기준치'],d.std[12])
        self.assertEqual(g.values[12,'측정값1'],'OK')
        self.assertEqual(g.values[13,'측정값1'],'KEEP')

    def test_short_br(self):
        j=inspection.br_demos()[0]
        d=inspection.make(j,inspection.Choices(motor_blank=True,reducer_blank=True),[])
        names=tuple(d.names[:10]+d.names[11:])
        old=b.Record(names,(('','',''),)*11+(('M','OK',''),('G','OK',''))+(('','',''),)*(len(names)-13),tuple(range(len(names))))
        p,_=b.prepare(d,old,{})
        self.assertFalse(any(p.std[12:14]+p.result[12:14]))
        self.assertEqual(b.row_source(d,old,12)[2][0],'M')
