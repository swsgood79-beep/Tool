(()=>{'use strict';
 const meta=document.getElementById('alpha-display-config');if(!meta)return;
 let payload;try{payload=JSON.parse(meta.dataset.values)}catch{return}let prefs=payload.preferences||{},queued=false;
 const root=document.documentElement,media=matchMedia('(prefers-color-scheme:dark)'),owned=new Set();
 const text=(key,fallback)=>prefs.texts?.[key]??fallback;
 const theme=()=>root.dataset.alphaTheme==='dark'?'dark':root.dataset.alphaTheme==='light'?'light':media.matches?'dark':'light';
 function mark(e,key){if(!e||e.closest('.display-studio'))return;if(!e.dataset.uiText){e.dataset.uiText=key;e.dataset.uiDefault=e.textContent}const value=text(key,e.dataset.uiDefault);if(e.textContent!==value)e.textContent=value}
 function paint(){
  document.querySelectorAll('[data-ui-text]').forEach(e=>{if(!e.closest('.display-studio'))mark(e,e.dataset.uiText)});
  document.querySelectorAll('.design-bottom-nav [data-tab]').forEach(a=>mark(a.querySelector(':scope > span:not(.talk-unread-badge)'),'nav.'+a.dataset.tab));
  document.querySelectorAll('.design-orders-title h1').forEach(e=>mark(e,'orders.title'));
  document.querySelectorAll('.design-list-title').forEach(e=>mark(e,'work.title'));
  document.querySelectorAll('.talk-page-title,.talk-board-heading h1').forEach(e=>mark(e,'talk.title'));
  const palette=prefs.colors?.[theme()]||{};
  for(const e of document.querySelectorAll('.outstanding-dialog'))for(const key of ['bg','text','border','accent']){
   const value=palette['robot-'+key],name='--outstanding-robot-'+key;if(value)e.style.setProperty(name,value);else e.style.removeProperty(name);
  }
  if(document.querySelector('#admin-account-config[data-owner=true]')){
   for(const menu of [...document.querySelectorAll('.design-menu-links')].slice(0,1))if(!menu.querySelector('[href="/ui-display-settings"]')){
    const a=document.createElement('a');a.href='/ui-display-settings';a.className='design-menu-link display-settings-link';a.textContent='화면 꾸미기';menu.append(a);
   }
  }
 }
 function apply(next){payload=next;prefs=payload.preferences||{};for(const name of owned)root.style.removeProperty(name);owned.clear();
  const palette=prefs.colors?.[theme()]||{};for(const [key,value]of Object.entries(palette))if(!key.startsWith('robot-')){const name='--ui-'+key;root.style.setProperty(name,value);owned.add(name);if(key==='action'){root.style.setProperty('--ui-primary',value);owned.add('--ui-primary')}}
  for(const key of ['body','heading','table','button','nav']){const value=prefs.fonts?.[key];root.toggleAttribute('data-display-'+key,value!=null);if(value!=null){const name='--display-'+key;root.style.setProperty(name,value+'px');owned.add(name)}}
  paint();document.dispatchEvent(new CustomEvent('alpha-display-change'));
 }
 window.AlphaDisplay={text,refresh, get payload(){return payload}};
 function schedule(){if(!queued){queued=true;requestAnimationFrame(()=>{queued=false;paint()})}}
 let loading=false;async function refresh(){if(loading||document.hidden)return;loading=true;try{const r=await fetch(meta.dataset.endpoint,{cache:'no-store',credentials:'same-origin'});if(r.ok){const next=await r.json();if(next.revision!==payload.revision)apply(next)}}catch{}finally{loading=false}}
 apply(payload);new MutationObserver(schedule).observe(document.body,{childList:true,subtree:true});
 new MutationObserver(()=>apply(payload)).observe(root,{attributes:true,attributeFilter:['data-alpha-theme']});media.addEventListener('change',()=>apply(payload));
 setInterval(refresh,10000);document.addEventListener('visibilitychange',refresh);window.addEventListener('storage',e=>{if(e.key==='alpha-display-saved')refresh()});
 document.addEventListener('alpha-display-saved',refresh);
})();
