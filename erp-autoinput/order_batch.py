"""One reviewed serial at a time. The only commit is the ERP toolbar action."""
from collections import Counter
from dataclasses import dataclass, replace
import time
import os,json,hashlib
from pathlib import Path
import bridge, br_rules, engine, sample_values
from bridge import require

FIELDS=('기준치','측정값1','비고')
READINGS={2:'소음',4:'반복정밀도',7:'LM 평행도'}

def unique(jobs):
    serials=Counter(j.serial.strip().upper() for j in jobs)
    keys=Counter(j.key for j in jobs)
    return [j.input_blocker() or ("" if serials[j.serial.strip().upper()]==keys[j.key]==1
                                 else "중복 시리얼 또는 생산지시") for j in jobs]

@dataclass(frozen=True)
class Record:
    names:tuple
    values:tuple
    codes:tuple

    def complete(self):
        return bool(self.values) and all(row[1] for row in self.values)

def record(job,records,items):
    rows=records.get(job.serial,[])
    require(rows,"ERP에서 해당 시리얼을 조회하지 못했습니다.")
    for r in rows:
        key='/'.join(r[k] for k in ('unit','cmdDate','cmdNo','cmdSeq'))
        require((key,r['ord'],r['line'],r['product'].upper(),r['serial'])==
                (job.key,job.order,job.seq,job.product.upper(),job.serial) and
                r['otherSerial'] in ('',job.serial),"성적서의 수주·생산지시·품번·시리얼 불일치")
    if len(rows)==1 and not rows[0]['code'] and not rows[0]['sheet']:
        return Record((),(),())
    codes=tuple((r['sheet'],r['code']) for r in rows)
    require(all(a and b for a,b in codes) and len(set(codes))==len(rows)
            and len({a for a,b in codes})==1,"성적서 항목 연결 중복 또는 누락")
    names=[r['item'] for r in rows]
    if len(names)!=len(items) and not (br_rules.supported(engine.product_for(job)) and len(names)==len(items)-1):
        raise ValueError(f'검사 항목 수 불일치 · ERP {len(names)}행 / 도우미 {len(items)}행')
    if br_rules.supported(engine.product_for(job)):
        bridge.br_layout(names,items)
    else:bridge.validate_rows(names,items)
    return Record(tuple(names),tuple((r['standard'],r['measured'],r['note']) for r in rows),codes)

def included(d,old):
    return [i for i in range(len(d.names))
            if not (i==10 and len(old.names)==len(d.names)-1)]

@dataclass(frozen=True)
class Review:
    source:tuple
    changes:tuple
    keep:bool
    shared:bool=False

def row_source(d,old,i):
    physical=included(d,old).index(i)
    original=old.values[physical] if old.values else ('','','')
    code=old.codes[physical] if old.codes else ()
    return (d.names[i],code,original,(d.std[i],d.result[i],d.notes[i]))

def differences(i,prior,proposed):
    return tuple(k for k in (0,2) if prior[k] and proposed[k] and prior[k]!=proposed[k]
                 and not (i==4 and k==0 and prior[k]=='±100' and proposed[k]=='100'))

def conflicts(d,i,prior,proposed):
    return tuple(k for k in differences(i,prior,proposed) if (i,FIELDS[k]) not in d.overwrite)

def speed(text):
    v=br_rules.reading(text,'Max Speed')
    require(v and float(v)>0,'Max Speed는 0보다 큰 숫자로 입력하세요. 단위는 mm/s입니다.')
    return v

def review(d,old,i,changes,keep=False,*,allow_existing=False):
    """Authorise only this proposal and this exact persisted row."""
    source=row_source(d,old,i)
    prior,proposed=source[2:]
    require(old.complete() or not set(conflicts(d,i,prior,proposed)).difference(changes) or keep,'도우미 값과 다른 ERP 값을 확인하고 기존 값 유지를 선택하세요.')
    values=[None]*3
    for k,text in changes.items():
        require(k in (0,1,2) and (not prior[k] or allow_existing),'이미 저장된 ERP 값은 수정할 수 없습니다.')
        require(isinstance(text,str) and len(text)<=120 and all(c.isprintable() for c in text),
                '한 줄에 120자 이내로 입력하세요.')
        text=text.strip()
        require(text or (k==2 and not prior[k]),'기준치 또는 측정값을 입력하세요.')
        if i==3 and k in (0,1):text=speed(text)
        if i in READINGS and k==1:
            raise ValueError('실측값은 실측 입력란에 반영하세요.')
        values[k]=text
    if not old.complete() and i==3 and not prior[0] and not proposed[0] and values[0] is None and values[1]:
        values[0]=values[1]
    return Review(source,tuple(values),bool(keep))

def numeric_reading(i,value):
    if i not in READINGS or not value:return False
    try:return bool(br_rules.reading(value,READINGS[i],i!=2))
    except ValueError:return False

def prepare(d,old,actual,examples=None,edits=None,*,replace_readings=False):
    """Preserve persisted cells unless the operator selected this particular replacement."""
    replace_readings=replace_readings and not old.complete()
    done=old.complete()
    plan=replace(d,overwrite=set() if done else d.overwrite.copy(),blank_rows=set() if done else d.blank_rows.copy(),assigned={},replace_readings=replace_readings,std=d.std.copy(),result=d.result.copy(),notes=d.notes.copy(),hints=d.hints.copy())
    errors=[]
    edits=edits or {}
    for k,i in enumerate(included(d,old)):
        prior=old.values[k] if old.values else ('','','')
        std,res,note=prior
        edit=edits.get(i)
        if edit and edit.source!=row_source(d,old,i):
            errors.append(f'{i+1}행 변경됨 · 다시 확인')
            plan.hints[i]='저장값 또는 설정 변경 · 더블클릭 후 다시 확인'
            edit=None
        if done:edit=None
        if i in d.unresolved and not done:errors.append(d.hints[i])
        if edit:
            for col,val in enumerate(edit.changes):
                if val and not edit.shared:plan.overwrite.add((i,FIELDS[col]))
        conflict=conflicts(plan,i,prior,(d.std[i],d.result[i],d.notes[i]))
        manual=bool(replace_readings and i in READINGS and actual.get(i) and d.result[i]!='N/A' and res and not numeric_reading(i,res))
        change=replace_readings and (numeric_reading(i,res) or manual) and d.result[i]!='N/A'
        if i in READINGS and d.result[i]!='N/A' and (not res or change):
            try:plan.result[i]=br_rules.reading(actual.get(i,d.result[i]),READINGS[i],i!=2)
            except ValueError as exc:errors.append(str(exc))
            else:
                if manual and numeric_reading(i,plan.result[i]):plan.overwrite.add((i,FIELDS[1]))
                if not plan.result[i] and examples and i in examples:
                    plan.assigned[i]=examples[i][0]
                    plan.result[i]=plan.assigned[i]
        if edit:
            for field,(array,val) in enumerate(zip((plan.std,plan.result,plan.notes),edit.changes)):
                if val is not None and (not prior[field] or (i,FIELDS[field]) in plan.overwrite):array[i]=val
            if any(v is not None for v in edit.changes):plan.hints[i]='직접 입력'+(' · mm/s' if i==3 else '')
            if edit.shared:plan.hints[i]='동일 품번 적용 · mm/s'
        if conflict:
            if edit and edit.keep:plan.hints[i]='ERP 기존 값 유지 · 확인 완료'
            else:
                errors.append(f'{i+1}행 기존 기준치·비고 확인')
                plan.hints[i]='ERP 값 다름 · 더블클릭 후 확인'
        for col,(array,value) in enumerate(zip((plan.std,plan.result,plan.notes),prior)):
            if (i,FIELDS[col]) in plan.overwrite:continue
            if value and not (array is plan.result and change and numeric_reading(i,plan.result[i])):
                array[i]=value
        if not plan.result[i] and i not in plan.blank_rows:
            errors.append(READINGS.get(i) or d.hints[i] or d.names[i])
        if i==3 and res and plan.alternative_speed and (i,FIELDS[1]) not in plan.overwrite:
            plan.hints[i]='ERP 기존 측정값' if std else 'ERP 기존 측정값 · 기준치 '+plan.hints[i]
        if note==sample_values.ORIGIN:
            errors.append(f'{i+1}행 이전 선정값 확인 필요')
        if i in READINGS and plan.result[i] not in ('','N/A'):
            try:
                val=float(plan.result[i].removeprefix('±'))
                limit=float(plan.std[i].removeprefix('±')) if plan.std[i] else None
                if limit is not None and val>limit:errors.append(READINGS[i]+' 기준 초과')
            except ValueError:errors.append(READINGS[i]+' 기준·실측 확인')
    return plan,errors

def correction_rows(d,old):
    return {r for r in READINGS if d.result[r]!='N/A' and old.values[r][1]!='N/A'}

def revision_changes(d,old):
    return tuple((r,col,before,after) for k,r in enumerate(included(d,old))
                 for col,(before,after) in enumerate(zip(old.values[k],(d.std[r],d.result[r],d.notes[r])))
                 if before!=after)

def old_labels(plan,old):
    # Only the three readings ever received the legacy suffix.
    if not old.values:return {}
    return {r:before for r in READINGS for before in [old.values[r][2]]
            if before!=sample_values.visible_note(r,before)
            and plan.notes[r]==sample_values.visible_note(r,before)
            and (r,FIELDS[2]) in plan.overwrite}

def clean_notes(plan,old):
    if not old.values:return plan
    p=replace(plan,notes=plan.notes.copy(),overwrite=plan.overwrite.copy())
    for r in READINGS:
        prior=old.values[r][2]
        if p.notes[r]!=prior:continue
        remaining=sample_values.visible_note(r,prior)
        if remaining!=prior:
            p.notes[r]=remaining
            p.overwrite.add((r,FIELDS[2]))
    if old.complete():p.corrections=revision_changes(p,old)
    return p

def note_file(job):
    folder=Path(os.environ.get("LOCALAPPDATA",os.environ.get("TMPDIR",".")))/"ERP_AutoInput"/"note-history"
    key=hashlib.sha256((job.unit+'|'+job.order).encode()).hexdigest()
    return folder/(key+'.jsonl')

def remember(j,p,old):
    labels=old_labels(p,old)
    if not labels and not p.assigned:return
    rows=[]
    for r in sorted(set(labels)|set(p.assigned)):
        original=old.values[r] if old.values else ('','','')
        rows.append(dict(row=r,field=p.names[r],previous=original,reading=p.result[r],
                    unmeasured=r in p.assigned or original[1]==p.result[r]))
    data=dict(time=time.time(),order=j.order,serial=j.serial,product=j.product,key=j.key,rows=rows)
    path=note_file(j)
    try:
        path.parent.mkdir(parents=True,exist_ok=True)
        with path.open('a',encoding='utf-8') as f:
            f.write(json.dumps(data,ensure_ascii=False)+'\n')
            f.flush()
            os.fsync(f.fileno())
    except OSError as exc:
        raise ValueError("이전 비고와 미실측 이력을 보관할 수 없어 ERP 입력 전 중지했습니다.") from exc

def prior_unmeasured(jobs):
    # Compare both the production identity and value. Never infer a measurement.
    out=set()
    if not jobs:return out
    ids={(j.order,j.serial,j.product,j.key):i for i,j in enumerate(jobs)}
    try:
        with note_file(jobs[0]).open(encoding='utf-8') as f:
            for line in f:
                item=json.loads(line)
                i=ids.get(tuple(item[k] for k in ('order','serial','product','key')))
                if i is not None:
                    for row in item['rows']:
                        if row['unmeasured']:out.add((i,row['row'],row['reading']))
    except FileNotFoundError:pass
    except (OSError,ValueError,KeyError,TypeError) as exc:
        raise ValueError('이 PC의 이전 미실측 이력을 읽지 못했습니다.') from exc
    return out

def revision_issues(p,labels=()):
    errors=[]
    for r,k,_,value in p.corrections:
        if k==2 and r in labels:continue
        if not value and not (r in p.blank_rows and r in (12,13) and k<2 and not p.std[r] and not p.result[r]):
            errors.append(f'{r+1}행 입력값 확인')
        if r in READINGS and k in (0,1) and p.result[r]!='N/A':
            try:
                number=br_rules.reading(p.result[r],READINGS[r],r!=2)
                limit=p.std[r].removeprefix('±')
                if limit and float(number.removeprefix('±'))>float(limit):
                    errors.append(READINGS[r]+' 기준 초과')
            except ValueError:errors.append(READINGS[r]+' 기준·실측 확인')
    return errors

def correction_plan(d,old,entered,*,selected=None,edits=None,drives=()):
    """Start with the saved snapshot. Only user actions create a delta."""
    require(old.complete(),'완료된 성적서를 다시 조회하세요.')
    p=replace(d,std=['']*len(d.names),result=['']*len(d.names),notes=['']*len(d.names),
              hints=['ERP 기존 값']*len(d.names),replace_readings=False,assigned={},overwrite=set(),
              blank_rows=set(),unresolved=set(),corrections=())
    issues=[]
    for k,r in enumerate(included(d,old)):
        p.std[r],p.result[r],p.notes[r]=old.values[k]
        if r in drives and r in (12,13):
            if r in d.unresolved:issues.append(d.hints[r])
            elif r in d.blank_rows or (r,FIELDS[0]) in d.overwrite:
                p.std[r],p.result[r]=d.std[r],d.result[r]
                if r in d.blank_rows:p.blank_rows.add(r)
        edit=(edits or {}).get(r)
        if edit:
            if edit.source!=row_source(d,old,r):
                issues.append(f'{r+1}행 변경됨 · 다시 확인')
                continue
            for column,val in zip((p.std,p.result,p.notes),edit.changes):
                if val is not None:column[r]=val
    allowed=correction_rows(d,old)
    for r,text in {**(selected or {}),**entered}.items():
        if r not in allowed:
            issues.append('해당 없는 항목입니다.')
            continue
        try:
            value=br_rules.reading(text,READINGS[r],r!=2)
            require(value,READINGS[r]+' 실측값을 입력하세요.')
            before=p.result[r]
            if numeric_reading(r,before) and value==br_rules.reading(before,READINGS[r],r!=2):continue
        except ValueError:
            issues.append(READINGS[r]+' 실측값 확인')
            continue
        p.result[r]=value
        if r not in entered:
            p.assigned[r]=value
        elif p.notes[r]==sample_values.ORIGIN:issues.append(READINGS[r]+' 이전 선정값 비고 확인')
    p.corrections=revision_changes(p,old)
    p.overwrite={(r,FIELDS[k]) for r,k,_,_ in p.corrections}
    return p,issues+revision_issues(p)

def check_correction(d,old,labels=()):
    require(old.complete() and d.corrections and not d.replace_readings and
            d.corrections==revision_changes(d,old) and
            d.overwrite=={(r,FIELDS[col]) for r,col,_,_ in d.corrections} and
            not revision_issues(d,labels),'완료 축 수정 범위나 값이 변경됐습니다. 다시 확인하세요.')
    for r in d.assigned:
        require((r,FIELDS[1]) in d.overwrite and d.result[r]==d.assigned[r]
                and (r in labels or ((r,FIELDS[2]) not in d.overwrite and d.notes[r]==old.values[r][2])),
                '선정값과 기존 비고를 확인하세요.')

def snapshot(grid,d):
    return tuple(tuple(grid.read(i,col).strip() for col in FIELDS)
                 for i in range(len(d.names)) if not grid.row_map or grid.row_map[i] is not None)

def validate_screen(grid,d,old,final=False,*,cells=None,replacements=None):
    if cells is None:cells=snapshot(grid,d)
    if old.values:
        require(len(old.values)==len(cells),"ERP의 저장 항목 수가 바뀌었습니다.")
        bridge.validate_rows(grid.item_names,list(old.names))
    target=[]
    for k,row in enumerate(cells):
        i=k+int(len(cells)<len(d.names) and k>=10)
        want=(d.std[i],d.result[i],d.notes[i])
        previous=old.values[k] if old.values else ('','','')
        if d.corrections:
            require(tuple(row)==(want if final else previous),
                    f'{i+1}행 완료 축 화면과 저장값이 다릅니다. 다시 확인하세요.')
        for col,(value,expected,prior) in enumerate(zip(row,want,previous)):
            key=(i,FIELDS[col])
            if final and (key in d.overwrite or replacements and key in replacements):
                require(value==expected,f'{i+1}행 {FIELDS[col]} 교체 결과 불일치')
                continue
            if prior:require(value==prior,f'{i+1}행 기존 {FIELDS[col]} 변경 감지')
            if not final and replacements is not None and key in d.overwrite:
                require(expected or (col==2 and i in old_labels(d,old)) or (i in (12,13) and i in d.blank_rows and col<2),'빈칸 지정 범위를 확인하세요.')
                if value and value!=expected:replacements[key]=value
                continue
            if (not final and replacements is not None and d.replace_readings and col==1
                    and value!=expected and numeric_reading(i,value) and numeric_reading(i,expected)):
                replacements[key]=value
                continue
            if value and expected and value!=expected:
                require(i==4 and col==0 and value=='±100' and expected=='100',
                        f'{i+1}행 {FIELDS[col]} 불일치 · 다른 축의 값 또는 수정 여부 확인')
            if value and not prior and col in (1,2) and not expected:
                raise ValueError(f'{i+1}행 검토하지 않은 {FIELDS[col]} 확인')
            if final and expected:require(bool(value),f'{i+1}행 {FIELDS[col]} 미입력')
        require(want[1] or (i in (12,13) and i in d.blank_rows and not want[0]),f'{i+1}행 측정값 확인 필요')
        target.append(tuple(w if replacements and (i,field) in replacements else v or w
                            for field,v,w in zip(FIELDS,row,want)))
    return tuple(target)

def run(tasks,ui,read,stop,report,probe=False,*,approved=False,begin_read=None,on_saved=None,review_notes=False):
    """Run in a single COM apartment. Never retry a potentially dispatched save."""
    def guard():
        require(not stop(),"중지 요청 · ERP에서 마지막 축을 확인하세요.")
    require(tasks and len({j.order for j,_,_ in tasks})==1,"수주를 확인하세요.")
    for reason in unique([j for j,_,_ in tasks]):require(not reason,reason)
    if not probe:
        for job,d,old in tasks:
            labels=old_labels(d,old)
            if labels:require(review_notes and approved,'비고 변경 확인이 필요합니다.')
            if d.corrections:
                require(approved,'완료 축 수정 확인이 필요합니다.')
                check_correction(d,old,labels)
            if not d.assigned:continue
            require(approved,"선정값 사용 확인이 필요합니다.")
            sample_values.validate(engine.product_for(job),d.assigned)
            require(all(d.result[r]==v for r,v in d.assigned.items()),"검토한 선정값이 변경됐습니다.")
    for job,d,old in tasks:
        guard()
        report(job,"저장 내역 대조")
        current=read(job,d)
        if current.complete() and not d.corrections:
            report(job,"기존 작성 완료")
            continue
        require(current==old,"검토 이후 저장값이 변경됐습니다. 다시 조회하세요.")
        guard()
        report(job,"시리얼 이동 · 일반 탭 확인")
        grid=ui.open(job,d)
        if probe:
            grid.verify(job,d.names)
            ui.action()
            report(job,"화면 확인 완료")
            return
        labels=old_labels(d,old)
        if review_notes:remember(job,d,old)
        target=None
        replacements={}
        if d.replace_readings:require(approved,'기존 측정값 교체 확인이 필요합니다.')
        def precheck():
            nonlocal target
            guard()
            if hasattr(ui,'preflight'):ui.preflight(grid)
            else:ui.action()  # resolve the save control before any edits
            cells=snapshot(grid,d)
            target=validate_screen(grid,d,old,cells=cells,replacements=replacements)
            if replacements:
                require(approved,'기존 값 교체 확인이 필요합니다.')
                # A tab switch may expose the previous serial's values briefly.
                # Re-identify the target and rebuild the plan from live cells.
                if hasattr(grid,'end_planning'):grid.end_planning()
                grid.prepared=False
                guard()
                grid.verify(job,d.names)
                ui.action()
                cells=snapshot(grid,d)
                first=dict(replacements)
                replacements.clear()
                target=validate_screen(grid,d,old,cells=cells,replacements=replacements)
                require(all(first.get(k)==v for k,v in replacements.items()),
                        '화면을 다시 읽는 동안 교체 대상이 바뀌었습니다. ERP를 확인하세요.')
                require(read(job,d)==old,'교체 전 ERP 저장값 변경 · 다시 조회하세요.')
            guard()
            report(job,"측정값 교체 및 입력 중" if replacements else "빈칸 입력 중")
            indices=(r for r in range(len(d.names)) if not grid.row_map or grid.row_map[r] is not None)
            return {r:dict(zip(FIELDS,row)) for r,row in zip(indices,cells)}
        # Feed selections through the same validation and write path as single-axis entry.
        results=['' if r in d.assigned else v for r,v in enumerate(d.result)]
        notes=['' if r in d.assigned else v for r,v in enumerate(d.notes)]
        action=None
        def final_check():
            nonlocal action
            guard()
            if hasattr(ui,'first_delays') and hasattr(grid,'entered') and getattr(grid,'first_send',None) is not None:
                ui.first_delays.append(grid.first_send-grid.entered)
                if hasattr(ui,'first_parts') and hasattr(grid,'table_ready') and hasattr(grid,'plan_ready'):
                    ui.first_parts.append((grid.table_ready-grid.entered,
                        grid.plan_ready-grid.table_ready,grid.first_send-grid.plan_ready,
                        int(bool(getattr(grid.reader,'local_count',0)))))
            report(job,"저장 전 대조")
            if begin_read:begin_read(job.serial)
            action=ui.save_control() if hasattr(ui,"save_control") else ui.action()
            cells=grid.final_cells(job,d.names,FIELDS) if hasattr(grid,'final_cells') else None
            if cells is None:
                grid.verify(job,d.names)
                cells=snapshot(grid,d)
            require(validate_screen(grid,d,old,True,cells=cells,replacements=replacements)==target,"입력 중 표가 변경되어 중지했습니다.")
            guard()
            require(read(job,d)==old,"입력 중 ERP 저장값이 변경됐습니다. 저장하지 않았습니다.")
        standards=d.std
        if d.corrections:
            # Never re-enter unchanged editor contents or fill unrelated empty cells.
            standards=['']*len(d.names)
            notes=['']*len(d.names)
            results=['']*len(d.names)
            for row,col,_,value in d.corrections:
                if col==1 and row in d.assigned:continue
                (standards,results,notes)[col][row]=value
        for r in labels:notes[r]=d.notes[r]
        bridge.write_cells(grid,job,d.names,standards,notes,stop,results=results,legacy_notes=labels,
                           assigned=d.assigned,precheck=precheck,final_check=final_check,replacements=replacements,approved_cells=d.overwrite if approved else ())
        guard()
        require(action is not None,"저장 버튼을 확인하지 못했습니다.")
        report(job,"저장 요청 · 결과 확인 중")
        ui.save(action)
        for delay in (0,.09,.23,.63):
            if delay:time.sleep(delay)
            guard()
            proof=read(job,d)
            if proof.values==target and (not old.codes or proof.codes==old.codes):
                bridge.validate_rows(list(proof.names),grid.item_names)
                break
            guard()
        else:raise ValueError("저장 결과 불일치 · 다시 저장하지 않고 중지했습니다.")
        if on_saved:on_saved(job,proof)
        report(job,"저장 확인 완료")
