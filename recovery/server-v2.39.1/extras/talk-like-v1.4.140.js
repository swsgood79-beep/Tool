(()=>{'use strict';
 for(const form of document.querySelectorAll('.talk-center-like form[action$="/like"]')){
  const button=form.querySelector('button'),id=form.querySelector('[name=id]')?.value;if(!button||!id)continue;
  const status=document.createElement('span');status.className='talk-like-status';status.setAttribute('role','status');status.setAttribute('aria-live','polite');form.append(status);
  let sending=false;
  form.addEventListener('submit',async event=>{
   event.preventDefault();if(sending)return;sending=true;button.disabled=true;status.classList.remove('is-error');status.textContent='';
   const controller=new AbortController(),timeout=setTimeout(()=>controller.abort(),8000);
   try{
    const response=await fetch(form.action,{method:'POST',credentials:'same-origin',cache:'no-store',headers:{Accept:'application/json','Content-Type':'application/x-www-form-urlencoded'},body:new URLSearchParams(new FormData(form)),signal:controller.signal});
    if(!response.ok)throw Error('좋아요를 반영하지 못했습니다. 화면을 새로고침한 뒤 확인해 주세요.');
    const data=await response.json();
    if(data.ok!==true||data.id!==id||typeof data.liked!=='boolean'||!Number.isSafeInteger(data.likes)||data.likes<0||!Number.isSafeInteger(data.revision)||data.revision<0)throw Error('반영 결과를 확인하지 못했습니다. 새로고침해 주세요.');
    button.setAttribute('aria-pressed',String(data.liked));button.textContent=(data.liked?'♥':'♡')+' 좋아요 '+data.likes;
    for(const sibling of document.querySelectorAll('form'))if(sibling.querySelector('[name=id]')?.value===id){const revision=sibling.querySelector('[name=revision]');if(revision)revision.value=String(data.revision)}
    status.textContent=data.liked?'좋아요를 눌렀습니다.':'좋아요를 취소했습니다.';
   }catch(error){status.classList.add('is-error');status.textContent=error.name==='AbortError'?'반영 여부를 확인하지 못했습니다. 새로고침해 주세요.':error.message||'반영 결과를 확인하지 못했습니다. 새로고침해 주세요.'}
   finally{clearTimeout(timeout);button.disabled=false;sending=false}
  });
 }
})();
