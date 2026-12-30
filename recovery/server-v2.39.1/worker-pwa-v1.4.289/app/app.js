(()=>{'use strict';
const frame=document.getElementById('workspace'),panel=document.getElementById('connection'),heading=document.getElementById('heading'),message=document.getElementById('message'),update=document.getElementById('update'),install=document.getElementById('install'),help=document.getElementById('install-help');
const themes=['system','light','dark'];let appTheme='system',rememberedTheme=false;try{const saved=localStorage.getItem('alpha-app-theme-v1');if(themes.includes(saved)){appTheme=saved;rememberedTheme=true}}catch(_){}
function applyTheme(value,notify=false,remember=true){if(!themes.includes(value))return;appTheme=value;document.documentElement.dataset.appTheme=value;if(remember){rememberedTheme=true;try{localStorage.setItem('alpha-app-theme-v1',value)}catch(_){}}const meta=document.querySelector('meta[name=color-scheme]');if(meta)meta.content=value==='light'?'only light':value==='dark'?'dark':'light dark';const color=document.querySelector('meta[name=theme-color]');if(color)color.content=value==='dark'||value==='system'&&matchMedia('(prefers-color-scheme:dark)').matches?'#101720':'#f3f5f8';if(notify&&target)frame.contentWindow?.postMessage({type:'alpha-app-theme-apply',board,value},target)}
applyTheme(appTheme,false,rememberedTheme);matchMedia('(prefers-color-scheme:dark)').addEventListener('change',()=>applyTheme(appTheme,false,false));
const valid=s=>typeof s==='string'&&/^[A-Za-z0-9_-]{43}$/.test(s),fresh=()=>{const b=crypto.getRandomValues(new Uint8Array(32));return btoa(String.fromCharCode(...b)).replaceAll('+','-').replaceAll('/','_').replace(/=+$/,'')},get=k=>{try{return localStorage.getItem(k)||''}catch(_){return ''}},put=(k,v)=>{try{localStorage.setItem(k,v);return true}catch(_){return false}};
const fragment=new URLSearchParams(location.hash.slice(1));let board=fragment.has('k')?fragment.get('k'):get('alpha-app-board-v1');let target='',currentPath='',release='',busy=false,checking=false,pending=null,nonce='',waitingWorker=null,reg=null,hadController=!!navigator.serviceWorker?.controller,installPrompt=null,lastLookup=0;
function origin(s){try{const u=new URL(s);return u.protocol==='https:'&&!u.username&&!u.password&&!u.port&&u.pathname==='/'&&!u.search&&!u.hash&&s===u.origin&&/^(?:[a-z0-9]+(?:-[a-z0-9]+)*\.trycloudflare\.com|server\.alphaworkapp\.com)$/.test(u.hostname)?u.origin:''}catch(_){return ''}}
function path(s){try{const u=new URL(s,'https://worker.invalid'),p=u.pathname.split('/').filter(Boolean);return u.origin==='https://worker.invalid'&&p[1]===board&&['work','community','shipping-records','project-info','client-directory','notices'].includes(p[0])?u.pathname+u.search:'/work/'+board+'?entry=skip'}catch(_){return '/work/'+board+'?entry=skip'}}
if(!valid(board)){heading.textContent='처음 한 번 작업장 연결이 필요합니다';message.textContent='브라우저를 바꾸면서 작업장 연결 정보가 빠졌습니다. 원래 작업자 QR 주소를 이 브라우저에서 다시 열거나 설치 버튼의 안내를 확인해 주세요.';document.getElementById('retry').hidden=true;return}
put('alpha-app-board-v1',board);let reader=get('alpha-app-reader-v1:'+board);if(!valid(reader)){reader=fresh();put('alpha-app-reader-v1:'+board,reader)}let owner=get('alpha-app-owner-v1:'+board);if(!valid(owner)){owner=fresh();put('alpha-app-owner-v1:'+board,owner)}const resumeKey='alpha-app-resume-v1:'+board;try{currentPath=sessionStorage.getItem(resumeKey)||'';sessionStorage.removeItem(resumeKey)}catch(_){}history.replaceState(null,'',location.pathname+location.search+(matchMedia('(display-mode: standalone)').matches?'':'#k='+encodeURIComponent(board)));
function notice(text){update.textContent=text;update.hidden=false}
function load(endpoint,nextPath){target=endpoint;busy=true;release='';currentPath=path(nextPath||currentPath);const url=new URL('/worker-app-entry/'+board,target);url.hash=new URLSearchParams({'talk-reader':reader,'app-owner':owner,'app-theme':rememberedTheme?appTheme:'',next:currentPath}).toString();frame.src=url.href;frame.hidden=false;panel.hidden=true;pending=null;notice('작업 화면에 연결하고 있습니다…')}
let signingIn=false, direct=fragment.get('signin')==='1', deviceError='';
addEventListener('pageshow',e=>{if(e.persisted)signingIn=false});
async function deviceLogin(){
 if(signingIn||!target||pending||!window.alphaDeviceLogin)return;
 const endpoint=target;
 signingIn=true;deviceError='';notice('이 기기의 로그인 정보를 확인하고 있어요.');
 try{
  await window.alphaDeviceLogin(board,endpoint,()=>target===endpoint&&!pending&&signingIn);
 }catch(err){
  deviceError=err.message==='identity'?'등록한 회사 PC와 인증 정보가 다릅니다. 관리자에게 연결을 확인해 주세요.':'기기 인증을 완료하지 못했습니다. 로그인을 다시 눌러 주세요.';
  notice(deviceError);
 }finally{signingIn=false}
}
function safe(){if(!pending||nonce)return;if(!target){apply();return}nonce=fresh();const issued=nonce;setTimeout(()=>{if(nonce===issued)nonce=''},2000);frame.contentWindow?.postMessage({type:'alpha-app-check',board,nonce},target)}
function apply(){nonce='';const item=pending;if(!item)return;pending=null;if(item.kind==='server'){notice('새 버전으로 화면을 전환합니다…');load(item.endpoint,currentPath)}else if(item.kind==='worker'){waitingWorker?.postMessage({type:'ACTIVATE'});waitingWorker=null}else if(item.kind==='shell'){try{sessionStorage.setItem(resumeKey,currentPath)}catch(_){}location.reload()}}
function schedule(item){nonce='';pending=item;notice('새 버전이 준비되었습니다. 작성·사진 업로드가 끝나면 자동 적용합니다.');safe()}
addEventListener('message',e=>{if(e.source!==frame.contentWindow||e.origin!==target||e.data?.board!==board)return;const d=e.data;
 if(d.type==='alpha-device-capable'&&window.alphaDeviceLogin){
  frame.contentWindow.postMessage({type:'alpha-device-ready',board},target);
  if(direct){direct=false;deviceLogin()}
  return;
 }
 if(d.type==='alpha-device-login'&&navigator.userActivation?.isActive!==false){deviceLogin();return}
 if(d.type==='alpha-app-theme-request'){if(!rememberedTheme&&themes.includes(d.value))applyTheme(d.value);frame.contentWindow?.postMessage({type:'alpha-app-theme-apply',board,value:appTheme},target);return}if(d.type==='alpha-app-theme'){applyTheme(d.value);return}if(d.type==='alpha-app-error'){if(direct&&window.alphaDeviceLogin){direct=false;deviceLogin();return}notice(typeof d.text==='string'?d.text:'작업 화면 연결을 확인해 주세요.');return}if(d.type==='alpha-app-leaving'){busy=true;return}if(d.type!=='alpha-app-state'||typeof d.dirty!=='boolean')return;busy=d.dirty;if(d.unavailable===true)connect();currentPath=path(d.path);if(typeof d.release==='string')release=d.release;
 if(!pending&&!signingIn&&!deviceError)update.hidden=true;if(!pending&&waitingWorker)schedule({kind:'worker'});if(pending&&nonce&&d.nonce===nonce){nonce='';if(!busy){apply();return}}if(typeof d.availableRelease==='string'&&release&&d.availableRelease!==release&&!pending)schedule({kind:'server',endpoint:target});if(pending&&!busy&&d.nonce!==nonce)safe();
});
async function timed(url,ms=6000,headers={}){const c=new AbortController(),t=setTimeout(()=>c.abort(),ms);try{return await fetch(url,{headers,cache:'no-store',credentials:'omit',referrerPolicy:'no-referrer',signal:c.signal})}finally{clearTimeout(t)}}
async function pointer(){
 const stamp=Date.now();
 const api='https://api.github.com/repos/swsgood79-beep/Tool/contents/qr-endpoint.json?ref=main&t='+stamp;
 const raw='https://raw.githubusercontent.com/swsgood79-beep/Tool/main/qr-endpoint.json?t='+stamp;
 let d;
 try{
  const r=await timed(api,2500,{'Accept':'application/vnd.github.raw+json'});
  if(!r.ok)throw Error('api');
  d=await r.json();
  if(d?.application!=='wanryotalk'||d.version!==1)throw Error('format');
 }catch(_){
  const r=await timed(raw);
  if(!r.ok)throw Error('pointer');
  d=await r.json();
 }
 if(d?.application!=='wanryotalk'||d.version!==1||d.online!==true)throw Error('offline');
 return origin(d.endpoint)
}
async function connect(force=false){if(checking||document.hidden||target&&force!==true&&Date.now()-lastLookup<10000)return;lastLookup=Date.now();checking=true;try{const endpoint=await pointer();if(!endpoint)throw Error();if(!target)load(endpoint);else if(endpoint!==target&&(!pending||pending.endpoint!==endpoint))schedule({kind:'server',endpoint});}catch(_){if(!target){heading.textContent='회사 PC 연결을 기다리고 있어요';message.textContent='회사 PC와 프로그램의 인터넷 연결을 확인해 주세요.\n15초마다 자동으로 다시 연결합니다.'}else notice('서버 연결을 확인하고 있습니다. 작성 중인 화면은 유지합니다.')}finally{checking=false}}
document.getElementById('retry').addEventListener('click',()=>connect(true));addEventListener('online',()=>connect(true));document.addEventListener('visibilitychange',()=>{if(!document.hidden){connect();reg?.update().catch(()=>{});if(pending)safe()}});setInterval(()=>{if(!target)connect();if(pending)safe()},15000);
if('serviceWorker'in navigator&&isSecureContext){navigator.serviceWorker.addEventListener('controllerchange',()=>{if(hadController)schedule({kind:'shell'});else hadController=true});navigator.serviceWorker.register('sw.js',{scope:'./',updateViaCache:'none'}).then(r=>{reg=r;const ready=()=>{if(r.waiting&&navigator.serviceWorker.controller){waitingWorker=r.waiting;schedule({kind:'worker'})}};ready();r.addEventListener('updatefound',()=>r.installing?.addEventListener('statechange',ready));setInterval(()=>r.update().catch(()=>{}),60000)}).catch(()=>{dispatchEvent(new CustomEvent('alpha-install-error'))})}
connect();
})();
