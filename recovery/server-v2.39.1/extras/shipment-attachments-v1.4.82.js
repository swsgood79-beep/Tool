(()=>{'use strict';const form=document.getElementById('shipment-attachment-form');if(!form)return;
const list=document.getElementById('shipment-attachment-list'),draft=document.getElementById('shipment-attachment-draft'),status=document.getElementById('shipment-attachment-status'),error=document.getElementById('shipment-attachment-error'),finish=document.getElementById('shipment-attachment-save'),cancel=document.getElementById('shipment-attachment-cancel');
const base=form.action.replace(/\/start$/,''),csrf=form.querySelector('[name=csrf]').value;let queue=[],running=false,controller,uploaded=[];
const nonce=()=>{const a=new Uint8Array(32);crypto.getRandomValues(a);return btoa(String.fromCharCode(...a)).replace(/\+/g,'-').replace(/\//g,'_').replace(/=+$/,'')};
const mb=n=>(n/(1024*1024)).toFixed(1)+' MB';const node=(tag,text)=>{const n=document.createElement(tag);if(text)n.textContent=text;return n};
function render(){document.getElementById('shipment-attachment-total').textContent=list.querySelectorAll('[data-attachment-row]').length+'개';draft.replaceChildren();for(const item of queue){const row=node('div');row.className='shipment-attachment-draft-row';row.append(node('span',item.file.name+' · '+mb(item.file.size)));const remove=node('button','선택 취소');remove.type='button';remove.className='quiet';remove.disabled=running;remove.onclick=()=>{queue=queue.filter(x=>x!==item);render();if(!queue.length)form.reset()};row.append(remove);draft.append(row)}finish.disabled=running||!queue.length;for(const input of form.querySelectorAll('input[type=file]'))input.disabled=running}
for(const input of form.querySelectorAll('input[type=file]'))input.addEventListener('change',()=>{
 if(running)return;error.hidden=true;const incoming=Array.from(input.files||[]);
 if(queue.length+incoming.length+list.querySelectorAll('[data-attachment-row]').length>20){error.textContent='수주당 첨부는 최대 20개입니다.';error.hidden=false;input.value='';return}
 for(const file of incoming){const kind=input.dataset.kind;
  if(kind==='file'&&file.size>100*1024*1024){error.textContent='첨부파일은 100MB 이하로 선택해 주세요.';error.hidden=false;continue}
  if(!file.size){error.textContent='비어 있는 파일은 등록할 수 없습니다.';error.hidden=false;continue}
  queue.push({file,kind,key:nonce(),original:file.size})
 }input.value='';render()
});
async function request(action,body,query='',signal=controller?.signal){const response=await fetch(base+'/'+action+query,{method:'POST',headers:{'X-CSRF-Token':csrf,'Content-Type':'application/json'},body:body===undefined?undefined:JSON.stringify(body),signal});if(form.dataset.filesOnly&&response.status===404)throw Error('수주나 검사 상태가 바뀌었습니다. 페이지를 새로 열어 주세요.');if(!response.ok){const text=await response.text();throw Error(text.length<600?text.trim():'첨부를 저장하지 못했습니다. 연결 상태를 확인해 주세요.')}const result=await response.json();if(result.ok!==true)throw Error('저장 결과를 확인하지 못했습니다.');return result}
function chunk(file,upload,part,offset){return new Promise((resolve,reject)=>{const xhr=new XMLHttpRequest();xhr.open('POST',base+'/chunk?upload='+encodeURIComponent(upload)+'&part='+part);xhr.setRequestHeader('X-CSRF-Token',csrf);xhr.timeout=180000;const onAbort=()=>xhr.abort();controller.signal.addEventListener('abort',onAbort,{once:true});const done=()=>controller.signal.removeEventListener('abort',onAbort);xhr.upload.onprogress=e=>{status.textContent=file.name+' · 업로드 '+Math.min(100,Math.floor((offset+e.loaded)/file.size*100))+'%'};xhr.onload=()=>{done();if(xhr.status===200)resolve();else reject(Error(xhr.responseText.length<600?xhr.responseText.trim():'첨부 전송에 실패했습니다.'))};xhr.onerror=xhr.ontimeout=()=>{done();reject(Error('연결이 끊겼습니다. 다시 시도해 주세요.'))};xhr.onabort=()=>{done();reject(Error('업로드를 취소했습니다.'))};xhr.send(file.slice(offset,Math.min(offset+4*1024*1024,file.size)))})}
function appendSaved(item,id){
 const row=node('article');
 row.dataset.attachmentRow='';
 row.className='shipment-attachment-row';
 row.append(node('strong',item.file.name));
 const url=base+'/file/'+encodeURIComponent(id)+'/'+encodeURIComponent(item.file.name);
 if(item.kind==='video'){
  row.append(node('small',item.original>item.file.size?'원본 '+mb(item.original)+' → '+mb(item.file.size):mb(item.file.size)));
  const video=node('video');
  video.controls=true;video.playsInline=true;video.preload='metadata';video.src=url;
  video.dataset.shipmentPlayback=base+'/playback/'+encodeURIComponent(id);
  row.append(video);
 }else{
  row.classList.add('shipment-attachment-row--file');
 }
 const actions=node('div');
 actions.className='shipment-attachment-actions';
 const download=node('a','다운로드 ↓');
 download.className='button quiet';download.href=url+'?download=1';
 actions.append(download);
 if(form.dataset.canDelete==='true'){
  const button=node('button','삭제');
  button.type='button';button.className='quiet';button.dataset.attachmentDelete=id;
  actions.append(button);
 }
 row.append(actions);
 if(item.kind==='video')list.insertBefore(row,list.querySelector('.shipment-attachment-row--file'));
 else list.append(row);
}
async function save(){if(running)return false;if(!queue.length)return true;running=true;controller=new AbortController();form.dataset.sending='1';error.hidden=true;cancel.hidden=false;render();let upload='';
 try{while(queue.length){const item=queue[0];if(controller.signal.aborted)throw Error('업로드를 취소했습니다.');
  if(item.kind==='video'&&!item.prepared&&item.file.size>300*1024*1024){status.textContent='동영상 용량을 줄이고 있습니다. 화면을 켜 두세요.';item.file=await AlphaShipmentVideo.shrink(item.file,{signal:controller.signal,progress:p=>status.textContent='영상 압축 '+p+'% · 화면을 켠 채 기다려 주세요.'});item.prepared=true;render()}
  if(item.kind==='video'&&item.file.size>300*1024*1024)throw Error('동영상은 압축 후 300MB 이하로 등록해 주세요. 영상을 짧게 나누어 주세요.');
  const start=await request('start',{Key:item.key,Name:item.file.name,Kind:item.kind,Size:item.file.size,OriginalSize:item.original});upload=start.id;
  if(!start.complete){for(let part=start.next,offset=part*4*1024*1024;offset<item.file.size;part++,offset+=4*1024*1024){let sent=false;for(let attempt=0;attempt<3;attempt++){try{await chunk(item.file,upload,part,offset);sent=true;break}catch(e){if(controller.signal.aborted||attempt===2)throw e;status.textContent='연결을 다시 확인하고 재시도합니다…'}}if(!sent)throw Error('전송하지 못했습니다.')}await request('finish',undefined,'?upload='+encodeURIComponent(upload))}
  appendSaved(item,upload);uploaded.push(item);queue.shift();upload='';render()
 }form.reset();status.textContent=form.dataset.filesOnly?'파일을 저장했습니다.':'파일·동영상을 저장했습니다.';return true;
 }catch(e){error.textContent=controller.signal.aborted?'업로드를 취소했습니다. 이미 저장된 첨부는 유지됩니다.':e.message;error.hidden=false;if(upload&&controller.signal.aborted)request('cancel',undefined,'?upload='+encodeURIComponent(upload),null).catch(()=>{});return false}
 finally{running=false;delete form.dataset.sending;cancel.hidden=true;render()}
}
form.addEventListener('submit',e=>{e.preventDefault();save()});cancel.onclick=()=>controller?.abort();
// Persist selected attachments before the existing photo completion form submits.
// Both forms reset only after confirmed persistence, preserving the existing dirty guards.
document.getElementById('shipment-photo-form')?.addEventListener('submit',async e=>{if(!queue.length&&!running)return;e.preventDefault();e.stopImmediatePropagation();if(running)return;const photos=e.currentTarget;if(await save())photos.requestSubmit()},true);
let deleteTarget=null;const dialog=node('dialog');dialog.className='shipment-attachment-dialog';dialog.append(node('h3','첨부를 삭제할까요?'),node('p',form.dataset.filesOnly?'선택한 파일만 삭제됩니다.':'선택한 파일 또는 동영상만 삭제됩니다.'));const no=node('button','취소'),yes=node('button','삭제');no.type=yes.type='button';no.className='quiet';yes.className='danger';dialog.append(no,yes);document.body.append(dialog);no.onclick=()=>dialog.close();
list.addEventListener('click',e=>{const b=e.target.closest('[data-attachment-delete]');if(!b||running)return;deleteTarget=b;dialog.showModal()});yes.onclick=async()=>{yes.disabled=true;try{await request('delete',{ID:deleteTarget.dataset.attachmentDelete},'',null);deleteTarget.closest('[data-attachment-row]').remove();dialog.close();status.textContent='선택한 첨부를 삭제했습니다.';render()}catch(e){error.textContent=e.message;error.hidden=false;dialog.close()}finally{yes.disabled=false}};
render();
})();
