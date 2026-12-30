(()=>{
 'use strict';
 const board=document.querySelector('meta[name="material-receipts-board"]')?.content;
 if(!board)return;
 const selector='.work-item.inspection-project[data-project][data-order]';
 const element=(tag,cls,text)=>{
  const el=document.createElement(tag);
  if(cls)el.className=cls;
  if(text!==undefined)el.textContent=text;
  return el;
 };
 const dialog=element('dialog','supplied-materials-dialog robot-order-dialog');
 dialog.setAttribute('aria-label','로봇 품번 및 수량');
 const header=element('header'),close=element('button','','×'),retry=element('button','robot-retry','다시 조회');
 close.type=retry.type='button';
 close.setAttribute('aria-label','닫기');
 header.append(element('h2','','로봇 품번 및 수량'),close);
 const label=element('div','material-receipt-order'),content=element('div','material-receipt-content');
 const footer=element('small','material-receipt-footer'),status=element('div','robot-order-status');
 status.setAttribute('role','status');
 dialog.append(header,label,content,footer);
 document.body.append(dialog);
 let current,request;
 const fmt=n=>n.toLocaleString('ko-KR');
 function hint(text,again=false){
  status.textContent=text;
  content.replaceChildren(status);
  if(again)content.append(retry);
  footer.textContent='ERP 수주 상세 기준';
 }
 function show(data){
  if(!data.items.length){hint('ERP에 등록된 수주 품목이 없습니다.',true);return}
  const box=element('div','material-receipt-scroll'),table=element('table'),head=table.createTHead().insertRow(),body=table.createTBody();
  box.tabIndex=0;
  for(const title of ['로봇 품번','수량']){
   const th=element('th','',title);th.scope='col';head.append(th);
  }
  for(const item of data.items){
   const row=body.insertRow();
   row.insertCell().textContent=item.item;
   row.insertCell().textContent=fmt(item.quantity);
  }
  box.append(table);
  content.replaceChildren(box);
  footer.textContent=fmt(data.items.length)+'개 품번 · 총수량 '+fmt(data.total)+'대 · ERP 수주 기준';
 }
 async function load(){
  request?.abort();
  const ctrl=request=new AbortController();
  const timer=setTimeout(()=>ctrl.abort(),26000);
  const {id,number}=current;
  hint('ERP에서 품번과 수량을 조회하고 있습니다.');
  try{
   const res=await fetch('/robot-order/'+encodeURIComponent(board)+'?project='+encodeURIComponent(id),{cache:'no-store',signal:ctrl.signal});
   if(request!==ctrl||!dialog.open)return;
   if([404,409].includes(res.status)){hint('수주 정보가 변경되었습니다. 목록을 새로고침해 주세요.');return}
   if(res.status===429){hint('다른 수주를 조회 중입니다. 잠시 후 다시 시도해 주세요.',true);return}
   if(!res.ok)throw Error();
   const data=await res.json();
   if(request!==ctrl||!dialog.open)return;
   if(data.number!==number){hint('수주번호가 변경되었습니다. 목록을 새로고침해 주세요.');return}
   show(data);
  }catch(_){
   if(request===ctrl&&dialog.open)hint('ERP 수주 상세를 불러오지 못했습니다. 잠시 후 다시 조회해 주세요.',true);
  }finally{clearTimeout(timer)}
 }
 function open(card){
  if(dialog.open)return;
  current={id:card.dataset.project,number:card.dataset.order.trim()};
  label.textContent='수주 '+current.number+' · '+card.dataset.name;
  dialog.showModal();
  load();
 }
 close.onclick=()=>dialog.close();
 retry.onclick=load;
 dialog.addEventListener('close',()=>{if(!dialog.open){request?.abort();current=null;content.replaceChildren();label.textContent=''}});
 document.addEventListener('click',e=>{
  const card=e.target.closest(selector);
  if(!card||e.target.closest('a,button,input,textarea,select,label,form,dialog,.expand-hint,.designer-label,.project-quick-actions,.design-order-meta,[role="button"]:not(.robot-trigger)'))return;
  if(e.target.closest('details')&&!e.target.closest('.project-summary'))return;
  if(window.getSelection()?.type==='Range')return;
  e.preventDefault();open(card);
 });
 function enable(root){
  for(const title of root.querySelectorAll(selector+' .work-name h2:not(.robot-trigger)')){
   title.classList.add('robot-trigger');
   title.tabIndex=0;
   title.setAttribute('role','button');
   title.setAttribute('aria-haspopup','dialog');
   title.setAttribute('aria-label',title.textContent.trim()+' 로봇 품번 및 수량 보기');
  }
 }
 enable(document);
 new MutationObserver(changes=>{
  for(const change of changes)for(const el of change.addedNodes)if(el.nodeType===1)enable(el);
 }).observe(document.body,{childList:true,subtree:true});
 document.addEventListener('keydown',e=>{
  if(e.target.matches('.robot-trigger')&&['Enter',' '].includes(e.key)){
   e.preventDefault();open(e.target.closest(selector));
  }
 });
})();
