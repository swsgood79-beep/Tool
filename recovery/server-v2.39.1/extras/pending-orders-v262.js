(()=>{
 'use strict';
 const $=id=>document.getElementById(id);
 const theme=$('theme'), scheme=matchMedia('(prefers-color-scheme: dark)');
 const themeKey='alpha.pending.theme';
 let preference;
 try{preference=localStorage.getItem(themeKey)}catch{}
 function applyTheme(){
   const dark=preference?preference==='dark':scheme.matches;
   document.documentElement.dataset.theme=dark?'dark':'light';
   theme.setAttribute('aria-pressed',String(dark));
   theme.title=dark?'라이트 모드로 변경':'다크 모드로 변경';
 }
 theme.onclick=()=>{
   preference=document.documentElement.dataset.theme==='dark'?'light':'dark';
   try{localStorage.setItem(themeKey,preference)}catch{}
   applyTheme();
 };
 scheme.addEventListener('change',applyTheme);
 applyTheme();
 const query=$('query'), vendor=$('vendor'), late=$('late'), items=$('items');
 let rows=[],today='',limit=50,available=false,busy=false,controller,epoch=0;
 const from=$('from'),to=$('to');
 const defaultPeriod=$('period').textContent;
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
     if(sourceRows.some(r=>r.vendor==='거래처명 미확인')&&!names.some(v=>v.name==='거래처명 미확인'))options.push(vendorOption('거래처명 미확인'));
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
       clearData();forgetDirectory();warning('로그인 상태와 미입고 현황 권한을 확인해 주세요. 권한은 대표 관리자가 설정합니다.');return;
     }
     if(!res.ok)throw Error();
     const data=await res.json();
     if(req!==directoryRequest)return;
     const collator=new Intl.Collator('ko',{numeric:true});
     names=data.vendors.sort(collator.compare).map(name=>({name,key:normalize(name).replace(/\s+/g,'')}));
     loadedAt=Date.now();
     if(suggesting)render(false);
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
 function quantityLabel(r){
   const qty=node('div',r.parts>1?'미입고 합계':'미입고 수량','qty');
   if(r.parts>1)qty.title=number.format(r.parts)+'건 합산';
   return qty;
 }
 function supplierItem(r){
   const box=node('article','','supplier-item');
   const heading=node('div','','item-heading');
   const code=node('span','','part-number');
   code.append(node('b',r.code?.trim()||'미등록'));
   heading.append(node('h2',r.item||'품명 미등록'),code);
   const qty=quantityLabel(r);
   const amount=number.format(r.quantity);
   const label=qty.textContent;
   qty.replaceChildren(node('b',amount));
   qty.setAttribute('aria-label',label+' '+amount);
   if(amount.length>6)qty.classList.add('long-quantity');
   if(amount.length>10)box.classList.add('wide-quantity');
   box.append(heading,qty);
   return box;
 }
 function card(r){
   const box=node('article'), meta=node('div','','meta'), line=node('div','','line');
   meta.append(node('strong',r.vendor||'거래처명 미확인'),node('span',r.project||'프로젝트 미지정'));
   const due=node('div',r.parts>1?'첫 납기':'납기예정일',overdue(r)?'due over':'due'), qty=quantityLabel(r);
   due.append(node('b',r.due||'미정'));
   qty.append(node('b',number.format(r.quantity)));
   line.append(due,qty);
   const purchase=node('div','발주번호 ','purchase');
   purchase.append(node('b',r.purchase||'미확인'));
   if(r.order)purchase.append(node('span',' · 수주번호 '+r.order));
   box.append(meta);
   box.append(node('h2',r.item||'품명 미등록'),node('div',r.code||'품번 미등록','code'),purchase,line);
   return box;
 }
 // Rows already contain only positive outstanding balances, in due-date order.
 // Qualify a project on the matching line, then open all its suppliers.
 const compact=s=>normalize(s).replace(/[\s-]+/g,'');
 const projects=new Map();
 let sourceRows=[];
 const suppliersInPeriod=new Set();
 // Keep the earliest due date and the original display order. Never merge
 // unknown identifiers or use fuzzy search normalization as an identity.
 function addQuantity(total,quantity){
   // Preserve fractional quantities when accumulating many rows.
   const delta=quantity-total.correction;
   const sum=total.quantity+delta;
   total.correction=(sum-total.quantity)-delta;
   total.quantity=sum;
 }
 function sumParts(lines,delays){
   const result=[],totals=new Map();
   for(const line of lines){
     if(delays&&!overdue(line))continue;
     const {order,vendor,purchase}=line;
     const code=line.code?.trim()||'';
     const key=order&&vendor&&vendor!=='거래처명 미확인'&&purchase&&code
       ?JSON.stringify([order,vendor,purchase,code]):null;
     const total=key&&totals.get(key);
     if(!total){
       const row={...line,code,parts:1,extra:[],correction:0};
       if(key)totals.set(key,row);
       result.push(row);
       continue;
     }
     addQuantity(total,line.quantity);
     total.parts++;
     if(!total.item)total.item=line.item;
     if(!total.project)total.project=line.project;
     total.extra.push(line.item,line.due);
   }
   return result;
 }
 function indexProjects(){
   projects.clear();
   rows=sumParts(sourceRows,late.getAttribute('aria-pressed')==='true');
   for(const r of rows){
     const key=r.order?'order:'+r.order:r.project?'name:'+r.project:'purchase:'+r.purchase;
     if(!projects.has(key))projects.set(key,{key,order:r.order,title:r.project,rows:[]});
     const group=projects.get(key);
     if(!group.title)group.title=r.project;
     group.rows.push(r);
     r.key=key;
     r.supplier=compact(r.vendor);
     r.projectSearch=[r.supplier,compact(r.project),compact(r.order||'')].join(' ');
     r.search=r.projectSearch+' '+[r.purchase,r.code,r.item,r.due,number.format(r.quantity).replace(/,/g,''),...r.extra].map(compact).join(' ');
   }
 }
 function projectRef(group){
   const ref=node('span','','project-ref');
   const purchaseOnly=!group.order&&!group.title;
   ref.append(node('span',purchaseOnly?'발주번호':'수주번호'),node('b',(purchaseOnly?group.rows[0].purchase:group.order)||'미등록'));
   return ref;
 }
 function projectTitle(group){
   const title=node('strong',group.title||'프로젝트 미지정','project-title');
   title.prepend(node('span','프로젝트','sr-label'));
   return title;
 }
 function projectButton(group,hits){
   const b=node('button','','project-choice');
   const head=node('span','','project-head');
   head.append(projectRef(group));
   const delayed=hits.filter(overdue).length;
   if(delayed)head.append(node('span','지연 '+number.format(delayed)+'건','delay-badge'));
   const vendorCount=new Set(group.rows.map(r=>r.vendor)).size;
   const stats=node('span','','project-summary');
   for(const [label,value] of [['미입고',number.format(hits.length)+'건'],['미입고 업체',number.format(vendorCount)+'곳'],['첫 납기',hits[0].due||'미정']]){
     const metric=node('span','',label==='미입고'?'pending-badge':'');
     metric.append(node('small',label),node('b',value));
     stats.append(metric);
   }
   b.append(head,projectTitle(group),stats);
   b.setAttribute('aria-haspopup','dialog');
   b.setAttribute('aria-controls','suppliers');
   b.setAttribute('aria-expanded',String(popupKey===group.key));
   b.onclick=()=>openSuppliers(group.key,b);
   return b;
 }
 function byField(lines,field){
   const groups=new Map();
   for(const line of lines){
     const key=line[field];
     if(!groups.has(key))groups.set(key,[]);
     groups.get(key).push(line);
   }
   return groups;
 }
 const suppliers=$('suppliers'), supplierList=$('supplier-list');
 let popupKey='',activeSupplier='',supplierLimit=80,itemLimit=50;
 function purchaseSection(lines,count){
   // The ERP response is ordered by due date, with undated rows last.
   const first=lines[0];
   const section=node('section','','purchase-group');
   const head=node('h3','','purchase-head');
   const purchase=node('span','발주번호 ','purchase');
   purchase.append(node('b',first.purchase||'미확인'));
   const date=node('span','첫 납기 ','purchase-date');
   date.append(node('b',first.due||'미정'));
   head.append(purchase,date);
   const labels=node('div','','purchase-labels');
   labels.append(node('span','품명 / 품번'),node('span','미입고 수량'));
   section.append(head,labels,...lines.slice(0,count).map(supplierItem));
   return section;
 }
 function drawItems(panel,entries){
   // Group before paging so interleaved orders never split across headings.
   const orders=new Map();
   const total={quantity:0,correction:0};
   for(const line of entries){
     const key=line.purchase||line;
     if(!orders.has(key))orders.set(key,[]);
     orders.get(key).push(line);
     addQuantity(total,line.quantity);
   }
   const sections=[];
   let remaining=itemLimit;
   for(const lines of orders.values()){
     if(remaining<=0)break;
     sections.push(purchaseSection(lines,remaining));
     remaining-=lines.length;
   }
   panel.replaceChildren(...sections);
   if(entries.length>itemLimit){
     const more=node('button','품목 더 보기 ('+itemLimit+' / '+entries.length+')','more-items');
     more.onclick=()=>{
       const y=supplierList.scrollTop;
       itemLimit+=50;
       drawItems(panel,entries);
       supplierList.scrollTop=y;
     };
     panel.append(more);
   }
   const summary=node('div','','supplier-total');
   const label=truncated?'조회분 미입고 수량':late.getAttribute('aria-pressed')==='true'?'지연 미입고 수량':'총 미입고 수량';
   summary.append(node('span',label),node('strong',number.format(total.quantity)+'개'));
   panel.append(summary);
 }
 function drawSuppliers(){
   const group=projects.get(popupKey);
   const delays=late.getAttribute('aria-pressed')==='true';
   const choices=byField(group?.rows||[],'vendor');
   const current=vendor.value;
   const names=Array.from(choices.keys());
   // Keep supplier order stable while expanding a row.
   if(choices.has(current))names.unshift(...names.splice(names.indexOf(current),1));
   if(!choices.has(activeSupplier))activeSupplier='';
   if(activeSupplier)supplierLimit=Math.max(supplierLimit,names.indexOf(activeSupplier)+1);
   const banner=$('supplier-project');
   $('supplier-count').textContent='총 '+number.format(group?.rows.length||0)+'건 미입고';
   if(group)banner.replaceChildren(projectRef(group),projectTitle(group));
   else banner.textContent='조회 기간에 해당 프로젝트가 없습니다.';
   $('supplier-status').textContent=names.length?(delays?'납기 지연 업체 ':'미입고 업체 ')+number.format(names.length)+'곳 · 업체를 누르면 품목이 펼쳐집니다':
     truncated?'표시 범위에 내역 없음':delays?'납기 지연 내역 없음':'현재 미입고 내역 없음';
   const buttons=names.slice(0,supplierLimit).map((name,index)=>{
     const entries=choices.get(name);
     const b=node('button','','supplier-option');
     const label=node('span');
     label.append(node('strong',name));
     const first=entries[0];
     label.append(node('small','첫 납기 '+(first.due||'미정'),overdue(first)?'delayed':''));
     b.append(label,node('b','미입고 '+number.format(entries.length)+'건','pending-badge'));
     if(name===current)b.classList.add('preferred');
     const row=node('div','','supplier-row');
     const panel=node('div','','supplier-items');
     panel.id='supplier-items-'+index;
     b.setAttribute('aria-controls',panel.id);
     b.setAttribute('aria-expanded',String(name===activeSupplier));
     panel.hidden=name!==activeSupplier;
     if(!panel.hidden)drawItems(panel,entries);
     b.onclick=()=>{
       const previous=supplierList.querySelector('[aria-expanded="true"]');
       if(previous){
         previous.setAttribute('aria-expanded','false');
         previous.nextElementSibling.hidden=true;
         previous.nextElementSibling.replaceChildren();
       }
       activeSupplier=previous===b?'':name;
       itemLimit=50;
       if(activeSupplier){
         b.setAttribute('aria-expanded','true');
         panel.hidden=false;
         drawItems(panel,entries);
       }
       // Move only the dialog list, leaving the project results in place.
       const top=b.getBoundingClientRect().top-supplierList.getBoundingClientRect().top;
       const needed=b.offsetHeight+(panel.firstElementChild?.offsetHeight||0);
       if(top<0||top+needed>supplierList.clientHeight)supplierList.scrollTop+=top;
     };
     row.append(b,panel);
     return row;
   });
   if(names.length>supplierLimit){
     const more=node('button','업체 더 보기','more-suppliers');
     more.onclick=()=>{supplierLimit+=80;drawSuppliers()};
     buttons.push(more);
   }
   const y=supplierList.scrollTop;
   supplierList.replaceChildren(...buttons);
   supplierList.scrollTop=y;
 }
 const desktop=matchMedia('(min-width: 940px)');
 function showPanel(){
   suppliers.parentElement.classList.toggle("split",desktop.matches);
   if(desktop.matches)suppliers.show();
   else suppliers.showModal();
 }
 desktop.addEventListener('change',()=>{
   if(!suppliers.open)return;
   const y=supplierList.scrollTop;
   suppliers.close();
   showPanel();
   supplierList.scrollTop=y;
 });
 document.addEventListener('keydown',event=>{
   if(event.key==='Escape'&&desktop.matches&&suppliers.open&&!directory.open&&!event.defaultPrevented){
     event.preventDefault();
     resetSuppliers();
   }
 });
 function openSuppliers(key,button){
   hideSuggestions();query.blur();
   popupKey=key;activeSupplier='';supplierLimit=80;itemLimit=50;
   items.querySelector('[aria-expanded=true]')?.setAttribute('aria-expanded','false');
   button.setAttribute('aria-expanded','true');
   drawSuppliers();
   if(!suppliers.open)showPanel();
   supplierList.scrollTop=0;
   if(desktop.matches)button.scrollIntoView({block:'nearest'});

 }
 function resetSuppliers(){
   if(suppliers.open)suppliers.close();
   suppliers.parentElement.classList.remove("split");
   items.querySelector('[aria-expanded=true]')?.setAttribute('aria-expanded','false');
   $('supplier-count').textContent='';
   popupKey='';activeSupplier='';supplierList.replaceChildren();
   $('supplier-project').textContent=$('supplier-status').textContent='';
 }
 suppliers.onclose=()=>{if(!suppliers.open)resetSuppliers()};
 $('close-suppliers').onclick=resetSuppliers;
 function showMetrics(lines,groups){
   $('metrics').hidden=!lines;
   $('count').classList.toggle('sr-label',!!lines);
   $('metric-label').textContent=truncated?'조회분 미입고':'총 미입고';
   $('total-lines').textContent=lines?number.format(lines)+'건':'';
   $('total-projects').textContent=lines?number.format(groups)+'개':'';
 }
 function results(){
   const terms=searchWords(query.value).map(compact).filter(Boolean);
   const lines=vendor.value?rows.filter(r=>vendor.value===r.vendor):rows;
   const text=terms.join('');
   // A known supplier may have nothing outstanding even when its name is
   // part of a different supplier's project title.
   const exact=text&&!vendor.value&&(suppliersInPeriod.has(text)||names?.some(v=>v.key===text));
   const hits=terms.length?lines.filter(r=>exact?r.supplier===text:terms.every(t=>r.projectSearch.includes(t))):lines;
   if(hits.length){
     const groups=byField(hits,'key');
     $('count').textContent='프로젝트 '+number.format(groups.size)+'개 · 미입고 '+number.format(hits.length)+'건';
     showMetrics(hits.length,groups.size);
     $('ordering').textContent='첫 납기 빠른 순';
     items.replaceChildren(...Array.from(groups).slice(0,limit).map(([key,entries])=>projectButton(projects.get(key),entries)));
     return groups.size;
   }
   const matches=terms.length?lines.filter(r=>!exact&&terms.every(t=>r.search.includes(t))):lines;
   const noOrders=exact?!suppliersInPeriod.has(text):vendor.value&&!sourceRows.some(r=>vendor.value===r.vendor);
   $('count').textContent=matches.length?'미입고 '+number.format(matches.length)+'건':
     noOrders&&!truncated?'이 기간 미입고 0건':truncated?'표시 범위에 내역 없음':sourceRows.length?'검색 결과 없음':'미입고 내역 없음';
   showMetrics(matches.length,new Set(matches.map(row=>row.key)).size);
   $('ordering').textContent='납기예정일 빠른 순';
   items.replaceChildren(...matches.slice(0,limit).map(card));
   return matches.length;
 }
 function render(reset=true){
   if(reset){limit=50;if(suppliers.open&&desktop.matches)resetSuppliers()}
   if(!available)return;
   const total=results();
   if(suppliers.open)drawSuppliers();
   $('more').hidden=total<=limit;
   $('more').textContent='더 보기 ('+limit+' / '+total+')';
 }
 function clearData(){
   resetSuppliers();projects.clear();showMetrics(0,0);
   sourceRows=[];suppliersInPeriod.clear();rows=[];available=false;items.replaceChildren();$('more').hidden=true;$('count').textContent='';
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
     if(res.status===403){forgetDirectory();message='로그인 상태와 미입고 현황 권한을 확인해 주세요. 권한은 대표 관리자가 설정합니다.';throw Error()}
     const data=await res.json();
     if(!res.ok||!Array.isArray(data.rows)){message=data.error||message;throw Error()}
     if(turn!==epoch)return;
     sourceRows=data.rows;today=data.today;
     suppliersInPeriod.clear();
     for(const r of sourceRows)suppliersInPeriod.add(compact(r.vendor));
     if(!dirty){from.value=data.from;to.value=data.to}
     if(!dirty)$('period').textContent=active?'발주일 직접 지정':defaultPeriod;
     indexProjects();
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
 function setLate(pressed){
   if(late.getAttribute('aria-pressed')===String(pressed))return;
   late.setAttribute('aria-pressed',String(pressed));
   indexProjects();
 }
 late.onclick=()=>{setLate(late.getAttribute('aria-pressed')!=='true');render()};
 $('clear').onclick=()=>{query.value='';setLate(false);pickVendor('')};
 $('more').onclick=()=>{limit+=50;render(false)};
 function reload(){
   if(busy)return;
   if(to.value<from.value){to.setCustomValidity('종료일은 시작일과 같거나 뒤여야 합니다.');to.reportValidity();return}
   const next=!dirty&&!active?'':new URLSearchParams({from:from.value,to:to.value}).toString();
   if(next!==active){
     clearData();
     limit=50;
   }
   active=next;dirty=false;warning('');$('period').textContent=active?'발주일 직접 지정':defaultPeriod;load(true);
 }
 from.oninput=to.oninput=()=>{
   dirty=true;to.setCustomValidity('');
   $('period').textContent='변경한 기간은 조회를 누르세요';
 };
 $('dates').onsubmit=e=>{e.preventDefault();reload()};
 $('refresh').onclick=()=>{if(dirty)$('dates').requestSubmit();else load(true)};
 window.addEventListener('pagehide',()=>{
   epoch++;controller?.abort();busy=false;clearData();forgetDirectory();query.value='';
   // History restoration can fire visibilitychange before pageshow.
   // Discard the manual range before either event starts the next request.
   active='';dirty=false;
   $('dates').reset();to.setCustomValidity('');$('period').textContent=defaultPeriod;
 });
 window.addEventListener('pageshow',e=>{if(e.persisted)load(true)});
 document.addEventListener('visibilitychange',()=>{if(!document.hidden)load(true)});
 setInterval(()=>load(true),60000);load();
})();
