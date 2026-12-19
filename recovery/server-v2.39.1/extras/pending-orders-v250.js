(()=>{
 'use strict';
 const $=id=>document.getElementById(id);
 const query=$('query'), vendor=$('vendor'), late=$('late'), items=$('items');
 let rows=[],today='',limit=50,available=false,busy=false,controller,epoch=0;
 const from=$('from'),to=$('to');
 let active='',dirty=false;
 const normalize=s=>s.normalize('NFKC').toLowerCase();
 const number=new Intl.NumberFormat('ko-KR',{maximumSignificantDigits:15});
 const overdue=r=>!!r.due&&r.due<today;
 function node(tag,value,cls){
   const el=document.createElement(tag);
   if(cls)el.className=cls;
   if(value)el.textContent=value;
   return el;
 }
 function card(r){
   const box=node('article'), meta=node('div','','meta'), line=node('div','','line');
   meta.append(node('strong',r.vendor||'거래처명 미확인'),node('span',r.project||'프로젝트 미지정'));
   const due=node('div','납기예정일',overdue(r)?'due over':'due'), qty=node('div','미입고 수량','qty');
   due.append(node('b',r.due||'미정'));
   qty.append(node('b',number.format(r.quantity)));
   line.append(due,qty);
   const purchase=node('div','발주번호 ','purchase');
   purchase.append(node('b',r.purchase||'미확인'));
   box.append(meta,node('h2',r.item||'품명 미등록'),node('div',r.code||'품번 미등록','code'),purchase,line);
   return box;
 }
 function render(reset=true){
   if(reset)limit=50;
   if(!available)return;
   const terms=normalize(query.value).trim().split(/\s+/).filter(Boolean);
   const delays=late.getAttribute('aria-pressed')==='true';
   const matches=rows.filter(r=>(!vendor.value||vendor.value===r.vendor)&&(!delays||overdue(r))&&terms.every(t=>r.search.includes(t)));
   $('count').textContent=matches.length?'미입고 '+number.format(matches.length)+'건':rows.length?'검색 결과 없음':'미입고 내역 없음';
   items.replaceChildren(...matches.slice(0,limit).map(card));
   $('more').hidden=matches.length<=limit;
   $('more').textContent='더 보기 ('+limit+' / '+matches.length+')';
 }
 function clearData(){
   rows=[];available=false;items.replaceChildren();vendor.replaceChildren(new Option('전체 거래처',''));$('more').hidden=true;$('count').textContent='';
 }
 function warning(text){
   $('warning').textContent=text;$('warning').hidden=!text;
 }
 async function load(fresh=false){
   if(busy||document.hidden||dirty)return;
   busy=true;$('refresh').disabled=$('apply').disabled=true;
   const turn=++epoch, cancel=controller=new AbortController();
   const timer=setTimeout(()=>cancel.abort(),45000);
   $('time').textContent='ERP 조회 중…';
   let message='조회에 실패했습니다. 회사 PC 연결을 확인하고 새로고침하세요.';
   try{
     const params=new URLSearchParams(active);
     if(fresh)params.set('refresh','1');
     const res=await fetch('/pending-orders/data?'+params,{cache:'no-store',signal:cancel.signal,redirect:'error'});
     if(res.status===403){message='조회 권한을 확인할 수 없습니다. 알파에서 다시 로그인해 주세요.';throw Error()}
     const data=await res.json();
     if(!res.ok||!Array.isArray(data.rows)){message=data.error||message;throw Error()}
     if(turn!==epoch)return;
     const selected=vendor.value;
     rows=data.rows;today=data.today;
     if(!dirty){from.value=data.from;to.value=data.to}
     if(!dirty)$('period').textContent=active?'발주일 직접 지정':'이번 달 발주';
     for(const r of rows)r.search=normalize([r.purchase,r.project,r.vendor,r.code,r.item,r.due,String(r.quantity)].join(' '));
     const vendors=new Set(rows.map(r=>r.vendor).filter(Boolean));
     if(selected)vendors.add(selected);
     vendor.replaceChildren(new Option('전체 거래처',''),...Array.from(vendors).sort((a,b)=>a.localeCompare(b,'ko')).map(s=>new Option(s,s)));
     vendor.value=selected;
     available=true;
     $('time').textContent=data.asOf.slice(5)+' 갱신';
     warning(data.truncated?'최근 2만 건까지만 표시됩니다. 발주 기간을 줄여 조회하세요.':'');
     render(false);
   }catch(e){
     if(turn!==epoch)return;
     const selected=vendor.value;
     clearData();
     if(selected)vendor.add(new Option(selected,selected,true,true));
     $('time').textContent='갱신 실패';warning(message);
   }finally{
     clearTimeout(timer);
     if(turn===epoch){busy=false;$('refresh').disabled=$('apply').disabled=false}
   }
 }
 query.oninput=vendor.onchange=()=>render();
 late.onclick=()=>{late.setAttribute('aria-pressed',String(late.getAttribute('aria-pressed')!=='true'));render()};
 $('clear').onclick=()=>{query.value='';vendor.value='';late.setAttribute('aria-pressed','false');render()};
 $('more').onclick=()=>{limit+=50;render(false)};
 function reload(){
   if(busy)return;
   if(to.value<from.value){to.setCustomValidity('종료일은 시작일과 같거나 뒤여야 합니다.');to.reportValidity();return}
   const next=!dirty&&!active?'':new URLSearchParams({from:from.value,to:to.value}).toString();
   if(next!==active){
     const selected=vendor.value;
     clearData();
     if(selected)vendor.add(new Option(selected,selected,true,true));
     limit=50;
   }
   active=next;dirty=false;warning('');$('period').textContent=active?'발주일 직접 지정':'이번 달 발주';load(true);
 }
 from.oninput=to.oninput=()=>{
   dirty=true;to.setCustomValidity('');
   $('period').textContent='변경한 기간은 조회를 누르세요';
 };
 $('dates').onsubmit=e=>{e.preventDefault();reload()};
 $('refresh').onclick=()=>{if(dirty)$('dates').requestSubmit();else load(true)};
 window.addEventListener('pagehide',()=>{epoch++;controller?.abort();busy=false;clearData();query.value=''});
 window.addEventListener('pageshow',e=>{if(e.persisted){dirty=false;load(true)}});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)load(true)});
 setInterval(()=>load(true),60000);load();
})();
