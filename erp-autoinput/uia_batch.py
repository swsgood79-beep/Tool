"""Read WinForms table metadata in batches. Never use a cached cell for writes."""
from functools import cached_property
from types import SimpleNamespace
import threading

_local=threading.local()


def request(api,fields):
    req=api.iuia.CreateCacheRequest()
    req.TreeScope=api.tree_scope['element']
    for field in fields:
        req.AddProperty(getattr(api.UIA_dll,'UIA_'+field+'PropertyId'))
    return req


class ValueAccess:
    @cached_property
    def iface_value(self):
        from pywinauto.uia_defines import get_elem_interface
        return get_elem_interface(self.raw,'Value')


class Live(ValueAccess):
    """Use the accessible name directly for named WinForms cells and headers."""
    def __init__(self,raw,kind,reader):
        self.reader=reader
        self.raw=raw
        self.element_info=SimpleNamespace(element=raw,control_type=kind,process_id=raw.CachedProcessId)
    @cached_property
    def legacy_interface(self):
        from pywinauto.uia_defines import get_elem_interface
        return get_elem_interface(self.raw,'LegacyIAccessible')

    def observe(self,geometry=False):
        # A new request per observation. Never reuse names or rectangles
        # across checks, or a cached value for a write or read-back.
        reader=self.reader
        if not getattr(reader,'individual',True):return None
        try:
            key='position' if geometry else 'identity'
            req=getattr(reader,key,None)
            if req is None:
                fields=('Name','IsOffscreen')+(('BoundingRectangle',) if geometry else ())
                req=request(reader.api,fields)
                setattr(reader,key,req)
            fresh=self.raw.BuildUpdatedCache(req)
            return (fresh.CachedName or '',not fresh.CachedIsOffscreen,
                    fresh.CachedBoundingRectangle if geometry else None)
        except Exception:
            reader.individual=False
            return None
    def window_text(self):return self.raw.CurrentName or ''
    def is_visible(self):return not self.raw.CurrentIsOffscreen
    def rectangle(self):return self.raw.CurrentBoundingRectangle


def observed(obj,geometry=False):
    if isinstance(obj,Live):
        current=obj.observe(geometry)
        if current is not None:return current
    return obj.window_text(),obj.is_visible(),obj.rectangle() if geometry else None


class Focus(ValueAccess):
    """One focus observation. The value pattern always reads the live editor."""
    def __init__(self,raw,api):
        self.raw=raw
        self.element_info=SimpleNamespace(control_type=api.known_control_type_ids[raw.CachedControlType],
            handle=raw.CachedNativeWindowHandle,process_id=raw.CachedProcessId)
    def is_visible(self):return not self.raw.CachedIsOffscreen
    def is_enabled(self):return self.raw.CachedIsEnabled
    def has_keyboard_focus(self):return self.raw.CachedHasKeyboardFocus
    def rectangle(self):return self.raw.CachedBoundingRectangle


def focus(api):
    if getattr(_local,'no_focus_cache',False):return None
    try:
        if not hasattr(_local,'focus_request'):
            _local.focus_request=request(api,('ProcessId','ControlType','NativeWindowHandle',
                'BoundingRectangle','IsOffscreen','IsEnabled','HasKeyboardFocus'))
        raw=api.iuia.GetFocusedElementBuildCache(_local.focus_request)
        return Focus(raw,api)
    except Exception:
        _local.no_focus_cache=True
        return None


class Snapshot:
    """Short-lived view for existing table recognition and geometry checks."""
    def __init__(self,raw,kind,reader,metadata=False):
        self.raw=raw
        self.reader=reader
        self.element_info=SimpleNamespace(control_type=kind,class_name='')
        if kind in ('Table','Header','HeaderItem') and getattr(reader,'ids',False) and metadata:
            try:
                ids=raw.GetCachedPropertyValue(reader.api.UIA_dll.UIA_RuntimeIdPropertyId)
                if isinstance(ids,(list,tuple)) and ids and all(isinstance(i,int) for i in ids):
                    self.element_info.runtime_id=tuple(ids)
            except Exception:pass
        if kind=='Table' and not getattr(self.element_info,'runtime_id',None):
            self.element_info.runtime_id=raw.GetRuntimeId()
        self.name=raw.CachedName or ''
        if kind in ('Text','DataItem','Edit'):
            value=raw.GetCachedPropertyValue(reader.api.UIA_dll.UIA_ValueValuePropertyId)
            if isinstance(value,str):self.iface_value=SimpleNamespace(CurrentValue=value)
    def window_text(self):return self.name
    def is_visible(self):return True
    def rectangle(self):return self.raw.CachedBoundingRectangle
    def descendants(self):
        if hasattr(self,'members'):return self.members
        return self.reader.children(self.raw,True)
    @cached_property
    def live(self):return Live(self.raw,self.element_info.control_type,self.reader)


class Reader:
    def __init__(self,api):
        self.api=api
        self.meta=request(api,('ProcessId','ControlType','Name','IsOffscreen',
                                'IsGridPatternAvailable','ValueValue'))
        self.cells=request(api,('ProcessId','ControlType','Name','IsOffscreen',
                                 'BoundingRectangle','ValueValue'))
    def enable_runtime_ids(self):
        if hasattr(self,'ids'):return
        try:
            self.meta.AddProperty(self.api.UIA_dll.UIA_RuntimeIdPropertyId)
            self.ids=True
        except Exception:self.ids=False

    def planning_cells(self):
        if not hasattr(self,'plan_request'):
            self.plan_request=request(self.api,('ProcessId','ControlType','Name','IsOffscreen',
                                  'BoundingRectangle','ValueValue'))
            for field in ('IsValuePatternAvailable','ValueIsReadOnly','LegacyIAccessibleValue',
                          'LegacyIAccessibleRole','LegacyIAccessibleState'):
                try:self.plan_request.AddProperty(getattr(self.api.UIA_dll,'UIA_'+field+'PropertyId'))
                except Exception:pass
        return self.plan_request

    def plan_properties(self,cell):
        """Unsupported or ambiguous providers stay on the live-read path."""
        def prop(name):
            return cell.raw.GetCachedPropertyValue(getattr(self.api.UIA_dll,'UIA_'+name+'PropertyId'))
        try:
            available=prop('IsValuePatternAvailable')
            if available is True:
                val=cell.iface_value.CurrentValue
                if isinstance(val,str):
                    cell.plan_value=val
                    cell.plan_writable=prop('ValueIsReadOnly') is False
            elif available is False and prop('LegacyIAccessibleRole')==0x1d:
                val=prop('LegacyIAccessibleValue')
                state=prop('LegacyIAccessibleState')
                if isinstance(val,str) and isinstance(state,int):
                    import cell_grid
                    cell.plan_value=val
                    cell.plan_writable=not (state & cell_grid.INVALID_STATE)
        except Exception:pass

    def frame(self,root):
        """Read one fresh UIA subtree, keeping each cell under its actual table."""
        api=self.api
        planning=getattr(self,'planning',False)
        fields=['ProcessId','ControlType','Name','IsOffscreen','BoundingRectangle',
                'IsGridPatternAvailable','NativeWindowHandle','ValueValue','RuntimeId']
        if planning:
            fields+=['IsValuePatternAvailable','ValueIsReadOnly','LegacyIAccessibleValue',
                     'LegacyIAccessibleRole','LegacyIAccessibleState']
        req=request(api,fields)
        req.TreeScope=api.tree_scope['subtree']
        req.TreeFilter=api.true_condition
        cached=root.BuildUpdatedCache(req)
        visible=[]
        tables=[]
        def visit(parent,table):
            seq=parent.GetCachedChildren()
            if not seq:return
            for i in range(seq.Length):
                raw=seq.GetElement(i)
                owner=table
                if not raw.CachedIsOffscreen:
                    kind=api.known_control_type_ids.get(raw.CachedControlType,'Other')
                    if kind=='DataGrid' or raw.GetCachedPropertyValue(api.UIA_dll.UIA_IsGridPatternAvailablePropertyId):
                        raise LookupError('Use native grid')
                    obj=Snapshot(raw,kind,self,metadata=True)
                    if kind=='Table':
                        if table is not None:raise LookupError('Nested tables')
                        obj.members=[]
                        obj.bands=set()
                        owner=obj
                        tables.append(obj)
                    elif table is not None and kind in ('Header','HeaderItem','DataItem'):
                        table.members.append(obj)
                        if kind in ('Header','HeaderItem') and parent is not table.raw:
                            uid=parent.GetCachedPropertyValue(api.UIA_dll.UIA_RuntimeIdPropertyId)
                            if isinstance(uid,(tuple,list)) and uid:table.bands.add(tuple(uid))
                            else:table.bands.add(None)
                        if planning and kind=='DataItem':self.plan_properties(obj)
                    visible.append(obj)
                visit(raw,owner)
        visit(cached,None)
        if not tables or not all(any(c.element_info.control_type=='DataItem' for c in t.members) for t in tables):
            raise LookupError('Incomplete UIA subtree')
        return visible

    def children(self,root,group=False):
        api=self.api
        if not group and getattr(self,'one_pass',False) and 'subtree' in api.tree_scope:
            try:return self.frame(root)
            except Exception:self.one_pass=False
        planning=group and getattr(self,'planning',False)
        req=self.planning_cells() if planning else self.cells if group else self.meta
        try:results=root.FindAllBuildCache(api.tree_scope['descendants'],api.true_condition,req)
        except Exception:
            if not planning:raise
            planning=False
            results=root.FindAllBuildCache(api.tree_scope['descendants'],api.true_condition,self.cells)
        found=[]
        for i in range(results.Length):
            raw=results.GetElement(i)
            if raw.CachedIsOffscreen:continue
            kind=api.known_control_type_ids.get(raw.CachedControlType,'Other')
            if group:
                if kind not in ('Header','HeaderItem','DataItem'):continue
            elif kind=='DataGrid' or raw.GetCachedPropertyValue(api.UIA_dll.UIA_IsGridPatternAvailablePropertyId):
                raise LookupError('Use native GridPattern')
            cell=Snapshot(raw,kind,self,metadata=not group)
            if planning and kind=='DataItem':self.plan_properties(cell)
            found.append(cell)
        if not group and not any(x.element_info.control_type=='Table' for x in found):
            raise LookupError('No table roots')
        return found

    def navigation(self,root,form):
        api=self.api
        cond=api.build_condition(title=form)
        for kind in ('Table','DataGrid'):
            cond=api.iuia.CreateOrCondition(cond,api.build_condition(control_type=kind))
        for ident in ('labelCnt_SN','labelCnt_PN'):
            part=api.iuia.CreatePropertyCondition(api.UIA_dll.UIA_AutomationIdPropertyId,ident)
            cond=api.iuia.CreateOrCondition(cond,part)
        found=root.FindAll(api.tree_scope['descendants'],cond)
        return [found.GetElement(i) for i in range(found.Length)]

    def headers(self,root):
        api=self.api
        if not hasattr(self,'head_request'):
            self.head_filter=api.iuia.CreateOrCondition(api.build_condition(control_type='Header'),
                                                       api.build_condition(control_type='HeaderItem'))
            self.head_request=request(api,('Name','IsOffscreen'))
        if 'children' in api.tree_scope:
            result=root.FindAllBuildCache(api.tree_scope['children'],self.head_filter,self.head_request)
            headers=[result.GetElement(i) for i in range(result.Length)]
            names=[x.CachedName or '' for x in headers if not x.CachedIsOffscreen]
            if len(names)>=2:return names
        result=root.FindAllBuildCache(api.tree_scope['descendants'],self.head_filter,self.head_request)
        cells=(result.GetElement(i) for i in range(result.Length))
        return [cell.CachedName or '' for cell in cells if not cell.CachedIsOffscreen]

    def list_cells(self,root):
        # Include off-screen rows and duplicates. Snapshot values are search hints
        # only. The matched serial and product are both read live before use.
        api=self.api
        if not hasattr(self,'list_request'):
            self.list_request=request(api,('ControlType','Name','BoundingRectangle','ValueValue'))
            try:self.list_request.AddProperty(api.UIA_dll.UIA_LegacyIAccessibleValuePropertyId)
            except Exception:pass
        result=root.FindAllBuildCache(api.tree_scope['descendants'],api.true_condition,self.list_request)
        cells=[]
        for i in range(result.Length):
            raw=result.GetElement(i)
            kind=api.known_control_type_ids.get(raw.CachedControlType,'Other')
            if kind in ('DataItem','Custom','Edit','Text'):
                cell=Snapshot(raw,kind,self)
                if not getattr(getattr(cell,'iface_value',None),'CurrentValue',None):
                    try:
                        val=raw.GetCachedPropertyValue(api.UIA_dll.UIA_LegacyIAccessibleValuePropertyId)
                        if isinstance(val,str) and val:cell.iface_value=SimpleNamespace(CurrentValue=val)
                    except Exception:pass
                cells.append(cell)
        return cells

    def named(self,root,names,ids=()):
        api=self.api
        conditions=[api.build_condition(title=title) for title in names]
        for ident in ids:
            conditions.append(api.iuia.CreatePropertyCondition(api.UIA_dll.UIA_AutomationIdPropertyId,ident))
        cond=conditions[0]
        for next_cond in conditions[1:]:cond=api.iuia.CreateOrCondition(cond,next_cond)
        matches=root.FindAll(api.tree_scope['descendants'],cond)
        return [matches.GetElement(i) for i in range(matches.Length)]

    def bind_tables(self,controls,expected,native):
        """Only native tables with independently identifiable header sets qualify."""
        self.scoped=None
        if not expected or not native or 'children' not in self.api.tree_scope:return
        try:
            handles={h for h,_ in native}
            tables=[]
            for x in controls:
                if x.element_info.control_type!='Table':continue
                try:h=x.raw.CachedNativeWindowHandle
                except Exception:h=x.raw.CurrentNativeWindowHandle
                if not h or h not in handles:return
                handles.remove(h)
                bands=getattr(x,'bands',set())
                if None in bands:return
                tables.append((x.raw,h,bands))
            if not tables:return
            self.scoped=(tables,expected,native)
        except Exception:self.scoped=None

    def local_shape(self,tables):
        """Re-read the tables and their immediate header bands, never cell contents."""
        api=self.api
        scope=api.tree_scope['element']|api.tree_scope['children']
        if not hasattr(self,'local_request'):
            self.local_request=request(api,('ControlType','Name','RuntimeId','IsOffscreen','NativeWindowHandle'))
        def query(parent,level,all_children=False):
            condition=api.true_condition if all_children else self.filter
            items=parent.FindAllBuildCache(level,condition,self.local_request)
            for n in range(items.Length):
                raw=items.GetElement(n)
                if raw.CachedIsOffscreen:continue
                kind=api.known_control_type_ids[raw.CachedControlType]
                rid=raw.GetCachedPropertyValue(api.UIA_dll.UIA_RuntimeIdPropertyId)
                if not isinstance(rid,(tuple,list)) or not rid:raise LookupError('No table identity')
                yield (kind,tuple(rid),raw.CachedName or ''),raw
        shape=[]
        for table,handle,bands in tables:
            found=False
            remaining=set(bands)
            for key,raw in query(table,scope,bool(bands)):
                if key[0] in ('Header','HeaderItem','Table','DataGrid'):shape.append(key)
                if key[0]=='Table':
                    if found or raw.CachedNativeWindowHandle!=handle:raise LookupError('Table changed')
                    found=True
                if key[1] in remaining:
                    remaining.remove(key[1])
                    shape.extend(k for k,_ in query(raw,api.tree_scope['children']))
            if not found or remaining:raise LookupError('Table or header band missing')
        return sorted(shape)

    def structure(self,root):
        """Read table membership and header names together before each write."""
        api=self.api
        if not hasattr(self,'layout'):
            clause=api.build_condition(control_type='Table')
            for kind in ('DataGrid','Header','HeaderItem'):
                clause=api.iuia.CreateOrCondition(clause,api.build_condition(control_type=kind))
            self.layout=request(api,('ControlType','Name','IsOffscreen'))
            try:
                self.runtime_id=api.UIA_dll.UIA_RuntimeIdPropertyId
                self.layout.AddProperty(self.runtime_id)
            except Exception:self.runtime_id=None
            self.filter=clause
        if getattr(self,'scoped',None):
            tables,expected,native=self.scoped
            try:
                if self.native_layout()==native:
                    current=self.local_shape(tables)
                    if current==expected and self.native_layout()==native:
                        self.local_count=getattr(self,'local_count',0)+1
                        return current
            except Exception:pass
            # Rebuild the complete shape when anything changes, including
            # an unknown UIA parent, new child window, or unsupported scope.
            self.scoped=None
        results=root.FindAllBuildCache(api.tree_scope['descendants'],self.filter,self.layout)
        keys=[]
        for i in range(results.Length):
            raw=results.GetElement(i)
            if raw.CachedIsOffscreen:continue
            kind=api.known_control_type_ids[raw.CachedControlType]
            rid=None
            if self.runtime_id is not None:
                try:
                    ids=raw.GetCachedPropertyValue(self.runtime_id)
                    if isinstance(ids,(list,tuple)) and ids and all(isinstance(i,int) for i in ids):
                        rid=tuple(ids)
                    else:self.runtime_id=None
                except Exception:self.runtime_id=None
            keys.append((kind,rid or tuple(raw.GetRuntimeId()),raw.CachedName or ''))
        return sorted(keys)
