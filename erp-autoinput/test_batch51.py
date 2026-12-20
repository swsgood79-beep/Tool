"""Compare live scans with synthetic native WinForms tables and a UIA tree."""
import unittest
from unittest.mock import patch
from types import SimpleNamespace as NS
from collections import Counter
import test_batch49 as prior
import test_uia_batch as st
from test_cell_grid import node
import certificate_ui as ui
import order_batch

class BatchTree(unittest.TestCase):
    def setUp(self):
        base=prior.Planning()
        base.setUp()
        self.addCleanup(base.doCleanups)
        self.case=base
        self.grid=g=base.g
        self.p=p=base.f.p
        self.nested=False
        self.no_tree=False
        self.log=log=Counter()
        self.native=layout={(710,101),(720,101)}
        self.enterContext(patch.object(ui,'child_layout',side_effect=lambda _:frozenset(layout)))
        self.handles={id(p.primary):710,id(p.other):720}
        self.headers={}
        for table in (p.primary,p.other):
            row=node('Header row',0,0,'Custom')
            row.elements=[x for x in table.elements if x.element_info.control_type=='Header']
            self.headers[id(table)]=row
        reader=g.reader
        reader.api.tree_scope.update(children=2,subtree=7)
        root=g.win.element_info.element.obj
        root.is_visible=lambda:True
        def kids(obj):
            if obj is root:
                cells={id(x) for t in (p.primary,p.other) for x in t.elements}
                return [x for x in root.elements if id(x) not in cells]
            if self.nested and id(obj) in self.headers:
                return [self.headers[id(obj)]]+[e for e in obj.elements if e.element_info.control_type!='Header']
            return getattr(obj,'elements',[])
        def array(obj,seq):
            return NS(Length=len(seq),GetElement=lambda i:st.Element(seq[i],obj.log))
        def children(obj):return array(obj,kids(obj.obj))
        build=st.Element.BuildUpdatedCache
        def refresh(x,req):
            if x.obj is root:
                log['frame']+=1
                if self.no_tree:raise RuntimeError('disabled')
            return build(x,req)
        find=st.Element.FindAllBuildCache
        def search(x,scope,condition,req):
            if scope==4:
                log['root' if x.obj is root else 'table']+=1
                return find(x,scope,condition,req)
            log['local']+=1
            seq=([x.obj] if scope&1 else [])+kids(x.obj)
            if condition is not True:
                seq=[c for c in seq if c.element_info.control_type in ('Header','HeaderItem','Table','DataGrid')]
            return array(x,seq)
        self.enterContext(patch.object(st.Element,'CachedNativeWindowHandle',property(
            lambda el:self.handles.get(id(el.obj),0)),create=True))
        self.enterContext(patch.object(st.Element,'GetCachedChildren',children,create=True))
        self.enterContext(patch.object(st.Element,'BuildUpdatedCache',refresh))
        self.enterContext(patch.object(st.Element,'FindAllBuildCache',search))

    def check_all(self):
        self.assertEqual(self.case.fill()[0],15)
        self.assertEqual(len(self.case.f.case.writes),15)
        self.assertEqual(self.p.values[4,4],'±81')
        self.assertEqual(self.p.other_values,self.p.before)
        self.assertTrue(self.grid.first_send>=self.grid.plan_ready>=self.grid.table_ready)
        self.assertEqual(self.grid.reader.local_count,15)
        self.assertEqual(self.log['root'],0)
        self.assertEqual(self.log['frame'],2)
    def test_two_tables(self):
        self.check_all()
        self.assertEqual(self.log['local'],30)
    def test_header_bands(self):
        self.nested=True
        self.check_all()
        self.assertEqual(self.log['local'],60)
    def test_no_tree(self):
        self.no_tree=True
        self.assertEqual(self.case.fill()[0],15)
        self.assertGreater(self.log['root'],0)
        self.assertEqual(self.log['frame'],1)
    def test_new_child(self):
        def change(n,total):
            if n==1:self.native.add((730,101))
        self.case.fill(change)
        self.assertEqual(self.grid.reader.local_count,1)
        self.assertGreater(self.log['root'],0)
    def test_non_native_table(self):
        self.handles.clear()
        self.case.fill()
        self.assertEqual(self.log['root'],15)
        self.assertEqual(self.log['local'],0)
    def test_header_changed(self):
        def change(n,total):
            if n==1:
                for c in self.p.primary.elements:
                    if c.window_text()=='측정값1':c.window_text=lambda:'측정값2'
        with self.assertRaises(ValueError):self.case.fill(change)
        self.assertEqual(len(self.case.f.case.writes),1)
    def test_serial_changed(self):
        def change(n,total):
            if n==0:self.p.controls[2].window_text=lambda:'UNEXPECTED'
        with self.assertRaisesRegex(ValueError,'시리얼'):self.case.fill(change)
        self.assertFalse(self.case.f.case.writes)
    def test_actual_changed(self):
        def change(n,total):
            if n==0:self.p.values[0,4]='OTHER'
        with self.assertRaisesRegex(ValueError,'바뀌'):self.case.fill(change)
        self.assertFalse(self.case.f.case.writes)
    def test_live_final(self):
        self.case.fill()
        self.p.values[3,4]='CHANGED'
        result=self.grid.final_cells(self.case.job,self.case.d.names,order_batch.FIELDS)
        self.assertEqual(result[3][1],'CHANGED')
