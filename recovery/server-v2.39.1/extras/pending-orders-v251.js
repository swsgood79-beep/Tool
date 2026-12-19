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
 const directory=$('directory'), vendorSearch=$('vendor-search'), list=$('vendor-list');
 const suggestions=$('suggestions');
 let directoryRequest,names=null,loadedAt=0,vendorLimit=80,truncated=false,suggesting=false;
 const searchWords=text=>normalize(text).trim().split(/\s+/).filter(Boolean);
 const findNames=words=>names.filter(entry=>words.every(word=>entry.key.includes(word)));
 function hideSuggestions(){
   suggesting=false;suggestions.hidden=true;suggestions.replaceChildren();
 }
 function pickVendor(name,fromSearch=false){
   hideSuggestions();
   if(fromSearch){query.value='';query.blur()}
   vendor.value=name;
   $('chosen').textContent=name||'전체 거래처';
   vendor.classList.toggle('selected',!!name);
   if(directory.open)directory.close();
   render();
   if(name&&dirty&&!busy)$('dates').requestSubmit();
 }
 function forgetDirectory(){
   directoryRequest?.abort();
   directoryRequest=null;
   if(directory.open)directory.close();
   hideSuggestions();names=null;list.replaceChildren();vendorSearch.value='';
   vendor.value='';$('chosen').textContent='전체 거래처';vendor.classList.remove('selected');
 }
 function vendorOption(name,fromSearch=false){
   const b=node('button',name||'전체 거래처');
   b.type='button';
   b.setAttribute('aria-pressed',String(name===vendor.value));
   b.onclick=()=>pickVendor(name,fromSearch||(directory.open&&directory.dataset.search==='yes'));
   return b;
 }
 function showVendors(reset=true){
   if(!directory.open||!names)return;
   if(reset){vendorLimit=80;list.scrollTop=0}
   const terms=searchWords(vendorSearch.value);
   const hits=findNames(terms);
   $('directory-status').textContent=terms.length?(hits.length?'검색 결과 '+number.format(hits.length)+'곳':'일치하는 거래처가 없습니다'):'ERP 등록 거래처 '+number.format(names.length)+'곳';
   const options=hits.slice(0,vendorLimit).map(v=>vendorOption(v.name));
   if(!terms.length){
     options.unshift(vendorOption(''));
     if(rows.some(r=>r.vendor==='거래처명 미확인')&&!names.some(v=>v.name==='거래처명 미확인'))options.push(vendorOption('거래처명 미확인'));
   }
   if(hits.length>vendorLimit){
     const more=node('button','더 보기 · '+number.format(hits.length-vendorLimit)+'곳 남음','more-vendors');
     more.onclick=()=>{vendorLimit+=80;showVendors(false)};
     options.push(more);
   }
   list.replaceChildren(...options);
 }
 function showSuggestions(){
   if(!suggesting||!names)return;
   const hits=findNames(searchWords(query.value));
   suggestions.hidden=!hits.length;
   suggestions.replaceChildren();
   if(!hits.length)return;
   suggestions.append(node('div','거래처 '+number.format(hits.length)+'곳','matches'));
   suggestions.append(...hits.slice(0,8).map(v=>vendorOption(v.name,true)));
   if(hits.length>8){
     const more=node('button','검색 결과 전체 보기','more-vendors');
     more.onclick=()=>openDirectory(query.value);
     suggestions.append(more);
   }
 }
 function updatePicker(){showVendors();showSuggestions()}
 async function fetchVendors(){
   if(names&&Date.now()-loadedAt<60000){updatePicker();return}
   if(directoryRequest)return;
   const req=directoryRequest=new AbortController();
   const timer=setTimeout(()=>req.abort(),45000);
   names=null;
   try{
     const res=await fetch('/pending-orders/vendors',{cache:'no-store',redirect:'error',signal:req.signal});
     if(req!==directoryRequest)return;
     if(res.status===403){
       clearData();forgetDirectory();warning('조회 권한을 확인할 수 없습니다. 알파에 다시 로그인해 주세요.');return;
     }
     if(!res.ok)throw Error();
     const data=await res.json();
     if(req!==directoryRequest)return;
     const collator=new Intl.Collator('ko',{numeric:true});
     names=data.vendors.sort(collator.compare).map(name=>({name,key:normalize(name).replace(/\s+/g,'')}));
     loadedAt=Date.now();
     updatePicker();
   }catch(e){
     if(req!==directoryRequest)return;
     $('directory-status').textContent='거래처 목록을 불러오지 못했습니다.';
     $('retry-vendors').hidden=false;
     if(suggesting)suggestions.replaceChildren(node('div','거래처 조회 실패 · 전체 거래처에서 다시 시도하세요.','matches'));
   }finally{
     clearTimeout(timer);
     if(directoryRequest===req)directoryRequest=null;
   }
 }
 function suggest(){
   if(Array.from(searchWords(query.value).join('')).length<2){hideSuggestions();return}
   suggesting=true;
   if(!names||Date.now()-loadedAt>=60000){
     suggestions.hidden=false;suggestions.replaceChildren(node('div','거래처 검색 중…','matches'));
   }
   fetchVendors();
 }
 function openDirectory(term=''){
   hideSuggestions();
   directory.dataset.search=term?'yes':'';
   vendorSearch.value=term;
   if(!directory.open)directory.showModal();
   vendorSearch.focus();
   list.replaceChildren(vendorOption(''));
   $('retry-vendors').hidden=true;
   $('directory-status').textContent='ERP 전체 거래처를 불러오는 중…';
   fetchVendors();
 }
 vendor.onclick=()=>openDirectory();
 vendorSearch.oninput=()=>showVendors();
 $('retry-vendors').onclick=()=>openDirectory(vendorSearch.value);
 $('dismiss').onclick=()=>directory.close();
 directory.onclose=()=>{if(!directory.open){list.replaceChildren();vendorSearch.value=''}};
 query.onfocus=suggest;
 query.onkeydown=e=>{
   if(e.isComposing)return;
   if(e.key==='Escape'){e.preventDefault();hideSuggestions()}
   if(e.key==='ArrowDown'&&!suggestions.hidden){e.preventDefault();suggestions.querySelector('button')?.focus()}
 };
 document.addEventListener('click',e=>{if(e.target!==query&&!suggestions.contains(e.target))hideSuggestions()});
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
   const noOrders=vendor.value&&!rows.some(r=>vendor.value===r.vendor);
   $('count').textContent=matches.length?'미입고 '+number.format(matches.length)+'건':
     noOrders&&!truncated?'이 기간 미입고 0건':truncated?'표시 범위에 내역 없음':rows.length?'검색 결과 없음':'미입고 내역 없음';
   items.replaceChildren(...matches.slice(0,limit).map(card));
   $('more').hidden=matches.length<=limit;
   $('more').textContent='더 보기 ('+limit+' / '+matches.length+')';
 }
 function clearData(){
   rows=[];available=false;items.replaceChildren();$('more').hidden=true;$('count').textContent='';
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
     if(res.status===403){forgetDirectory();message='조회 권한을 확인할 수 없습니다. 알파에서 다시 로그인해 주세요.';throw Error()}
     const data=await res.json();
     if(!res.ok||!Array.isArray(data.rows)){message=data.error||message;throw Error()}
     if(turn!==epoch)return;
     rows=data.rows;today=data.today;
     if(!dirty){from.value=data.from;to.value=data.to}
     if(!dirty)$('period').textContent=active?'발주일 직접 지정':'이번 달 발주';
     for(const r of rows)r.search=normalize([r.purchase,r.project,r.vendor,r.code,r.item,r.due,String(r.quantity)].join(' '));
     truncated=!!data.truncated;
     available=true;
     $('time').textContent=data.asOf.slice(5)+' 갱신';
     warning(data.truncated?'최근 2만 건까지만 표시됩니다. 발주 기간을 줄여 조회하세요.':'');
     render(false);
   }catch(e){
     if(turn!==epoch)return;
     clearData();
     $('time').textContent='갱신 실패';warning(message);
   }finally{
     clearTimeout(timer);
     if(turn===epoch){busy=false;$('refresh').disabled=$('apply').disabled=false}
   }
 }
 query.oninput=()=>{render();suggest()};
 late.onclick=()=>{late.setAttribute('aria-pressed',String(late.getAttribute('aria-pressed')!=='true'));render()};
 $('clear').onclick=()=>{query.value='';late.setAttribute('aria-pressed','false');pickVendor('')};
 $('more').onclick=()=>{limit+=50;render(false)};
 function reload(){
   if(busy)return;
   if(to.value<from.value){to.setCustomValidity('종료일은 시작일과 같거나 뒤여야 합니다.');to.reportValidity();return}
   const next=!dirty&&!active?'':new URLSearchParams({from:from.value,to:to.value}).toString();
   if(next!==active){
     clearData();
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
 window.addEventListener('pagehide',()=>{epoch++;controller?.abort();busy=false;clearData();forgetDirectory();query.value=''});
 window.addEventListener('pageshow',e=>{if(e.persisted){dirty=false;load(true)}});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)load(true)});
 setInterval(()=>load(true),60000);load();
})();
