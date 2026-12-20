from dataclasses import replace
import unittest
import bridge, engine, inspection, sample_values
import test_existing_header as fixture

class IdleTest(unittest.TestCase):
    def test_idle_uses_product_only(self):
        for model in ("AR120-S1-200-40N-N-V3","AG140-P1-408/100/133-40N-N-V3",
                      "BR200-SL1-2330(2470)-2KN-R15-V3","BG180-S1-408/100/133-75B-R05-V3",
                      "MR080-ML-600-40N-R05-V3","CMR080-PL-600-40N-R05-V3"):
            with self.subTest(model=model):
                j=replace(inspection.br_demos()[0],product=model,serial="IDLE")
                c=inspection.Choices(noise="70",accuracy="80")
                normal=inspection.make(j,c,[])
                self.assertEqual(normal.result[5],"Check")
                for suffix in ("-idle","#IDLE","-XIDLE1"):
                    idle=replace(j,product=model+suffix)
                    d=inspection.make(idle,replace(c,noise="invalid",accuracy="invalid"),[])
                    self.assertEqual(d.std,normal.std)
                    self.assertEqual(d.notes,normal.notes)
                    for i,v in enumerate(normal.result):
                        if i in (2,4,5):
                            self.assertEqual(d.preview_value(i),"N/A")
                            self.assertNotIn(i,d.references)
                        else:self.assertEqual(d.result[i],v)
                    p=engine.parse_product(idle.product)
                    self.assertFalse({2,4,5}&sample_values.bands(p).keys())
                    with self.assertRaises(ValueError):sample_values.validate(p,{2:"71"})

    def test_erp_keeps_existing_cells(self):
        f=fixture.ExistingHeader()
        f.setUp()
        f.job=replace(f.job,product=f.job.product+"-IDLE")
        f.d=inspection.make(f.job,inspection.Choices(),[])
        f.fill()
        for row in (2,4,5):self.assertEqual(f.g.read(row,'측정값1'),'N/A')
        self.assertEqual(f.g.read(4,'기준치'),'±100')
        self.assertEqual(f.g.read(3,'측정값1'),'355')
        f.g.values[2,'측정값1']='71'
        self.assertEqual(f.fill()[0],0)
        self.assertEqual(f.g.read(2,'측정값1'),'71')
