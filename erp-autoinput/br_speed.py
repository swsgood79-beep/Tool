"""BR and MR Max Speed in mm/s. Ratios are read from the product, never from sample cells."""
from decimal import Decimal, ROUND_HALF_UP
import re

# BR model size -> (PCD in mm, available motor speeds in rpm).
ROWS = {
    90:  ('23.87', (3000,)),
    120: ('33.42', (3000,)),
    160: ('33.42', (3000,)),
    200: ('50.93', (3000,2000)),
    230: ('50.93', (3000,2000)),
    300: ('50.93', (2000,)),
}

# PCD and RPM columns from the MR rows of BR.xlsx.
MR_ROWS = {
    50:  ('33.42', (3000,)),
    60:  ('44.56', (3000,2000)),
    80:  ('56.02', (3000,2000)),
    110: ('76.39', (3000,2000)),
}


def model_row(product):
    table = MR_ROWS if product['계열']=='MR' else ROWS if product['계열']=='BR' else {}
    return table.get(product['크기'])


MOTOR_RPM = {'20':3000, '40':3000, '75':3000, '1K':2000, '1.5K':2000, '2K':2000}

def ratio(product):
    if product['계열'] not in ('BR','MR'):return None
    token=product['감속기']
    if not re.fullmatch(r'R[0-9]+(?:\.[0-9]+)?',token):return None
    r=Decimal(token[1:])
    return r if r>0 else None

def rpm_for(product):
    row=model_row(product)
    if row is None:return None
    _,available=row
    motor=product['모터']
    value=MOTOR_RPM.get(motor[:-1]) if motor.endswith(('N','B')) else None
    if product['계열']=='MR' and motor in ('10N','10B'):value=3000
    if value is not None:return value if value in available else None
    return available[0] if len(available)==1 else None

def raw_speed(size,rpm,reduction):
    return _raw_speed(ROWS[size],rpm,reduction)

def _raw_speed(row,rpm,reduction):
    pcd,available=row
    if rpm not in available or reduction<=0:raise ValueError("BR 회전수와 감속비를 확인하세요.")
    return Decimal(pcd)*Decimal('3.14')*rpm/60/reduction

def formatted(value):
    return str(value.quantize(Decimal('1'),rounding=ROUND_HALF_UP))

def calculate(product,selected=None):
    reduction=ratio(product)
    if reduction is None:return '', '감속비 확인 필요'
    rpm=selected or rpm_for(product)
    if not rpm:return '',f"{product['감속기']} · RPM 선택 필요"
    row=model_row(product)
    if not row:return '', '모델별 RPM 확인 필요'
    value=formatted(_raw_speed(row,rpm,reduction))
    if Decimal(value)<=0:return '', '감속비 확인 필요'
    return value,f"{product['감속기']} · {rpm:,} RPM"+(' (선택)' if selected else '')

def candidates(product):
    reduction=ratio(product)
    row=model_row(product)
    if reduction is None or row is None:return {}
    return {rpm:formatted(_raw_speed(row,rpm,reduction)) for rpm in row[1]}
