(()=>{
'use strict';
const $=id=>document.getElementById(id);
const form=$('search'), robots=$('robots'), pages=$('pages'), status=$('status');
const url='/machining-admin/process-sheet';
const meta=['ticket','designer','worker'];
let groups=[],selection=[],listed=[],selectedOrder='',running=false;
const text=(tag,value)=>{
  const el=document.createElement(tag);el.textContent=value;return el;
};
function clearSheet(){
  pages.replaceChildren();$('parts').replaceChildren();$('print').disabled=true;
  $('settings').hidden=true;selection=[];listed=[];meta.forEach(id=>$(id).value='');
}
function reset(){
  clearSheet();groups=[];selectedOrder='';
  robots.replaceChildren(new Option('수주번호로 조회하세요',''));robots.disabled=true;
}
function show(data){
  status.textContent=data.message;
  if(!data.rows?.length)return;
  selectedOrder=data.order;
  const byRobot=new Map();
  for(const row of data.rows){
    const key=JSON.stringify([row.unit,row.line,row.robot]);
    if(!byRobot.has(key))byRobot.set(key,[]);
    byRobot.get(key).push(row);
  }
  groups=Array.from(byRobot.values());
  robots.replaceChildren(new Option('출력할 로봇을 선택하세요',''));
  groups.forEach(([r,...rest],i)=>robots.add(new Option(r.robot+'  ·  '+r.line+'행  ·  사업장 '+r.unit+'  ·  부품 '+(rest.length+1)+'행',String(i))));
  robots.disabled=false;
  if(groups.length===1){robots.value='0';choose()}
}
function choose(){
  clearSheet();
  if(robots.value==='')return;
  listed=groups[Number(robots.value)];
  $('settings').hidden=false;
  $('choices').open=false;
  const list=document.createDocumentFragment();
  listed.forEach((p,i)=>{
    const label=document.createElement('label'),check=document.createElement('input');
    check.type='checkbox';check.checked=true;check.value=String(i);
    label.append(check,text('span',p.name||'품명 미등록'),text('span',[p.code,p.spec].filter(Boolean).join(' / ')),text('span',qty(p.qty)));
    label.title='청구 '+p.req_no+' · '+p.req_seq+'행';
    list.append(label);
  });
  $('parts').append(list);refresh();
}
function qty(v){return (v||'—').replace(/(\.\d*?)0+$/,'$1').replace(/\.$/,'')}
function newPage(){
  const page=$('sheet').content.firstElementChild.cloneNode(true);
  const r=selection[0];
  const fields={robot:r.robot,order:'수주번호  '+r.order+'　 /　수주 순번  '+r.line+'　 /　사업장  '+r.unit};
  for(const id of meta)fields[id]=$(id).value.trim();
  for(const [k,v] of Object.entries(fields))page.querySelector('[data-field='+k+']').textContent=v;
  pages.append(page);
  return page;
}
function partRow(p,n){
  const row=document.createElement('tr'), code=text('td',p.code||'품번 미등록');
  if(p.spec&&p.spec!==p.code)code.append(text('small',p.spec));
  row.append(text('td',n),text('td',p.name||'—'),code,text('td',qty(p.qty)));
  for(let i=0;i<2;i++){
    const box=document.createElement('i');box.className='tick';
    row.insertCell().append(box);
  }
  return row;
}
function render(){
  pages.replaceChildren();$('print').disabled=true;
  if(!selection.length){status.textContent='출력할 부품을 한 개 이상 선택하세요.';return}
  let page=newPage();
  // Measure at the actual A4 column widths, including wrapped names and specs.
  // Allocate the available height once per page, not once per row.
  let index=0;
  while(index<selection.length){
    const body=page.querySelector('tbody'),sheet=page.querySelector('.sheet');
    const memo=page.querySelector('.memo');
    const space=memo.getBoundingClientRect().height-parseFloat(getComputedStyle(memo).minHeight)-10;
    const batch=selection.slice(index,index+18).map((p,k)=>partRow(p,index+1+k));
    body.append(...batch);
    let height=0,used=0;
    for(const row of batch){
      height+=row.getBoundingClientRect().height;
      if(height>space)break;
      used++;
    }
    if(!Number.isFinite(space)||!used){
      pages.replaceChildren();
      status.textContent='한 행의 내용이 너무 길어 인쇄할 수 없습니다. 청구 원본을 확인하세요.';
      return;
    }
    for(const row of batch.slice(used))row.remove();
    index+=used;
    if(index<selection.length)page=newPage();
  }
  const total=pages.children.length;
  Array.from(pages.children).forEach((el,i)=>{
    el.querySelector('[data-field=page]').textContent=(i+1)+' / '+total;
  });
  status.textContent=selectedOrder+'  ·  '+listed.length+'행 중 '+selection.length+'행 선택  ·  A4 '+total+'장';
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
$('mainOnly').onclick=()=>filter(p=>/^(LMGUIDE|LMRAIL|LMBLOCK|LM가이드|GUIDERAIL|BALLSCREW|볼스크류|SLIDETABLE|슬라이드테이블|SENSOR[AB]?|센서[AB]?|(?:SERVO)?MOTOR|(?:서보)?모터|REDUCER|GEARBOX|감속기|COUPLING|커플링|(?:SCREW|MOTOR|TIMING|IDLE)?PULLEY|풀리|TIMINGBELT|타이밍벨트|BELT)$/.test(p.name.toUpperCase().replace(/[\s\-_/\.]/g,'')));
$('parts').onchange=refresh;
meta.forEach(id=>$(id).addEventListener('input',render));
robots.onchange=choose;
$('order').addEventListener('input',reset);
$('print').onclick=()=>{if(!running&&selection.length&&!$('print').disabled)window.print()};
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
