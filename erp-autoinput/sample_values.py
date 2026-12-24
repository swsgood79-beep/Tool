"""Rule-based selections. Keep them distinct from instrument readings."""
import random

import br_rules
import inspection


def bands(p):
    """Map row number to inclusive bounds, preferred value, sign and unit."""
    if not p or not p["스트로크"] or p["방식"] not in ("S","P"):
        return {}
    size,stroke=p["크기"],int(p["스트로크"])
    if stroke<=0:return {}
    pulley=p["방식"]=="P"
    if br_rules.supported(p):
        (sound,noise),(repeat,accuracy),parallel=br_rules.references(p)
    elif p["계열"]=="AR" and size in inspection.SIZES:
        noise,sound=inspection.ar_sound(size,stroke,pulley)
        repeat=(7,12 if size<=90 else 14) if pulley else (6,8)
        weight=.25*inspection.SIZES.index(size)/(len(inspection.SIZES)-1)+.75*stroke/(stroke+500)
        accuracy=repeat[0]+(repeat[1]-repeat[0])*weight
        parallel=None if size<=90 else 6 if stroke<500 else 8 if stroke>=800 else 7
    else:return {}
    ranges={2:(sound,noise,"","dB"),4:(repeat,accuracy,"±","㎛")}
    if parallel is not None:ranges[7]=((6,8),parallel,"±","㎛")
    if inspection.is_idle(p):
        for i in inspection.IDLE_ROWS:
            ranges.pop(i,None)
    return ranges


def draw(ranges,previous=None,rng=random,*,different_each=False,stored=None):
    """Weight integers near the model's nominal point. Avoid identical sets."""
    result={}
    for i,((low,high),target,sign,unit) in ranges.items():
        values=range(low,high+1)
        if different_each and previous and i in previous and low<high:
            values=[n for n in values if f"{sign}{n}"!=previous[i][0]]
            # Repeated redraws should still produce a change from the saved report.
            if stored and i in stored and len(values)>1:
                values=[n for n in values if f"{sign}{n}"!=stored[i]]
        width=max(.5,(high-low)/4)
        weights=[1/(1+((n-target)/width)**2) for n in values]
        val=rng.choices(values,weights=weights,k=1)[0]
        result[i]=(f"{sign}{val}",f"{sign}{low}~{high} {unit}")
    if result and result==previous:
        mutable=[i for i,((lo,hi),_,_,_) in ranges.items() if lo<hi]
        if not mutable:return result
        i=rng.choice(mutable)
        (low,high),_,sign,_=ranges[i]
        alternatives=[f"{sign}{n}" for n in range(low,high+1) if f"{sign}{n}"!=result[i][0]]
        result[i]=(rng.choice(alternatives),result[i][1])
    return result

# Recognize the note used by 0.24 on existing ERP records.
ORIGIN = "미실측·난수"


# Versions 0.55–0.58 appended this exact token, optionally after a memo.
LEGACY_NOTE = "규칙 선정(미실측)"

def visible_note(row, text):
    if row not in (2,4,7):return text
    suffix=" · "+LEGACY_NOTE
    while text.endswith(suffix):
        text=text[:-len(suffix)]
    return "" if text==LEGACY_NOTE else text

def validate(product, selected):
    limits=bands(product)
    for i,value in selected.items():
        if i not in limits:
            raise ValueError("선정 대상이 아닌 항목입니다.")
        (lo,hi),_,sign,_=limits[i]
        if value not in {sign+str(x) for x in range(lo,hi+1)}:
            raise ValueError(f"{i+1}행 선정값이 품번별 범위 또는 형식과 다릅니다.")
