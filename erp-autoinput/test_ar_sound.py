from dataclasses import replace
import unittest
import inspection as i
import bridge
from test_app import Grid

class ARSound(unittest.TestCase):
    def test_ranges_and_order(self):
        bands=[((59,64),(61,66))]*3+[((64,68),(66,68))]*2+[
               ((66,68),(67,70))]*3+[((67,70),(68,72))]*2
        previous=[(0,0)]*len(i.SIZES)
        for stroke in [1,50,100,250,499,500,700,900,1500,2500,4000,9999]:
            last=(0,0)
            for k,size in enumerate(i.SIZES):
                pair=tuple(i.ar_sound(size,stroke,p) for p in (False,True))
                s,p=(a[0] for a in pair)
                self.assertGreater(p,s)
                for j,(value,limits) in enumerate(pair):
                    self.assertEqual(limits,bands[k][j])
                    self.assertTrue(limits[0]<=value<=limits[1])
                    self.assertGreaterEqual(value,previous[k][j])
                    self.assertGreaterEqual(value,last[j])
                last=previous[k]=(s,p)
        for size in i.SIZES:
            for p in (False,True):
                self.assertLess(i.ar_sound(size,50,p)[0],i.ar_sound(size,2000,p)[0])
    def test_aliases(self):
        for prefix in ('AR','ACR','ACM'):
            for kind in ('SL1','PR1'):
                job=replace(i.demos()[0],product=f'{prefix}060-{kind}-70(110)-10B-N-V3')
                d=i.make(job,i.Choices(),[])
                value,bounds=i.ar_sound(60,70,kind=='PR1')
                self.assertEqual(d.preview_value(2),str(value))
                self.assertIn(f'{bounds[0]}~{bounds[1]} dB',d.hints[2])
                self.assertFalse(d.std[2] or d.result[2])
                with self.assertRaises(ValueError):d.proposal({2:d.references[2]})
    def test_reading_requires_confirmation(self):
        job=replace(i.demos()[0],unit='T')
        with self.assertRaises(ValueError):i.make(job,i.Choices(noise='67 (참고)'),[])
        for measurement,confirm in [('',False),('66.8',False),('66.8',True),('76',True)]:
            d=i.make(job,i.Choices(noise=measurement),[])
            g=Grid()
            selected=d.proposal({2:measurement} if confirm else {})
            bridge.write_cells(g,job,d.names,d.std,d.notes,lambda:False,selected)
            self.assertEqual(g.read(2,'측정값1'),measurement if confirm else '')
