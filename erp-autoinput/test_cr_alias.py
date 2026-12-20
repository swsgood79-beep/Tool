"""Series mapping must not weaken the identity check before ERP entry."""
from dataclasses import replace
import unittest
import engine, inspection, bridge
from screen_reader import codes

class CRAliases(unittest.TestCase):
    def test_exact_identity_with_inherited_speed(self):
        for family,alias,suffix,expected in (
            ("AR","ACR","120-S1-200-20B-H-V3","1000"),
            ("AR","ACR","120-PR1-200-20B-H-V3","1000"),
            ("BR","BCR","090-2SR1-1600(1750)-40N-R10-ER-V3","375"),
            ("BR","BCR","200-SL1-2300(2470)-2KN-R15-V3-S","355"),
            ("BR","BCR","200-PL1-2300-2KN-R15-V3","355"),
        ):
            with self.subTest(series=alias,suffix=suffix):
                base,actual=family+suffix,alias+suffix
                p=engine.parse_product(actual.lower())
                self.assertEqual((p['계열'],p['제품명'],p['시리즈']),(family,actual,actual.split('-')[0]))
                self.assertEqual(codes("품번 "+actual),{actual})
                item=replace(inspection.demos()[0],product=actual,
                    parts=(engine.Part("BALL SCREW","BNK1520DEMO",1,"DEMO"),))
                bridge.verify_identity(item,["검사성적서 등록 및 조회",actual,item.serial])
                with self.assertRaises(ValueError):
                    bridge.verify_identity(item,["검사성적서 등록 및 조회",base,item.serial])
                draft=inspection.make(item,inspection.Choices(),[])
                control=inspection.make(replace(item,product=base),inspection.Choices(),[])
                self.assertEqual(draft.names,control.names)
                self.assertEqual((draft.std[3],draft.result[3]),(expected,expected))
                self.assertEqual(draft.result[3],control.result[3])

    def test_inherit_base_rules_and_keep_specific_override(self):
        for code,base in (("ACR120-S1-200-20B-H-V3","AR120"),("BCR200-SL1-2300-2KN-R15-V3","BR200")):
            model=engine.parse_product(code)
            shared={"시리즈":base,"항목":"Max Speed","기준치":"123","_line":1}
            own=dict(shared,시리즈=model["시리즈"],기준치="456")
            self.assertEqual(engine.compute(engine.COMMON_ITEMS,[shared],model)[0][3],"123")
            self.assertEqual(engine.compute(engine.COMMON_ITEMS,[own,shared],model)[0][3],"456")
        self.assertEqual(engine.parse_product("BCR180-S1-400-40N-R15-V3")["크기"],180)
        self.assertIsNone(engine.parse_product("BCR120-S1-408/100/133-20N-R15-V3"))

    def test_mismatch_holds_speed_even_with_table_match(self):
        for family in ("ACR","AR","AG","ACM"):
            for size in ("120","060"):
                for marker,expected,actual in (("N",10,20),("H",20,10),("L",5,10)):
                    with self.subTest(family=family,size=size,marker=marker):
                        job=replace(inspection.demos()[0],product=f"{family}{size}-S1-200-20N-{marker}-V3",
                            parts=(engine.Part("BALL SCREW",f"BNK15{actual:02}DEMO",1,"DEMO"),))
                        d=inspection.make(job,inspection.Choices(),[])
                        self.assertEqual((d.std[3],d.result[3],d.preview_value(3)),("","",""))
                        self.assertIn("품번과 리드 불일치",d.hints[3])
                        self.assertIn(f"{marker} {expected} mm",d.hints[3])
                        self.assertIn(f"볼스크류 {actual} mm",d.hints[3])
                        self.assertIn(d.hints[3],d.warnings)
                        self.assertEqual(d.result[1],"200")
                        with self.assertRaises(ValueError):
                            d.proposal({3:str(actual*50)})

    def test_matching_lead_can_still_use_fallback(self):
        job=replace(inspection.demos()[0],product="ACR060-S1-125-20N-L-V3",
            parts=(engine.Part("BALL SCREW","BNK1505DEMO",1,"DEMO"),))
        draft=inspection.make(job,inspection.Choices(),[])
        self.assertEqual((draft.std[3],draft.result[3]),("250","250"))
        self.assertTrue(draft.alternative_speed)
