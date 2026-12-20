from dataclasses import replace
import unittest
import br_rules as br
import engine as e
import inspection as i
import bridge
from test_app import Grid

class BR(unittest.TestCase):
    def setUp(self):
        self.job=i.br_demos()[0]
        self.rules=e.load_rules(e.os.path.join(e.base_dir(),"규칙.csv"))
    def job_for(self,size,kind,stroke):
        return replace(self.job,product=f'BR{size:03}-{kind}-{stroke}-75B-R05-V3')
    def draft(self,size,kind,stroke,**kw):
        return i.make(self.job_for(size,kind,stroke),i.Choices(**kw),self.rules)
    def test_bands(self):
        pairs=[(69,73,69,75),(70,74,70,75),(70,74,70,76),(71,75,72,77),(71,75,72,77),(72,77,73,78)]
        for k,size in enumerate([90,120,160,200,230,300]):
            for n,mode in enumerate(['S1','PL']):
                d=self.draft(size,mode,660)
                self.assertEqual((d.std[2],d.std[4]),('80','100'))
                self.assertEqual(d.std[6],['50','50','60','101','101',''][k])
                self.assertEqual(d.result[6],d.std[6])
                self.assertFalse(d.result[2] or d.result[4])
                self.assertEqual(d.result[7],'N/A' if size==90 else '')
                self.assertEqual(d.std[1],"660")
                (sound,_),(rep,_),_=br.references(e.parse_product(self.job_for(size,mode,660).product))
                self.assertEqual(sound,pairs[k][2*n:2*n+2])
                self.assertEqual(rep,((72,84),(78,88))[n] if size<=160 else ((74,86),(80,90))[n])
    def test_trend(self):
        prev={}
        for st in [1,50,200,499,500,600,700,799,800,1000,1200,2500,3200,5000,10000]:
            last=[(0,0),(0,0)]
            for size in br.BANDS:
                for k,mode in enumerate(('S','P')):
                    (sound,a),(repeat,b),_=br.references(dict(크기=size,방식=mode,스트로크=st))
                    self.assertTrue(sound[0]<=a<=sound[1] and repeat[0]<=b<=repeat[1])
                    old=prev.get((size,mode),(0,0))
                    self.assertGreaterEqual(a,max(old[0],last[k][0]))
                    self.assertGreaterEqual(b,max(old[1],last[k][1]))
                    prev[size,mode]=last[k]=(a,b)
                self.assertGreater(last[1][0],last[0][0])
    def test_guide(self):
        for mode in ['PL','S1']:
            for st,v in [(100,'±6'),(499,'±6'),(500,'±7'),(799,'±7'),(800,'±8')]:
                self.assertIn(v,self.draft(120,mode,st).hints[7])
                self.assertEqual(self.draft(90,mode,st).result[7],'N/A')
            for bolt,torque in [('M6','101'),('M8','246'),('','')]:
                d=self.draft(300,mode,900,lm=bolt)
                self.assertEqual((d.std[6],d.result[6]),(torque,torque))
    def test_actual(self):
        d=self.draft(230,'PL',1800,noise='73.2',accuracy='85',parallel='7')
        self.assertEqual((d.result[2],d.result[4],d.result[7]),('73.2','±85','±7'))
        self.assertFalse(any(d.proposal({})))
        d=self.draft(230,'PL',1800,noise='81',accuracy='101')
        self.assertEqual(d.result[2],'81')
        self.assertEqual(sum("기준 초과" in warning for warning in d.warnings),2)
        self.assertIn("벨트 미조회",d.warnings)
        with self.assertRaises(ValueError):self.draft(230,'S1',800,noise='NaN')
        with self.assertRaises(ValueError):self.draft(230,'S1',800,parallel='±')
    def test_repeatability_format(self):
        for mode in ('S1','PL'):
            for raw,expected in [('', ''), ('82','±82'), ('±82','±82'),
                                 (' 82.5 ', '±82.5'),('±100','±100'),('±100.1','±100.1')]:
                d=self.draft(200,mode,2330,accuracy=raw)
                self.assertEqual(d.std[4],'100')
                self.assertEqual(d.result[4],expected)
                self.assertRegex(d.preview_value(4),r'^±[0-9]+(?:[.][0-9]+)?$')
                self.assertEqual(any("반복정밀도 기준 초과" in w for w in d.warnings),raw=='±100.1')
                self.assertEqual(d.proposal({4:expected} if expected else {})[4],expected)
            for invalid in ('±','±±82','-82','82±'):
                with self.assertRaises(ValueError):self.draft(200,mode,2330,accuracy=invalid)
    def test_layout(self):
        for mode in ['S1','PL']:
            j=replace(self.job_for(160,mode,900),unit='T')
            d=self.draft(160,mode,900,accuracy='79')
            short=d.names[:10]+d.names[11:]
            self.assertEqual(bridge.br_layout(short,d.names)[11],10)
            self.assertIsNone(bridge.br_layout(short,d.names)[10])
            self.assertEqual(bridge.br_layout(d.names,d.names)[11],11)
            with self.assertRaises(ValueError):bridge.br_layout(d.names[1:],d.names)
            g=Grid()
            g.values[4,"기준치"]="±100"
            bridge.write_cells(g,j,d.names,d.std,d.notes,lambda:False,d.proposal({4:'±79'}))
            self.assertEqual(g.values[4,'측정값1'],'±79')
            self.assertEqual(g.values[4,'기준치'],'±100')
            self.assertNotIn((2,'측정값1'),g.values)
            self.assertNotIn((7,'측정값1'),g.values)
    def test_no_change(self):
        for j in [replace(e.demo_jobs()[-1],product="MR090-ML-3200-94N-R07-V3"),self.job_for(100,'PL',500)]:
            self.assertEqual(i.make(j,i.Choices(),self.rules).std,e.plan(j,self.rules,'미리보기')[1])
