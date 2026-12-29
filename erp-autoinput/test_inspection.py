"""All fixtures use local, synthetic records."""
from dataclasses import replace
import sqlite3
import unittest
import engine as e
import inspection as i
import lookup
from screen_reader import codes
from bridge import write_cells
from test_app import Grid

class Rules(unittest.TestCase):
    def setUp(self):
        self.s,self.p,self.big=i.demos()
    def test_table(self):
        self.assertEqual(len(i.DATA),41)
        motors={v:k for k,v in i.WATTS.items()}
        for (size,watt,d,lead),(limit,v,pts) in i.DATA.items():
            p=e.parse_product(f"AR{size:03}-S1-100-{motors.get(watt,'15K')}B-{'L' if lead==5 else 'N' if lead==10 else 'H'}-V3")
            code=f"BNK{d:02}{lead:02}CE-2"
            for st in [1,limit,0,limit+1,*pts]:
                p["스트로크"]=str(st)
                val,_=i.speed(p,code,table_watts=watt)
                if not 0<st<=limit:self.assertFalse(val)
                else:self.assertEqual(float(val),v if st<=min(pts) else pts[max(k for k in pts if k<=st)])
    def test_cases(self):
        for family in ('AR','ACR','ACM'):
            prod=family+'040-S1-870(980)-10B-N-EL-V3'
            self.assertEqual(codes(prod),{prod})
            p=e.parse_product(prod)
            self.assertEqual(i.speed(p,'BNK1510CE-123')[0],"379")
            self.assertEqual(i.speed(p,'BNK1210')[0],"379")
            for raw in ('BNK1520','BNK15','BNK15101'):
                self.assertFalse(i.speed(p,raw)[0])
        self.assertEqual(i.speed(e.parse_product("AR060-S1-70(110)-20B-N-ER-V3"),"BNK1210CE")[0],"500")
        self.assertEqual(i.speed(e.parse_product("AR060-S1-70(110)-10B-N-ER-V3"),"BNK1210CE")[0],"500")
    def test_s(self):
        d=i.make(self.s,i.Choices(motor='미쯔비시'),[])
        self.assertEqual((d.result[0],d.std[1],d.std[3],d.std[6]),('N/A','900','304','50'))
        self.assertEqual((d.notes[8],d.result[8],d.result[9]),('PM-Y65D','외장포토','비표준'))
        self.assertEqual(d.std[12:],['HG-KR43','','42C-10-14','50'])
        self.assertEqual(d.result[10:],['N/A','기준표','OK','','OK','50'])
        self.assertFalse(any(d.result[k] for k in [2,4,7]))
        self.assertFalse(any(d.proposal({})))
        with self.assertRaises(ValueError):d.proposal({4:"±6"})
    def test_p(self):
        d=i.make(self.p,i.Choices(motor='미쯔비시',reducer=True),[])
        self.assertEqual(d.std[12:],['HG-KR73B','N/A','70','3',''])
        self.assertEqual(d.result[12:],['OK','N/A','70','3','S3M'])
        self.assertEqual((d.result[8],d.result[9],d.std[3]),('내장표준','표준','1000'))
        d=i.make(self.p,i.Choices(motor='사급품 없음'),[])
        self.assertEqual(d.result[12:14],['N/A',''])
    def test_exceptions(self):
        d=i.make(self.big,i.Choices(),[])
        self.assertTrue(d.needs_b)
        self.assertFalse(d.notes[8] or d.std[6] or d.result[6])
        for choice,torque in [('M6','101'),('M8','246')]:
            d=i.make(self.big,i.Choices(sensor_b=True,lm=choice,motor='미쯔비시'),[])
            self.assertEqual((d.notes[8],d.std[6],d.std[12]),('EE-SX674',torque,'HG-SR102'))
        p=replace(self.p,parts=self.p.parts+(replace(self.p.parts[0],code="BNK1520"),))
        self.assertFalse(i.make(p,i.Choices(),[]).std[3])
        for size,torque in [(26,'50'),(42,'50'),(47,'50'),(53,'50'),(64,'60'),(80,'101'),(88,'')]:
            self.assertEqual(i.coupling('TEST-'+str(size)+'C-10-14(ABC)')[1],torque)
        self.assertEqual(i.motor("1KB")[1],"HG-SR102B")
    def test_confirmed(self):
        job=replace(self.p,unit="T1")
        d=i.make(job,i.Choices(),[])
        g=Grid()
        g.values[14,"기준치"]="700"
        write=lambda:write_cells(g,job,d.names,d.std,d.notes,lambda:False,d.proposal({14:'70'}))
        with self.assertRaises(ValueError):write()
        self.assertEqual(len(g.values),3)
        g.values.pop((14,"기준치"))
        write()
        self.assertEqual({k:v for k,v in g.values.items() if k[1]=="측정값1"},{(14,"측정값1"):"70"})

class Query(unittest.TestCase):
    def test_order(self):
        db=sqlite3.connect(':memory:')
        self.addCleanup(db.close)
        db.row_factory=sqlite3.Row
        db.executescript("""
        ATTACH DATABASE ':memory:' AS dbo;
        CREATE TABLE dbo.DEMREQ_HIS(UNT_CD,RCVORD_NO,RCVORD_SEQ,MITM_CD,DEMREQ_DATE,DEMREQ_NO,DEMREQ_SEQ,TITM_CD,PARTS_TYPE,REQ_QTY,ITM_SIZE);
        CREATE TABLE dbo.ITMMST_INFO(ITM_CD,PARTS_TYPE,ITM_NM);
        CREATE TABLE dbo.PDTCMD_MST(UNT_CD,RCV_ORDNO,RCV_ORDSEQ,PDTCMD_DATE,PDTCMD_NO,ITM_CD);
        CREATE TABLE dbo.PDTCMD_HIS(UNT_CD,PDTCMD_DATE,PDTCMD_NO,PDTCMD_SEQ,ITM_CD,SERIAL_NO);
        CREATE TABLE dbo.INSCER_MST(UNT_CD,PDTCMD_DATE,PDTCMD_NO,PDTCMD_SEQ,SERIAL_NO);
        INSERT INTO dbo.ITMMST_INFO VALUES ('A','1','SENSOR A'),('A','2','SENSOR DOG'),('B','1','SENSOR B'),('BNK2020','1','BALL SCREW');
        INSERT INTO dbo.INSCER_MST VALUES ('T','D','2',1,'ZZZZ');
        """)
        one,two,_=i.demos()
        for line,robot in enumerate([one.product,two.product,one.product],1):
            db.execute("INSERT INTO dbo.PDTCMD_MST VALUES ('T','ORD',?,'D',?,?)",(line,str(line),robot))
            db.execute("INSERT INTO dbo.PDTCMD_HIS VALUES ('T','D',?,1,'',?)",(str(line),'SER'+str(line)))
        rows=[('ORD',1,one.product,'A','1'),('ORD',1,one.product,'A','2'),('ORD',2,two.product,'BNK2020','1'),
              ('ORD',3,one.product,'B','1'),('OTHER',1,one.product,'B','1'),('ORD',4,one.product,'A','1')]
        for n,(order,line,robot,code,part_type) in enumerate(rows,1):
            db.execute("INSERT INTO dbo.DEMREQ_HIS VALUES ('T',?,?,?,'D','R',?,?,?,1,'')",(order,line,robot,n,code,part_type))
        def read(sql,kind):
            return [dict(kind=kind,**{k:str(r[k] or '') for k in r.keys()}) for r in db.execute(sql.replace('TOP (5001)',''),{'ord':'ORD'})]
        raw=read(lookup.PART_SQL,'part')
        jobs=lookup.group(raw+read(lookup.JOB_SQL,'job'),'ORD')
        self.assertEqual([len(j.raw) for j in jobs],[2,1,1,1])
        self.assertEqual([[p.code for p in j.parts] for j in jobs],[['A'],['BNK2020'],['B'],['A']])
        self.assertEqual(i.make(jobs[1],i.Choices(),[]).std[3],'1000')
        self.assertTrue(jobs[1].registered and jobs[1].conflict)
        self.assertFalse(jobs[-1].serial or jobs[-1].key)
        self.assertTrue(all(not j.serial for j in lookup.group(raw,'ORD')))
