"""Synthetic Windows Forms grids with the same layout statistics as two ERP tables."""
import unittest
import cell_grid as cg
import test_inspection_screen as fixture
from test_cell_grid import Value,node

class TablePair(unittest.TestCase):
    cell=fixture.Form.cell
    run_write=fixture.Form.run_write

    def make_table(self,cols,offset,values):
        table=node('',-1,offset,'Table')
        table.bounds.right=(len(cols)+offset)*80
        table.bounds.bottom=340
        table.elements=[]
        table.data={}
        for k,name in enumerate(cols):
            header=node(name,-1,k+offset,'Header')
            table.elements.append(header)
            for i in range(16):
                obj=node(f'{name} 행 {i}',i,k+offset,'DataItem')
                obj.iface_value=Value(values,(i,k),k==1)
                table.data[i,k]=obj
                table.elements.append(obj)
        if offset:
            for element in [table,*table.elements]:
                element.bounds.top+=40
                element.bounds.bottom+=40
        table.descendants=lambda:list(reversed(table.elements))
        return table

    def setUp(self):
        fixture.Form.setUp(self)
        self.controls.pop()
        self.other_values=self.values.copy()
        self.primary=self.make_table(self.cols,0,self.values)
        self.other=self.make_table(['구분','항목명','기준치','단위','판정','순번','비고'],9,self.other_values)
        # The helper controls have the same bounds as two measurement cells.
        self.decoys=[node('',i,4,'Custom') for i in (0,1)]
        self.primary.elements.extend(self.decoys)
        self.rebuild()
        self.before=self.values.copy()

    def rebuild(self):
        self.controls[:]=self.controls[:3]
        for t in (self.other,self.primary):
            self.controls.extend([t,*t.elements])
        self.controls.extend(fixture.control('') for _ in range(405-len(self.controls)))

    def blocked(self):
        with self.assertRaises(ValueError):self.run_write()
        self.assertEqual(self.values,self.before)
        self.assertEqual(self.other_values,self.before)

    def test_logged_layout(self):
        nodes=cg.accessible_nodes(self.controls,[x.window_text() for x in self.controls],[])
        self.assertEqual(len(self.controls),405)
        self.assertEqual(sum(n.obj.element_info.control_type=='DataItem' for n in nodes),208)
        self.assertEqual(sum(bool(cg.named_cell(n.name)) for n in nodes),112)
        self.assertEqual(sum(n.name in cg.ITEMS for n in nodes),0)
        self.assertEqual(sum(cg.title(n.obj.iface_value.CurrentValue) in cg.ITEMS for n in nodes
                             if hasattr(n.obj,'iface_value')),32)
        self.assertEqual([sum(n.name==c for n in nodes) for c in cg.COLUMNS],[2,2,1,2])
        band,=list(cg.header_rows(nodes))
        self.assertEqual([sum(n.top>=h.bottom-1 and n.aligned(h) for n in nodes)
                          for h in band.values()],[16,16,18,16])
        self.grid.verify(self.job,self.d.names)
        self.grid.diagnose()
        self.assertEqual(self.values,self.before)
        self.assertEqual(self.other_values,self.before)
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.values[3,4],'355')
        self.assertEqual(self.other_values,self.before)
        self.assertEqual(self.run_write()[0],0)
        self.assertNotIn(self.job.product,str(self.grid.info))
        self.assertNotIn(self.job.serial,str(self.grid.info))

    def test_title_only_in_value_and_overlap(self):
        self.other=self.make_table(['구분','항목명','기준치','단위','판정','순번','비고'],0,self.other_values)
        self.rebuild()
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.other_values,self.before)

    def test_two_input_tables(self):
        self.other=self.make_table(self.cols,9,self.other_values)
        self.rebuild()
        self.blocked()

    def test_missing_cell_not_taken_from_another_table(self):
        self.primary.elements.remove(self.primary.data[3,2])
        self.other=self.make_table(['구분','항목명','기준치','단위','판정','순번','비고'],0,self.other_values)
        self.rebuild()
        self.blocked()

    def test_wrong_item_in_only_input_table(self):
        self.values[3,1]='wrong'
        with self.assertRaisesRegex(ValueError,'4행'):self.run_write()
        self.assertEqual(self.other_values,self.before)
        self.assertNotIn((3,4),self.values)

    def test_duplicate_cell(self):
        self.primary.elements.append(self.primary.data[2,4])
        self.rebuild()
        self.blocked()

    def test_row_index_mismatch(self):
        self.primary.data[5,4].window_text=lambda:'측정값1 행 7'
        self.blocked()

    def test_extra_editor_is_not_a_cell(self):
        self.primary.elements.extend(node('',i,4,'Edit') for i in (4,5))
        self.rebuild()
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.other_values,self.before)

    def test_outside_table_ignored(self):
        self.other.elements.remove(self.other.data[0,1])
        self.rebuild()
        self.values[3,4]='710'
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.values[3,4],'710')
        self.assertEqual(self.other_values,self.before)

    def test_disjoint_bounds_without_children(self):
        for t in (self.primary,self.other):t.descendants=lambda:[]
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.other_values,self.before)

    def test_ambiguous_flat_tree_never_merged(self):
        self.other=self.make_table(['구분','항목명','기준치','단위','판정','순번','비고'],0,self.other_values)
        self.rebuild()
        for t in (self.primary,self.other):t.descendants=lambda:[]
        self.blocked()

    def test_table_order_is_not_used(self):
        self.controls[:]=self.controls[:3]+[self.primary,*self.primary.elements,self.other,*self.other.elements]
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.other_values,self.before)

    def test_partial_cell_names(self):
        for i in range(16):
            self.primary.data[i,4].window_text=lambda:''
        self.assertGreater(self.run_write()[0],0)
        self.assertEqual(self.values[3,4],'355')
        self.assertEqual(self.other_values,self.before)

    def test_measurement_not_readable(self):
        del self.primary.data[3,4].iface_value
        self.grid.verify(self.job,self.d.names)
        with self.assertRaisesRegex(ValueError,'일부 측정값'):self.grid.diagnose()
        self.blocked()

    def test_table_change_while_typing(self):
        import bridge
        d=self.d
        def progress(n,total):
            if n==1:
                self.other=self.make_table(self.cols,9,self.other_values)
                self.rebuild()
        with self.assertRaisesRegex(ValueError,'1칸 확인됨'):
            bridge.write_cells(self.grid,self.job,d.names,d.std,d.notes,lambda:False,
                               d.proposal({3:'355'}),progress)
        self.assertEqual(self.other_values,self.before)
        self.assertEqual(len(self.values)-len(self.before),1)
