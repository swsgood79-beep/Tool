import unittest,json,base64,subprocess
from erp_auto_input import saved_folder
from lookup import PS,parse_result,ConnectionIssue

def response(code,*rows):
    data='\n'.join(json.dumps(row) for row in rows)
    return subprocess.CompletedProcess([],code,data.encode('utf-8-sig'),b'private text')

class Connection(unittest.TestCase):
    def test_previous_selection(self):
        self.assertEqual(saved_folder(dict(method='erp',ini=r'C:\ERP\ini\DB_Information.ini')),r'C:\ERP')
        self.assertEqual(saved_folder(dict(method='erp',ini='')),'')
        self.assertIsNone(saved_folder(dict(method='windows')))
        self.assertIsNone(saved_folder(dict(method='erp',ini=r'C:\other\settings.ini')))
        self.assertEqual(saved_folder(dict(method='erp',folder=r'D:\ERP')),r'D:\ERP')
    def test_check_only(self):
        self.assertTrue(parse_result(response(0,dict(kind="connected")),'',True))
        with self.assertRaises(ValueError):parse_result(response(0),'',True)
        self.assertEqual(parse_result(response(0),'DEMO',False),([],''))
        self.assertLess(len(base64.b64encode(PS.encode('utf-16le'))),30000)
        self.assertLess(PS.index('if($cfg.test)'),PS.index('Rows $partSql'))
    def test_diagnosis(self):
        for code,reason,number,text in [(10,'folder',0,'폴더'),(11,'login',18456,'로그인'),(11,'timeout',-2,'시간'),
            (11,'database',4060,'권한'),(11,'network',53,'사내망'),(11,'name',0,'서버 이름'),
            (11,'chain',-2146893019,'발급'),(11,'expired',0,'유효기간'),(12,'unknown',229,'권한')]:
            diag=dict(kind="diagnostic",target="A"*64,reason=reason,number=number,message='private')
            with self.assertRaises(ConnectionIssue) as c:parse_result(response(code,diag),'DEMO',False)
            self.assertIn(text,str(c.exception))
            self.assertNotIn('private',str(c.exception))
            self.assertNotIn('A'*64,str(c.exception))
            self.assertFalse(hasattr(c.exception,'target'))
    def test_partial(self):
        r=dict(kind='part',unit='TEST',line='1',product='P',ord='T1',reqDate='D',reqNo='R',reqSeq='1',partName='SENSOR A',partCode='X',qty='1',spec='')
        ret=response(13,r,dict(kind='diagnostic',reason='unknown',number=229))
        data,warn=parse_result(ret,'T1',False)
        self.assertEqual(data[0].parts[0].code,'X')
        self.assertFalse(data[0].key)
        self.assertIn('229',warn)
        with self.assertRaises(ValueError):parse_result(response(12,r),'T1',False)
