"""Identify an ERP table from accessible cells when the control has no GridPattern.

Rectangles associate labels with controls only. All edits go through the individual
control's Value or cell LegacyIAccessible pattern. No mouse or keyboard fallback.
"""
from collections import Counter, defaultdict
from dataclasses import dataclass
import re
import unicodedata

from engine import norm, ALL_ITEMS

COLUMNS=("항목명","기준치","측정값1","비고")
KNOWN=COLUMNS+("검사항목구분","단위","측정값")
ITEMS={norm(x) for x in ALL_ITEMS}
INVALID_STATE=0x1|0x40|0x8000|0x10000  # unavailable, read-only, invisible, offscreen

def title(s):
    s=norm(unicodedata.normalize('NFKC', s or ''))
    return re.sub(r'^(측정값)\(1\)$',r'\g<1>1',s)

def headers(names):
    labels=[title(n) for n in names]
    if '측정값' in labels and not any(re.fullmatch(r'측정값[0-9]+',x) for x in labels):
        labels=['측정값1' if x=='측정값' else x for x in labels]
    return labels

def legacy(el):
    # Reuse the pattern interface for one live element. Every Current*
    # property still reads the provider, including permissions and contents.
    if hasattr(type(el),'legacy_interface'):return el.legacy_interface
    raw=el.element_info.element
    from pywinauto import uia_defines
    return uia_defines.get_elem_interface(raw,'LegacyIAccessible')

class LegacyValue:
    def __init__(self,pattern):
        self.pattern=pattern
    @property
    def CurrentValue(self):
        value=self.pattern.CurrentValue
        if not isinstance(value,str):
            raise ValueError("셀 값을 읽을 수 없습니다.")
        return value
    @property
    def CurrentIsReadOnly(self):
        # MSAA ROLE_SYSTEM_CELL only. A row, label or container is never an editor.
        return self.pattern.CurrentRole!=0x1d or bool(self.pattern.CurrentState & INVALID_STATE)
    def SetValue(self,value):
        if self.CurrentIsReadOnly or self.CurrentValue.strip():
            raise ValueError("셀 값 또는 편집 권한이 변경됐습니다.")
        self.pattern.SetValue(value)

def value_pattern(el):
    try:return el.iface_value
    except Exception:return LegacyValue(legacy(el))

@dataclass
class Node:
    obj:object
    name:str
    left:int
    top:int
    right:int
    bottom:int

    def aligned(self,header):
        return abs(self.left-header.left)<=3 and abs(self.right-header.right)<=3

def accessible_nodes(controls,names,log):
    kinds=Counter()
    groups=Counter()
    nodes=[]
    for el,name in zip(controls,names):
        kind=el.element_info.control_type
        kinds[kind]+=1
        try:
            cls=el.element_info.class_name.lower()
            for keyword in ('spread','flexgrid','xtragrid','datagrid','grid','sheet','listview','table','windowsforms','activex'):
                if keyword in cls:
                    groups[keyword]+=1
                    break
        except Exception:pass
        if kind in ('Button','Window','ScrollBar','ToolBar','MenuItem','TabItem','MenuBar','TitleBar','Thumb'):continue
        try:
            r=el.rectangle()
            if r.right<=r.left or r.bottom<=r.top:continue
            if not name:
                try:name=legacy(el).CurrentName
                except Exception:pass
                if not name and kind in ('Text','HeaderItem','Header','Custom'):
                    try:
                        v=title(el.iface_value.CurrentValue)
                        if v in KNOWN or v in ITEMS:name=v
                    except Exception:pass
            nodes.append(Node(el,title(name),r.left,r.top,r.right,r.bottom))
        except Exception:continue
    log.append("요소 종류 "+" ".join(f"{k} {v}" for k,v in kinds.most_common()
                   if k in ('Table','DataGrid','Custom','Pane','Header','HeaderItem','List','ListItem','DataItem','Text','Edit','Group','TreeItem')))
    log.append("컨트롤 유형 "+(" ".join(f"{k} {v}" for k,v in groups.most_common()) or "미확인"))
    return nodes

# Common WinForms and MSAA names: '측정값1 행 0', '기준치 Row 3', 'Row 2, 비고'.
CELL_NAME=re.compile(r'^(항목명|기준치|측정값[0-9]*|비고)[,:-]?(?:row|행)[:#]?(\d+)$')
ROW_FIRST=re.compile(r'^(?:row|행)[:#]?(\d+)[,:-]?(항목명|기준치|측정값[0-9]*|비고)$')

def named_cell(name):
    match=CELL_NAME.fullmatch(name)
    if match:return match[1],int(match[2])
    match=ROW_FIRST.fullmatch(name)
    if match:return match[2],int(match[1])
    match=re.fullmatch(r'(항목명|기준치|측정값[0-9]*|비고)[,:-]?(?:\((?:row|행)([0-9]+)\)|[,:-]([0-9]+)행)',name)
    if match:return match[1],int(match[2] or match[3])
    return None

class Cells:
    def __init__(self,rows):
        self.rows=rows
        self.CurrentRowCount=len(rows)
    def cell(self,i,column):
        return self.rows[i][column].obj

def by_name(nodes,log):
    indexed=defaultdict(list)
    for node in nodes:
        key=named_cell(node.name)
        if key:indexed[key].append(node)
    log.append(f"행 번호와 열 이름이 있는 셀 {sum(map(len,indexed.values()))}개")
    indices=sorted({i for col,i in indexed if col=='항목명'})
    if len(indices) not in (15,16,17) or indices!=list(range(indices[0],indices[0]+len(indices))):return
    measured={col for col,i in indexed if col.startswith('측정값')}
    if measured not in ({'측정값'},{'측정값1'}):return
    rows=[]
    for i in indices:
        row={}
        for col in COLUMNS:
            targets=indexed[next(iter(measured)) if col=='측정값1' else col,i]
            if len(targets)!=1:return
            row[col]=targets[0]
        if max(n.top for n in row.values())>=min(n.bottom for n in row.values()):return
        if rows and row['항목명'].top<rows[-1]['항목명'].bottom-1:return
        spans=sorted((n.left,n.right) for n in row.values())
        if any(a[1]>b[0]+1 for a,b in zip(spans,spans[1:])):return
        rows.append(row)
    return Cells(rows)

def header_rows(nodes):
    for first in nodes:
        if first.name!='항목명':continue
        band=[n for n in nodes if abs(n.top-first.top)<=3 and abs(n.bottom-first.bottom)<=3
              and (n.name in KNOWN or re.fullmatch('측정값[0-9]+',n.name))]
        labels=headers(n.name for n in band)
        if any(labels.count(k)!=1 for k in COLUMNS):continue
        if sum(k.startswith('측정값') for k in labels)!=1:continue
        head={k:band[labels.index(k)] for k in COLUMNS}
        spans=sorted((n.left,n.right) for n in head.values())
        if all(a[1]<=b[0]+1 for a,b in zip(spans,spans[1:])):yield head

def by_header(nodes,head,log):
    # Every row needs four distinct, unambiguous accessible cells. No offsets
    # inferred from a screenshot or a neighbouring row, even for blank cells.
    columns={k:[n for n in nodes if n.top>=h.bottom-1 and n.aligned(h)] for k,h in head.items()}
    log.append("열 경계와 일치 "+' '.join(f"{k} {len(v)}" for k,v in columns.items()))
    rows=[]
    for item in sorted(columns['항목명'],key=lambda n:n.top):
        if rows and item.top<rows[-1]['항목명'].bottom-1:return
        row={}
        for col,group in columns.items():
            targets=[n for n in group if abs(n.top-item.top)<=2 and abs(n.bottom-item.bottom)<=2]
            if len(targets)!=1:return
            cell=targets[0]
            key=named_cell(cell.name)
            label=key[0] if key else cell.name
            if label in KNOWN or re.fullmatch('측정값[0-9]+',label):
                if headers([label])[0]!=col:return
            row[col]=cell
        rows.append(row)
    if len(rows) in (15,16,17):return Cells(rows)

def _table_elements(table):
    """Keep the actual parent relationship, including when two tables overlap."""
    return [x for x in table.descendants()
            if x.element_info.control_type in ('Header','HeaderItem','DataItem') and x.is_visible()]


def _table_groups(tables,controls,log):
    groups=[]
    for table in tables:
        try:group=_table_elements(table)
        except Exception:group=[]
        groups.append(group)
    if all(any(x.element_info.control_type=='DataItem' for x in g) for g in groups):
        return groups
    # Some providers flatten the tree. Only separate such tables if each
    # rectangle is disjoint and each participating cell belongs to one table.
    try:
        boxes=[x.rectangle() for x in tables]
        if any(b.left>=b.right or b.top>=b.bottom for b in boxes):return
        for i,a in enumerate(boxes):
            for b in boxes[i+1:]:
                if min(a.right,b.right)>max(a.left,b.left) and min(a.bottom,b.bottom)>max(a.top,b.top):
                    return
        grouped=[[] for b in boxes]
        for x in controls:
            if x.element_info.control_type not in ('Header','HeaderItem','DataItem'):continue
            r=x.rectangle()
            for box,group in zip(boxes,grouped):
                if box.left<=r.left<r.right<=box.right and box.top<=r.top<r.bottom<=box.bottom:
                    group.append(x)
        if all(any(x.element_info.control_type=='DataItem' for x in g) for g in grouped):
            log.append("서로 겹치지 않는 표 영역으로 분리")
            return grouped
    except Exception:pass


def _scoped_cells(groups,log):
    candidates=[]
    for number,group in enumerate(groups,1):
        nodes=accessible_nodes(group,[x.window_text() or '' for x in group],[])
        heads=[n for n in nodes if n.obj.element_info.control_type in ('Header','HeaderItem')]
        cells=[n for n in nodes if n.obj.element_info.control_type=='DataItem']
        labels=headers(n.name for n in heads)
        counts=Counter()
        for n in cells:
            key=named_cell(n.name)
            if key:counts[headers([key[0]])[0]]+=1
        log.append(f"표 {number} · 열 제목 {len(heads)} · 데이터 셀 {len(cells)} · 측정값1 제목 {labels.count('측정값1')}개")
        log.append("행 번호 확인 "+" ".join(f"{col} {counts[col]}" for col in COLUMNS))
        if not all(col in labels for col in COLUMNS):continue
        if any(labels.count(col)!=1 for col in COLUMNS) or sum(k.startswith('측정값') for k in labels)!=1:
            raise ValueError("같은 표 안에 검사표 열 제목이 중복됩니다.")
        candidates.append((number,heads,cells))
    if len(candidates)>1:
        raise ValueError("측정값 열이 있는 검사표가 여러 개입니다. 대상 검사표 하나만 열어 주세요.")
    if not candidates:return
    number,heads,cells=candidates[0]
    bands=list(header_rows(heads))
    if len(bands)!=1:
        log.append("열 제목의 위치를 확인할 수 없음")
        return
    head=bands[0]
    log.append(f"입력 표 {number} 선택 · 항목명 / 기준치 / 측정값1 / 비고")
    # Prefer row IDs and explicit column names over unrelated editor rectangles.
    # Never complete a row using a cell from another table.
    named=by_name(cells,log)
    if named:
        for row in named.rows:
            for col,header in head.items():
                cell=row[col]
                if not (header.left<=(cell.left+cell.right)/2<header.right and cell.top>=header.bottom-2):
                    log.append(f"{col} 셀과 열 제목의 위치 불일치")
                    return
        matched=named
        log.append("표 내부 셀 이름과 행 번호 대조 성공")
    else:
        # No valid named mapping. If the provider only names some columns,
        # any available row number must agree with all others in that row.
        matched=by_header(cells,head,log)
        if not matched:return
        bases=set()
        for i,row in enumerate(matched.rows):
            for col,cell in row.items():
                key=named_cell(cell.name)
                if key:bases.add(key[1]-i)
        if len(bases)>1:
            log.append("표 내부 행 번호 불일치")
            return
        log.append("표 내부의 열 제목과 셀 경계 대조 성공")
    return matched


def find_cells(controls,names,log):
    roots=[x for x in controls if x.element_info.control_type in ('Table','DataGrid')]
    if roots and any(x.element_info.control_type=='DataItem' for x in controls):
        log.append(f"개별 검사할 표 {len(roots)}개")
        groups=_table_groups(roots,controls,log)
        if groups:
            if len(roots)>1 or any(x.element_info.control_type in ('Header','HeaderItem') for x in groups[0]):
                return _scoped_cells(groups,log)
        if len(roots)>1:
            log.append("표별 셀 분리 실패 · 서로 다른 표의 셀 결합 금지")
            return
    nodes=accessible_nodes(controls,names,log)
    labels=Counter(n.name for n in nodes)
    log.append("화면의 열 제목 "+" ".join(f"{k} {labels[k]}" for k in KNOWN))
    log.append(f"항목명 텍스트 {sum(labels[k] for k in ITEMS)}개")
    bands=list(header_rows(nodes))
    log.append(f"열 제목 묶음 {len(bands)}개")
    if len(bands)>1:raise ValueError("검사표 제목이 여러 개입니다. 대상 검사표 하나만 열어 주세요.")
    named=by_name(nodes,log)
    if bands:
        cells=by_header(nodes,bands[0],log)
        if cells:
            if named and (named.CurrentRowCount!=cells.CurrentRowCount or any(
                  cells.cell(i,c) is not named.cell(i,c) for i in range(cells.CurrentRowCount) for c in COLUMNS)):
                raise ValueError("셀 이름과 열 위치가 일치하지 않습니다.")
            log.append("열 제목과 셀 경계 대조 성공")
            return cells
    if named:
        if bands and any(not (h.left<=(row[c].left+row[c].right)/2<=h.right)
                         for row in named.rows for c,h in bands[0].items()):return
        log.append("셀 이름과 행 번호 대조 성공")
        return named

def capabilities(controls,log):
    # Only counters and a fixed vocabulary leave this function.
    roles=Counter()
    value_count=0
    titles=Counter()
    row_values=0
    for el in controls:
        try:
            val=title(el.iface_value.CurrentValue)
            value_count+=1
            if val in KNOWN:titles[val]+=1
            if val in ITEMS:row_values+=1
        except Exception:pass
        try:
            p=legacy(el)
            roles[p.CurrentRole]+=1
        except Exception:pass
    log.append(f"값 접근 가능 {value_count}개 · 값에서 확인한 열 제목 {sum(titles.values())}개 · 검사 항목 {row_values}개")
    log.append(f"기존 접근성 방식 표 {roles[24]} · 열 제목 {roles[25]} · 행 {roles[28]} · 셀 {roles[29]}")
