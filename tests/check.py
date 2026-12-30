import openpyxl
for filename in ('edge','sample'):
 b=openpyxl.load_workbook('build/'+filename+'.xlsx')
 assert b.sheetnames==['품목 순위','선택 품번 월별','청구 상세']
 a,m,d=b.worksheets
 assert m['E15'].value==a['E3'].value==sum(r[4].value for r in d.iter_rows(min_row=3) if r[3].value=='EA')
 if filename=='edge':
  assert a['B3'].value=='00123' and a['C3'].data_type=='s' and d['F3'].value=='0012'
 print(filename, a['E3'].value,m['E15'].value,d.max_row)
