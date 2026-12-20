"""BR and MR inspection ranges from the reference table."""
import re
from decimal import Decimal

# size: sound S, sound P, repeatability S, repeatability P, LM torque
BANDS = {
    90:  ((69,73), (69,75), (72,84), (78,88), '50'),
    120: ((70,74), (70,75), (72,84), (78,88), '50'),
    160: ((70,74), (70,76), (72,84), (78,88), '60'),
    200: ((71,75), (72,77), (74,86), (80,90), '101'),
    230: ((71,75), (72,77), (74,86), (80,90), '101'),
    300: ((72,77), (73,78), (74,86), (80,90), ''),
}

MR_BANDS = {
    50:  ((68,72), (68,74), (72,84), (78,88), '50'),
    60:  ((69,74), (69,76), (72,84), (78,88), '50'),
    80:  ((70,75), (71,77), (74,86), (80,90), '60'),
    110: ((70,75), (71,77), (74,86), (80,90), '101'),
}
BANDS_BY_FAMILY = {"BR": BANDS, "MR": MR_BANDS}


def supported(p):
    return bool(p and p["크기"] in BANDS_BY_FAMILY.get(p["계열"], {}))


def references(p):
    size=p['크기']
    stroke=int(p['스트로크'] or 0)
    family=p.get('계열','BR')
    model_bands=BANDS_BY_FAMILY.get(family, {})
    if size not in model_bands or stroke<=0:
        raise ValueError("모델 크기와 스트로크를 확인하세요.")
    row=model_bands[size]
    # Relative position within a reference interval, never a test result.
    weight=.25*tuple(model_bands).index(size)/(len(model_bands)-1)+.75*stroke/(stroke+1000)
    def point(limits):
        low,high=limits
        return low+int((high-low)*weight+.5)
    is_p=p['방식']=='P'
    sound=row[int(is_p)]
    noise=point(sound)
    if is_p:noise=min(sound[1],max(noise,point(row[0])+1))
    repeat=row[2+int(is_p)]
    parallel=None if family=="MR" or size==90 else (6 if stroke<500 else 8 if stroke>=800 else 7)
    return (sound,noise),(repeat,point(repeat)),parallel

def reading(value,label,pm=False):
    value=value.strip()
    if not value:return ''
    if not re.fullmatch(r'[0-9]{1,5}(?:\.[0-9]{1,4})?',value.removeprefix('±') if pm else value):
        raise ValueError(label+" 실측값을 숫자로 입력하세요.")
    return '±'+value.removeprefix('±') if pm else value

def model(value):
    value=value.strip().upper()
    if not re.fullmatch(r'[A-Z0-9][A-Z0-9_ +./#()\-]{0,63}',value):
        raise ValueError("실물 품번의 길이와 기호를 확인하세요.")
    return value

def apply(d,p,c):
    size=p['크기']
    (sound,noise),(repeat,accuracy),parallel=references(p)
    std,res,hint=d.std,d.result,d.hints
    std[2],std[4]='80','100'
    for idx,bounds,ref,actual,label,unit in (
        (2,sound,noise,c.noise,'소음','dB'),
        (4,repeat,accuracy,c.accuracy,'반복정밀도','㎛')):
        pm=idx==4
        d.references[idx]=reading(str(ref),label,pm)
        hint[idx]=f"계산값 {d.references[idx]} · {bounds[0]}~{bounds[1]} {unit}"
        res[idx]=reading(actual,label,pm)
        if res[idx] and Decimal(res[idx].removeprefix("±"))>int(std[idx]):
            d.warnings.append(label+" 기준 초과 · 실측 확인")
    torque=BANDS_BY_FAMILY[p["계열"]][size][4]
    if size==300:
        torque={'M6':'101','M8':'246'}.get(c.lm,'')
        hint[6]=c.lm if torque else 'M6 / M8 선택 필요'
        if not torque:d.warnings.append('BR300 LM 규격 선택 필요')
    else:hint[6]=p['시리즈']+' 공통'
    std[6]=res[6]=torque
    if parallel is None:
        res[7]='N/A'
        hint[7]=p['시리즈']+' · Wide'
    else:
        hint[7]=f'계산값 ±{parallel} · ±4~8 ㎛'
        d.references[7]=f'±{parallel}'
        res[7]=reading(c.parallel,'LM 평행도',True)
    return d
