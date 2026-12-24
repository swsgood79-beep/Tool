"""검사성적서 입력 도우미 · 형번 분석과 CSV 규칙"""
import csv
import fnmatch
import os
import re
import sys
import threading
import time

SEG_NAMES = ["시리즈", "타입", "스트로크", "모터", "감속기", "버전"]
COND_COLS = ["계열", "방식", "시리즈", "타입", "모터", "감속기", "버전"]
RULE_COLS = COND_COLS + ["항목", "기준치", "측정값", "메모"]
SERIES_ALIASES = {"AG": "AR", "BG": "BR", "ACR": "AR", "BCR": "BR", "CMR": "MR"}
AG_BG_RULE_SIZES = {140: 120, 180: 160}
MODEL_PREFIX = r"-[A-Z][A-Z0-9]*-"
AR_MODEL_PREFIX = r"-(?:2SN1?|[A-Z][A-Z0-9]*)-"
BR_MODEL_PREFIX = r"-(?:2SR1|[A-Z][A-Z0-9]*)-"
SINGLE_STROKE = r"\d+(?:\(\d+\))?"
AG_BG_DIMENSIONS = r"\d+/\d+/\d+"
PRODUCT_RE = re.compile(
    rf"(?:(?:ACR|ACM|CMR|MR)\d{{2,4}}{MODEL_PREFIX}{SINGLE_STROKE}"
    rf"|AR\d{{2,4}}{AR_MODEL_PREFIX}{SINGLE_STROKE}"
    rf"|(?:BR|BCR)\d{{2,4}}{BR_MODEL_PREFIX}{SINGLE_STROKE}"
    rf"|(?:AG|BG)\d{{2,4}}{MODEL_PREFIX}(?:{AG_BG_DIMENSIONS}|{SINGLE_STROKE}))"
    r"(?:-(?:R\d+\.\d+|1\.5K[NB]|[A-Z0-9]+)){2,}(?:#[A-Z0-9]+)?"
)

# ERP 화면 순서 그대로 — 앞 14개는 공통, 뒤는 S/P 방식별
COMMON_ITEMS = [
    "Pay Load", "Max. Travel", "Sound Level", "Max Speed", "반복정밀도", "Homing (5회)",
    "LM Guide장착시 TORQUE", "LM GUIDE간 평행도(Wide type제외)", "Sensor 종류",
    "Slide Table표준,비표준", "Slide 구름저항 측정", "Block 기준 Torque",
    "Motor 사양확인", "감속기 사양확인",
]
TYPE_ITEMS = {
    "S": ["S-Type Coupling 확인", "S-Type Coupling Torque 체결확인"],
    "P": ["P-Type Power Lock 체결Torque", "P-Type Pulley Plate 간격확인", "P-Type Pulley, Belt 확인"],
}
TYPE_NAMES = {"S": "S-TYPE(커플링)", "P": "P-TYPE(풀리)"}
ALL_ITEMS = COMMON_ITEMS + TYPE_ITEMS["S"] + TYPE_ITEMS["P"]


def items_for(prod):
    return COMMON_ITEMS + TYPE_ITEMS[prod["방식"] if prod else "S"]


SAMPLE_RULES = [
    # 계열, 방식, 시리즈, 타입, 모터, 감속기, 버전, 항목, 기준치, 측정값, 메모
    ["*", "*", "*", "*", "*", "*", "*", "Max. Travel", "{스트로크}", "", "모든 제품: 스트로크 숫자 그대로"],
    ["*", "*", "*", "*", "94N", "*", "*", "Motor 사양확인", "", "", "← 94N 모터 사양을 기준치 칸에"],
    ["*", "*", "*", "*", "*", "R07", "*", "감속기 사양확인", "", "", "← R07 감속기 사양을 기준치 칸에"],
    ["MR/BR", "S", "*", "*", "*", "*", "*", "S-Type Coupling 확인", "", "", "← MR·BR 계열 S-TYPE 전용"],
    ["AR", "P", "*", "*", "*", "*", "*", "P-Type Power Lock 체결Torque", "", "", "← AR 계열 P-TYPE 전용"],
    ["AR", "*", "*", "*", "*", "*", "*", "Max Speed", "", "", "← AR 계열 공통값"],
]


def base_dir():
    if getattr(sys, "frozen", False):
        return os.path.dirname(sys.executable)
    if getattr(__loader__, "archive", None):
        # The launcher runs signed packages with the original install folder as cwd.
        return os.getcwd()
    return os.path.dirname(os.path.abspath(__file__))


def norm(s):
    return re.sub(r"\s+", "", str(s)).lower()


# ---------------------------------------------------------------- 분석·규칙
def parse_product(name):
    """'MR080-ML-3200-94N-R07-V3' → {'시리즈': 'MR080', ...}.  형식이 아니면 None"""
    s = re.sub(r"\s+", "", name or "").upper()
    if not PRODUCT_RE.fullmatch(s):
        return None
    parts = s.partition("#")[0].split("-")
    version = [i for i, p in enumerate(parts) if i >= 3 and re.fullmatch(r"V[0-9]+", p)]
    if len(version) != 1:
        return None
    pos = version[0]
    options = parts[3:pos]
    prefix=re.match(r"[A-Z]+",parts[0])[0]
    size=int(parts[0][len(prefix):])
    rule_size=AG_BG_RULE_SIZES.get(size,size) if prefix in ("AG","BG") else size
    family="AR" if prefix=="ACM" else SERIES_ALIASES.get(prefix,prefix)
    if family in ("BR","MR"):
        ratios=[p for p in options if re.fullmatch(r"R[0-9]+(?:\.[0-9]+)?",p)]
        reducer=ratios[0] if len(ratios)==1 else ""
        motor=options[0] if options and re.fullmatch(r"(?:[0-9]+[A-Z]+|1\.5K[NB])",options[0]) else ""
    else:
        reducer=next((p for p in options if re.fullmatch(r"R[0-9]+",p)), "")
        motor=options[0] if options and re.fullmatch(r"[0-9]+[A-Z]+",options[0]) else ""
    lead=options[1] if len(options)>1 and options[1] in ("L","N","H") else ""
    dimensions=parts[2]
    if "/" in dimensions:
        stroke=dimensions.split("/")[1]
    elif family in ("AR","BR","MR") or dimensions.isdigit():
        stroke=dimensions.split("(")[0]
    else:
        stroke=""
    return {"리드":lead,"크기":rule_size,"제품명":s, "시리즈":parts[0], "계열":family, "타입":parts[1],
            "방식":"P" if parts[1].startswith("P") else "S",
            "스트로크":stroke,
            "모터":motor,"감속기":reducer,
            "버전":parts[pos]}


def describe(prod):
    fam = prod["계열"]
    parts = [f"{fam} 계열", TYPE_NAMES[prod["방식"]]]
    if prod.get("구동근거"):parts[1]+=" · "+prod["구동근거"]
    parts += [f"{k} {prod[k]}" for k in ("스트로크", "모터", "감속기", "버전") if prod[k]]
    return " · ".join(parts[:2])+"\n"+" · ".join(parts[2:])


def read_csv_any(path):
    for enc in ("utf-8-sig", "cp949"):
        try:
            with open(path, encoding=enc, newline="") as f:
                return list(csv.DictReader(f))
        except UnicodeDecodeError:
            continue
    raise ValueError("규칙.csv 글자 인코딩을 읽을 수 없어요")


def write_sample_rules(path):
    with open(path, "w", encoding="utf-8-sig", newline="") as f:
        w = csv.writer(f)
        w.writerow(RULE_COLS)
        w.writerows(SAMPLE_RULES)


def load_rules(path):
    rows = read_csv_any(path)
    rules = []
    for line_no, r in enumerate(rows, start=2):
        r = {k.strip(): (v or "").strip() for k, v in r.items() if k}
        if not r.get("항목"):
            continue
        r["_line"] = line_no
        rules.append(r)
    return rules


def cond_match(pattern, value):
    pattern = pattern.strip()
    if pattern in ("", "*"):
        return True
    return any(fnmatch.fnmatchcase(value.upper(), p.strip().upper())
               for p in pattern.split("/") if p.strip())


def specificity(rule):
    """정확한 코드(94N)는 2점, 와일드카드(9?N, R*)는 1점, 전체(*)는 0점"""
    score = 0
    for c in COND_COLS:
        v = rule.get(c, "").strip()
        if v not in ("", "*"):
            score += 1 if any(ch in v for ch in "*?[/") else 2
    return score


def find_item(items, key):
    """규칙의 '항목'을 화면 항목 번호로 찾기 (번호, 정확한 이름, 앞부분 일치 순)"""
    if key.isdigit() and 1 <= int(key) <= len(items):
        return int(key) - 1
    k = norm(key)
    for i, name in enumerate(items):
        if norm(name) == k:
            return i
    matches = [i for i,name in enumerate(items) if k and norm(name).startswith(k)]
    return matches[0] if len(matches) == 1 else None


def fill(template, prod):
    for field in re.findall(r"\{([^{}]+)\}",template):
        if not prod.get(field):
            return ""
        template = template.replace("{"+field+"}",prod[field])
    if re.search(r"[{}\x00-\x1f]",template) or len(template)>100:
        raise ValueError("규칙 입력값의 기호 또는 길이를 확인하세요.")
    return template.strip()


def compute(items, rules, prod):
    """→ (기준치 목록, 측정값 목록, 경고 목록)"""
    std = [""] * len(items)
    meas = [""] * len(items)
    best = {}  # (항목번호, 열) → 우선순위
    warns = []
    series = prod.get("시리즈", "")
    inherited = ""
    match = re.fullmatch(r"([A-Z]+)([0-9]+)", series)
    if match and match[1] in SERIES_ALIASES:
        prefix, digits = match.groups()
        if prefix in ("AG","BG"):
            digits = str(AG_BG_RULE_SIZES.get(int(digits), int(digits))).zfill(len(digits))
        inherited = SERIES_ALIASES[prefix] + digits
    for order, r in enumerate(rules):
        idx = find_item(items, r["항목"])
        if idx is None:
            if find_item(ALL_ITEMS, r["항목"]) is None:
                warns.append(f"{r['_line']}행: 항목 '{r['항목']}'을 찾을 수 없어요")
            continue  # 다른 방식(S/P) 전용 항목이면 조용히 넘어감
        if not all(cond_match(r.get(c, ""), prod.get(c, "")) for c in COND_COLS if c != "시리즈"):
            continue
        series_pattern = r.get("시리즈", "")
        matches_series = cond_match(series_pattern, series)
        if not matches_series and not (inherited and cond_match(series_pattern, inherited)):
            continue
        rank = (specificity(r), matches_series, order)  # 조건이 구체적일수록, 같으면 아래 줄이 우선
        for col, target in (("기준치", std), ("측정값", meas)):
            if r.get(col) and rank > best.get((idx, col), (-1, False, -1)):
                best[(idx, col)] = rank
                target[idx] = fill(r[col], prod)
    if any(meas):
        warns.append("CSV 측정값은 제외합니다. 실측 결과는 직접 기록하세요.")
    return std, [""]*len(items), warns


from dataclasses import dataclass

@dataclass(frozen=True)
class Part:
    name:str
    code:str
    qty:int
    request:str
    spec:str=""
    row:str=""

@dataclass(frozen=True)
class Job:
    order:str
    product:str
    serial:str
    seq:str
    unit:str
    key:str
    parts:tuple
    registered:bool=False  # INSCER_MST header exists. This says nothing about individual cells.
    conflict:bool=False
    raw:tuple=()

    def input_blocker(self):
        if self.unit in ("TEST","SCREEN"):return "샘플과 화면 감지 결과는 입력할 수 없습니다."
        if self.conflict:return "생산지시와 성적서의 시리얼이 다릅니다."
        if not self.serial.strip():return "시리얼을 확인할 수 없습니다."
        if not (self.unit and self.seq and self.key):return "생산지시 연결을 확인하세요."
        if not self.parts:return "청구 부품 연결을 확인하세요."
        return ""

def role(name):
    key=norm(name)
    return {"sensor":"센서","sensora":"센서 A","sensorb":"센서 B","coupling":"커플링",
            "ballscrew":"볼스크류","slidetable":"슬라이드","timingbelt":"벨트"}.get(key,"")

def product_for(job):
    """Use only the requisition rows joined to this order line and product."""
    prod=parse_product(job.product)
    if prod and prod['계열']=='MR' and any(
            role(part.name)=='벨트' and part.qty>0 for part in job.parts):
        prod['방식']='P'
        prod['구동근거']='청구 TIMING BELT'
    return prod


def plan(job,rules,where):
    prod=product_for(job)
    if not prod:
        raise ValueError("지원 전 품번입니다. 우선 AR / ACR / ACM / AG / MR / CMR / BR / BCR / BG 형번만 분석합니다.")
    items=items_for(prod)
    std,_,warnings=compute(items,rules,prod)
    notes=[""]*len(items)
    if not prod["스트로크"]:
        warnings.append("괄호 치수는 자동 입력하지 않습니다.")
    if job.conflict:
        warnings.append("생산지시와 성적서의 시리얼이 다릅니다.")
    if not job.serial:
        warnings.append("시리얼 없음")
    candidates={}
    for type_,idx in [("센서",8),("커플링",14)]:
        if type_=="커플링" and prod["방식"]=="P":
            continue
        ps=[p for p in job.parts if role(p.name).startswith(type_)]
        if not ps:
            warnings.append(type_+" 조회 내역 없음")
            continue
        if (len({p.request for p in ps})!=1 or any(not p.request or not p.code or p.qty<=0 for p in ps)
            or len({norm(p.name) for p in ps})!=len(ps)):
            warnings.append(type_+" 복수 청구 또는 수량 확인")
            continue
        val=" / ".join(p.code for p in sorted(ps,key=lambda p:p.name))
        if len(val)>100 or re.search(r"[\x00-\x1f]",val):
            warnings.append(type_+" 품번 길이·문자 확인")
            continue
        candidates[idx]=val
        if where=="비고":
            notes[idx]=val
        if where=="기준치":
            if std[idx] and std[idx]!=val:
                std[idx]=""
                warnings.append(type_+" 규칙 충돌")
            else:
                std[idx]=val
    return items,std,notes,candidates,warnings

def demo_jobs():
    return [
        Job("DEMO-001","AR300-S1-1700-EL-V1-S","TEST-001","1","TEST","1",(
            Part("SENSOR A","EE-SX674A",1,"DEMO-PR01"),Part("SENSOR B","EE-SX674",4,"DEMO-PR01"),
            Part("COUPLING","DEMO-CPL-01",1,"DEMO-PR01"))),
        Job("DEMO-001","AR160-PR1-250-75B-H-V3","TEST-002","2","TEST","2",(
            Part("SENSOR A","DEMO-SENSOR-P",2,"DEMO-PR02"),)),
        Job("DEMO-001","MR080-ML-3200-94N-R07-V3","TEST-003","3","TEST","3",(
            Part("COUPLING","DEMO-CPL-02",1,"DEMO-PR03"),Part("COUPLING","DEMO-CPL-03",1,"DEMO-PR04")))]
