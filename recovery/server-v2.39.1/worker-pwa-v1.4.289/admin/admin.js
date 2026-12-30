(()=>{
 'use strict';
 const pointerURL='https://raw.githubusercontent.com/swsgood79-beep/Tool/main/qr-endpoint.json',contentsURL='https://api.github.com/repos/swsgood79-beep/Tool/contents/qr-endpoint.json?ref=main';
 const button=document.getElementById('open-admin'),status=document.getElementById('status');let busy=false;
  async function fetchTimed(url, options, milliseconds) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), milliseconds);
    try { return await fetch(url, {...options, signal: controller.signal}); }
    finally { clearTimeout(timer); }
  }
  async function currentPointer() {
    const opts = {cache:'no-store',credentials:'omit',referrerPolicy:'no-referrer'};
    const stamp = Date.now();
    try {
      const response = await fetchTimed(contentsURL+'&t='+stamp, {...opts,headers:{Accept:'application/vnd.github.raw+json'}}, 2500);
      if (response.ok) {
        const d = await response.json();
        if (d?.application === 'wanryotalk' && d.version === 1) return d;
      }
    } catch (_) { /* Keep the public raw fallback for network or API limits. */ }
    const response = await fetchTimed(pointerURL+'?t='+stamp, opts, 6000);
    if (!response.ok) throw Error('pointer');
    return response.json();
  }
 function origin(value){if(typeof value!=='string')return null;try{const u=new URL(value);return u.protocol==='https:'&&!u.username&&!u.password&&!u.port&&!u.search&&!u.hash&&u.pathname==='/'&&/^(?:[a-z0-9]+(?:-[a-z0-9]+)*\.trycloudflare\.com|server\.alphaworkapp\.com)$/.test(u.hostname)&&value===u.origin?u.origin:null}catch(_){return null}}
 const incoming=new URLSearchParams(location.search);let next=incoming.get('next')||'';if(!/^(?:\/projects\/[1-9][0-9]*\/inspection(?:\?request=[1-9][0-9]*)?|\/inspection-requests(?:\?request=[1-9][0-9]*)?)$/.test(next)){const id=incoming.get('project'),request=incoming.get('request');next=/^[1-9][0-9]{0,18}$/.test(id||'')?'/projects/'+id+'/inspection'+(/^[1-9][0-9]{0,18}$/.test(request||'')?'?request='+request:''):/^[1-9][0-9]{0,18}$/.test(request||'')?'/inspection-requests?request='+request:''}const nextQuery=next?'?next='+encodeURIComponent(next):'';
 window.AlphaAdminEntry={nextQuery,resolve:async()=>{const data=await currentPointer();if(data.application!=='wanryotalk'||data.version!==1||data.online!==true)throw Error();const endpoint=origin(data.endpoint);if(!endpoint)throw Error();return endpoint}};
 button.addEventListener('click',async()=>{if(busy)return;busy=true;button.disabled=true;status.classList.remove('error');status.textContent='회사 PC의 최신 관리자 주소를 확인하고 있습니다…';try{const data=await currentPointer();if(data.application!=='wanryotalk'||data.version!==1||data.online!==true){status.classList.add('error');status.textContent='회사 PC의 인터넷 연결이 꺼져 있습니다. PC 프로그램에서 인터넷 연결을 시작한 뒤 다시 눌러 주세요.';return}const endpoint=origin(data.endpoint);if(!endpoint)throw Error('endpoint');location.assign(`${endpoint}/mobile-admin${nextQuery}`)}catch(_){status.classList.add('error');status.textContent='연결 정보를 읽지 못했습니다. 잠시 후 다시 눌러 주세요.'}finally{busy=false;button.disabled=false}});
 if(nextQuery&&incoming.get('open')==='inspection'&&!incoming.has('passkey'))button.click();
 document.getElementById('copy-url').addEventListener('click',async()=>{const input=document.getElementById('shortcut-url'),note=document.getElementById('copy-status');try{await navigator.clipboard.writeText(input.value);note.textContent='주소를 복사했습니다.'}catch(_){input.select();note.textContent='주소를 길게 누르거나 선택해서 복사해 주세요.'}});
})();
