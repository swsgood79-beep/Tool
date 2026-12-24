"""Synthetic ERP lists. No calls to a real ERP, mouse, or keyboard."""
from types import SimpleNamespace as NS
from unittest.mock import patch
import unittest
import certificate_ui as ui
import test_batch48 as fake
from test_order_batch import fixture


class VirtualList(unittest.TestCase):
    def setUp(self):
        sim=self.sim=fake.NavigationCases()
        self.addCleanup(sim.doCleanups)
        sim.setUp()
        self.rows=list(zip(sim.cells[::2],sim.cells[1::2]))[:97]
        self.start=0
        self.moves=[]
        def page():
            result=[]
            for i,(sn,pn) in enumerate(self.rows[self.start:self.start+5]):
                for cell,field in [(sn,'SERIAL_NO'),(pn,'품번')]:
                    cell.window_text=lambda field=field,i=i:f'{field} 행 {i}'
                    cell.rectangle=lambda i=i:NS(top=i*20,bottom=i*20+20)
                    result.append(cell)
            return result
        sim.read.side_effect=lambda *_:page()
        sim.list.descendants=page
        sim.list.rectangle=lambda:NS(top=0,bottom=100)
        def scroll(horizontal,amount):
            self.assertEqual(horizontal,2)
            self.moves.append(amount)
            self.start=max(0,min(92,self.start+(1 if amount==4 else -1)))
        sim.list.iface_scroll=NS(CurrentVerticallyScrollable=True,Scroll=scroll)
        self.enterContext(patch.object(ui.time,'sleep'))
        self.c=ui.CertificateUI(lambda:False)
    def test_97_virtual_rows(self):
        for n in (5,6,7,97,1):
            job,plan=fixture(n)
            self.c.open(job,plan)
            self.assertEqual(self.sim.visible,job.serial)
            self.c.return_to_list()
        self.assertIn(1,self.moves)
        self.assertIn(4,self.moves)
        self.sim.save.assert_not_called()
    def test_duplicate_is_not_scrollable_miss(self):
        self.rows[6][0].iface_value.CurrentValue='SAMPLE-6'
        self.rows[5],self.rows[6]=self.rows[6],self.rows[5]
        self.start=4
        with self.assertRaisesRegex(ValueError,'2건'):self.c.open(*fixture(6))
        self.assertFalse(self.moves)
        self.sim.click.assert_not_called()
    def test_product_mismatch_while_scrolling(self):
        self.rows[5][1].iface_value.CurrentValue='WRONG'
        with self.assertRaisesRegex(ValueError,'같은 품번'):self.c.open(*fixture(6))
        self.sim.click.assert_not_called()
        self.sim.save.assert_not_called()
    def test_missing(self):
        with self.assertRaisesRegex(ui.MissingSerial,'0건'):self.c.open(*fixture(101))
        self.sim.click.assert_not_called()
        self.sim.save.assert_not_called()
    def test_cancel_during_search(self):
        self.c.stop=lambda:bool(self.moves)
        with self.assertRaisesRegex(ValueError,'사용자'):self.c.open(*fixture(97))
        self.assertEqual(len(self.moves),1)
        self.sim.click.assert_not_called()
    def test_stale_window(self):
        self.sim.grid.same_foreground=lambda:not self.moves
        with self.assertRaisesRegex(ValueError,'창이 변경'):self.c.open(*fixture(8))
        self.sim.click.assert_not_called()
    def test_no_response(self):
        self.sim.list.iface_scroll.Scroll=lambda *args:self.moves.append(args)
        with self.assertRaisesRegex(ui.MissingSerial,'이동하지'):self.c.open(*fixture(97))
        self.assertEqual(len(self.moves),2)
        self.sim.click.assert_not_called()
    def test_native_fallback(self):
        fn=self.sim.list.iface_scroll.Scroll
        del self.sim.list.iface_scroll
        with patch.object(ui,'wheel_step',side_effect=lambda h,t,d,g:fn(2,4 if d==1 else 1)):
            self.c.open(*fixture(8))
        self.assertEqual(self.sim.visible,'SAMPLE-8')
        self.assertEqual(len(self.moves),3)
    def test_no_reverse_or_click_after_replacement(self):
        def replace(*args):
            self.sim.list.element_info.handle=221
        self.sim.list.iface_scroll.Scroll=replace
        with self.assertRaises(ValueError):self.c.open(*fixture(9))
        self.sim.click.assert_not_called()


class PulleyForm(unittest.TestCase):
    def test_mr060_ul1_certificate(self):
        from dataclasses import replace
        import engine,inspection,sample_values,order_batch
        from test_order_batch import records
        j=replace(fixture()[0],product='MR060-UL1-1200-40N-R10-EL-V3',
                  parts=(engine.Part('TIMING BELT','S3M-SAMPLE',1,'DEMO'),))
        p=engine.product_for(j)
        self.assertEqual((p['타입'],p['방식']),('UL1','P'))
        d=inspection.make(j,inspection.Choices(),[])
        self.assertEqual(len(d.names),17)
        self.assertEqual(d.names[-3:],['P-Type Power Lock 체결Torque','P-Type Pulley Plate 간격확인','P-Type Pulley, Belt 확인'])
        self.assertEqual(d.result[-3:],['70','3','S3M'])
        self.assertEqual(d.result[3],'700')
        self.assertEqual(sample_values.bands(p)[4][0],(78,88))
        data={j.serial:records(j,d,blank=True)}
        self.assertEqual(order_batch.record(j,data,d.names).names,tuple(d.names))
        data[j.serial][14]['item']='S-Type Coupling 확인'
        with self.assertRaisesRegex(ValueError,'15행'):order_batch.record(j,data,d.names)
    def test_other_models_unchanged(self):
        import engine
        for series,kind,style in [('MR060','ML','S'),('MR060','UL10','S'),('MR080','UL1','S'),('MR060','PL','P'),('BR090','UL1','S')]:
            self.assertEqual(engine.parse_product(f'{series}-{kind}-600-40N-R10-V3')['방식'],style)

    def test_same_model_separate_requisition_lines(self):
        from dataclasses import replace
        import engine,inspection,bridge,sample_values
        from test_app import Grid
        product='MR060-UL1-1200-40N-R10-EL-V3'
        a=replace(fixture()[0],product=product,parts=(engine.Part('COUPLING','TEST-42C-08-14',1,'TEST'),))
        b=replace(a,seq='2',serial='SAMPLE-2',parts=(engine.Part('timing  Belt','T5-TEST',1,'REQ'),))
        for job,style in [(a,'S'),(b,'P'),(a,'S'),(replace(b,product=product.replace('UL1','ML')),'P')]:
            p=engine.product_for(job)
            self.assertEqual(p['방식'],style)
            self.assertEqual(p['제품명'],job.product)
            d=inspection.make(job,inspection.Choices(),[])
            self.assertEqual(d.names,engine.COMMON_ITEMS+engine.TYPE_ITEMS[style])
            self.assertEqual(d.result[14:17],['70','3','T5'] if style=='P' else ['OK','50'])
            grid=Grid();grid.values={};grid.row_map=bridge.br_layout(d.names,d.names)
            assigned={i:v for i,(v,_) in sample_values.draw(sample_values.bands(p)).items()}
            bridge.write_cells(grid,job,d.names,d.std,d.notes,lambda:False,d.result,assigned=assigned)
            self.assertEqual(grid.read(14,'측정값1'),d.result[14])
        self.assertEqual(engine.product_for(replace(b,parts=(replace(b.parts[0],qty=0),)))['방식'],'S')
        self.assertEqual(engine.product_for(replace(b,parts=(replace(b.parts[0],name='TIMING BELT COVER'),)))['방식'],'S')
        self.assertEqual(engine.product_for(replace(b,product='BR090-S1-350-20N-R10-V3'))['방식'],'S')
        with self.assertRaises(ValueError):
            bridge.write_cells(Grid(),a,d.names,d.std,d.notes,lambda:False,d.result)


class TwoSN(unittest.TestCase):
    def test_ar_numeric_type_and_stroke(self):
        from dataclasses import replace
        import engine,inspection,bridge,screen_reader
        for kind in ('2SN','2SN1'):
            for dim in ('350','350(500)'):
                model=f'AR090-{kind}-{dim}-20N-N-EL-V3'
                job=replace(fixture()[0],product=model,parts=(engine.Part('BALL SCREW','BNK1510TEST',1,'DEMO'),))
                p=engine.product_for(job)
                self.assertEqual((p['타입'],p['방식'],p['스트로크'],p['리드']),(kind,'S','350','N'))
                self.assertEqual(screen_reader.codes(model),{model})
                bridge.verify_identity(job,['검사성적서 등록 및 조회',model,job.serial])
                with self.assertRaises(ValueError):
                    bridge.verify_identity(job,['검사성적서 등록 및 조회',model.replace('2SN','SN'),job.serial])
                d=inspection.make(job,inspection.Choices(),[])
                sibling=inspection.make(replace(job,product=model.replace('2SN','SN')),inspection.Choices(),[])
                self.assertEqual(d.names,engine.COMMON_ITEMS+engine.TYPE_ITEMS['S'])
                self.assertEqual(d.result[1],'350')
                self.assertEqual(d.result[3],sibling.result[3])
    def test_partial_numeric_model_is_not_accepted(self):
        import engine,screen_reader
        for token in ('12SN1','2SN10','2SR1','2S','2SN1X'):
            model=f'AR090-{token}-350(500)-20N-N-EL-V3'
            self.assertIsNone(engine.parse_product(model))
            self.assertFalse(screen_reader.codes(model))
