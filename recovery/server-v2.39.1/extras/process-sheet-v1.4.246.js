(()=>{
'use strict';
const $=id=>document.getElementById(id);
const form=$('search'), robots=$('robots'), pages=$('pages'), status=$('status');
const url='/machining-admin/process-sheet';
const meta=['ticket','designer','worker','robotQty'];
const robotQty=$('robotQty');
let batch=null;
let groups=[],selection=[],listed=[],selectedOrder='',running=false;
const text=(tag,value)=>{
  const el=document.createElement(tag);el.textContent=value;return el;
};
function clearSheet(){
  pages.replaceChildren();$('parts').replaceChildren();$('print').disabled=true;
  batch=null;robotQty.disabled=true;robotQty.setCustomValidity('');
  $('settings').hidden=true;selection=[];listed=[];meta.forEach(id=>$(id).value='');
}
function reset(){
  clearSheet();groups=[];selectedOrder='';
  robots.replaceChildren(new Option('수주번호로 조회하세요',''));robots.disabled=true;
}
// One order quantity per order line, even when many parts refer to it.
// Keep different sites and component lists separate for inspection.
function groupOrders(rows){
  const lines=new Map(),batches=new Map();
  for(const part of rows){
    const key=JSON.stringify([part.unit,part.order,part.line,part.robot]);
    if(!lines.has(key))lines.set(key,[]);
    lines.get(key).push(part);
  }
  for(const parts of lines.values()){
    const r=parts[0],amount=qty(r.robot_qty);
    const valid=/^[1-9]\d{0,8}$/.test(amount)&&parts.every(p=>qty(p.robot_qty)===amount);
    const components=parts.map(p=>JSON.stringify([p.code,p.spec,p.name])).sort();
    const key=JSON.stringify([r.unit,r.order,r.robot,components,valid&&parts.every(p=>p.code)?null:r.line]);
    if(!batches.has(key))batches.set(key,{rows:[],lines:[],quantity:0});
    const batch=batches.get(key);
    batch.rows.push(...parts);
    batch.lines.push(r.line);
    batch.quantity+=valid?Number(amount):0;
  }
  return Array.from(batches.values());
}
function show(data){
  status.textContent=data.message;
  if(!data.rows?.length)return;
  selectedOrder=data.order;
  groups=groupOrders(data.rows);
  robots.replaceChildren(new Option('출력할 로봇을 선택하세요',''));
  groups.forEach(({rows,lines,quantity},i)=>{
    const r=rows[0],count=quantity&&quantity<=999999999?quantity+'대':'수량 확인';
    robots.add(new Option(r.robot+'  ·  '+count+'  ·  '+lines.join(', ')+'행  ·  사업장 '+r.unit,String(i)));
  });
  robots.disabled=false;
  if(groups.length===1){robots.value='0';choose()}
}
function choose(){
  clearSheet();
  if(robots.value==='')return;
  batch=groups[Number(robots.value)];
  listed=batch.rows;
  robotQty.disabled=false;
  robotQty.value=batch.quantity&&batch.quantity<=999999999?String(batch.quantity):'';
  $('settings').hidden=false;
  $('choices').open=false;
  const list=document.createDocumentFragment();
  listed.forEach((p,i)=>{
    const label=document.createElement('label'),check=document.createElement('input');
    check.type='checkbox';p.section=category(p);check.checked=p.section>0;check.value=String(i);
    label.append(check,text('span',(batch.lines.length>1?p.line+'행 · ':'')+(p.name||'품명 미등록')),text('span',[p.code,p.spec].filter(Boolean).join(' / ')),text('span',qty(p.qty)));
    const group=document.createElement('select');
    group.setAttribute('aria-label',(p.name||p.code)+' 인쇄 구분');
    sections.forEach((s,i)=>group.add(new Option(s.title,String(i))));
    group.value=String(p.section);
    group.onchange=()=>{p.section=Number(group.value);check.checked=true};
    label.append(group);
    label.title='청구 '+p.req_no+' · '+p.req_seq+'행';
    list.append(label);
  });
  $('parts').append(list);refresh();if(!selection.length)$('choices').open=true;
}
function qty(v){return (v||'—').replace(/(\.\d*?)0+$/,'$1').replace(/\.$/,'')}
function newPage(){
  const page=$('sheet').content.firstElementChild.cloneNode(true);
  const r=listed[0];
  const fields={robot:r.robot,order:'수주번호  '+r.order+'　 /　수주 순번  '+batch.lines.join(', ')+'　 /　사업장  '+r.unit};
  for(const id of meta)fields[id]=$(id).value.trim();
  if(fields.robotQty)fields.robotQty+='대';
  for(const [k,v] of Object.entries(fields))page.querySelector('[data-field='+k+']').textContent=v;
  pages.append(page);
  return page;
}
const boltTorqueOptions=['50','60','101','246'];

// Classification is based on the ERP part name. Never derive an installed
// component or a result from the robot code alone.
const sections=[
 {title:'부품검사',checks:[['각 부품 육안검사 (긁힘, 찍힘, 얼룩)']]},
 {title:'L/M GUIDE 조립',label:'L/M GUIDE MAKER · 규격',match:/^(?:LMGUIDE|LM가이드|LMRAIL|LMBLOCK|LM블록|LM레일|LINEARGUIDE|GUIDERAIL|GUIDEBLOCK)(?:RAIL|BLOCK|레일|블록|ASSY|[ABLR]|[12])?$/,
  checks:[['L/M BLOCK 그리스 도포 유무 확인'],['L/M RAIL 간 평행 측정(mm)','기준  0.01mm 이하','mm'],['bolt 체결 torque 확인',boltTorqueOptions,'N']]},
 {title:'BALL SCREW 조립',label:'ballscrew MAKER · Lead',match:/^(?:BALLSCREW|볼스크류|볼스크루|BSCREW)(?:ASSY|[ABLR]|[12])?$/,
  checks:[['ballscrew 그리스 도포 유무 확인'],['RING NUT 체결 TORQUE 확인(N)','기준  700 N','N']]},
 {title:'SENSOR 조립',label:'SENSOR 규격 확인',match:/^(?:SENSOR|센서|PHOTOSENSOR|근접센서|포토센서)(?:[ABC]|[0-9]+|[+-])?$/,
  checks:[['SENSOR 감지 유무 확인'],['SENSOR STROKE 확인']]},
 {title:'MOTOR',label:'MOTOR 사양 · 용량',match:/^(?:SERVO|서보|ACSERVO|AC|STEP|스테핑)?(?:MOTOR|모터)(?:ASSY|[ABLR]|[12])?$/,
  checks:[['P-TYPE MOTOR 방향 확인']]},
 {title:'COUPLING',label:'COUPLING 규격 확인',match:/^(?:COUPLING|커플링|카플링|커플링조립)(?:ASSY|[ABLR]|[12])?$/,
  checks:[['COUPLING BOLT 체결 확인',boltTorqueOptions,'']]},
 {title:'PULLEY / BELT',label:'PULLEY / BELT 규격 확인',match:/^(?:(?:TIMING|DRIVE|DRIVEN|MOTOR|IDLE|IDLER|SCREW|타이밍|모터|스크류)?(?:PULLEY|풀리|풀리벨트|BELT|벨트))(?:ASSY|[ABLR]|[12])?$/,
  checks:[['BELT TENSION 상태 확인']]}
];
function category(p){
  const name=p.name.toUpperCase().replace(/[\s\-_/\.()']/g,'');
  const group=sections.findIndex(s=>s.match?.test(name));
  return group>0?group:0;
}
function box(label){
  const span=text('span','');
  span.append(document.createElement('i'),document.createTextNode(label));
  span.className='option';
  return span;
}
function line(label){
  const row=document.createElement('tr');
  row.append(text('td',label));
  row.insertCell();
  return row;
}
function partRow(p,s){
  const row=line(s.label||p.name||'부품');
  row.className='partrow';
  const cell=row.lastChild,actual=text('div','');
  actual.className='actual';
  const value=text('span','');
  if(p){
    const detail=p.spec&&p.spec!==p.code?' / '+p.spec:'';
    value.textContent=(p.code||'품번 미등록')+detail;
    if(s.label&&p.name&&s.title.indexOf(p.name)<0)value.title=p.name;
    if(p.name&&[4,7].includes(sections.indexOf(s)+1))row.firstChild.textContent=p.name+' 규격 확인';
    if(s===sections[1]&&/BLOCK|RAIL|레일|블록/i.test(p.name))row.firstChild.textContent=p.name+' 규격 확인';
  }else{
    value.className='unfilled';value.textContent='품번 / 규격';
  }
  actual.append(value,box('일치'),box('불일치'));
  cell.append(actual);
  return row;
}
function checkRow([label,options,unit]){
  const row=line(label),cell=row.lastChild;
  const content=text('div','');content.className='checkline';
  if(Array.isArray(options)){
    options.forEach(v=>content.append(box(v)));
    content.append(box('(　　　　 ) '+unit));
  }else{
    if(options)content.append(text('span',options));
    content.append(box('확인'),box('미확인'));
    if(options)content.append(box('(　　　 ) '+unit));
  }
  cell.append(content);return row;
}
function addGroup(page,index,rows){
  const body=page.querySelector('table').createTBody();
  const title=body.insertRow();
  const number=title.insertCell();number.rowSpan=rows.length+1;
  number.className='section-no';number.textContent=index+1;
  const heading=title.insertCell();heading.colSpan=2;
  heading.textContent=sections[index].title;heading.className='section-title';
  body.append(...rows);
  return body;
}
function fits(page){
  const sheet=page.querySelector('.sheet');
  const memo=sheet.querySelector('.memo');
  return sheet.scrollHeight<=sheet.clientHeight+1&&memo.getBoundingClientRect().height>=35;
}
function render(){
  pages.replaceChildren();$('print').disabled=true;
  if(!listed.length)return;
  const amount=robotQty.value.trim();
  const invalid=amount!==''&&!/^[1-9]\d{0,8}$/.test(amount);
  robotQty.setCustomValidity(invalid?'양의 정수를 입력하세요.':'');
  if(invalid){status.textContent='로봇 수량은 1 이상의 정수로 입력하거나 수기 기입용으로 비워 주세요.';return}
  let page=newPage();
  for(let index=0;index<sections.length;index++){
    const s=sections[index];
    let parts=selection.filter(p=>p.section===index);
    if(batch.lines.length>1){
      const seen=new Set();
      parts=parts.filter(p=>{
        const key=JSON.stringify([p.code,p.name,p.spec]);
        if(seen.has(key))return false;
        seen.add(key);return true;
      });
    }
    if(!parts.length&&s.label)parts.push(null);
    const rows=[...parts.map(p=>partRow(p,s)),...s.checks.map(checkRow)];
    // Keep a section intact whenever it fits a fresh page. A very long group
    // repeats its number and heading on subsequent pages.
    let offset=0;
    while(offset<rows.length){
      let take=Math.min(30,rows.length-offset);
      let body=addGroup(page,index,rows.slice(offset,offset+take));
      if(!fits(page)&&body.previousElementSibling.tagName==='TBODY'){
        body.remove();page=newPage();
        body=addGroup(page,index,rows.slice(offset,offset+take));
      }
      while(!fits(page)&&take>1){
        body.lastChild.remove();
        body.rows[0].cells[0].rowSpan=take;
        take--;
      }
      if(!fits(page)){
        pages.replaceChildren();status.textContent='한 행의 규격이 너무 길어 인쇄할 수 없습니다. 청구 원본을 확인하세요.';return;
      }
      offset+=take;
      if(offset<rows.length)page=newPage();
    }
  }
  const total=pages.children.length;
  Array.from(pages.children).forEach((el,i)=>el.querySelector('[data-field=page]').textContent=(i+1)+' / '+total);
  const source=!amount?'수량 수기 기입':(Number(amount)===batch.quantity?'수주 수량 ':'직접 기입 ')+amount+'대';
  status.textContent=selectedOrder+'  ·  '+source+'  ·  1부  ·  청구 '+listed.length+'행 중 '+selection.length+'행 반영  ·  A4 '+total+'장'+(selection.length?'':'  ·  자동으로 연결한 부품이 없습니다. 출력 부품 선택에서 품명을 확인하세요.');
  $('print').disabled=false;
}
function refresh(){
  selection=Array.from($('parts').querySelectorAll('input:checked'),el=>listed[+el.value]);
  $('count').textContent=selection.length+' / '+listed.length;
  render();
}
function filter(fn){
  for(const el of $('parts').querySelectorAll('input'))el.checked=fn(listed[+el.value]);
  refresh();
}
$('all').onclick=()=>filter(()=>true);
$('none').onclick=()=>filter(()=>false);
$('mainOnly').onclick=()=>{listed.forEach((p,i)=>{p.section=category(p);$('parts').children[i].querySelector('select').value=String(p.section)});filter(p=>p.section>0)};
$('parts').onchange=refresh;
meta.forEach(id=>$(id).addEventListener('input',render));
robotQty.onkeydown=e=>{if(e.key==='Enter')e.preventDefault()};
robots.onchange=choose;
$('order').addEventListener('input',reset);
$('print').onclick=()=>{if(!running&&listed.length&&!$('print').disabled)window.print()};
async function request(path,options={}){
  const response=await fetch(path,{cache:'no-store',...options});
  if(!response.ok)throw Error((await response.text()).slice(0,150));
  if(response.redirected)throw Error('로그인 상태를 확인하세요.');
  return response.json();
}
form.addEventListener('submit',async e=>{
  e.preventDefault();if(running)return;
  reset();running=true;$('find').disabled=true;$('order').readOnly=true;
  status.textContent='ERP에서 수주별 청구 내역을 조회하고 있습니다.';
  try{
    const body=new URLSearchParams({order:$('order').value.trim(),csrf:form.dataset.csrf});
    let result=await request(url,{method:'POST',body});
    while(result.busy){
      await new Promise(done=>setTimeout(done,450));
      result=await request(url+'/status?id='+encodeURIComponent(result.id));
    }
    show(result);
  }catch(err){reset();status.textContent=err.message||'청구 조회에 실패했습니다.'}
  finally{running=false;$('find').disabled=false;$('order').readOnly=false}
});
})();
