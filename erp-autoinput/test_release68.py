import unittest
from test_speed47 import axis,plan,batch,ins

class Lead20(unittest.TestCase):
    def test_individual_and_batch(self):
        for size in (40,50,60,70):
            screw='BNK1220CE' if size==60 else 'BNK1520CE'
            for stroke in (1,100,125,200,300,400,499,500):
                with self.subTest(size=size,stroke=stroke):
                    d=plan(axis(f'AR{size:03d}-S1-{stroke}-10N-H-V3',screw))
                    p,_=batch.prepare(d,batch.Record((),(),()),{})
                    self.assertEqual((d.std[3],d.preview_value(3),p.std[3],p.preview_value(3)),('1000',)*4)
                    self.assertFalse(d.alternative_speed)
    def test_limits_and_mismatch(self):
        for size,screw in ((60,'1220'),(70,'1520')):
            for stroke in (0,501):
                self.assertEqual(ins.speed({'크기':size,'리드':'H','스트로크':str(stroke)},screw,table_watts='100')[0],'')
            self.assertFalse(plan(axis(f'AR{size:03d}-S1-500-10N-N-V3','BNK'+screw)).result[3])
