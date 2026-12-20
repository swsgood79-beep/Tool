"""Model the UIA cache and the separate, mutable cell interfaces."""
import unittest
from unittest.mock import patch,Mock
from types import SimpleNamespace as NS
import bridge,cell_grid,uia_batch
import test_fast_batch as fixture


class Element:
    def __init__(self,obj,log):
        self.obj,self.log=obj,log
        self.CachedControlType=obj.element_info.control_type
        self.CachedProcessId=15
        self.CachedIsOffscreen=False
        self.CachedName=obj.window_text()
        self.CachedBoundingRectangle=getattr(obj,'bounds',None)
    def GetRuntimeId(self):return (id(self.obj),)
    def BuildUpdatedCache(self,req):
        result=Element(self.obj,self.log)
        result.CachedIsOffscreen=not self.obj.is_visible()
        return result
    def GetCachedPropertyValue(self,field):
        if field=='UIA_RuntimeIdPropertyId':return self.GetRuntimeId()
        if field=='UIA_IsGridPatternAvailablePropertyId':return False
        return getattr(getattr(self.obj,'iface_value',None),'CurrentValue','')
    def FindAllBuildCache(self,scope,condition,request):
        seq=self.obj.elements
        if condition is not True:
            self.log.append("layout")
            seq=[x for x in seq if x.element_info.control_type in ('Table','DataGrid','Header','HeaderItem')]
        else:self.log.append(self.CachedControlType)
        return NS(Length=len(seq),GetElement=lambda i:Element(seq[i],self.log))
    @property
    def CurrentBoundingRectangle(self):return self.obj.rectangle()
    @property
    def CurrentName(self):return self.obj.window_text()
    @property
    def CurrentIsOffscreen(self):return not self.obj.is_visible()


class Constants:
    def __getattr__(self,key):return key


class Batch(unittest.TestCase):
    def setUp(self):
        self.f=f=fixture.FastBatch()
        f.setUp()
        self.addCleanup(f.doCleanups)
        self.g=g=f.p.grid
        self.api=NS(iuia=Mock(),build_condition=Mock(),UIA_dll=Constants(),true_condition=True,
            tree_scope={'element':1,'descendants':4},
            known_control_type_ids={k:k for k in ('Table','DataItem','Header','Edit','Text','Custom','Pane')})
        g.reader=uia_batch.Reader(self.api)
        self.log=[]
        root=NS(element_info=NS(control_type='Pane'),window_text=lambda:'',elements=f.p.controls)
        self.root=Element(root,self.log)
        g.win.element_info=NS(element=self.root)
        self.stub=patch.object(uia_batch.Live,'iface_value',property(lambda x:x.raw.obj.iface_value))
        self.stub.start()
        self.addCleanup(self.stub.stop)
        # Use the original MSAA test hooks with live values from the COM adapter.
        legacy=cell_grid.legacy
        def access(x):return legacy(x.raw.obj if isinstance(x,uia_batch.Live) else x)
        self.legacy=patch.object(cell_grid,'legacy',side_effect=access)
        self.legacy.start()
        self.addCleanup(self.legacy.stop)

    def test_two_tables_full_run(self):
        self.assertEqual(self.f.fill(noise='73',accuracy='81',parallel='7'),(20,2))
        self.assertIsNotNone(self.g.reader)
        self.assertIn('화면 속성 일괄 조회',self.g.info)
        self.assertEqual(self.log,['Pane','Table','Table']+['layout']*20+['Pane','Table','Table'])
        self.assertNotIn(None,self.f.calls)
        self.assertEqual(self.f.p.values[4,4],'±81')
        self.assertEqual(self.f.p.other_values,self.f.p.before)

    def test_cache_unavailable(self):
        self.root.FindAllBuildCache=Mock(side_effect=RuntimeError('unsupported'))
        self.assertEqual(self.f.fill(),(17,2))
        self.assertIsNone(self.g.reader)
        self.assertEqual(self.root.FindAllBuildCache.call_count,1)

    def test_live_serial_required(self):
        def progress(n,total):
            if n==1:self.f.p.controls[2].window_text=lambda:'OTHER'
        with self.assertRaisesRegex(ValueError,'시리얼'):self.f.fill(progress)
        self.assertEqual(len(self.f.case.writes),1)

    def test_live_cell_still_required(self):
        def progress(n,total):
            if n==0:self.f.p.values[0,4]='USER'
        with self.assertRaisesRegex(ValueError,'값이 바뀌'):self.f.fill(progress)
        self.assertFalse(self.f.case.writes)
        self.assertEqual(self.f.p.values[0,4],'USER')

    def test_header_change(self):
        def progress(n,total):
            if n==1:
                for element in self.f.p.primary.elements:
                    if element.window_text()=='측정값1':element.window_text=lambda:'측정값2'
        with self.assertRaisesRegex(ValueError,'1칸 확인됨'):self.f.fill(progress)
        self.assertEqual(len(self.f.case.writes),1)

    def test_prepare_is_read_only_and_single_use(self):
        token=object()
        with patch('screen_reader.windows',return_value=([],0)),patch('bridge.automatic_target',return_value=101),patch('bridge.PrimeGrid',return_value=self.g):
            bridge.prepare_table(token,self.f.job)
        self.assertFalse(self.f.case.writes)
        self.assertIs(bridge.take_table(token,101),self.g)
        self.assertIsNone(bridge.take_table(token,101))
        self.assertEqual(self.f.fill(),(17,2))
        self.assertEqual(self.log.count("Table"),4)
        self.assertEqual(self.log.count("Pane"),3)
    def test_changed_serial_after_prepare_stops_before_writing(self):
        self.g.scan(self.f.job)
        self.g.prepared=True
        self.f.p.controls[2].window_text=lambda:'OTHER'
        with self.assertRaisesRegex(ValueError,'시리얼'):self.f.fill()
        self.assertFalse(self.f.case.writes)
    def test_preparation_must_match_window_dialog_and_age(self):
        token=object()
        for other,hwnd,age in ((object(),101,1),(token,102,1),(token,101,30)):
            bridge._prepared.entry=(token,bridge.time.monotonic()-age,self.g)
            self.assertIsNone(bridge.take_table(other,hwnd))
    def test_focus_refresh(self):
        with patch.object(uia_batch,'_local',NS()):
            raw=NS(CachedControlType='Edit',CachedNativeWindowHandle=20,CachedProcessId=15,
                   CachedIsOffscreen=False,CachedIsEnabled=True,CachedHasKeyboardFocus=True)
            self.api.iuia.GetFocusedElementBuildCache.return_value=raw
            self.assertEqual(uia_batch.focus(self.api).element_info.handle,20)
            raw.CachedNativeWindowHandle=30
            self.assertEqual(uia_batch.focus(self.api).element_info.handle,30)
            self.api.iuia.GetFocusedElementBuildCache.side_effect=RuntimeError()
            self.assertIsNone(uia_batch.focus(self.api))

    def test_fresh_cell_observation_and_fallback(self):
        self.g.verify(self.f.job,self.f.p.d.names)
        cell=self.g.cell(1,'기준치')
        self.assertIsInstance(cell,uia_batch.Live)
        original=cell.raw.obj
        original.window_text=lambda:'변경'
        self.assertEqual(uia_batch.observed(cell,True)[0],'변경')
        original.is_visible=lambda:False
        self.assertFalse(uia_batch.observed(cell,True)[1])
        cell.raw.BuildUpdatedCache=Mock(side_effect=RuntimeError())
        original.window_text=lambda:'다른 이름'
        self.assertEqual(uia_batch.observed(cell),('다른 이름',False,None))
        self.assertFalse(self.g.reader.individual)

    def test_active_cell_renamed_during_batch(self):
        def progress(n,total):
            if n==1:self.f.p.primary.data[1,2].window_text=lambda:'비고 행 1'
        with self.assertRaisesRegex(ValueError,'열이 변경'):self.f.fill(progress)
        self.assertEqual(len(self.f.case.writes),1)

    def test_owner_change_stops_before_next_write(self):
        same_foreground=self.g.same_foreground
        def progress(n,total):
            if n==1:self.g.same_foreground=lambda:False
        try:
            with self.assertRaisesRegex(ValueError,'ERP 창이 바뀌었습니다'):
                self.f.fill(progress)
            self.assertEqual(len(self.f.case.writes),1)
        finally:self.g.same_foreground=same_foreground
