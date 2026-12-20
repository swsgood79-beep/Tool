import unittest
from dataclasses import replace
from engine import *
from bridge import write_cells,verify_identity,validate_rows

class Grid:
    def __init__(self,stop=False):
        self.values={(0,"기준치"):"N/A",(8,"기준치"):"기존 값"}
        self.stop=stop
    def verify(self,j,items):
        if self.stop: raise ValueError("창 변경")
    def writable(self,*args):return True
    def read(self,i,col):return self.values.get((i,col),"")
    def set(self,i,col,val):
        assert col in ("기준치","비고","측정값1")
        self.values[(i,col)]=val

class Check(unittest.TestCase):
    def setUp(self):
        self.job=replace(demo_jobs()[0],unit="100")
        self.rules=load_rules(os.path.join(base_dir(),"규칙.csv"))
    def test_demo(self):
        for j,mode,number,travel in zip(demo_jobs(),["S","P","S"],[16,17,16],["1700","250","3200"]):
            items,std,_,_,_=plan(j,self.rules,"미리보기")
            self.assertEqual(len(items),number)
            self.assertEqual(std[1],travel)
            self.assertEqual(parse_product(j.product)["방식"],mode)
        p=parse_product(self.job.product)
        self.assertEqual((p["감속기"],p["모터"],p["버전"]),("","","V1"))
        self.assertEqual(parse_product(demo_jobs()[1].product)["감속기"],"")
        self.assertIsNone(parse_product("XAR230126-015-1"))
        self.assertEqual(parse_product("BR100-PL-500-94N-R05-V3")["방식"],"P")
        self.assertEqual(parse_product("AR120-PR1-150(170)-10B-N-EL-V3")["스트로크"],"150")
    def test_rules(self):
        p=parse_product(demo_jobs()[2].product)
        rules=[dict(항목="Max Speed",기준치="one",모터="94N"),dict(항목="4",기준치="two",모터="9?N")]
        self.assertEqual(compute(items_for(p),rules,p)[0][3],"one")
        self.assertEqual(fill("{미확인}",p),"")
    def test_class(self):
        for s in ["SENSOR DOG","SENSOR BRACKET","SENSOR CABLE (+)","SENSOR RAIL","COUPLING BOLT"]:
            self.assertFalse(role(s))
        self.assertEqual(plan(self.job,self.rules,"미리보기")[3][8],"EE-SX674A / EE-SX674")
        self.assertNotIn(14,plan(demo_jobs()[1],self.rules,"비고")[3])
        self.assertNotIn(14,plan(demo_jobs()[2],self.rules,"비고")[3])
    def test_blank(self):
        g=Grid()
        p=plan(self.job,self.rules,"기준치")
        self.assertEqual(write_cells(g,self.job,*p[:3],lambda:False),(2,1))
        self.assertEqual(g.values[8,"기준치"],"기존 값")
        self.assertEqual(write_cells(g,self.job,*p[:3],lambda:False),(0,3))
    def test_identity(self):
        labels=["검사성적서등록및조회","출하검사성적서데이터(일반)",self.job.product,self.job.serial]
        verify_identity(self.job,labels)
        for bad in [labels[:-1],labels+[demo_jobs()[1].product],labels[1:]]:
            with self.assertRaises(ValueError):verify_identity(self.job,bad)
        with self.assertRaises(ValueError): validate_rows(["Max Speed","Pay Load"],["Pay Load","Max Speed"])
    def test_stop(self):
        p=plan(self.job,self.rules,"비고")
        for j in [replace(self.job,key=""),replace(self.job,parts=()),replace(self.job,conflict=True),demo_jobs()[0],replace(self.job,serial="")]:
            with self.assertRaises(ValueError):write_cells(Grid(),j,*p[:3],lambda:False)
        with self.assertRaises(ValueError):write_cells(Grid(True),self.job,*p[:3],lambda:False)
        with self.assertRaises(ValueError):write_cells(Grid(),self.job,*p[:3],lambda:True)
    def test_join(self):
        r=dict(unit="100",cmdDate="20261214",cmdNo="1",cmdSeq="1",ord="A1",line="2",product=self.job.product,
            serial="TEST-001",registered="0",otherSerial="",partName="SENSOR A",partCode="PART",qty="1",spec="",
            request="R",robot=self.job.product,partUnit="100",partOrd="A1",partLine="2")
        from lookup import group
        j=dict(r,kind='job')
        p=dict(r,kind='part',reqNo='1',reqDate='20260101',reqSeq='1')
        self.assertEqual(group([j,p],"A1")[0].parts[0].code,"PART")
        for mod in [dict(unit="200"),dict(line="3"),dict(product="xx")]:
            self.assertFalse(any(x.serial and x.parts for x in group([j,dict(p,**mod)],"A1")))
        with self.assertRaises(ValueError):group([j,dict(p,ord="A2")],"A1")
        with self.assertRaises(ValueError):group([j,p,p],"A1")

if __name__=="__main__":unittest.main()
