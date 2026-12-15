(()=>{'use strict';
const app=document.querySelector('#machining-app');if(!app)return;
const $=s=>document.querySelector(s),admin=app.dataset.admin==='true',account=app.dataset.account,csrf=app.dataset.csrf,readOnly=app.dataset.readonly==='true';
const detail=$('#machining-detail'),actionDialog=$('#machining-action');
const receiptSection=$('#detail-receipts'),receiptRows=$('#receipt-rows');let filter=new URLSearchParams(location.search).get('filter')==='receipt'?'receipt':'all';
let jobs=[],selected='',selectedJob='',sortKey='length',sortAscending=true,resizing=false,pending=null,busy=false,loading=false,listDirty=false,writeRevision=0;const completionDrafts=new Map();
const mobileMedia=matchMedia('(max-width:699px)');let mobileFull=false,summaryJob='';
const compact=()=>mobileMedia.matches&&!mobileFull;
function mobileMode(){app.dataset.compact=String(compact());const toggle=document.querySelector('#machining-mobile-toggle');if(toggle){toggle.textContent=mobileFull?'간단히 보기':'전체 열 보기';toggle.setAttribute('aria-pressed',String(mobileFull))}render()}
function openJob(j){selected=j.Order;selectedJob=j.ID;renderDetail();detail.showModal()}
function summaryInfo(){const j=jobs.find(j=>j.ID===summaryJob),sheet=document.querySelector('#machining-item-summary');if(!j){if(sheet.open)sheet.close();return}document.querySelector('#summary-length').textContent='길이 '+(baseLength(j.Part)??'미확인')+(baseLength(j.Part)===null?'':' mm')+' · 수량 '+j.Required+'개';document.querySelector('#summary-part').textContent=j.Part;const list=document.querySelector('#summary-info');list.replaceChildren();for(const [label,value] of [['수주번호',j.Order],['프로젝트',j.Project],['로봇품번',robots(j).join(' / ')],['작업 상태',phaseStatus(j)],['발주번호',j.Purchase],['납기',dueText(j)]]){list.append(node('dt',label),node('dd',value||'—'))}const mark=$('#summary-urgent');
if(mark)mark.replaceChildren(...(done(runs(j,'milling2'))<j.Required?[urgentToggle(j)]:[]));
if(j.SourceChanged)list.append(node('dt','확인 사항'),node('dd','ERP 수량 변경 · 관리자 확인 필요'));}

function dueDate(value){const raw=String(value||'').trim(),m=raw.match(/^(\d{4}|\d{2})[-./]\s*(\d{1,2})[-./]\s*(\d{1,2})\.?(?:[T\s].*)?$/);if(!m)return {key:null,text:raw||'미등록'};const year=Number(m[1])+(m[1].length===2?2000:0),month=Number(m[2]),day=Number(m[3]),d=new Date(Date.UTC(year,month-1,day));if(d.getUTCFullYear()!==year||d.getUTCMonth()!==month-1||d.getUTCDate()!==day)return {key:null,text:raw||'미등록'};return {key:year*10000+month*100+day,text:String(year).slice(-2)+'.'+String(month).padStart(2,'0')+'.'+String(day).padStart(2,'0')};}
function dueRows(j){const rows=[],seen=new Set();for(const source of (j.Sources?.length?j.Sources:[{}])){const purchase=source.Purchase||j.Purchase||'미등록',date=dueDate(source.Due),id=purchase+'|'+(date.key??date.text);if(seen.has(id))continue;seen.add(id);rows.push({purchase,...date});}return rows.sort((a,b)=>(a.key===null)-(b.key===null)||(a.key??0)-(b.key??0)||a.purchase.localeCompare(b.purchase));}
function dueText(j){return [...new Set(dueRows(j).map(r=>r.text))].join(' / ');}
function mobileProjectLine(j){
  const line=node('div',undefined,'machining-mobile-meta');
  const dates=[...new Set(dueRows(j).map(row=>row.text))];
  const due=node('small','납기 '+dates[0],'machining-mobile-due');
  due.title='납기 '+dates.join(' / ');
  line.append(due);
  const project=String(j.Project||'').trim();
  if(!project)return line;
  const count=project.match(/[0-9０-９]+(?:[,.][0-9０-９]+)*\s*축/);
  const label=node('small',undefined,'machining-mobile-project');
  label.title=project;
  if(count){
    label.append(node('span',project.slice(0,count.index).trim(),'machining-mobile-project-name'));
    label.append(node('span',count[0],'machining-mobile-project-count'));
  }else{
    label.append(node('span',project,'machining-mobile-project-name'));
  }
  line.append(label);
  return line;
}
function referenceInfo(j){const section=node('section',undefined,'work-reference');section.setAttribute('aria-label','발주번호와 납기');const table=node('table',undefined,'work-reference-table'),head=node('thead'),hr=node('tr');for(const label of ['발주번호','납기'])hr.append(node('th',label));head.append(hr);const body=node('tbody');for(const row of dueRows(j)){const tr=node('tr');tr.append(node('td',row.purchase),node('td',row.text));body.append(tr)}table.append(head,body);section.append(table);return section;}

function openSummary(j){summaryJob=j.ID;summaryInfo();document.querySelector('#machining-item-summary').showModal()}
const referenceColumn=admin?'purchase':'order';
const columnKeys=['length','part','quantity','due','status',referenceColumn,'robots','project','action'],columnLabels=['길이(mm)','전체 품번',admin?'수량':'2차/전체','납기','작업 상태',admin?'발주번호':'수주번호','로봇품번','프로젝트','작업'],defaultWidths=[110,290,70,125,140,140,330,250,110],storageKey='alpha-machining-grid-v1';let widths=[...defaultWidths];
try{const saved=JSON.parse(localStorage.getItem(storageKey)||'null');if(saved&&Array.isArray(saved.widths)&&[8,9].includes(saved.widths.length)&&saved.widths.every(w=>Number.isFinite(w)&&w>=60&&w<=1000)){widths=[...saved.widths];if(widths.length===8)widths.splice(3,0,125);}const savedSort=['order','purchase'].includes(saved?.sortKey)?referenceColumn:saved?.sortKey;if(columnKeys.filter(k=>k!=='action').includes(savedSort)&&typeof saved.ascending==='boolean'){sortKey=savedSort;sortAscending=saved.ascending}}catch{}
function rememberGrid(){try{localStorage.setItem(storageKey,JSON.stringify({widths,sortKey,ascending:sortAscending}))}catch{}}
// Saved widths remain preferences. On PC they share the available pixels so
// expanding one column keeps the rightmost action within the viewport.
const desktopColumnMinimums=[58,82,38,60,62,72,91,82,76];
const desktopPreferredWidths=[86,444,62,96,122,112,325,477,94];
// Leave long part numbers readable when the last two columns share a row.
const urgentPreferredWidths=[86,460,62,96,122,112,295,405,94];
function applyTableWidths(wrap,table){
  const desktop=!mobileMedia.matches;
  const total=widths.reduce((sum,width)=>sum+width,0);
  wrap.style.width=desktop?'100%':(total+2)+'px';
  table.style.width=desktop?'100%':total+'px';
  // Keep the nine saved user widths independent of the PC-only urgency control.
  const urgentCol=table.querySelector('col.machining-urgent-col');
  const preferredWidths=urgentCol?urgentPreferredWidths:desktopPreferredWidths;
  const totalWidth=wrap.clientWidth,urgentWidth=urgentCol?86:0;
  const available=totalWidth-urgentWidth;
  if(urgentCol)urgentCol.style.width=urgentWidth+'px';
  const minimumTotal=desktopColumnMinimums.reduce((sum,width)=>sum+width,0);
  // Apply existing column adjustments on top of the wider desktop defaults.
  const weights=widths.map((width,index)=>{
    const preferred=preferredWidths[index]*width/defaultWidths[index];
    return Math.max(1,preferred-desktopColumnMinimums[index]);
  });
  const weightTotal=weights.reduce((sum,weight)=>sum+weight,0);
  const desktopWidths=weights.map((weight,index)=>desktop && available>=minimumTotal
    ?desktopColumnMinimums[index]+(available-minimumTotal)*weight/weightTotal
    :urgentCol?desktopColumnMinimums[index]*available/minimumTotal:available*widths[index]/total);
  table.querySelectorAll('col').forEach((col,i)=>{
    if(col===urgentCol)return;
    col.style.width=desktop && available>0 ? (desktopWidths[i]/totalWidth*100)+'%' : widths[i]+'px';
  });
  table.querySelectorAll('.machining-resize').forEach((handle,i)=>handle.setAttribute('aria-valuenow',String(widths[i])));
}
function applyWidths(){
  for(const table of document.querySelectorAll('.machining-flat-table')){
    applyTableWidths(table.closest('.machining-list-scroll'),table);
  }
}
window.addEventListener('resize',applyWidths);
function resizeHandle(th,index,label){const handle=node('span',undefined,'machining-resize');handle.tabIndex=0;handle.setAttribute('role','separator');handle.setAttribute('aria-orientation','vertical');handle.setAttribute('aria-label',label+' 열 너비');handle.setAttribute('aria-valuemin','60');handle.setAttribute('aria-valuemax','1000');handle.setAttribute('aria-valuenow',String(widths[index]));
handle.addEventListener('click',e=>e.stopPropagation());handle.addEventListener('keydown',e=>{if(!['ArrowLeft','ArrowRight'].includes(e.key))return;e.preventDefault();widths[index]=Math.max(60,Math.min(1000,widths[index]+(e.key==='ArrowRight'?10:-10)));applyWidths();rememberGrid()});
handle.addEventListener('pointerdown',e=>{if(e.button!==0)return;e.preventDefault();e.stopPropagation();resizing=true;handle.setPointerCapture(e.pointerId);const start=e.clientX,old=widths[index];document.body.classList.add('machining-resizing');const move=event=>{widths[index]=Math.round(Math.max(60,Math.min(1000,old+event.clientX-start)));applyWidths()};const end=()=>{resizing=false;document.body.classList.remove('machining-resizing');rememberGrid();handle.removeEventListener('pointermove',move);handle.removeEventListener('pointerup',end);handle.removeEventListener('pointercancel',end);handle.removeEventListener('lostpointercapture',end)};handle.addEventListener('pointermove',move);handle.addEventListener('pointerup',end);handle.addEventListener('pointercancel',end);handle.addEventListener('lostpointercapture',end)});th.append(handle)}
function sortValue(j,key){switch(key){case'length':return baseLength(j.Part);case'part':return j.Part;case'quantity':return j.Required;case'due':return dueRows(j).find(r=>r.key)?.key??null;case'status':return phaseStatus(j);case'order':return j.Order;case'purchase':return j.Purchase||null;case'robots':return robots(j).join(' / ');case'project':return j.Project;default:return ''}}
const collator=new Intl.Collator('ko',{numeric:true,sensitivity:'base'});function compareJobs(a,b){const av=sortValue(a,sortKey),bv=sortValue(b,sortKey);if(av===null&&bv!==null)return 1;if(bv===null&&av!==null)return -1;const primary=typeof av==='number'&&typeof bv==='number'?av-bv:collator.compare(String(av??''),String(bv??''));return primary*(sortAscending?1:-1)||collator.compare(a.Part,b.Part)||collator.compare(a.Order,b.Order)||collator.compare(a.ID,b.ID)}

const node=(tag,text,cls)=>{const e=document.createElement(tag);if(text!==undefined)e.textContent=text;if(cls)e.className=cls;return e};
const runs=(j,p)=>(p==='cutting'?j.Cutting:p==='milling1'?j.MillingFirst:j.Milling)||[],done=rs=>rs.filter(r=>r.Completed).reduce((a,r)=>a+r.Quantity,0),active=rs=>rs.find(r=>!r.Completed),owed=j=>runs(j,'milling').filter(r=>r.Completed&&!r.ReceiptAt).reduce((a,r)=>a+r.Quantity,0);
const fmt=t=>t?new Intl.DateTimeFormat('ko-KR',{timeZone:'Asia/Seoul',month:'2-digit',day:'2-digit',...(admin?{hour:'2-digit',minute:'2-digit',hour12:false}:{year:'numeric'})}).format(new Date(t)):'';
const legacy=(j,r)=>j.Workflow<2||(j.LegacyMilling||[]).includes(r.ID),credit=(j,completed)=>runs(j,'milling2').filter(r=>legacy(j,r)&&(!completed||r.Completed)).reduce((a,r)=>a+r.Quantity,0),firstDone=j=>done(runs(j,'milling1'))+credit(j,true),phaseName=p=>p==='cutting'?'절단':p==='milling1'?'가공 1차':'가공 2차';
function state(j){
  if(done(runs(j,'milling2'))>=j.Required)return owed(j)>0?'receipt':'done';
  return runs(j,'cutting').length||runs(j,'milling1').length||runs(j,'milling2').length?'working':'waiting';
}
function message(text){for(const id of ['#machining-message','#detail-message']){const e=$(id);if(e){e.textContent=text;e.hidden=!text;}}}
function robots(j){return [...new Set((j.Sources||[]).map(s=>s.Robot))];}
function baseLength(part){const values=[...String(part||'').matchAll(/(?:^|[^0-9.])(\d+(?:\.\d+)?)L(?=$|[^A-Za-z0-9])/gi)].map(m=>Number(m[1]));return values.length===1&&Number.isFinite(values[0])?values[0]:null;}
function match(j){const tokens=$('#machining-search').value.trim().toLowerCase().split(/\s+/).filter(Boolean),hay=[baseLength(j.Part)??'',j.Order,j.Project,j.Purchase,j.Part,...robots(j)].join(' ').toLowerCase();return tokens.every(q=>hay.includes(q));}
function phaseStatus(j){const status=state(j);if(status==='done')return '입고 확인 완료';if(status==='receipt')return '가공 2차 완료';for(const p of ['milling2','milling1','cutting'])if(active(runs(j,p)))return phaseName(p)+' 진행';if(firstDone(j)>done(runs(j,'milling2')))return '가공 2차 대기';if(done(runs(j,'cutting'))>firstDone(j))return '가공 1차 대기';return '절단 대기';}
async function refresh(){if(loading||busy||resizing||markingUrgent||document.querySelector('#machining-stage-edit').open||actionDialog.open||document.activeElement?.classList.contains('completion-quantity'))return;const revision=writeRevision;loading=true;try{const r=await fetch('/machining/status',{cache:'no-store'});if(!r.ok)throw new Error(r.status===401?'로그인이 필요합니다. 화면을 다시 열어 주세요.':'작업목록을 불러오지 못했습니다.');const data=await r.json();if(revision!==writeRevision)return;jobs=data.jobs||[];const period=data.erp_query;$('#machining-erp-period').textContent=period?.from&&period?.to?period.from+' ~ '+period.to+(period.enabled?'':' · 자동 조회 꺼짐'):'미설정';updateWorkViews();const last=data.last_import;$('#machining-last-import').textContent=last?'최근 ERP 목록 반영 '+fmt(last.At)+' · '+last.Filename:'아직 ERP 목록이 없습니다. 관리자에게 목록 가져오기를 요청해 주세요.';if(document.querySelector('#machining-item-summary').open)summaryInfo();}catch(e){message(e.message);}finally{loading=false;}}
// Receipt order belongs only to completed admin jobs. Preserve the regular grid sort.
const receiptSort=$('#machining-receipt-sort'),receiptOption=$('#machining-mobile-sort option[value=receiptAt]');
const receiptPreference='alpha-machining-done-receipt-sort';
let receiptDirection=0;
if(admin){
  try{
    const saved=localStorage.getItem(receiptPreference);
    if(saved==='desc'||saved==='asc')receiptDirection=saved==='desc'?-1:1;
  }catch{}
}
function setReceiptDirection(direction){
  receiptDirection=direction;
  try{
    if(direction)localStorage.setItem(receiptPreference,direction<0?'desc':'asc');
    else localStorage.removeItem(receiptPreference);
  }catch{}
}
function latestReceipt(j){
  let latest=null;
  for(const r of runs(j,'milling2')){
    if(!r.Completed||!r.ReceiptAt)continue;
    const t=Date.parse(r.ReceiptAt);
    if(Number.isFinite(t)&&(latest===null||t>latest))latest=t;
  }
  return latest;
}
const receiptClock=new Intl.DateTimeFormat('sv-SE',{timeZone:'Asia/Seoul',year:'numeric',month:'2-digit',day:'2-digit',hour:'2-digit',minute:'2-digit',second:'2-digit',hourCycle:'h23'});
function receiptStamp(time){
  const stamp=node('time','시각 미기록','machining-receipt-time');
  if(time!==null){
    const date=receiptClock.format(time).replaceAll('-','.');
    stamp.dateTime=new Date(time).toISOString();
    stamp.textContent=date.slice(5);
    stamp.title='ERP 입고 확인 · '+date+' (한국 시간)';
  }
  return stamp;
}
function sortReceipts(){
  if(!admin||filter!=='done')return;
  setReceiptDirection(receiptDirection===-1?1:-1);
  render(true);
}
receiptSort?.addEventListener('click',sortReceipts);
// Recalculate offsets when a column is resized or mobile rows wrap.
// Keep at least half the list available for scrolling, even with many urgent jobs.
let pinObserver;
function pinUrgentRows(wrap,table){
  const rows=table.querySelectorAll('tr.machining-pinned-row');
  if(!rows.length)return;
  const head=table.tHead;
  function positionPins(){
    const headerHeight=head.getBoundingClientRect().height;
    const limit=(wrap.clientHeight-headerHeight)/2;
    const heights=Array.from(rows,row=>row.getBoundingClientRect().height);
    let offset=0,pinnedBottom=headerHeight;
    rows.forEach((row,index)=>{
      const top=headerHeight+offset;
      offset+=heights[index];
      const fixed=offset<=limit;
      if(fixed)pinnedBottom=headerHeight+offset;
      row.classList.toggle('machining-sticky',fixed);
      row.style.top=fixed?top+'px':'';
    });
    wrap.style.scrollPaddingTop=pinnedBottom+'px';
  }
  positionPins();
  if(typeof ResizeObserver!=='undefined'){
    pinObserver=new ResizeObserver(positionPins);
    pinObserver.observe(wrap);
    pinObserver.observe(head);
    rows.forEach(row=>pinObserver.observe(row));
  }
}
function render(scrollToTop=false){
const completedList=admin&&filter==='done',byReceipt=completedList&&receiptDirection!==0;
if(receiptSort){
  receiptSort.hidden=!completedList;
  receiptSort.setAttribute('aria-pressed',String(byReceipt));
  receiptSort.textContent=!byReceipt?'ERP 입고 최신순':receiptDirection<0?'ERP 입고 최신순 ↓':'ERP 입고 오래된순 ↑';
  receiptOption.hidden=receiptOption.disabled=!completedList;
}
const picker=$('#machining-mobile-sort');
picker.value=byReceipt?'receiptAt':sortKey;
$('#machining-mobile-direction').textContent=(byReceipt?receiptDirection>0:sortAscending)?'오름차순 ↑':'내림차순 ↓';
const counts={all:0,waiting:0,working:0,done:0,receipt:0},items=[];
for(const j of jobs){
  const status=state(j);
  if(j.Missing&&status==='waiting')continue;
  const tabs=[status];
  if(!j.Missing)tabs.push('all');
  if(status==='working'&&owed(j)>0)tabs.push('receipt');
  for(const tab of tabs)counts[tab]++;
  if(tabs.includes(filter)&&match(j))items.push(j);
}
for(const b of document.querySelectorAll('[data-filter]')){b.setAttribute('aria-pressed',b.dataset.filter===filter?'true':'false');b.querySelector('span').textContent=counts[b.dataset.filter];}
const list=$('#machining-orders'),previous=list.querySelector('.machining-list-scroll'),position={left:previous?.scrollLeft||0,top:previous?.scrollTop||0};
const receipts=completedList?new Map(items.map(j=>[j,latestReceipt(j)])):null;
if(byReceipt){
  items.sort((a,b)=>{
    const x=receipts.get(a),y=receipts.get(b);
    if(x===y)return compareJobs(a,b);
    if(x===null)return 1;
    if(y===null)return -1;
    return (x-y)*receiptDirection;
  });
}else{
  // A descending sort reverses only the order within each priority group.
  items.sort((a,b)=>Number(!!b.Urgent)-Number(!!a.Urgent)||compareJobs(a,b));
}
pinObserver?.disconnect();
pinObserver=null;
list.replaceChildren();
if(items.length){const wrap=node('div',undefined,'machining-list-scroll');wrap.tabIndex=0;wrap.setAttribute('aria-label','BASE 품목');
const table=node('table',undefined,'machining-flat-table'),head=node('thead'),hr=node('tr');
const canMark=app.dataset.canMarkUrgent==='true';
const separateUrgent=canMark&&!mobileMedia.matches&&!completedList;
const cols=node('colgroup');widths.forEach(()=>cols.append(node('col')));
if(separateUrgent)cols.append(node('col',undefined,'machining-urgent-col'));
table.append(cols);
columnLabels.forEach((defaultLabel,index)=>{
  const key=columnKeys[index],th=node('th');
  const workerMobile=!admin&&mobileMedia.matches;
  const label=workerMobile&&key==='quantity'?'수량':defaultLabel;
  th.scope='col';th.dataset.column=key;
  if(key!=='action'){
    th.setAttribute('aria-sort',!byReceipt&&sortKey===key?(sortAscending?'ascending':'descending'):'none');
    const showDirection=!byReceipt&&sortKey===key&&!(workerMobile&&key==='length');
    const sort=node('button',label+(showDirection?(sortAscending?' ↑':' ↓'):''),'machining-sort');
    sort.type='button';sort.dataset.sort=key;
    if(key==='quantity')sort.title='가공 2차 완료 수량 / 전체 작업 수량 · 전체 작업 수량 기준 정렬';
    sort.addEventListener('click',()=>{if(byReceipt)setReceiptDirection(0);
      sortAscending=!byReceipt&&sortKey===key?!sortAscending:true;sortKey=key;rememberGrid();render(byReceipt)});
    th.append(sort);
  }else th.textContent=label;
  resizeHandle(th,index,label);hr.append(th);
});
if(separateUrgent){
  const th=node('th','긴급');
  th.scope='col';th.dataset.column='urgent';
  hr.append(th);
}
head.append(hr);table.append(head);
const body=node('tbody');for(const j of items){const tr=node('tr');tr.addEventListener('click',e=>{if(compact()&&!e.target.closest('button,input,a'))openSummary(j)});tr.dataset.job=j.ID;const jobState=state(j);tr.dataset.state=jobState;const rowStatus=jobState==='done'?'received':jobState==='receipt'?'done':jobState;tr.dataset.rowStatus=rowStatus;
const length=baseLength(j.Part),len=node('td',length===null?'미확인':String(length),'machining-length');tr.append(len);
const partCell=node('td',undefined,'machining-part');
const blackFinish=/#B/i.test(j.Part);
const isCompact=compact();
let part=node('span',j.Part);
if(isCompact){
  part=node('button',j.Part,'machining-part-link');
  part.type='button';
  part.setAttribute('aria-label',j.Part+' 상세 보기');
  part.addEventListener('click',()=>openSummary(j));
}
if(blackFinish){
  const label=node('div',undefined,'machining-black-finish-label');
  label.append(part,node('span','흑색','machining-black-finish-badge'));
  partCell.append(label);
}else if(isCompact){
  partCell.append(part);
}else{
  partCell.textContent=j.Part;
}
if(j.Urgent){
  tr.classList.add('machining-pinned-row');
  partCell.prepend(node('span','긴급','machining-pinned-badge'));
}
if(isCompact)partCell.append(admin?node('small','납기 '+dueText(j),'machining-mobile-due'):mobileProjectLine(j));
const dueCell=node('td',undefined,'machining-due');for(const text of [...new Set(dueRows(j).map(r=>r.text))])dueCell.append(node('span',text));const completed=done(runs(j,'milling2'));
const quantity=node('td',completed+'/'+j.Required,'machining-quantity');
quantity.title='가공 2차 완료 '+completed+'개 / 전체 '+j.Required+'개';
tr.append(partCell,quantity,dueCell);
const status=node('td'),badge=node('span',phaseStatus(j),'machining-status');if(compact()&&rowStatus!=='waiting')partCell.append(badge);else status.append(badge);const robotCell=node('td',undefined,'machining-robots');for(const robot of robots(j))robotCell.append(node('span',robot));tr.append(status,node('td',admin?(j.Purchase||'—'):j.Order),robotCell,node('td',j.Project,'machining-project'));
const action=node('td'),button=node('button','작업 열기','machining-open');button.type='button';button.setAttribute('aria-label',j.Part+' 작업 열기');button.addEventListener('click',()=>{openJob(j)});action.append(button);
tr.append(action);
const urgentCell=separateUrgent?node('td',undefined,'machining-urgent-cell'):action;
if(separateUrgent){
  action.className='machining-open-cell';
  tr.append(urgentCell);
}
if(canMark&&!isCompact&&completed<j.Required)urgentCell.append(urgentToggle(j));
if(j.SourceChanged)action.append(node('small','수량 확인 필요','warn'));
const receiptNeeded=owed(j),statusCell=compact()?partCell:status;
if(completedList){
  badge.classList.add('machining-confirmed');
  statusCell.append(receiptStamp(receipts.get(j)));
}
if(j.Missing)statusCell.append(node('small','ERP 목록 제외','machining-erp-excluded'));
if(receiptNeeded>0){
  statusCell.append(node('small','입고 확인 필요 · '+receiptNeeded+'개','machining-receipt-needed'));
}
body.append(tr)}table.append(body);wrap.append(table);list.append(wrap);applyTableWidths(wrap,table);
pinUrgentRows(wrap,table);
wrap.scrollLeft=position.left;wrap.scrollTop=scrollToTop?0:position.top}
const orders=new Set(items.map(j=>j.Order)),units=items.reduce((n,j)=>n+j.Required,0);
$('#machining-summary').textContent=`BASE ${items.length}품목 · 수주 ${orders.size}건 · 작업 수량 ${units}개`;
if(!items.length)list.append(node('p','검색 조건에 맞는 작업이 없습니다.','muted'));
}
function phaseCell(j,p){const cell=node('td',undefined,'phase-cell'),rs=runs(j,p),current=active(rs),completed=p==='milling1'?firstDone(j):done(rs),available=p==='cutting'?j.Required-completed:p==='milling1'?done(runs(j,'cutting'))-done(rs)-credit(j,false):firstDone(j)-completed;
if(current){if(admin||current.StartedBy.ID!==account){cell.append(node('span','진행 중','badge'));}else{const input=node('input');input.type='number';input.className='completion-quantity';input.min='1';input.step='1';input.inputMode='numeric';input.enterKeyHint='done';input.placeholder='완료 수량';const limit=current.QuantityOnComplete?available:legacy(j,current)&&p==='milling2'?current.Quantity:Math.min(current.Quantity,available);input.max=String(limit);input.required=true;input.setAttribute('aria-label',phaseName(p)+' 완료 수량');input.value=completionDrafts.get(current.ID)??(limit>0?String(limit):'');input.addEventListener('input',()=>completionDrafts.set(current.ID,input.value));const b=node('button','완료','complete');b.type='button';const complete=()=>{if(!input.reportValidity())return;input.blur();saveWork({j,p,action:'complete',run:current,quantity:input.value});};b.addEventListener('click',complete);input.addEventListener('keydown',e=>{if(e.key==='Enter'){e.preventDefault();complete();}});if(limit<j.Required-completed)cell.append(node('small','최대 '+limit+'개','completion-limit'));cell.append(input,b);}cell.append(node('small',current.StartedBy.Name));cell.append(node('small',fmt(current.Started)+' 시작')); }

else if(completed>=j.Required){cell.append(node('span',p==='milling1'&&credit(j,false)>0?'기존 기록':'완료','done'));cell.append(node('small',completed+'/'+j.Required+'개'));const last=rs.at(-1);if(last){cell.append(node('small',last.CompletedBy?.Name||''));cell.append(node('small',fmt(last.Completed)+' 완료'));}}
else if(admin){cell.append(node('span',available>0?'대기':p==='milling2'?'1차 대기':'절단 대기','muted'));}
else if(j.SourceChanged){cell.append(node('span','수량 확인','warn'));}
else if(available>0){const b=node('button','시작');b.type='button';b.disabled=readOnly;if(readOnly)b.title='가공팀 계정에서 시작할 수 있습니다';b.addEventListener('click',()=>saveWork({j,p,action:'start',quantity:0}));cell.append(b);}
else cell.append(node('span',p==='milling1'?'절단 대기':p==='milling2'?'1차 대기':'대기','muted'));
if(admin&&rs.length){const manage=node('button','수정·취소','phase-manage');manage.type='button';manage.addEventListener('click',()=>stageEdit(j,p,rs.at(-1)));cell.append(manage)}
if(completed===0)cell.append(node('small','완료 0 / '+j.Required+'개','phase-progress'));
if(completed>0&&completed<j.Required){cell.append(node('small',`완료 ${completed}/${j.Required}`));cell.append(node('small',`남음 ${j.Required-completed}`,'remaining'));const last=rs.filter(r=>r.Completed).at(-1);if(last)cell.append(node('small',fmt(last.Completed)+' 완료'));}return cell;}
function renderDetail(){const items=jobs.filter(j=>j.Order===selected&&(!selectedJob||j.ID===selectedJob));if(!items.length){if(detail.open)detail.close();return;}$('#detail-title').textContent=items[0].Project;$('#detail-order').textContent='수주 '+selected;$('#detail-summary').textContent='';const info=$('#detail-part-info');info.replaceChildren();
const report=$('#machining-report-download');report.hidden=!admin||items.length!==1||done(runs(items[0],'milling2'))===0;report.href='/machining-admin/report.xlsx?id='+encodeURIComponent(items[0].ID);
const cancelAll = $('#machining-cancel-all');
const job = items[0];
cancelAll.hidden = !admin || items.length !== 1 || !['cutting','milling1','milling2'].some(phase => runs(job,phase).length);
cancelAll.onclick = () => openAction({j:job,action:'stage-cancel-all'});

const body=$('#detail-rows');body.replaceChildren();for(const j of items){const tr=node('tr'),part=node('td');for(const robot of robots(j))part.append(node('span',robot,'robot-code'));part.append(node('span',j.Part,'part-code'),node('div','발주 '+j.Purchase,'source-meta'));const dues=[...new Set((j.Sources||[]).map(s=>s.Due).filter(Boolean))];if(dues.length)part.append(node('div','납기 '+dues.join(' / '),'source-meta'));if(credit(j,false)>0)part.append(node('small','기존 가공 '+credit(j,false)+'개 · 기록 유지','source-meta'));if(j.Missing)part.append(node('small','최근 ERP 목록에서 제외됨 · 기록 유지','warn'));if(j.SourceChanged)part.append(node('small','ERP 미입고 수량 변경 · 관리자 확인 필요','warn'));if(admin){const adjust=node('button','수량 수정','quiet');adjust.type='button';adjust.style.cssText='font-size:10px;min-height:26px;padding:3px 6px;margin-top:6px';adjust.addEventListener('click',()=>openAction({j,action:'quantity',available:1000000}));part.append(adjust);}const itemInfo=node('section',undefined,'work-item-info'),main=node('div',undefined,'work-item-main'),length=baseLength(j.Part);main.append(node('span','길이 '+(length===null?'미확인':length+' mm'),'work-length'),node('strong',j.Part,'work-part'));for(const robot of robots(j))main.append(node('span',robot,'work-robot'));main.append(referenceInfo(j));if(admin){const adjust=part.querySelector('button');if(adjust)main.append(adjust)}for(const warning of part.querySelectorAll('.warn'))main.append(node('p',warning.textContent,'warn'));const quantity=node('div',undefined,'work-item-quantity');quantity.append(node('small','작업 수량'),node('strong',j.Required+'개'));itemInfo.append(main);if(receiptSection)itemInfo.append(receiptSection);itemInfo.append(quantity);info.append(itemInfo);const qty=node('td');qty.append(node('span',String(j.Required),'qty'));tr.append(part,qty,phaseCell(j,'cutting'),phaseCell(j,'milling1'),phaseCell(j,'milling2'));body.append(tr);}
const history=$('#history-rows');history.replaceChildren();receiptRows?.replaceChildren();
if(admin)for(const j of items){
const completedRuns=runs(j,'milling2').filter(r=>r.Completed);
const confirmedCount=completedRuns.filter(r=>r.ReceiptAt).length;
const pendingReceiptCount=completedRuns.length-confirmedCount;
let receiptIndex=0,confirmedIndex=0;
for(const p of ['cutting','milling1','milling2'])for(const r of runs(j,p)){
if(!r.Completed)continue;
const entry=node('div',undefined,'history-item');
const phase=p==='milling2'&&legacy(j,r)?'기존 가공':phaseName(p);
entry.append(node('b',phase+' 완료 · '+r.Quantity+'개'),node('div',(r.CompletedBy?.Name||'완료 작업자 미기록')+' · '+fmt(r.Completed)));
history.append(entry);
if(p==='milling2'&&r.ReceiptAt){
  const confirmer=r.ReceiptBy?.Name?'관리자 '+r.ReceiptBy.Name:'관리자 이름 미기록';
  const receiptEntry=node('div',undefined,'history-item');
  receiptEntry.append(node('b','ERP 입고 완료'),node('div',confirmer+' · '+fmt(r.ReceiptAt)));
  history.append(receiptEntry);
}
if(receiptRows&&p==='milling2'){
  const received=!!r.ReceiptAt;
  const label=received?'ERP 입고 확인 취소':'ERP 입고 처리 확인';
  const count=received?confirmedCount:pendingReceiptCount;
  const index=received?++confirmedIndex:++receiptIndex;
  const button=node('button',count>1?label+' · '+index+'번째 '+r.Quantity+'개':label,received?'quiet':undefined);
  button.type='button';
  if(received)button.title='입고 확인 '+fmt(r.ReceiptAt)+' · '+r.Quantity+'개';
  button.addEventListener('click',()=>openAction({j,action:received?'receipt-cancel':'receipt',run:r}));
  receiptRows.append(button);
}}
}if(!history.children.length)history.append(node('p','완료된 작업이 없습니다.','muted'));if(receiptSection){
  const hasReceiptActions=receiptRows.childElementCount>0;
  receiptSection.hidden=!hasReceiptActions;
  receiptSection.parentElement.classList.toggle('has-receipt-actions',hasReceiptActions);
}}
// While the dialog covers the list, refresh just the visible work. Rebuild
// the list once on close so it reflects the latest saved phase and quantities.
function updateWorkViews(){
  if(detail.open){listDirty=true;renderDetail();return;}
  listDirty=false;
  render();
}
detail.addEventListener('close',()=>{if(listDirty&&!detail.open)updateWorkViews();});
function applySavedJob(j){
  if(!j?.ID)return false;
  const i=jobs.findIndex(old=>old.ID===j.ID);
  if(i<0)return false;
  jobs[i]=j;
  updateWorkViews();
  return true;
}
async function saveWork({j,p,action,run,quantity}){if(readOnly||busy)return;busy=true;writeRevision++;message('');const buttons=[...detail.querySelectorAll('button')].map(e=>({e,disabled:e.disabled,text:e.textContent}));detail.setAttribute('aria-busy','true');for(const {e}of buttons)e.disabled=true;const phaseIndex=p==='cutting'?3:p==='milling1'?4:5;const indicator=detail.querySelector('#detail-rows td:nth-child('+phaseIndex+') button:not(.phase-manage)');if(indicator)indicator.textContent=action==='start'?'시작 처리 중…':'완료 저장 중…';let updated=false;
try{const body=new URLSearchParams({csrf,id:j.ID,phase:p,action,run:run?.ID||'',revision:String(j.Revision),quantity:String(quantity),quantity_entry:'actual'});const response=await fetch('/machining/action',{method:'POST',body});const result=await response.json();if(!response.ok||!result.ok)throw Error(result.error||'저장하지 못했습니다. 다시 확인해 주세요.');if(run)completionDrafts.delete(run.ID);if(result.job?.ID===j.ID)updated=applySavedJob(result.job);}catch(e){message(e.message);}finally{busy=false;detail.removeAttribute('aria-busy');if(!updated)await refresh();for(const item of buttons)if(item.e.isConnected){item.e.disabled=item.disabled;item.e.textContent=item.text}}}
function openAction(data){
  if(readOnly||busy)return;
  pending=data;
  const {j,p,action,run,available}=data;
  const cancelAll=action==='stage-cancel-all';
  const receive=action==='receipt';
  const cancelReceipt=action==='receipt-cancel';
  const adjust=action==='quantity';
  $('#action-title').textContent=cancelAll?'전 공정 전체 취소':adjust?'작업 수량 수정':receive?'ERP 입고 처리 확인':cancelReceipt?'ERP 입고 확인 취소':phaseName(p)+' '+(action==='start'?'시작':'완료');
  let description;
  if(cancelAll){
    description='수주 '+j.Order+' · 발주 '+(j.Purchase||'미등록')+'\n절단·가공 1차·가공 2차의 작업과 알파의 입고 확인을 모두 취소합니다. 이 작업은 절단 대기로 돌아가며 ERP 입고는 그대로입니다.';
  }else if(cancelReceipt){
    description=run.Quantity+'개 · '+fmt(run.ReceiptAt)+'에 확인한 입고를 취소하시겠어요? 알파에서 입고 확인 필요로 돌아갑니다. 가공 완료 기록은 보관됩니다.';
  }else if(receive){
    description=run.Quantity+'개를 ERP에서 입고 처리하셨나요? 이 버튼은 ERP를 수정하지 않습니다.';
  }else if(adjust){
    description='현재 '+j.Required+'개 · 최근 ERP 미입고 '+j.ReportOutstanding+'개. 수정 내역이 기록됩니다.';
  }else{
    description=action==='start'?'작업할 수량을 확인해 주세요.':run.Quantity+'개를 완료합니다. 현재 시간이 기록됩니다.';
  }
  $('#action-description').textContent=j.Part+'\n'+description;
  $('#action-confirm').textContent=cancelAll?'전 공정 취소':cancelReceipt?'입고 확인 취소':'확인';
  const needs=action==='start'||adjust;
  $('#quantity-label').hidden=!needs;
  const input=$('#action-quantity');
  input.disabled=!needs;
  input.max=available||1000000;
  input.value=adjust?j.Required:available||1;
  $('#action-error').textContent='';
  actionDialog.showModal();
  if(cancelAll||cancelReceipt)$('#action-cancel').focus();
}
$('#action-form').addEventListener('submit',async e=>{e.preventDefault();if(!pending||busy)return;busy=true;writeRevision++;let updated=false;$('#action-confirm').disabled=true;try{const {j,p,action,run}=pending,body=new URLSearchParams({csrf,id:j.ID,phase:p||'',action,run:run?.ID||'',revision:String(j.Revision),quantity:$('#action-quantity').value});const r=await fetch(admin?'/machining-admin/action':'/machining/action',{method:'POST',body});const result=await r.json();if(!r.ok||!result.ok)throw new Error(result.error||'저장하지 못했습니다. 다시 확인해 주세요.');actionDialog.close();pending=null;message('');updated=applySavedJob(result.job);}catch(err){$('#action-error').textContent=err.message;}finally{busy=false;$('#action-confirm').disabled=false;if(!actionDialog.open&&!updated)refresh();}});
$('#action-cancel').addEventListener('click',()=>{if(!busy)actionDialog.close();});actionDialog.addEventListener('cancel',e=>{if(busy)e.preventDefault();});
for(const b of document.querySelectorAll('[data-filter]'))b.addEventListener('click',()=>{
  filter=b.dataset.filter;
  const url=new URL(location.href);
  if(filter==='receipt')url.searchParams.set('filter','receipt');
  else if(url.searchParams.get('filter')==='receipt')url.searchParams.delete('filter');
  if(url.href!==location.href)history.replaceState(history.state,'',url);
  window.AlphaReceiptWindow?.updateTitle();
  render(admin&&filter==='done');
});
$('#machining-columns-reset')?.addEventListener('click',()=>{widths=[...defaultWidths];rememberGrid();applyWidths()});
$('#machining-refresh')?.addEventListener('click',()=>refresh());
$('#machining-search').addEventListener('input',e=>{if(!e.isComposing)render();});$('#machining-search-form').addEventListener('submit',e=>{e.preventDefault();$('#machining-search').blur();render();});
for(const b of document.querySelectorAll('.close'))b.addEventListener('click',()=>b.closest('dialog').close());$('#open-menu')?.addEventListener('click',()=>$('#machining-menu').showModal());
document.querySelector('#machining-mobile-toggle').addEventListener('click',()=>{mobileFull=!mobileFull;mobileMode()});
document.querySelector('#machining-mobile-sort').addEventListener('change',e=>{
  if(e.target.value==='receiptAt')return sortReceipts();
  if(admin&&filter==='done')setReceiptDirection(0);
  sortKey=e.target.value;sortAscending=true;rememberGrid();render(true);
});
document.querySelector('#machining-mobile-direction').addEventListener('click',()=>{
  if(admin&&filter==='done'&&receiptDirection)return sortReceipts();
  sortAscending=!sortAscending;rememberGrid();render();
});
document.querySelector('#summary-close').addEventListener('click',()=>document.querySelector('#machining-item-summary').close());
document.querySelector('#summary-work').addEventListener('click',()=>{const j=jobs.find(j=>j.ID===summaryJob);document.querySelector('#machining-item-summary').close();if(j)openJob(j)});
mobileMedia.addEventListener('change',mobileMode);app.dataset.compact=String(compact());
let stagePending=null;
function stageEdit(j,p,run){stagePending={j,p,run};document.querySelector('#stage-edit-title').textContent=phaseName(p)+' 수정·취소';document.querySelector('#stage-edit-description').textContent=j.Part+' · '+(run.Completed?'기존 완료 '+run.Quantity+'개':'진행 중')+(run.ReceiptAt?' · 취소하면 알파의 완료와 입고 확인이 함께 풀립니다.':'');const select=document.querySelector('#stage-edit-action');select.querySelector('[value=stage-quantity]').disabled=!run.Completed;select.value=run.Completed?'stage-quantity':'stage-cancel';document.querySelector('#stage-edit-quantity').value=run.Quantity||1;document.querySelector('#stage-edit-quantity').disabled=!run.Completed;document.querySelector('#stage-edit-reason').value='';document.querySelector('#stage-edit-error').textContent='';updateStageEditFields();document.querySelector('#machining-stage-edit').showModal()}
function updateStageEditFields(){
  const adjusting = $('#stage-edit-action').value === 'stage-quantity';
  $('#stage-edit-quantity').disabled = !adjusting;
  const reason = $('#stage-edit-reason');
  reason.disabled = !adjusting;
  reason.required = adjusting;
  reason.closest('label').hidden = !adjusting;
}
$('#stage-edit-action').addEventListener('change', updateStageEditFields);
document.querySelector('#stage-edit-cancel').addEventListener('click',()=>{if(!busy)document.querySelector('#machining-stage-edit').close()});
document.querySelector('#stage-edit-form').addEventListener('submit',async e=>{e.preventDefault();if(busy||!stagePending)return;busy=true;writeRevision++;let updated=false;const button=document.querySelector('#stage-edit-save');button.disabled=true;try{const {j,p,run}=stagePending;const response=await fetch('/machining-admin/action',{method:'POST',body:new URLSearchParams({csrf,id:j.ID,phase:p,run:run.ID,revision:String(j.Revision),action:document.querySelector('#stage-edit-action').value,quantity:document.querySelector('#stage-edit-quantity').value,reason:document.querySelector('#stage-edit-reason').value})});const data=await response.json();if(!response.ok||!data.ok)throw Error(data.error||'저장하지 못했습니다');document.querySelector('#machining-stage-edit').close();stagePending=null;updated=applySavedJob(data.job);}catch(error){document.querySelector('#stage-edit-error').textContent=error.message}finally{busy=false;button.disabled=false;if(!document.querySelector('#machining-stage-edit').open&&!updated)refresh()}});
let markingUrgent = false;
function urgentToggle(job) {
  const label = job.Urgent ? '긴급 해제' : '긴급 표시';
  const button = node('button', label, 'machining-urgent-toggle');
  button.type = 'button';
  button.setAttribute('aria-pressed', String(!!job.Urgent));
  button.setAttribute('aria-label', [job.Part, job.Purchase, job.Order, label].join(' '));
  button.disabled = markingUrgent;
  button.addEventListener('click', async () => {
    if (markingUrgent || busy) return;
    markingUrgent = true;
    writeRevision++;
    message('');
    document.querySelectorAll('.machining-urgent-toggle').forEach(el => el.disabled = true);
    try {
      const body = new URLSearchParams({csrf, job:job.ID, action:job.Urgent ? 'clear' : 'mark'});
      const response = await fetch('/machining-admin/urgent', {method:'POST',body});
      const result = await response.json().catch(() => null);
      if (!response.ok || !result?.ok || result.job?.ID !== job.ID) {
        throw Error(result?.error || '긴급 표시를 저장하지 못했습니다. 권한과 연결을 확인해 주세요.');
      }
      applySavedJob(result.job);
      if(result.job.Urgent)$('#machining-orders .machining-list-scroll')?.scrollTo({top:0});
      if ($('#machining-item-summary').open) summaryInfo();
    } catch (error) {
      if ($('#machining-item-summary').open) $('#machining-item-summary').close();
      message(error.message);
    } finally {
      markingUrgent = false;
      document.querySelectorAll('.machining-urgent-toggle').forEach(el => el.disabled = false);
    }
  });
  return button;
}

document.addEventListener('visibilitychange',()=>{if(!document.hidden)refresh();});refresh();setInterval(()=>{if(!document.hidden)refresh();},15000);
})();
