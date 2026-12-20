from dataclasses import replace
import unittest

import engine
import inspection
from bridge import verify_identity
from screen_reader import codes


class BRTypeTests(unittest.TestCase):
    def test_numeric_s_type(self):
        code="BR090-2SR1-1500(1650)-40N-R10-ER-V3"
        product=engine.parse_product(code)
        self.assertEqual(
            tuple(product[k] for k in ("제품명","타입","방식","스트로크","모터","감속기","버전")),
            (code,"2SR1","S","1500","40N","R10","V3"))
        self.assertEqual(codes("품번 "+code),{code})
        job=replace(inspection.br_demos()[0],product=code)
        verify_identity(job,["검사성적서 등록 및 조회",code,job.serial])
        draft=inspection.make(job,inspection.Choices(),[])
        self.assertEqual(draft.names[-2:],engine.TYPE_ITEMS["S"])
        self.assertEqual((draft.std[1],draft.result[3]),("1500","375"))
        self.assertIn("3,000 RPM",draft.hints[3])

    def test_unrecognized_type_is_not_matched_as_partial_product(self):
        for code in (
            "BR090-12SR1-1500-40N-R10-V3",
            "AR090-2SR1-1500-40N-N-V3",
            "BR090-2SR10-1500-40N-R10-V3",
        ):
            self.assertIsNone(engine.parse_product(code))
            self.assertEqual(codes("품번 "+code),set())
