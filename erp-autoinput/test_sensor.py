from dataclasses import replace
import unittest
import engine as e
import inspection as i
import lookup
import bridge
from test_app import Grid

class PlainSensor(unittest.TestCase):
    def job(self,*items):
        product=i.br_demos()[-1].product
        row=dict(unit="T",ord="O",line="1",product=product)
        job=dict(row,kind='job',cmdDate='D',cmdNo='N',cmdSeq='1',serial='TEST-001',otherSerial='',registered='0')
        parts=[dict(row,kind='part',reqDate='D',reqNo='R',reqSeq=str(k),partName=name,partCode=code,qty='3',spec='')
               for k,(name,code) in enumerate(items,1)]
        return lookup.group([job,*parts],'O')[0]

    def test_plain(self):
        job=self.job(('SENSOR DOG','RS-1'),('SENSOR','PM-L25'),('SENSOR RAIL','RS-2'),
                     ('SENSOR BRACKET','RS-3'),('SENSOR CABLE','RS-4'))
        self.assertEqual(len(job.raw),5)
        self.assertEqual([(p.code,p.qty) for p in job.parts],[('PM-L25',3)])
        for prod in (job.product,i.demos()[0].product):
            d=i.make(replace(job,product=prod),i.Choices(),[])
            self.assertEqual((d.preview_value(8),d.notes[8]),('외장포토','PM-L25'))
            self.assertFalse(d.needs_b)
            self.assertNotIn('센서 미조회',d.warnings)

    def test_priority(self):
        a=('SENSOR A','PM-Y65-D')
        b=('SENSOR B','PM-B')
        plain=(' sensor ','rs-test')
        for parts,want in [([b,plain,a],'PM-Y65D'),([plain,b],'RS-TEST'),([plain],'RS-TEST')]:
            d=i.make(self.job(*parts),i.Choices(sensor_model='TEST'),[])
            self.assertFalse(d.needs_b)
            self.assertEqual(d.notes[8],want)
            self.assertEqual(d.result[8],'내장표준' if want.startswith('RS') else '외장포토')
        d=i.make(self.job(b),i.Choices(),[])
        self.assertTrue(d.needs_b)
        self.assertEqual(d.preview_value(8),'B 승인 대기')
        self.assertFalse(d.notes[8])
        self.assertEqual(i.make(self.job(b),i.Choices(sensor_b=True),[]).notes[8],'PM-B')

    def test_ambiguous(self):
        for parts in [(('SENSOR','PM-1'),('SENSOR','PM-2')),(('SENSOR',''),)]:
            d=i.make(self.job(*parts),i.Choices(),[])
            self.assertFalse(d.notes[8] or d.result[8])
            self.assertEqual(d.preview_value(8),'센서 확인')

    def test_confirmation(self):
        j=self.job(('SENSOR','PM-L25'))
        d=i.make(j,i.Choices(),[])
        g=Grid()
        bridge.write_cells(g,j,d.names,d.std,d.notes,lambda:False,d.proposal({8:'외장포토'}))
        self.assertEqual(g.read(8,'비고'),'PM-L25')
        self.assertEqual(g.read(8,'측정값1'),'외장포토')
        for k in [2,4,7]:
            self.assertEqual(d.preview_value(k),d.references[k])
            self.assertEqual(g.read(k,'측정값1'),'')
            with self.assertRaises(ValueError):d.proposal({k:d.preview_value(k)})
