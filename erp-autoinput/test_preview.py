"""Regression tests use synthetic models, serials and part records."""
from dataclasses import replace
import unittest
import inspection as i
import engine as e
import bridge
from test_app import Grid

class BRPreview(unittest.TestCase):
    def setUp(self):
        self.job=i.br_demos()[-1]
        self.rules=e.load_rules(e.os.path.join(e.base_dir(),'규칙.csv'))
    def draft(self,j,**options):
        return i.make(j,i.Choices(**options),self.rules)
    def test_complete_preview(self):
        d=self.draft(self.job)
        self.assertEqual(self.draft(replace(self.job,registered=True)),d)
        self.assertEqual(d.result[0:2],['N/A','2300'])
        self.assertEqual(d.result[5:7],['Check','101'])
        self.assertEqual(d.result[9:12],['비표준','N/A','기준표'])
        self.assertEqual(d.std[14:],['64C-19K6-22K6','60'])
        self.assertEqual(d.result[14:],['OK','60'])
        self.assertTrue(all(d.preview_value(k) for k in range(16)))
        for k in [2,4,7]:
            self.assertEqual(d.preview_value(k),d.references[k])
            self.assertFalse(d.result[k])
            with self.assertRaises(ValueError):d.proposal({k:d.references[k]})
        self.assertEqual((d.std[3],d.result[3]),('355','355'))
        for k in [8,12,13]:
            self.assertIn('확인',d.preview_value(k))
            self.assertFalse(d.result[k])
        for t in [2,4,7,8,12,13]:
            self.assertFalse(d.proposal({})[t])
    def test_manual(self):
        d=self.draft(self.job,noise='73',accuracy='83',parallel='7',drawing_speed='600',sensor_model='PM-Y65-D',motor_model='TEST-M',reducer_model='TEST-R')
        self.assertEqual(d.preview_value(2),'73')
        self.assertEqual(d.preview_value(4),'±83')
        self.assertEqual(d.preview_value(7),'±7')
        self.assertEqual(d.std[3],'600')
        self.assertEqual(d.result[3],'600')
        self.assertEqual((d.notes[8],d.result[8]),('PM-Y65D','외장포토'))
        self.assertEqual(d.std[12:14],['TEST-M','TEST-R'])
        with self.assertRaises(ValueError):self.draft(self.job,drawing_speed='0')
        with self.assertRaises(ValueError):self.draft(self.job,motor_model='x\ny')
        d=self.draft(self.job,motor='사급품 없음',reducer=True)
        self.assertEqual(d.result[12:14],['N/A','N/A'])
        self.assertEqual(d.std[12:14],['N/A','N/A'])
        self.assertFalse(self.draft(self.job,motor='미쯔비시').result[12])
    def test_sensor_priority(self):
        part=e.Part('SENSOR B','RS-TEST',1,'DEMO')
        j=replace(self.job,parts=self.job.parts+(part,))
        d=self.draft(j,sensor_model='NOT-USED')
        self.assertTrue(d.needs_b)
        self.assertFalse(d.notes[8])
        self.assertEqual(self.draft(j,sensor_b=True).result[8],'내장표준')
        j=replace(j,parts=j.parts+(replace(part,code='PM-Y65-D',name='SENSOR A'),))
        self.assertEqual(self.draft(j).notes[8],'PM-Y65D')
    def test_all_models(self):
        for size in (90,120,160,200,230,300):
            for p in ('SL1','PL'):
                base=i.br_demos()[int(p=='PL')]
                j=replace(base,product=f'BR{size:03}-{p}-600-75B-R05-V3')
                d=self.draft(j,motor='미쯔비시',lm='M6')
                self.assertEqual(d.std[12],'HG-KR73B')
                self.assertTrue(all(d.preview_value(k) for k in range(len(d.names))))
                if p=='PL':
                    self.assertEqual(d.result[14:],['110' if size>=230 else '70','3','S3M'])
                else:self.assertEqual(d.result[14:],['OK','50'])
    def test_short_form(self):
        j=replace(self.job,unit='T')
        d=self.draft(j)
        g=Grid()
        g.row_map=bridge.br_layout(d.names[:10]+d.names[11:],d.names)
        vals=d.proposal({10:'N/A',11:'기준표',15:'60'})
        bridge.write_cells(g,j,d.names,d.std,d.notes,lambda:False,vals)
        self.assertNotIn((10,'측정값1'),g.values)
        self.assertEqual(g.values[11,'측정값1'],'기준표')
        self.assertEqual(g.values[15,'측정값1'],'60')
        before=g.values.copy()
        count,_=bridge.write_cells(g,replace(j,registered=True),d.names,d.std,d.notes,lambda:False,vals)
        self.assertEqual(count,0)
        self.assertEqual(g.values,before)
