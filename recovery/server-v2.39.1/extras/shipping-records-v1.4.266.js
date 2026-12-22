(()=>{'use strict';
const pendingList=document.querySelector('[data-shipping-pending-list]');let queryEditing=false;document.querySelector('.shipment-query-form')?.addEventListener('input',e=>{if(e.isTrusted)queryEditing=true});
const board=document.querySelector('meta[name=shipping-records-board]')?.content||document.querySelector('main[data-shipping-records-page]')?.dataset.board;
async function refresh(){if(!board||document.hidden)return;try{const response=await fetch('/shipping-records/'+encodeURIComponent(board)+'/status',{cache:'no-store'});if(!response.ok)return;const data=await response.json();if(!Array.isArray(data.pending))return;if(pendingList&&!queryEditing&&typeof data.pending_signature==='string'&&data.pending_signature!==pendingList.dataset.pendingSignature){location.reload();return}document.querySelectorAll('[data-shipping-pending-count]').forEach(n=>{n.textContent=String(data.pending.length)})}catch(_){}}
if(board){refresh();setInterval(refresh,10000);document.addEventListener('visibilitychange',refresh)}
for(const node of document.querySelectorAll('[data-shipment-material-color]')){const color=node.dataset.shipmentMaterialColor;if(/^#[0-9a-f]{6}$/i.test(color)){node.style.backgroundColor=color;const values=color.slice(1).match(/../g).map(v=>parseInt(v,16));node.style.color=values[0]*.299+values[1]*.587+values[2]*.114>155?'#111':'#fff'}}
const custom=document.getElementById('shipment-period-custom'),range=document.getElementById('shipment-date-range'),period=document.getElementById('shipment-period');if(custom&&range&&period){custom.addEventListener('click',()=>{range.hidden=false;period.value='custom';custom.setAttribute('aria-expanded','true');custom.setAttribute('aria-pressed','true');document.querySelector('.shipment-period-tabs [aria-current]')?.removeAttribute('aria-current');for(const date of range.querySelectorAll('input'))date.required=true;range.querySelector('input')?.focus()})}document.getElementById('shipment-sort')?.addEventListener('change',e=>e.target.form.requestSubmit());
const form=document.getElementById('shipment-photo-form');if(!form)return;
const main=document.getElementById('shipment-files'),camera=document.getElementById('shipment-camera'),album=document.getElementById('shipment-album'),preview=document.getElementById('shipment-photo-preview'),count=document.getElementById('shipment-photo-count'),error=document.getElementById('shipment-photo-error'),finish=document.getElementById('shipment-finish');const existing=Number(form.dataset.existing||0),addition=form.action.endsWith('/add-photos');let files=[];
// Never retain an original file as the upload body. Some Android providers
// release access before the worker presses Save.
main.required=false;main.disabled=true;
const status=document.getElementById('shipment-upload-status');
const panel=document.getElementById('shipment-add-panel'),open=document.getElementById('shipment-add-open');
const cancel=document.getElementById('shipment-add-cancel'),idleText=finish.textContent;
const picker=document.createElement('input');
picker.type='file';picker.accept=album.accept;picker.hidden=true;form.append(picker);
let replacing=null,running=false;
const wait=ms=>new Promise(resolve=>setTimeout(resolve,ms));
function showError(message){error.textContent=message;error.hidden=false}
function counts(){
 const ready=files.filter(x=>x.photo).length,failed=files.filter(x=>x.problem).length;
 const pending=files.length-ready-failed;
 const total=existing+files.length;
 count.textContent=(existing?'기존 '+existing+'장 + 추가 '+files.length+'장 · 총 ':'사진 ')+total+' / 50장';
 if(files.length){
  const summary=document.createElement('span');
  summary.textContent='준비 완료 '+ready+'장'+(pending?' · 준비 중 '+pending+'장':'');
  if(failed){
   const warning=document.createElement('strong');
   warning.textContent='실패 '+failed+'장';summary.append(warning)
  }
  count.append(summary)
 }
 finish.disabled=!!form.dataset.sending||pending>0||failed>0;
 if(!form.dataset.sending)status.textContent=failed?'빨간색 사진만 다시 선택하거나 삭제해 주세요.':pending?'한 장씩 사진을 압축하고 있습니다.':'';
}
function button(label,action){
 const b=document.createElement('button');b.type='button';b.className='quiet';
 b.textContent=label;b.addEventListener('click',action);return b
}
function label(item){
 const n=files.indexOf(item)+1;
 item.remove.textContent='사진 '+n+' 삭제';
 if(item.image)item.image.alt='출하사진 '+n;
 if(item.retry)item.retry.setAttribute('aria-label','사진 '+n+' 다시 선택');
}
function remove(item){
 if(form.dataset.sending||!files.includes(item))return;
 if(replacing===item)replacing=null;
 files.splice(files.indexOf(item),1);item.figure.remove();item.source=item.photo=null;
 files.forEach(label);error.hidden=true;counts();main.dispatchEvent(new Event('input',{bubbles:true}))
}
function queue(file,item){
 if(!item){
  item={figure:document.createElement('figure'),message:document.createElement('div')};
  item.figure.className='shipment-preview-item';
  item.message.className='shipment-preparing';
  item.remove=button('',()=>remove(item));
  files.push(item);preview.append(item.figure)
 }
 item.problem=false;item.source=file;item.retry=null;
 item.figure.dataset.state='queued';item.message.textContent='준비 대기';
 item.figure.replaceChildren(item.message,item.remove);label(item)
}
function fail(item,message){
 item.problem=true;item.figure.dataset.state='failed';item.message.textContent=message;
 item.retry=button('다시 선택',()=>{
  if(form.dataset.sending||!files.includes(item))return;
  replacing=item;picker.value='';picker.click()
 });
 item.retry.className='primary';item.figure.replaceChildren(item.message,item.retry,item.remove);label(item)
}
function invalid(file){
 if(!file.size)return '빈 파일입니다.';
 if(file.size>32*1024*1024)return '32MB 이하 사진을 선택해 주세요.';
 const type=(file.type||'').toLowerCase();
 if(['image/jpeg','image/jpg','image/png','image/gif','image/webp'].includes(type))return '';
 if(['','application/octet-stream','binary/octet-stream'].includes(type)&&/\.(jpe?g|png|gif|webp)$/i.test(file.name))return '';
 return /hei[cf]/i.test(type+' '+file.name)?'HEIC 사진은 JPG로 변환해 주세요.':'JPG·PNG·GIF·WebP 사진을 선택해 주세요.'
}
async function prepare(file){
 const image=new Image(),url=URL.createObjectURL(file);
 const canvas=document.createElement('canvas');
 try{
  await new Promise((resolve,reject)=>{
   const timer=setTimeout(()=>reject(Error('사진 읽기 시간 초과')),20000);
   image.onload=()=>{clearTimeout(timer);resolve()};
   image.onerror=()=>{clearTimeout(timer);reject(Error('사진을 읽을 수 없습니다.'))};
   image.src=url
  });
  const w=image.naturalWidth,h=image.naturalHeight;
  if(!w||!h)throw Error('사진을 읽을 수 없습니다.');
  if(w*h>40000000)throw Object.assign(Error('4천만 화소 이하 사진을 선택해 주세요.'),{permanent:true});
  const scale=Math.min(1,1600/Math.max(w,h));
  canvas.width=Math.max(1,Math.round(w*scale));canvas.height=Math.max(1,Math.round(h*scale));
  const ctx=canvas.getContext('2d',{alpha:false});
  ctx.fillStyle='#fff';ctx.fillRect(0,0,canvas.width,canvas.height);
  ctx.drawImage(image,0,0,canvas.width,canvas.height);
  image.removeAttribute('src');
  const photo=await new Promise((resolve,reject)=>{
   const timer=setTimeout(()=>reject(Error('사진 변환 시간 초과')),20000);
   canvas.toBlob(blob=>{clearTimeout(timer);if(blob&&blob.size&&blob.size<=8*1024*1024)resolve(blob);else reject(Error('사진 변환 실패'))},'image/jpeg',.82)
  });
  // A separate small preview keeps the memory cost of fifty visible photos bounded.
  const thumb=document.createElement('canvas'),ratio=Math.min(1,360/Math.max(canvas.width,canvas.height));
  thumb.width=Math.max(1,Math.round(canvas.width*ratio));thumb.height=Math.max(1,Math.round(canvas.height*ratio));
  thumb.getContext('2d').drawImage(canvas,0,0,thumb.width,thumb.height);
  const src=thumb.toDataURL('image/jpeg',.8);thumb.width=thumb.height=1;
  if(!src.startsWith('data:image/jpeg'))throw Error('미리보기 생성 실패');
  return {photo,src}
 }finally{
  image.onload=image.onerror=null;image.removeAttribute('src');URL.revokeObjectURL(url);canvas.width=canvas.height=1
 }
}
async function processQueue(){
 if(running)return;
 running=true;
 try{
  let item;
  while((item=files.find(x=>x.source))){
   const file=item.source;
   item.source=null;
   const reason=invalid(file);
   if(reason){fail(item,reason);counts();continue}
   item.figure.dataset.state='processing';item.message.textContent='압축 중';
   for(let attempt=0;attempt<2&&files.includes(item);attempt++){
    try{
     const result=await prepare(file);
     if(!files.includes(item))break;
     item.photo=result.photo;item.name=(file.name||'사진').replace(/\.[^.]+$/,'')+'.jpg';
     item.image=new Image();item.image.src=result.src;label(item);
     item.figure.dataset.state='ready';item.figure.replaceChildren(item.image,item.remove);
     break
    }catch(e){
     if(!files.includes(item))break;
     if(e.permanent||attempt){fail(item,e.permanent?e.message:'사진을 읽거나 변환할 수 없습니다.');break}
     item.message.textContent='다시 읽는 중';await wait(400)
    }
   }
   counts()
  }
 }finally{running=false;counts()}
}
function add(input){
 if(form.dataset.sending)return;
 const incoming=Array.from(input.files||[]);input.value='';
 if(!incoming.length)return;
 error.hidden=true;
 if(existing+files.length+incoming.length>50){showError('기존 사진을 포함해 최대 50장입니다.');return}
 for(const file of incoming)queue(file);
 counts();processQueue()
}
picker.addEventListener('change',()=>{
 const item=replacing,file=picker.files?.[0];picker.value='';replacing=null;
 if(!file||!files.includes(item)||!item.problem||form.dataset.sending)return;
 error.hidden=true;queue(file,item);counts();processQueue()
});
open?.addEventListener('click',()=>{panel.hidden=false;open.setAttribute('aria-expanded','true');panel.scrollIntoView({block:'center',behavior:'smooth'})});
function reset(){files=[];replacing=null;preview.replaceChildren();form.reset();counts();error.hidden=true;status.textContent=''}
cancel?.addEventListener('click',()=>{if(form.dataset.sending)return;reset();panel.hidden=true;open.setAttribute('aria-expanded','false');open.focus()});
camera.addEventListener('change',()=>add(camera));album.addEventListener('change',()=>add(album));
function busy(value){
 if(value)form.dataset.sending='1';else delete form.dataset.sending;
 for(const control of [camera,album,cancel,picker,...preview.querySelectorAll('button')])if(control)control.disabled=value;
 finish.textContent=value?'사진 저장 중…':idleText;counts()
}
form.addEventListener('submit',async event=>{
 event.preventDefault();if(form.dataset.sending||files.some(x=>!x.photo))return;
 if(!files.length&&!(form.dataset.allowExisting==='true'&&existing>0)){showError('출하사진을 1장 이상 등록해 주세요.');return}
 error.hidden=true;busy(true);
 try{
 const body=new FormData(form);body.delete('photos');
 for(const item of files)body.append('photos',item.photo,item.name);
 status.textContent='사진을 저장하고 있습니다. 잠시 기다려 주세요.';
  const response=await fetch(form.action,{method:'POST',body,credentials:'same-origin',headers:{Accept:'application/json'}});
  if(!response.ok){const message=await response.text();throw Error(response.status===400&&message.length<600?message.trim():'사진을 저장하지 못했습니다. 로그인·연결 상태를 확인한 후 다시 시도해 주세요.')}
  const result=await response.json(),next=new URL(result.next,location.href),action=new URL(form.action);
  const expected=action.pathname.replace(/\/(save|add-photos)$/,'');
  if(result.ok!==true||next.origin!==location.origin||next.pathname!==expected||next.search!==(addition?'?photos_added=1':'?saved=1'))throw Error('저장 결과를 확인하지 못했습니다. 다시 저장을 눌러 주세요.');
  // Reset only AFTER confirmed persistence. All app/worker dirty guards observe
  // reset and permit the success navigation without a leave-site warning.
  reset();busy(false);status.textContent='사진이 저장되었습니다.';location.assign(next.href)
 }catch(e){busy(false);status.textContent='';showError(e.message||'사진 저장 중 연결이 끊겼습니다. 다시 시도해 주세요.')}
});
})();
