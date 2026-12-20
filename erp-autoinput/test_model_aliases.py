import unittest
from dataclasses import replace
import bridge
import engine
import inspection
import sample_values
from screen_reader import codes
from test_app import Grid


class ModelAliases(unittest.TestCase):
    def test_rules_and_input(self):
        for jobs, prefix in ((inspection.demos(), "AG"), (inspection.br_demos(), "BG")):
            for original in jobs:
                job = replace(original, product=prefix+original.product[2:], unit="T")
                with self.subTest(product=job.product):
                    model = engine.parse_product(job.product)
                    source = engine.parse_product(original.product)
                    self.assertEqual(model["제품명"], job.product)
                    self.assertEqual(model["시리즈"], prefix+source["시리즈"][2:])
                    for field in ("계열", "크기", "방식", "스트로크", "감속기", "모터"):
                        self.assertEqual(model[field], source[field])
                    self.assertEqual(codes(f"품번 {job.product}"), {job.product})
                    form = "검사성적서 등록 및 조회"
                    bridge.verify_identity(job, [form, job.product, job.serial])
                    with self.assertRaises(ValueError):
                        bridge.verify_identity(job, [form, original.product, job.serial])
                    draft = inspection.make(job, inspection.Choices(lm="M6"), [])
                    expected = inspection.make(original, inspection.Choices(lm="M6"), [])
                    self.assertEqual((draft.std, draft.result), (expected.std, expected.result))
                    bands = sample_values.bands(model)
                    self.assertEqual(bands, sample_values.bands(source))
                    # Enable the complete write path on a fake ERP table.
                    grid = Grid()
                    chosen = {i:value for i,(value,_) in sample_values.draw(bands).items()}
                    bridge.write_cells(grid, job, draft.names, draft.std, draft.notes,
                                       lambda:False, draft.result, assigned=chosen)
                    for row,value in chosen.items():
                        self.assertEqual(grid.read(row, "측정값1"), value)

    def test_bg_fractional_ratio_and_series_override(self):
        model = engine.parse_product("BG200-SL1-2330(2470)-1.5KB-R12.5-V3-S")
        self.assertEqual((model["모터"], model["감속기"], model["스트로크"]),
                         ("1.5KB", "R12.5", "2330"))
        ref = {"시리즈":"BR200", "항목":"Max Speed", "기준치":"355"}
        override = dict(ref, 시리즈="BG200", 기준치="400")
        names = engine.items_for(model)
        self.assertEqual(engine.compute(names, [ref], model)[0][3], "355")
        self.assertEqual(engine.compute(names, [override, ref], model)[0][3], "400")

    def test_three_dimensions_use_middle_stroke(self):
        for original, prefix in ((inspection.demos()[0], "AG"), (inspection.br_demos()[-1], "BG")):
            original_segments = original.product.split("-")
            source_segments = original_segments.copy()
            source_segments[2] = "100"
            alias_segments = original_segments.copy()
            alias_segments[0] = prefix + alias_segments[0][2:]
            alias_segments[2] = "408/100/133"
            product = "-".join(alias_segments)
            job = replace(original, product=product, unit="T")
            source = replace(original, product="-".join(source_segments))
            self.assertEqual(codes(f"품번 {product}"), {product})
            bridge.verify_identity(job, ["검사성적서 등록 및 조회", product, job.serial])
            draft = inspection.make(job, inspection.Choices(), [])
            expected = inspection.make(source, inspection.Choices(), [])
            self.assertEqual((draft.std[1], draft.result[1]), ("100", "100"))
            self.assertEqual(draft.std[3], expected.std[3])
            self.assertEqual(draft.result[3], expected.result[3])
            self.assertEqual(draft.hints[1], "형번의 가운데 치수")
            self.assertEqual(sample_values.bands(engine.parse_product(product)),
                             sample_values.bands(engine.parse_product(source.product)))
            grid = Grid()
            bridge.write_cells(grid, job, draft.names, draft.std, draft.notes,
                               lambda:False, draft.result)
            self.assertEqual(grid.read(1, "측정값1"), "100")

    def test_other_families_and_incomplete_dimensions(self):
        for product in ("AR120-S1-408/100/133-40N-N-V3",
                        "AG120-S1-408/100-40N-N-V3",
                        "BG200-SL1-408/100/133/80-2KN-R15-V3"):
            self.assertIsNone(engine.parse_product(product))
            self.assertFalse(codes(product))

    def test_ag_bg_140_and_180_share_base_model_rules(self):
        for original, prefix, base in ((inspection.demos()[0], "AG", "AR"),
                                       (inspection.br_demos()[0], "BG", "BR")):
            for size, reference in ((140, 120), (180, 160)):
                with self.subTest(prefix=prefix, size=size):
                    suffix = "-S1-408/100/133-40N-R15-V3" if prefix=="BG" else "-S1-408/100/133-40N-N-V3"
                    job = replace(original, product=f"{prefix}{size}"+suffix, unit="T")
                    base_job = replace(job, product=f"{base}{reference}"+suffix.replace("408/100/133", "100"))
                    model = engine.parse_product(job.product)
                    self.assertEqual(model["시리즈"], f"{prefix}{size}")
                    self.assertEqual(model["크기"], reference)
                    self.assertEqual(codes(job.product), {job.product})
                    bridge.verify_identity(job, ["검사성적서 등록 및 조회", job.product, job.serial])
                    draft = inspection.make(job, inspection.Choices(), [])
                    expected = inspection.make(base_job, inspection.Choices(), [])
                    self.assertEqual((draft.std, draft.result), (expected.std, expected.result))
                    self.assertTrue(draft.std[3])
                    self.assertEqual(draft.result[1], "100")
                    self.assertEqual(draft.std[6], "50" if size==140 else "60")
                    self.assertEqual(sample_values.bands(model),
                                     sample_values.bands(engine.parse_product(base_job.product)))
                    rule = {"시리즈":f"{base}{reference}", "항목":"Max Speed", "기준치":"400"}
                    self.assertEqual(engine.compute(draft.names, [rule], model)[0][3], "400")
        self.assertEqual(engine.parse_product("AR140-S1-100-40N-N-V3")["크기"], 140)
        self.assertEqual(engine.parse_product("BR180-S1-100-40N-R15-V3")["크기"], 180)
