(()=>{'use strict';const cfg=document.getElementById('team-admin-config');if(!cfg)return;const csrf=cfg.dataset.csrf,account=cfg.dataset.account;let notices=[],current=null,loading=false,saving=false,nativeDesktop=false,confirmationVersion=0;const dismissed=new Set();const node=(tag,text)=>{const e=document.createElement(tag);if(text!==undefined)e.textContent=text;return e};
let mobileAlerts=!!navigator.userAgentData?.mobile||/Android|iPhone|iPad|iPod|Mobile/i.test(navigator.userAgent)||
  (navigator.platform==='MacIntel'&&navigator.maxTouchPoints>1)||matchMedia('(pointer: coarse) and (max-width: 699px)').matches;
const alertURL=()=>'/team-alerts'+(mobileAlerts?'?display=mobile':'');
const homeMenu=document.getElementById('team-home-menu');
const design=document.getElementById('alpha-design');
const hasDesign=!!design,workerPage=design?.dataset.page==='work.html';
const menu=homeMenu?.querySelector('nav.team-menu-cards')||node('nav');
menu.className='team-menu-cards';
menu.setAttribute('aria-label','팀별 메뉴');
const alertButton=node('button');
alertButton.id='team-alert-button';
alertButton.type='button';
alertButton.hidden=true;
const links=[
  ['Purchasing','구매팀 메뉴','/purchasing-admin'],
  ['Production','생산팀 메뉴','/'],
  ['Machining','가공팀 메뉴','/machining-admin']
].map(([key,label,href])=>{
  const link=menu.querySelector('a[href="'+href+'"]')||node('a',label);
  link.href=href;
  menu.append(link);
  return [key,link];
});
const pending=menu.querySelector('a[href="/pending-orders"]')||node('a','미입고 현황');
pending.href='/pending-orders';
menu.append(alertButton);
const notificationSettings=node('div');
notificationSettings.className='team-notification-settings';
function placeMenu(){
  if(homeMenu&&!menu.isConnected)homeMenu.append(menu);
  if(!hasDesign&&!homeMenu&&!menu.isConnected)document.querySelector('main')?.prepend(menu);
  if(workerPage)return;
  const settings=document.querySelector('.design-menu-links');
  if(settings&&!settings.contains(notificationSettings))settings.append(notificationSettings);
}
const dialog=node('dialog');dialog.id='team-alert-dialog';const title=node('h2');title.className='team-alert-title';const body=node('div');body.className='team-alert-body';const content=node('div'),error=node('p');error.id='team-alert-error';error.setAttribute('role','status');const actions=node('div');actions.className='team-alert-actions';const ack=node('button','확인'),open=node('button','가공팀 메뉴 보기');ack.className='team-alert-confirm';ack.type=open.type='button';actions.append(ack,open);body.append(content,error,actions);const dismiss=node('button','×');dismiss.className='team-alert-dismiss';dismiss.type='button';dismiss.setAttribute('aria-label','알림 닫기');dismiss.addEventListener('click',()=>{if(current)dismissed.add(current.ID);dialog.close();current=null});dialog.append(title,dismiss,body);document.body.append(dialog);
const pcButton=node('button','PC 팝업 알림 켜기');pcButton.className='team-pc-notifications';pcButton.type='button';pcButton.addEventListener('click',async()=>{if(!('Notification'in window)){alert('이 브라우저는 PC 알림을 지원하지 않습니다. 화면 내 완료 알림은 계속 표시됩니다.');return}let result='denied';try{result=await Notification.requestPermission()}catch{}pcButton.textContent=result==='granted'?'PC 팝업 알림 켜짐':'화면 내 알림 사용';});
if(hasDesign||homeMenu)notificationSettings.append(pcButton);
else menu.append(pcButton);
if(!workerPage||homeMenu){
  placeMenu();
  if(hasDesign||homeMenu)new MutationObserver(placeMenu).observe(document.body,{subtree:true,childList:true});
}
updateAlertBadge({Purchasing:cfg.dataset.purchasing==='true',Production:cfg.dataset.production==='true',Machining:cfg.dataset.machining==='true',MachiningAlertsOff:cfg.dataset.machiningAlertsOff==='true'},cfg.dataset.pending==='true');
const notified=new Set(),browserNotifications=new Map();
const tab=String(Math.random())+Date.now(),leaseKey='alpha-team-alert-lease:'+location.host+':'+account;let leader=true;function claim(){try{const old=JSON.parse(localStorage.getItem(leaseKey)||'null');if(old&&old.id!==tab&&old.until>Date.now()&&!new URL(location.href).searchParams.has('notice')&&(document.hidden||old.visible))return false;localStorage.setItem(leaseKey,JSON.stringify({id:tab,until:Date.now()+12000,visible:!document.hidden}));return true}catch{return true}}
function show(){
  if(!notices.length||dialog.open)return;
  const requested=new URL(location.href).searchParams.get('notice');
  if(nativeDesktop&&!requested||!leader)return;
  current=notices.find(n=>String(n.ID)===requested)||notices.find(n=>!dismissed.has(n.ID));
  if(!current)return;

  const assembly=current.TestKind==='assembly';
  const full=current.Required>0&&current.Completed>=current.Required;
  dialog.dataset.completion=full?'full':'partial';
  title.textContent=assembly?'조립 알림 테스트':(current.Test?'테스트 · ':'')+current.Phase+' · '+(full?'전량 완료':'일부 완료');
  content.replaceChildren();

  const quantity=node('p','이번 완료 '+current.Quantity+'개');
  const progress=node('div');
  progress.className='team-alert-metrics';
  const metaFields=[];
  if(assembly){
    quantity.className='team-alert-quantity';
    content.append(quantity);
    metaFields.push(['수주',current.Order],['프로젝트',current.Project]);
  }else{
    const order=node('p',current.Order?.trim()||'수주번호 확인 필요');
    order.className='team-alert-order';
    const project=node('p',current.Project?.trim()||'프로젝트명 확인 필요');
    project.className='team-alert-project';
    content.append(order,project);
    progress.classList.add('team-alert-machining-metrics');
    progress.append(quantity);
  }
  progress.append(node('p','누적 완료 '+current.Completed+'/'+current.Required+'개'),node('p','남음 '+Math.max(0,current.Required-current.Completed)+'개'));
  content.append(progress);
  const part=node('p',current.Part);
  part.className='team-alert-part';
  content.append(part);

  const meta=node('dl');
  meta.className='team-alert-meta';
  metaFields.push(['작업자',current.Worker],['발주번호',current.Purchase||'확인 필요']);
  for(const [label,value] of metaFields)meta.append(node('dt',label),node('dd',value));
  content.append(meta);
  open.textContent=assembly?'조립 화면 보기':'가공팀 메뉴 보기';
  error.textContent='';
  const docked=!assembly&&(workerPage||account!=='');
  dialog.classList.toggle('team-alert-docked',docked);
  if(docked)dialog.show();
  else dialog.showModal();
}
function updateAlertBadge(menusState,pendingAllowed){
  const canSeePending=pendingAllowed===true&&(!workerPage||!!homeMenu);
  if(canSeePending&&pending.nextSibling!==alertButton)menu.insertBefore(pending,alertButton);
  if(!canSeePending)pending.remove();
  const assembly=notices.some(n=>n.TestKind==='assembly');
  for(const [key,link] of links)link.hidden=!menusState[key];
  const machiningAlerts=menusState.Machining&&!menusState.MachiningAlertsOff;
  pcButton.hidden=mobileAlerts||!machiningAlerts;
  notificationSettings.hidden=pcButton.hidden;
  const label=(assembly?'테스트 알림 ':'가공 완료 알림 ')+notices.length;
  alertButton.hidden=((mobileAlerts||!machiningAlerts)&&!assembly)||(!!homeMenu&&notices.length===0);
  alertButton.textContent=homeMenu?String(notices.length):label;
  alertButton.setAttribute('aria-label',label);
  alertButton.title=label;
  menu.hidden=!canSeePending&&alertButton.hidden&&links.every(([,link])=>link.hidden)&&pcButton.hidden;
}
async function poll(){
  if(loading||saving)return;
  loading=true;
  const version=confirmationVersion;
  try{
    leader=claim();
    const r=await fetch(alertURL(),{cache:'no-store',signal:AbortSignal.timeout(10000)});
    if(version!==confirmationVersion||saving)return;
    if(!r.ok){if(r.status===401||r.status===403){notices=[];dialog.close();alertButton.hidden=true;pending.remove()}return}
    const d=await r.json();
    if(version!==confirmationVersion||saving)return;
    nativeDesktop=!!d.native_desktop;
    mobileAlerts=mobileAlerts||!!d.mobile;
    notices=d.notices||[];
    for(const [id,notification] of browserNotifications){
      if(!notices.some(n=>n.ID===id)){
        notification.close();
        browserNotifications.delete(id);
      }
    }
    if(leader&&!nativeDesktop&&'Notification'in window&&Notification.permission==='granted'){
      for(const n of notices.slice(0,1)){
        if(notified.has(n.ID))continue;
        notified.add(n.ID);
        try{
          const os=new Notification(n.Phase+' 완료',{body:n.Project+' · '+n.Worker+' · '+n.Quantity+'개 완료',tag:'alpha-team-'+account+'-'+n.ID});
          browserNotifications.set(n.ID,os);
          os.onclose=()=>browserNotifications.delete(n.ID);
          os.onclick=()=>{window.focus();show();os.close()};
        }catch{}
      }
    }
    updateAlertBadge(d.menus,d.pending);
    if(current&&!notices.some(n=>n.ID===current.ID)){dialog.close();current=null}
    show();
  }catch{}finally{loading=false;}
}
async function confirm(go){
  if(saving||!current)return;
  const next=current.TestKind==='assembly'?'/':'/machining-admin?filter=receipt';
  saving=true;
  confirmationVersion++;
  ack.disabled=open.disabled=dismiss.disabled=true;
  const label=ack.textContent;
  ack.textContent='확인 저장 중…';
  error.textContent='';
  dialog.setAttribute('aria-busy','true');
  let saved=false;
  try{
    const r=await fetch(alertURL(),{
      method:'POST',body:new URLSearchParams({csrf,id:String(current.ID)}),signal:AbortSignal.timeout(10000)
    });
    if(r.status===401||r.status===403)throw Error('관리자 로그인과 알림 권한을 확인해 주세요.');
    if(r.status===503)throw Error('다른 작업을 저장 중입니다. 잠시 후 다시 확인해 주세요.');
    if(!r.ok)throw Error('알림 확인을 저장하지 못했습니다. 다시 눌러 주세요.');
    const data=await r.json();
    notices=data.notices||[];
    updateAlertBadge(data.menus,data.pending);
    dialog.close();
    current=null;
    saved=true;
    if(go){
      if(next!=='/'&&window.AlphaReceiptWindow)await window.AlphaReceiptWindow.open(next);
      else location.href=next;
    }
  }catch(e){
    error.textContent=e.name==='TimeoutError'?'서버 응답을 기다리다 시간이 지났습니다. 다시 확인해 주세요.':e.message;
  }finally{
    saving=false;
    ack.disabled=open.disabled=dismiss.disabled=false;
    ack.textContent=label;
    dialog.removeAttribute('aria-busy');
    if(saved&&(!go||next!=='/'))show();
  }
}
ack.addEventListener('click',()=>confirm(current?.TestKind!=='assembly'));open.addEventListener('click',()=>confirm(true));dialog.addEventListener('cancel',e=>{e.preventDefault();if(saving)return;if(current)dismissed.add(current.ID);dialog.close();current=null});alertButton.addEventListener('click',()=>{nativeDesktop=false;dismissed.clear();show()});poll();setInterval(poll,3000);addEventListener('pagehide',()=>{try{const old=JSON.parse(localStorage.getItem(leaseKey)||'null');if(old?.id===tab)localStorage.removeItem(leaseKey)}catch{}});
})();
