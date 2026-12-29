import unittest
import inspection as ins
import order_batch as batch
from test_lead_speed import job_for_lead

class AR060Speed(unittest.TestCase):
    def test_individual_and_batch(self):
        for stroke in (1,70,100,101,125,200,250,300,400,499,500):
            with self.subTest(stroke=stroke):
                self.check_speed(stroke)

    def check_speed(self,stroke):
        job=job_for_lead(10,product=f'AR060-S1-{stroke}-10N-V3',screw='BNK1210CE')
        for bulk in (False,True):
            d=ins.make(job,ins.Choices(),[],auto_sensor_b=bulk)
            if bulk:
                d,_=batch.prepare(d,batch.Record((),(),()),{})
            self.assertEqual((d.std[3],d.result[3],d.preview_value(3)),('500','500','500'))
            self.assertFalse(d.alternative_speed)
            self.assertIn('mm 기준',d.hints[3])

    def test_speed_table_confirmed_range(self):
        for stroke in range(502):
            expected='500' if 1<=stroke<=500 else ''
            spec={'크기':60,'리드':'','스트로크':str(stroke)}
            self.assertEqual(ins.speed(spec,'1210',table_watts='100')[0],expected)

    def test_family_range(self):
        for size in (40,50,60,70):
            screw='BNK1210' if size==60 else 'BNK1510'
            for stroke in (100,125,200,300,400,499,500):
                job=job_for_lead(10,product=f'AR{size:03d}-S1-{stroke}-10N-N-V3',screw=screw)
                d=ins.make(job,ins.Choices(),[])
                p,_=batch.prepare(d,batch.Record((),(),()),{})
                self.assertEqual((d.result[3],p.result[3]),('500','500'))
                self.assertFalse(d.alternative_speed)
