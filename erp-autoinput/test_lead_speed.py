import unittest
from dataclasses import replace
import engine
import inspection


def job_for_lead(lead, *, product=None, screw=None):
    marker={5:"L",10:"N",20:"H"}[lead]
    return replace(
        inspection.demos()[0],
        product=product or f"AR060-S1-125-20N-{marker}-V3",
        parts=(engine.Part("BALL SCREW",screw or f"BNK15{lead:02}CE",1,"DEMO"),))


class LeadSpeedTests(unittest.TestCase):
    def test_automatic_for_each_supported_lead(self):
        for lead,expected in [(5,"250"),(10,"500"),(20,"1000")]:
            # Ø12 + 200 W has no listed AR060 combination at these leads.
            job=job_for_lead(lead,screw=f"BNK12{lead:02}CE")
            draft=inspection.make(job,inspection.Choices(),[])
            with self.subTest(lead=lead):
                self.assertTrue(draft.alternative_speed)
                self.assertIn("125 mm",draft.hints[3])
                self.assertEqual(draft.proposal({})[3],"")
                with self.assertRaises(ValueError):draft.proposal({3:"999"})
                self.assertEqual((draft.std[3],draft.result[3],draft.proposal({3:expected})[3]),
                                 (expected,expected,expected))

    def test_table_and_invalid_inputs_keep_existing_behavior(self):
        for job in (
            job_for_lead(10,product="AR060-S1-125-10B-N-V3",screw="BNK1210CE"),
            job_for_lead(10,product="AR060-S1-9999-10B-N-V3",screw="BNK1210CE"),
            job_for_lead(10,screw="BNK1520CE"),
            job_for_lead(10,screw="BNK15"),
            job_for_lead(10,screw="BNK0020CE"),
        ):
            self.assertEqual(inspection.make(job,inspection.Choices(),[]).result[3],"")
        job=job_for_lead(10,screw="BNK1210CE")
        self.assertEqual(inspection.make(job,inspection.Choices(),[]).result[3],"500")


class EquivalentMotorPowerTests(unittest.TestCase):
    def test_shared_speed_rows_and_original_motor_models(self):
        cases=[
            ("AR160-S1-1100-20N-N-V3","BNK1510CE","400","205","HG-KR23"),
            ("AR090-S1-700-40N-H-V3","BNK1520CE","200","984","HG-KR43"),
            ("AG180-S1-408/1100/133-20N-N-V3","BNK1510CE","400","205","HG-KR23"),
        ]
        for product,screw,table_watts,expected,model in cases:
            with self.subTest(product=product):
                job=job_for_lead(10,product=product,screw=screw)
                draft=inspection.make(job,inspection.Choices(motor="미쯔비시"),[])
                self.assertEqual((draft.std[3],draft.result[3],draft.std[12]),(expected,expected,model))
                self.assertIn(f"{table_watts}W 속도표 공용",draft.hints[3])
                self.assertEqual(inspection.speed_key(engine.parse_product(product),job)[1],table_watts)

    def test_exact_row_and_existing_range_rules(self):
        requested=(120,"200",15,10)
        self.assertEqual(inspection.matching_speed_key(requested),requested)
        self.assertIsNone(inspection.matching_speed_key((90,"750",15,10)))
        for product,screw in [
            ("AR160-S1-1300-20N-N-V3","BNK1510CE"),
            ("AR160-S1-1100-20N-H-V3","BNK1510CE"),
        ]:
            draft=inspection.make(job_for_lead(10,product=product,screw=screw),inspection.Choices(),[])
            self.assertEqual(draft.result[3],"")
        job=job_for_lead(5,product="AR090-S1-125-20N-L-V3",screw="BNK1505CE")
        draft=inspection.make(job,inspection.Choices(),[])
        self.assertEqual(draft.result[3],"250")
