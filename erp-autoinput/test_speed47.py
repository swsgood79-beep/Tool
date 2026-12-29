"""Synthetic AR dimensions. Exercise both individual and batch proposals."""
import unittest
from dataclasses import replace
import engine,inspection as ins,order_batch as batch
from test_order_batch import fixture,records,FakeUI

def axis(product,code,n=1):
    j=fixture(n)[0]
    parts=tuple(replace(p,code=code) if p.name=='BALL SCREW' else p for p in j.parts)
    return replace(j,product=product,parts=parts,raw=parts)

def plan(j):
    return ins.make(j,ins.Choices(motor='미쯔비시',reducer=True),[])

def example_jobs():
    return [axis('AR070-S1-350-20N-H-V3','BNK1520',1),
            axis('AR070-S1-120-10N-N-V3','BNK1510',2)]

class Speed(unittest.TestCase):
    def test_both_views_and_dispatch(self):
        ui=FakeUI()
        tasks=[]
        for j,value,model in zip(example_jobs(),['1000','500'],['HG-KR23','HG-KR13']):
            d=plan(j)
            self.assertEqual((d.std[3],d.result[3],d.std[12]),(value,value,model))
            self.assertEqual(d.alternative_speed, value=='1000')
            rows=records(j,d,True)
            rows[3]['standard']=''
            old=batch.record(j,{j.serial:rows},d.names)
            p,errors=batch.prepare(d,old,{2:'65',4:'7',7:'6'})
            self.assertFalse(errors)
            self.assertEqual((p.std[3],p.result[3]),(value,value))
            ui.db[j.serial]=old
            tasks.append((j,p,old))
        batch.run(tasks,ui,ui.read,lambda:False,lambda *_:None)
        self.assertEqual(len(ui.saved),2)
        for s,v in zip(ui.saved,['1000','500']):
            self.assertEqual(ui.db[s].values[3],(v,v,''))

    def test_same_frame_any_motor_and_lower_breakpoint(self):
        for lead,expected in [(10,['500','492','388']),(20,['1000','984','775'])]:
            marker='N' if lead==10 else 'H'
            for stroke,value in zip([699,750,800],expected):
                j=axis(f'AR090-S1-{stroke}-75N-{marker}-V3',f'BNK15{lead}')
                d=plan(j)
                self.assertEqual(d.result[3],value)
                self.assertIn('동일 크기',d.hints[3])
                self.assertEqual(d.std[12],'HG-KR73')

    def test_no_guess_on_disagreement(self):
        for product,code in [('AR070-S1-750-20N-H-V3','BNK1520'),
                             ('AR230-S1-400-40N-H-V3','BNK2020')]:
            d=plan(axis(product,code))
            self.assertFalse(d.result[3] or d.std[3])
            self.assertIn('불일치',d.hints[3])

    def test_over_limit_includes_every_frame(self):
        from unittest.mock import patch
        j=axis('AR070-S1-750-10N-H-V3','BNK1520')
        extra={(70,'400',15,20):(1000,1000,{100:1000,700:902})}
        with patch.dict(ins.DATA,extra):
            d=plan(j)
            self.assertEqual(d.result[3],'')
            self.assertIn('불일치',d.hints[3])

    def test_original_motor_priority_and_manual_table(self):
        for watts,expected in [('75','1000'),('1K','660')]:
            d=plan(axis(f'AR230-S1-400-{watts}N-H-V3','BNK2020'))
            self.assertEqual(d.result[3],expected)
            self.assertFalse(d.alternative_speed)
        p=engine.parse_product(example_jobs()[1].product)
        self.assertEqual(ins.speed(p,'BNK1510',table_watts='100')[0],'500')

    def test_invalid_or_unmatched_screws(self):
        for code in ('BNK1510','BNK0000','BNK','BNK15200'):
            self.assertFalse(plan(axis(example_jobs()[0].product,code)).result[3])
        j=example_jobs()[0]
        self.assertFalse(plan(replace(j,parts=())).result[3])
        self.assertFalse(plan(replace(j,parts=j.parts+example_jobs()[1].parts)).result[3])
        self.assertFalse(plan(axis('AR070-SN2-1500-10N-N-V2','BNK1510')).result[3])

    def test_saved_values_and_edit(self):
        j=example_jobs()[0]
        d=plan(j)
        data=records(j,d,True)
        data[3].update(standard='450',measured='440')
        old=batch.record(j,{j.serial:data},d.names)
        p,issues=batch.prepare(d,old,{})
        self.assertEqual((p.std[3],p.result[3]),('450','440'))
        self.assertIn('4행 기존 기준치·비고 확인',issues)
        data[3].update(standard='',measured='')
        old=batch.record(j,{j.serial:data},d.names)
        edit=batch.review(d,old,3,{0:'700',1:'690'})
        p,_=batch.prepare(d,old,{},edits={3:edit})
        self.assertEqual((p.std[3],p.result[3]),('700','690'))
        self.assertFalse(p.alternative_speed)
