import unittest
from screen_reader import Window, choose_window, codes, decide

class Detection(unittest.TestCase):
    def setUp(self):
        self.erp=Window(123,12,'PrimeXAR.EXE','ERP')
        self.other=Window(456,45,'other.exe','PrimeERP v1')
        self.tool=Window(789,78,'pythonw.exe','검사성적서 입력 도우미')
    def test_background(self):
        for window in [self.erp,self.other,Window(1,5,'PrimeERP.exe','검사')]:
            self.assertEqual(choose_window([self.tool,window],789,[]),window)
    def test_foreground_when_multiple(self):
        self.assertEqual(choose_window([self.tool,self.erp,self.other],456,[]),self.other)
        with self.assertRaises(ValueError):choose_window([self.tool,self.erp,self.other],789,[])
    def test_minimized(self):
        with self.assertRaises(ValueError):choose_window([Window(1,2,'PrimeXAR.exe','ERP',True)],789,[])
    def test_not_erp(self):
        with self.assertRaises(ValueError):choose_window([self.tool,Window(2,3,'chrome.exe','PrimeERP - Chrome')],789,[])
    def test_tabs(self):
        model='AR300-S1-1700-EL-V1-S'
        b='MR080-ML-3200-94N-R07-V3'
        self.assertEqual(codes("품명 AR300 – S1-1700-EL-V1-S"),{model})
        self.assertEqual(decide({b},{model},{model,b},set(),[]),model)
        self.assertEqual(decide({model},set(),set(),set(),[]),model)
        with self.assertRaises(ValueError):decide(set(),set(),{model,b},set(),[])
        with self.assertRaises(ValueError):decide(set(),set(),set(),set(),[])
    def test_no_partial(self):
        self.assertFalse(codes("ALR300-S1-1700-EL-V1-S"))
        self.assertFalse(codes("XAR230126-015-1"))
        self.assertEqual(codes("AR160-PR1-250-75B-H-V3"),{"AR160-PR1-250-75B-H-V3"})

if __name__=="__main__":unittest.main()
