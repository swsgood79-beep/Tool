import unittest
import inspection as ins
import order_batch as batch
from test_lead_speed import job_for_lead

class AR060Speed(unittest.TestCase):
    def test_individual_and_batch(self):
        job=job_for_lead(10,product='AR060-S1-500-10N-V3',screw='BNK1210CE')
        for bulk in (False,True):
            d=ins.make(job,ins.Choices(),[],auto_sensor_b=bulk)
            if bulk:
                d,_=batch.prepare(d,batch.Record((),(),()),{})
            self.assertEqual((d.std[3],d.result[3],d.preview_value(3)),('500','500','500'))
            self.assertFalse(d.alternative_speed)
            self.assertIn('500 mm 기준',d.hints[3])

    def test_speed_table_only_confirmed_point(self):
        for stroke,expected in [(100,'500'),(101,''),(499,''),(500,'500'),(501,'')]:
            spec={'크기':60,'리드':'','스트로크':str(stroke)}
            self.assertEqual(ins.speed(spec,'1210',table_watts='100')[0],expected)
