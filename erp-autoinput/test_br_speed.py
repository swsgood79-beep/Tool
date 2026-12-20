from dataclasses import replace
from decimal import Decimal
import unittest
import br_speed
import engine
import inspection
import screen_reader
import bridge
from test_app import Grid

class BRSpeed(unittest.TestCase):
    def job(self,size,code,ratio,side='SL1',travel='2300(2440)'):
        return replace(inspection.br_demos()[-1],product=f'BR{size:03}-{side}-{travel}-{code}-{ratio}-V3-S')
    def plan(self,job,**values):
        return inspection.make(job,inspection.Choices(**values),[])
    def test_cached(self):
        for n,m,r,v in [(90,'20N','R2.5','1499'),(120,'40B','R05','1049'),(160,'75N','R10','525'),
                        (200,'75B','R10','800'),(200,'1KN','R10','533'),(230,'75N','R10','800'),
                        (230,'1KB','R10','533'),(300,'1KN','R05','1066')]:
            job=self.job(n,m,r)
            self.assertEqual(screen_reader.codes(job.product),{job.product})
            self.assertEqual(engine.parse_product(job.product)['감속기'],r)
            d=self.plan(job)
            self.assertEqual((d.std[3],d.result[3]),(v,v))
            self.assertNotIn('볼스크류',' '.join(d.warnings))
    def test_reduction(self):
        for code in ('2KN','2KB','1KN','1KB','1.5KN'):
            for side in ('SL1','SR1','PL'):
                j=self.job(200,code,'R15',side)
                p=engine.parse_product(j.product)
                self.assertEqual(br_speed.rpm_for(p),2000)
                self.assertEqual(br_speed.candidates(p),{2000:'355',3000:'533'})
                d=self.plan(j)
                self.assertEqual((d.std[3],d.preview_value(3)),('355','355'))
                self.assertEqual(d.hints[3],'R15 · 2,000 RPM')
                self.assertEqual(self.plan(j,br_rpm=3000).std[3],'533')
                self.assertEqual(self.plan(j,drawing_speed='399').std[3],'399')
                self.assertEqual(self.plan(replace(j,parts=(),registered=True)).std[3],'355')
    def test_invalid(self):
        for r in ('R00','R00.0','R15-R05','X'):
            d=self.plan(self.job(200,'2KN',r))
            self.assertFalse(d.std[3] or d.result[3])
            self.assertEqual(d.preview_value(3),'감속비 확인')
        j=self.job(200,'94N','R15')
        d=self.plan(j)
        self.assertEqual(d.preview_value(3),'RPM 선택')
        self.assertFalse(d.std[3] or d.result[3])
        self.assertEqual(self.plan(j,br_rpm=3000).result[3],'533')
        with self.assertRaises(ValueError):self.plan(j,br_rpm=1000)
    def test_confirmed_only(self):
        j=replace(self.job(230,'2KB','R15'),unit='U')
        d=self.plan(j)
        g=Grid()
        for send in (False,True):
            v=d.proposal({3:'355'} if send else {})
            bridge.write_cells(g,j,d.names,d.std,d.notes,lambda:False,v)
            self.assertEqual(g.values[3,'기준치'],'355')
            self.assertEqual(g.read(3,'측정값1'),'355' if send else '')
    def test_round_only_once(self):
        self.assertEqual(br_speed.formatted(Decimal('352.5')),'353')
        self.assertEqual(br_speed.formatted(Decimal('352.49')),'352')
    def test_family(self):
        self.assertIsNone(br_speed.ratio(engine.parse_product('AR120-S1-900-40N-N-V3')))
        self.assertFalse(self.plan(engine.demo_jobs()[-1]).std[3])
        self.assertEqual([self.plan(x).std[3] for x in inspection.demos()],['304','1000','326'])
