"""Sampling checks use synthetic specifications only."""
import random
import unittest

import br_rules
import inspection
import sample_values as samples


def spec(family,size,style,stroke):
    return dict(계열=family,크기=size,방식=style,스트로크=str(stroke))


class SampleRanges(unittest.TestCase):
    def test_models(self):
        rng=random.Random(5)
        for family,sizes in (("AR",inspection.SIZES),("BR",br_rules.BANDS)):
            for size in sizes:
                for style in ("S","P"):
                    for stroke in (200,499,500,700,799,800,2400):
                        bounds=samples.bands(spec(family,size,style,stroke))
                        self.assertEqual(set(bounds),{2,4} if size<=90 else {2,4,7})
                        if family=="BR":
                            row=br_rules.BANDS[size]
                            self.assertEqual(bounds[2][0],row[int(style=="P")])
                            self.assertEqual(bounds[4][0],row[2+int(style=="P")])
                        if size>90:self.assertEqual(bounds[7][0],(6,8))
                        prev={}
                        for _ in range(30):
                            current=samples.draw(bounds,prev,rng)
                            self.assertNotEqual(current,prev)
                            for i,(value,span) in current.items():
                                lo,hi=bounds[i][0]
                                self.assertTrue(lo<=int(value.removeprefix("±"))<=hi)
                                self.assertEqual(value.startswith("±"),i in (4,7))
                            prev=current

    def test_longer_strokes_favor_larger_values(self):
        def means(stroke):
            ranges=samples.bands(spec("BR",200,"S",stroke))
            rng=random.Random(43)
            rows=[samples.draw(ranges,rng=rng) for _ in range(500)]
            return [sum(int(row[i][0].lstrip("±")) for row in rows)/len(rows) for i in ranges]
        self.assertTrue(all(a<b for a,b in zip(means(150),means(2400))))

    def test_no_unknown_models(self):
        self.assertEqual(samples.bands(spec("MR",90,"P",200)),{})
        self.assertEqual(samples.bands(spec("BR",40,"S",200)),{})
        self.assertEqual(samples.draw({}),{})

    def test_sample_is_not_a_measurement(self):
        d=inspection.make(inspection.br_demos()[-1],inspection.Choices(),[])
        preview=samples.draw(samples.bands(spec("BR",200,"S",2300)))
        for i,(text,_) in preview.items():
            self.assertFalse(d.result[i])
            with self.assertRaises(ValueError):d.proposal({i:text})
