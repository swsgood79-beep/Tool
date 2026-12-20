import unittest
from dataclasses import replace
from decimal import Decimal
import bridge
import br_speed
import engine
import inspection
import sample_values
from screen_reader import codes
from test_app import Grid


class MR(unittest.TestCase):
    def test_table_and_speed(self):
        cases = (
            (50, '10N', '3', '1749', (68,72), (68,74), '50'),
            (60, '20N', '10', '700', (69,74), (69,76), '50'),
            (80, '40N', '5', '1759', (70,75), (71,77), '60'),
            (110, '1KN', '10', '800', (70,75), (71,77), '101'),
        )
        for family in ('MR','CMR'):
            for size, motor, ratio, speed, sound_s, sound_p, torque in cases:
                for kind in ('ML','PL'):
                    with self.subTest(family=family,size=size,kind=kind):
                        product=f'{family}{size:03}-{kind}-600-{motor}-R{ratio}-V3'
                        base=inspection.br_demos()[0]
                        job=replace(base, product=product, unit='T')
                        self.assertEqual(codes(product), {product})
                        bridge.verify_identity(job, ["검사성적서 등록 및 조회",product,job.serial])
                        p=engine.parse_product(product)
                        self.assertEqual(br_speed.ratio(p), Decimal(ratio))
                        d=inspection.make(job,inspection.Choices(),[])
                        self.assertEqual(d.std[3],speed)
                        self.assertEqual(d.result[3],speed)
                        self.assertEqual((d.std[2],d.std[4],d.std[6]),('80','100',torque))
                        self.assertEqual(d.result[7],'N/A')
                        self.assertEqual(d.result[11],'기준표')
                        if kind=='PL':
                            self.assertEqual(d.result[14:16],['110' if size==110 else '70','3'])
                        bands=sample_values.bands(p)
                        self.assertEqual(set(bands),{2,4})
                        self.assertEqual(bands[2][0],sound_p if kind=='PL' else sound_s)
                        repeat=((72,84),(78,88)) if size<=60 else ((74,86),(80,90))
                        self.assertEqual(bands[4][0],repeat[kind=='PL'])
                        assigned={i:value for i,(value,_) in sample_values.draw(bands).items()}
                        grid=Grid()
                        grid.values[4,"기준치"]="±100"
                        grid.row_map=bridge.br_layout(d.names[:10]+d.names[11:],d.names)
                        bridge.write_cells(grid,job,d.names,d.std,d.notes,lambda:False,d.result,assigned=assigned)
                        self.assertEqual(grid.read(3,"측정값1"),speed)
                        self.assertEqual(grid.read(4,"측정값1"),assigned[4])
                        self.assertEqual(grid.read(7,"측정값1"),"N/A")
                        self.assertFalse(grid.read(10,"측정값1"))
                        self.assertEqual(grid.read(11,"측정값1"),"기준표")

    def test_missing_ratio_and_unknown_motor(self):
        base=inspection.br_demos()[0]
        no_ratio=replace(base,product='CMR060-ML-600-20N-N-V3')
        d=inspection.make(no_ratio,inspection.Choices(),[])
        self.assertFalse(d.result[3])
        self.assertEqual(inspection.make(no_ratio,inspection.Choices(drawing_speed='350'),[]).result[3],'350')
        unknown=replace(base,product='MR080-ML-600-94N-R2.5-V3')
        self.assertFalse(inspection.make(unknown,inspection.Choices(),[]).result[3])
        p=engine.parse_product(unknown.product)
        self.assertEqual(br_speed.candidates(p),{3000:'3518',2000:'2345'})
        self.assertEqual(inspection.make(unknown,inspection.Choices(br_rpm=2000),[]).result[3],'2345')
