(()=>{'use strict';
 const meta=document.getElementById('alpha-design'),nav=document.querySelector('.design-bottom-nav');
 if(!meta||meta.dataset.role!=='admin'||!nav)return;
 nav.dataset.adminTalk='true';
 let link=nav.querySelector('[data-tab=community]');
 if(!link){
  link=document.createElement('a');link.className='design-nav-item';link.dataset.tab='community';
  const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');
  for(const [k,v]of Object.entries({viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-width':'1.8','stroke-linecap':'round','stroke-linejoin':'round','aria-hidden':'true'}))svg.setAttribute(k,v);
  const path=document.createElementNS(svg.namespaceURI,'path');path.setAttribute('d','M15.5 9.5c0 3.6-3.1 6.5-7 6.5-1.2 0-2.3-.3-3.3-.8L2 17l1-3.2a6.1 6.1 0 0 1-1.5-4.3c0-3.6 3.1-6.5 7-6.5s7 2.9 7 6.5ZM17 8a6.3 6.3 0 0 1 5.5 6.2 5.9 5.9 0 0 1-1.4 3.8L22 21l-3.4-1.6a7.2 7.2 0 0 1-6.6-1.3');svg.append(path);
  const label=document.createElement('span');label.textContent='토크';link.append(svg,label);nav.insertBefore(link,nav.querySelector('[data-tab=menu]'));
 }
 link.href='/community-admin';
 const sync=()=>{if((meta.dataset.page.startsWith('community')||meta.dataset.page.startsWith('manual'))&&document.body.dataset.designTab!=='menu'){
  for(const item of nav.querySelectorAll('[aria-current]'))if(item!==link)item.removeAttribute('aria-current');link.setAttribute('aria-current','page');
 }};
 sync();new MutationObserver(sync).observe(document.body,{attributes:true,attributeFilter:['data-design-tab']});
})();
