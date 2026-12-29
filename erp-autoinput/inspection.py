"""Product-specific draft. Only confirmed inspection results can leave the preview."""
from dataclasses import dataclass, field, replace
import re, unicodedata
import engine as e
import br_rules, br_speed
from ar_speed import DATA, EXACT_SPEEDS

WATTS={'10':'100','20':'200','40':'400','75':'750','1K':'1K'}
MITSU={'10':'HG-KR13','20':'HG-KR23','40':'HG-KR43','75':'HG-KR73','1K':'HG-SR102'}
LEADS={'L':5,'N':10,'H':20}
SIZES=(40,50,60,70,90,120,160,200,230,300)

def ar_sound(size,stroke,pulley):
    """Return an indicative whole-dB level and range, never a measured value."""
    s_band,p_band=(
        ((59,64),(61,66)) if size<=60 else
        ((64,68),(66,68)) if size<=90 else
        ((66,68),(67,70)) if size<=200 else
        ((67,70),(68,72)))
    # Monotone interpolation within the user's bands. 500 mm is the
    # midpoint of the stroke contribution, not a mechanical limit.
    weight=.25*SIZES.index(size)/(len(SIZES)-1)+.75*stroke/(stroke+500)
    def level(band):
        low,high=band
        return low+int((high-low)*weight+.5)
    s=min(level(s_band),p_band[1]-1)
    return (max(level(p_band),s+1),p_band) if pulley else (s,s_band)

def txt(v):
    return unicodedata.normalize("NFKC",v).strip().upper()

def motor(part):
    if part[-1:] not in ('B','N') or part[:-1] not in MITSU:return '', ''
    return WATTS[part[:-1]],MITSU[part[:-1]]+('B' if part.endswith('B') else '')

def coupling(code):
    match=re.search(r'([0-9]+C(?:-[A-Z0-9]+)+)$',txt(code).split('(')[0].strip())
    if not match:return '', ''
    size=int(match[1].split("C")[0])
    val=50 if 0<size<=42 else {47:50,53:50,64:60,80:101}.get(size,'')
    return match[1],str(val)

SPEED_TABLE_WATT_EQUIVALENTS={"200":"400","400":"200"}

def matching_speed_key(key):
    if key in DATA:
        return key
    size,watt,diameter,lead=key
    equivalent=SPEED_TABLE_WATT_EQUIVALENTS.get(watt)
    if equivalent:
        alternate=(size,equivalent,diameter,lead)
        if alternate in DATA:
            return alternate
    return None

def speed_key(prod,job):
    screws={txt(p.code) for p in rows_for(job,"볼스크류")}
    if len(screws)!=1:return None
    m=re.match(r'^[A-Z -]*(\d{2})(\d{2})(?!\d)',screws.pop())
    if not m:return None
    requested=(50 if prod['크기']==40 else prod['크기'],motor(prod['모터'])[0],int(m[1]),int(m[2]))
    return matching_speed_key(requested) or requested

def table_speed(row,stroke):
    """Use the existing lower stroke breakpoint. Never extend a table."""
    limit,rated,points=row
    if not 0<stroke<=limit:return None
    first=min(points)
    if stroke<=first:return rated,first
    ref=max(n for n in points if n<=stroke)
    return points[ref],ref

def alternate_speeds(requested,stroke):
    """Keep screw diameter and lead fixed. Prefer the same frame at any wattage."""
    size,_,diameter,lead=requested
    same={}
    others={}
    for key,row in DATA.items():
        if key[2:]!=(diameter,lead):continue
        point=table_speed(row,stroke)
        if point is not None:
            (same if key[0]==size else others)[key]=point[0]
    return same,others

def lead_at_stroke(requested,stroke):
    """Estimate linear travel at the reference screw's stroke-specific RPM.

    Prefer the same screw diameter. With no covering row, compare the
    frame's other screws. Never project a row beyond its stroke limit.
    """
    size,watt,diameter,lead=requested
    if lead not in LEADS.values() or stroke<=0:return '',''
    # At 5 mm, exhaust both references for the same frame and screw
    # before comparing other frames. Prefer 10 to avoid mixing rounded RPMs.
    refs=(10,20) if lead==5 else (lead,)
    rows={}
    for key,row in DATA.items():
        if key[3] not in refs:continue
        point=table_speed(row,stroke)
        if point is not None:rows[key]=point[0]
    same_dia={k:v for k,v in rows.items() if k[2]==diameter}
    if same_dia:
        rows={k:v for k,v in same_dia.items() if k[0]==size} or same_dia
    else:
        # Do not switch to thicker screws past a known frame's travel.
        if diameter and any(k[0]==size and k[2]==diameter and k[3] in refs and
                            k[1]==watt for k in DATA):return '',''
        frame={k:v for k,v in rows.items() if k[0]==size}
        ratings={r[1]/k[3] for k,r in DATA.items() if k[0]==size}
        rows=frame or {k:v for k,v in rows.items() if DATA[k][1]/k[3] in ratings}
    for reference in refs:
        pool={k:v for k,v in rows.items() if k[3]==reference}
        if not pool:continue
        key=matching_speed_key((size,watt,diameter,reference))
        if key in pool:pool={key:pool[key]}
        values=set(pool.values())
        if len(values)!=1:
            return '',f"대체 속도 불일치 · 리드 {lead} · {stroke} mm · 허용 범위와 도면 확인"
        source=values.pop()
        value=source*lead/reference
        scope=f"Ø{diameter}" if same_dia else "리드 기준"
        detail=f"{source:g} × {lead}/{reference}" if reference!=lead else f"{len(pool)}개 사양"
        return f"{value:g}",f"대체 계산 · 리드 {lead} · {stroke} mm · {scope} · {detail}"
    return '',''

def speed(prod,code,*,table_watts=None):
    m=re.match(r'^[A-Z -]*(\d{2})(\d{2})(?!\d)',txt(code))
    if not m or int(m[1])<=0 or int(m[2])<=0:
        return '',"볼스크류 직경·리드 확인"
    diameter,lead=int(m[1]),int(m[2])
    size=prod["크기"]
    label=("040→050 · " if size==40 else "")+f"Ø{diameter} · 리드 {lead}"
    if prod["리드"] and LEADS[prod["리드"]]!=lead:
        marker=prod["리드"]
        return "",f"품번과 리드 불일치 · 품번 {marker} {LEADS[marker]} mm / 청구 볼스크류 {lead} mm (Ø{diameter})"
    watt=table_watts or motor(prod["모터"])[0]
    if watt:label+=f" · {watt}W"
    requested=(50 if size==40 else size,watt,diameter,lead)
    key=matching_speed_key(requested)
    stroke=int(prod["스트로크"] or 0)
    if stroke<=0:return '',label+" · 스트로크 확인"
    if key is not None:
        if key[1]!=watt:label+=f" · {key[1]}W 속도표 공용"
        confirmed=EXACT_SPEEDS.get(requested,{}).get(stroke)
        if confirmed is not None:
            return f"{confirmed:g}",label+f" · {stroke} mm 기준"
        point=table_speed(DATA[key],stroke)
        if point is not None:
            val,ref=point
            return f"{val:g}",label+f" · {ref} mm 기준"
    # A manually selected row in the table viewer is always checked on its own.
    if table_watts is None:
        same,others=alternate_speeds(requested,stroke)
        # If a listed row ended before this stroke, require agreement
        # across all frames that actually cover the requested stroke.
        matches=(same | others) if key is not None else (same or others)
        speeds=set(matches.values())
        if len(speeds)==1:
            source="동일 크기" if matches==same else "AR 비교표"
            hint=f"대체 계산 · Ø{diameter} · 리드 {lead} · {stroke} mm · {source} {len(matches)}개 사양"
            return f"{speeds.pop():g}",hint
        if speeds:
            return '',f"대체 속도 불일치 · Ø{diameter} · 리드 {lead} · {stroke} mm · 도면 확인"
        # If the exact table ended, only a matching screw diameter can
        # extend coverage. A thicker screw must not lift a known limit.
        if key is None:
            value,reason=lead_at_stroke(requested,stroke)
            if reason:return value,reason
    if key in EXACT_SPEEDS:
        return '',label+" · 속도 미등록 (100 mm 이하 또는 500 mm만 등록)"
    if key is not None:
        return '',label+f" · 허용 범위 확인 (최대 {DATA[key][0]} mm)"
    return '',label+f" · {stroke} mm 속도 근거 확인"

DRIVE_FIELDS=("motor","reducer","motor_model","reducer_model","motor_blank","reducer_blank")

@dataclass(frozen=True)
class Choices:
    sensor_b:bool=False
    lm:str=''
    motor:str=''
    reducer:bool=False
    noise:str=''
    accuracy:str=''
    parallel:str=''
    drawing_speed:str=''
    br_rpm:int=0
    motor_model:str=''
    reducer_model:str=''
    sensor_model:str=''
    motor_blank:bool=False
    reducer_blank:bool=False

@dataclass
class Draft:
    names:list
    std:list
    result:list
    notes:list
    hints:list
    warnings:list
    needs_b:bool=False

    # Display-only values are never eligible for ERP entry.
    references:dict=field(default_factory=dict)
    pending:dict=field(default_factory=dict)
    corrections:tuple=()  # (logical row, field index, saved value, reviewed value)
    replace_readings:bool=False
    overwrite:set=field(default_factory=set)  # logical row and ERP field title
    blank_rows:set=field(default_factory=set)
    unresolved:set=field(default_factory=set)
    assigned:dict=field(default_factory=dict)  # Reviewed rule selections, separate from actual readings.

    @property
    def alternative_speed(self):
        return "대체 계산 · " in self.hints[3]

    def preview_value(self,row):
        if self.result[row]:return self.result[row]
        if row in self.references:return self.references[row]
        return self.pending.get(row,"")

    def proposal(self,confirmed):
        # No generated numeric readings. Actual inspection is confirmed per row.
        for i,v in confirmed.items():
            if not self.result[i] or self.result[i]!=v:raise ValueError("확인한 검사값이 달라졌습니다.")
        return [confirmed.get(i,'') for i in range(len(self.names))]

def rows_for(job,kind):
    return [p for p in job.parts if e.role(p.name)==kind]

def sensor_source(job):
    # A labelled primary takes precedence. A plain SENSOR is a standalone model.
    return next((k for k in ('센서 A','센서','센서 B') if rows_for(job,k)),'')

def valid(part):
    return (bool(part.request and part.code.strip()) and part.qty>0 and len(part.code)<150
            and not re.search(r'[\x00-\x1f]',part.code))

def single(job,kind,d,idx):
    parts=rows_for(job,kind)
    codes={txt(p.code) for p in parts}
    if not parts or not all(valid(p) for p in parts) or len(codes)!=1 or len({p.request for p in parts})>1:
        d.hints[idx]=kind+(" 미조회" if not parts else " 중복·수량 확인")
        d.warnings.append(d.hints[idx])
        return ''
    return next(iter(codes))

IDLE_ROWS = (2, 4, 5)  # Sound Level, 반복정밀도, Homing

def is_idle(product):
    return "IDLE" in product.get("제품명","").upper()

def make(job,choice,rules,*,auto_sensor_b=False):
    p=e.product_for(job)
    if not p:raise ValueError("지원 전 품번 · 청구 원본을 확인하세요.")
    idle=is_idle(p)
    if idle:
        choice=replace(choice,noise="",accuracy="")
    draft=_make(job,choice,rules,p,auto_sensor_b=auto_sensor_b)
    if idle:
        for index in IDLE_ROWS:
            draft.result[index]="N/A"
            draft.hints[index]="IDLE · 해당 없음"
            draft.references.pop(index,None)
            draft.pending.pop(index,None)
    return draft

def _make(job,choice,rules,p,*,auto_sensor_b=False):
    names=e.items_for(p)
    blank=lambda:['']*len(names)
    d=Draft(names,blank(),blank(),blank(),blank(),[])
    size=p['크기']
    pulley=p["방식"]=="P"
    geared=br_rules.supported(p)
    if not geared and p['계열']!='AR':
        prev=e.plan(job,rules,'미리보기')
        d.std=prev[1]
        d.warnings=prev[4]+['해당 모델은 기존 규칙만 적용']
        return d
    ar_type=p["타입"]
    if not geared and (size not in SIZES or not (ar_type.startswith(('P','S')) or ar_type in ('2SN','2SN1'))):
        raise ValueError("AR 모델·타입 확인 필요 · 청구 원본만 표시합니다.")
    if not int(p['스트로크']):raise ValueError("스트로크가 0입니다.")
    if geared:
        d.std,_,d.warnings=e.compute(names,rules,p)
    a,b,n,h,w=d.std,d.result,d.notes,d.hints,d.warnings
    b[0]='N/A'
    a[1]=b[1]=str(int(p['스트로크']))
    h[1]='형번의 가운데 치수' if '/' in job.product.partition('#')[0] else '형번의 첫 치수'
    b[5]='Check'
    h[5]='5회 확인 후'
    if geared:
        br_rules.apply(d,p,choice)
        if choice.drawing_speed.strip():
            val=br_rules.reading(choice.drawing_speed,"도면 속도")
            if float(val)<=0:raise ValueError("도면 속도는 0보다 커야 합니다.")
            a[3]=b[3]=val
            h[3]="도면 입력 · mm/s"
        elif a[3]:
            b[3]=a[3]
            h[3]="규칙.csv · mm/s"
        else:
            a[3],h[3]=br_speed.calculate(p,choice.br_rpm)
            b[3]=a[3]
            if not a[3]:
                d.pending[3]="RPM 선택" if br_speed.ratio(p) else "감속비 확인"
                w.append(h[3])
    else:
        if job.parts and not rows_for(job,'볼스크류') and p['리드']:
            # No screw on this requisition. Do not infer a diameter or
            # override conflicting or malformed part records.
            lead=LEADS[p['리드']]
            requested=(50 if size==40 else size,motor(p['모터'])[0],None,lead)
            a[3],reason=lead_at_stroke(requested,int(p['스트로크']))
            h[3]='품번 기준 · '+(reason or '볼스크류 미조회 · 도면 확인')
            if not a[3]:w.append(h[3])
        else:
            screw=single(job,'볼스크류',d,3)
            if screw:
                a[3],h[3]=speed(p,screw)
                if not a[3]:w.append(h[3])
        b[3]=a[3]
        noise,(low,high)=ar_sound(size,int(p["스트로크"]),pulley)
        d.references[2]=str(noise)
        h[2]=f"계산값 {noise} · {low}~{high} dB"
        b[2]=br_rules.reading(choice.noise,'소음')
        h[4]='실측 범위 · '+(('±7~12' if pulley else '±4~8') if size<=90 else
                        ('±7~14' if pulley else '±4~10'))+' ㎛'
        if size==300:
            lm={'M6':'101','M8':'246'}.get(choice.lm,'')
            h[6]=choice.lm or "AR300 · 규격 선택 필요"
            if not lm:w.append(h[6])
        else:lm='50' if size<=120 else '60' if size==160 else '101'
        a[6]=b[6]=lm
        if size<=90:b[7]='N/A'
        else:
            st=int(p["스트로크"])
            h[7]="실측 범위 · "+("±6" if st<500 else "±8" if st>=800 else "±6~8")+" ㎛"
    kind=sensor_source(job)
    d.needs_b=kind=='센서 B'
    sensor=''
    # Batch approval authorizes the source only. Only an explicit choice
    # grants overwrite permission for a previously recorded sensor.
    waiting_b=d.needs_b and not (choice.sensor_b or auto_sensor_b)
    if waiting_b:
        h[8]="B만 존재 · 승인 대기"
        w.append(h[8])
    elif kind:
        sensor=single(job,kind,d,8)
    elif geared and choice.sensor_model.strip():
        sensor=br_rules.model(choice.sensor_model)
        kind='실물 확인'
    else:
        h[8]='센서 미조회'
        w.append(h[8])
    if sensor:
        n[8]='PM-Y65D' if sensor=='PM-Y65-D' else sensor
        b[8]='내장표준' if sensor.startswith('RS') else '외장포토'
        h[8]='청구 · SENSOR' if kind=='센서' else kind
        if d.needs_b and auto_sensor_b:h[8]='센서 B · 자동 승인'
    slides=rows_for(job,'슬라이드')
    if slides and all(valid(part) for part in slides):
        b[9]='표준' if all(re.search(r'-V[123]$',txt(part.code)) for part in slides) else '비표준'
        h[9]=f"슬라이드 {len(slides)}행"
    else:
        h[9]="슬라이드 확인"
        w.append(h[9])
    b[10]='N/A'
    b[11]='기준표'
    if geared:
        d.pending.update({6:'규격 선택',8:'B 승인 대기' if waiting_b else '센서 확인',9:'품번 확인',
                          12:'모터 확인',13:'감속기 확인',14:'커플링 확인',15:'토크 확인',16:'벨트 확인'})
        h[12]=p['모터'] or '모터 코드 없음'
        h[13]=p['감속기'] or '감속기 코드 없음'
    if choice.motor=='미쯔비시':
        _,a[12]=motor(p["모터"])
        if a[12]:
            b[12]='OK'
            h[12]='미쯔비시'
        else:
            h[12]=(p['모터'] or '미확인')+' · 모델 확인 필요'
            w.append('모터 코드 확인')
    elif choice.motor=='사급품 없음':
        a[12]=b[12]='N/A'
        h[12]='사급품 없음'
    elif choice.motor_model.strip():
        a[12]=br_rules.model(choice.motor_model)
        b[12]='OK'
        h[12]='실물 확인'
    elif not geared:h[12]='모터 선택 전'
    if choice.reducer:
        a[13]=b[13]='N/A'
        h[13]='사급품 없음'
    elif choice.reducer_model.strip():
        a[13]=br_rules.model(choice.reducer_model)
        b[13]='OK'
        h[13]='실물 확인'
    for row,clear,chosen in ((12,choice.motor_blank,choice.motor or choice.motor_model),
                             (13,choice.reducer_blank,choice.reducer or choice.reducer_model)):
        if clear:
            a[row]=b[row]=''
            h[row]='빈칸 지정 · 기존 기준치와 측정값 삭제'
            d.pending.pop(row,None)
            d.blank_rows.add(row)
        elif not chosen:continue
        elif not (a[row] and b[row]):
            d.unresolved.add(row)
            continue
        d.overwrite.update((row,key) for key in ('기준치','측정값1'))
    for row,chosen,keys in ((3,choice.drawing_speed or choice.br_rpm,('기준치','측정값1')),
                            (6,choice.lm,('기준치','측정값1')),
                            (8,(d.needs_b and choice.sensor_b) or (not kind or kind=='실물 확인') and choice.sensor_model,('측정값1','비고'))):
        if chosen and b[row]:
            d.overwrite.update((row,key) for key in keys if key!='기준치' or a[row])
    if pulley:
        a[14]=b[14]='110' if (p['계열']=='BR' and size in (230,300)) or (p['계열']=='MR' and size==110) else '70'
        if geared:h[14]=p['시리즈']+' P형 기준표'
        a[15]=b[15]='3'
        belt=single(job,'벨트',d,16)
        if belt:
            prefix,sep,_=belt.partition('-')
            if sep and re.fullmatch(r'[A-Z0-9]+',prefix):b[16]=prefix
            else:w.append('벨트 품번 확인')
    else:
        c=single(job,'커플링',d,14)
        if c:
            a[14],a[15]=coupling(c)
            h[14]=c
            if a[15]:h[15]=a[14].split('-')[0]+' 토크표'
            if a[14]:b[14]='OK'
            else:w.append('커플링 규격 확인')
            if a[15]:b[15]=a[15]
            else:
                h[15]='토크표 확인 필요'
                w.append(h[15])
    return d

def demos():
    def job(i,prod,parts):
        items=tuple(e.Part(name,code,1,'예시-'+str(i),'',str(j+1)) for j,(name,code) in enumerate(parts))
        return e.Job("DEMO-001",prod,f"TEST-00{i}",str(i),"TEST",str(i),items,raw=items)
    return [job(1,'AR120-S1-900(980)-40N-N-EL-V3-S',[
        ('BALL SCREW','BNK1510-TEST'),('SENSOR A','PM-Y65-D'),('SENSOR B','PM-Y65'),
        ('SLIDE TABLE','AR120-TEST-V3'),('SLIDE TABLE','AR120-TEST-V3#M'),('COUPLING','SDWA-42C-10-14')]),
        job(2,'AR160-PR1-250-75B-H-V3',[('BALL SCREW','BNK2020-TEST'),('SENSOR A','RS-TEST'),
            ('SLIDE TABLE','AR160-TEST-V2'),('TIMING BELT','S3M-15W-375L')]),
        job(3,'AR300-S1-1700-1KN-H-V1-S',[('BALL SCREW','BNK2520-TEST'),('SENSOR B','EE-SX674'),
            ('SLIDE TABLE','AR300-TEST-V1'),('COUPLING','TEST-80C-15-20')])]


def br_demos():
    jobs=[]
    for size,kind,stroke,motor,ratio in [(90,'S1',350,'20N','2.5'),(160,'PL',680,'75B','10'),(300,'PL',2400,'1KN','05')]:
        prod=f'BR{size:03}-{kind}-{stroke}-{motor}-R{ratio}-V3'
        last=('COUPLING','TEST-42C-08-14') if kind=='S1' else ('TIMING BELT','S3M-15W-375L')
        parts=(e.Part('SENSOR A','TEST-A',1,'DEMO-BR'),e.Part('SLIDE TABLE','TEST-V3',1,'DEMO-BR'),
               e.Part(*last,1,'DEMO-BR'))
        jobs.append(e.Job('DEMO-001',prod,f'TEST-BR{size}',str(len(jobs)+4),'TEST',prod,parts,raw=parts))
    parts=(e.Part('SLIDE TABLE','TEST-V3#M',1,'DEMO-BR'),e.Part('COUPLING','TEST-64C-19K6-22K6',1,'DEMO-BR'))
    jobs.append(e.Job('DEMO-001','BR200-SL1-2300(2440)-2KN-R15-V3','TEST-BR200','7','TEST','7',parts,raw=parts))
    return jobs
