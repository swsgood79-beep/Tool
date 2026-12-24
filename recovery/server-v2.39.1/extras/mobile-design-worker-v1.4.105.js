(()=>{
 'use strict';
 const meta=document.getElementById('alpha-design'),main=document.querySelector('main');if(!meta||!main)return;
 const accountMeta=document.getElementById('admin-account-config'),accountOwner=accountMeta?.dataset.owner!=='false';
 const html=document.documentElement,body=document.body,role=meta.dataset.role,page=meta.dataset.page,isAdmin=role==='admin',isHome=page==='admin.html',isQueue=page==='inspection-queue.html',isWork=page==='work.html',isDirectory=page==='worker-client-directory.html';
 body.dataset.designPage=page;body.dataset.alphaRole=role;
 const key='alpha-design-default-v2';let modern=false;
 const node=(tag,cls,text)=>{const el=document.createElement(tag);if(cls)el.className=cls;if(text!==undefined)el.textContent=text;return el};
 const icons={chat:'M15.5 9.5c0 3.6-3.1 6.5-7 6.5-1.2 0-2.3-.3-3.3-.8L2 17l1-3.2a6.1 6.1 0 0 1-1.5-4.3c0-3.6 3.1-6.5 7-6.5s7 2.9 7 6.5ZM17 8a6.3 6.3 0 0 1 5.5 6.2 5.9 5.9 0 0 1-1.4 3.8L22 21l-3.4-1.6a7.2 7.2 0 0 1-6.6-1.3',home:'M3 10 12 3l9 7v10H15v-6H9v6H3Z',orders:'m12 3 9 5-9 5-9-5Zm-9 9 9 5 9-5m-18 5 9 5 9-5',check:'m7 12 3 3 7-7M8 3h8v3H8zM6 5H4v16h16V5h-2',calendar:'M4 5h16v16H4zM8 3v4m8-4v4M4 10h16m-12 4h1m6 0h1m-8 3h1',notes:'M5 3h14v18H5zM8 8h8M8 12h8M8 16h5',menu:'M4 4h6v6H4zm10 0h6v6h-6zM4 14h6v6H4zm10 0h6v6h-6z',arrow:'m9 5 7 7-7 7',bell:'M5 17h14l-2-4V9a5 5 0 0 0-10 0v4Zm5 3h4',search:'M10 3a7 7 0 1 0 0 14 7 7 0 0 0 0-14m5 12 6 6',person:'M12 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8M4 21v-3a8 8 0 0 1 16 0v3',link:'m8 14 8-8m-6-2 2-2a5 5 0 0 1 7 7l-2 2m-3 3-2 2a5 5 0 0 1-7-7l2-2'};
 function icon(name){const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');for(const [k,v]of Object.entries({viewBox:'0 0 24 24',fill:'none',stroke:'currentColor','stroke-width':'1.8','stroke-linecap':'round','stroke-linejoin':'round','aria-hidden':'true'}))svg.setAttribute(k,v);const p=document.createElementNS(svg.namespaceURI,'path');p.setAttribute('d',icons[name]||icons.menu);svg.append(p);return svg}
 function action(text,fn,cls=''){const b=node('button',cls,text);b.type='button';b.addEventListener('click',fn);return b}
 function route(tab){const target=new URL(isAdmin?'/':meta.dataset.workerUrl||location.pathname,location.origin);if(!isAdmin)target.searchParams.set('entry','skip');target.searchParams.set('design-tab',tab);return target.pathname+target.search}
 const classicBar=node('aside','design-classic-bar');classicBar.append(node('span','','알파 새 디자인'));classicBar.append(action('새 디자인 사용',()=>setDesign(true),'design-blue'));body.prepend(classicBar);
 const header=node('div','design-header design-only'),brand=node('a','design-brand');brand.href=isAdmin?'/':meta.dataset.workerUrl||'#';brand.append(node('span','design-logo','α'),node('b','','알파'),node('small','',isAdmin?'관리자':'작업자'));
 const restore=action('기존 화면',()=>setDesign(false),'design-restore');header.append(brand);const modeSource=document.querySelector(isAdmin?'header .header-worker-link':'header .mobile-admin-link');if(modeSource){const mode=modeSource.matches('.worker-login-button')?modeSource.cloneNode(true):node('a','design-mode-switch',isAdmin?'작업자 ↗':'관리자 ↗');mode.href=modeSource.getAttribute('href');header.append(mode)}
 if(isWork){
  const manage=document.querySelector('header .worker-machining-admin-button');
  if(manage)header.append(manage.cloneNode(true));
 }
 body.prepend(header);
 const menu=node('section','design-menu design-only');menu.setAttribute('aria-label','전체 메뉴');menu.append(node('h1','','전체'));
 const profile=node('div','design-profile');profile.append(node('span','design-logo','α'));const profileText=node('div');profileText.append(node('b','',isAdmin?'알파 관리자':'알파 작업자'),node('p','','필요한 메뉴를 한곳에서 확인하세요'));profile.append(profileText);menu.append(profile);
 function menuGroup(title,links){if(!links.length)return;const group=node('section','design-menu-group'),box=node('div','design-menu-links');group.append(node('h2','',title));for(const item of links){const link=node(item.fn?'button':'a','design-menu-link');if(item.fn){link.type='button';link.addEventListener('click',item.fn)}else link.href=item.href;link.append(icon(item.icon||'menu'),node('span','',item.text),icon('arrow'));box.append(link)}group.append(box);menu.append(group)}
 if(isAdmin&&accountMeta){const identity=node('a','design-account-link',accountMeta.dataset.label);identity.href=accountOwner?'/admin-accounts':'/my-password';identity.title=accountMeta.dataset.label;header.append(identity);profileText.querySelector('b').textContent=accountMeta.dataset.label;if(accountOwner)menuGroup('관리자 앱',[{text:'관리자 앱 알림 연결',href:'/android-admin-settings',icon:'bell'}]);menuGroup('내 계정',[{text:accountOwner?'관리자 계정 관리':'내 비밀번호 변경',href:identity.href,icon:'person'}])}
 const worker=meta.dataset.workerUrl,board=worker.startsWith('/work/')?worker.slice(6):'';
 if(isAdmin){
  if(worker)menuGroup('화면 전환',[{text:'작업자 화면으로 전환',href:worker,icon:'person'}]);
  menuGroup('업무 관리',[{text:'토크 관리',href:'/community-admin',icon:'notes'},{text:'출하 기록',href:'/shipping-archive-admin',icon:'orders'},...(accountOwner?[{text:'자료 저장 위치',href:'/data-storage',icon:'link'}]:[]),{text:'공지사항 관리',href:'/announcements',icon:'notes'},{text:'수주 등록',href:'/projects/new',icon:'orders'},{text:'엑셀 일괄등록',href:'/orders/import',icon:'orders'},{text:'설계담당자 관리',href:'/designers',icon:'person'},{text:'업체 특이사항 관리',href:'/client-notes',icon:'notes'},{text:'안 읽은 알림·비고',href:'/unread',icon:'bell'}]);
  // Reuse the exact accessible settings links on the home page; other pages
  // expose navigation only. Server authentication/local-PC checks remain intact.
  const originals=[...document.querySelectorAll('.admin-settings-links a')];
  const available=originals.length?originals.map(a=>({text:a.textContent.replace(/[›]/g,'').trim(),href:a.getAttribute('href'),icon:'link'})):
   meta.dataset.mobile==='true'?[{text:'지문 로그인 등록',href:'/mobile-admin/passkey',icon:'person'}]:[{text:'납기표 연결',href:'/schedule',icon:'calendar'},{text:'시장 정보',href:'/market-settings',icon:'orders'},{text:'음성 설정·테스트',href:'/tts-settings',icon:'bell'},{text:'휴대폰 관리자 접속',href:'/mobile-access',icon:'person'},{text:'인터넷 연결·PC 알림',href:'/connection',icon:'link'},{text:'엑셀 저장 설정',href:'/report-settings',icon:'notes'},{text:'백업·복원',href:'/backup',icon:'link'}];
  const adminTasks=new Set(['/client-notes','/designers','/announcements']);menuGroup('연결·설정',available.filter(x=>!adminTasks.has(x.href)&&(accountOwner||!['/settings','/phone','/backup','/market-settings','/schedule','/mobile-access','/connection','/mobile-admin/passkey'].some(path=>x.href===path||x.href.startsWith(path+'/')))));
  menuGroup('자료·관리 도구',[{text:'검사 기록 엑셀 받기',href:'/report.xlsx',icon:'notes'}]);
  const logout=document.querySelector('form[action="/mobile-admin/logout"],main>form[action="/logout"]');if(logout){const copy=logout.cloneNode(true);copy.className='design-logout';menu.append(copy)}
 }else{
  menuGroup('작업 메뉴',[{text:'작업 수주 목록',href:route('work'),icon:'orders'},{text:'출고 일정',href:route('calendar'),icon:'calendar'},{text:'출하 기록',href:'/shipping-records/'+encodeURIComponent(board),icon:'orders'},...(board?[{text:'토크',href:'/community/'+encodeURIComponent(board),icon:'notes'},{text:'공지사항',href:'/notices/'+encodeURIComponent(board),icon:'notes'},{text:'업체 특이사항 전체 보기',href:'/client-directory/'+encodeURIComponent(board),icon:'notes'}]:[])]);
  icons.arcade='M7 6h10c3 0 4 3 5 11 0 2-2 3-3.5 1.5L16 16H8l-2.5 2.5C4 20 2 19 2 17 3 9 4 6 7 6ZM6 11h4m-2-2v4m7-2h.1m2.4-1.5h.1';
  async function playJackpot(event){
   const button=event.currentTarget;
   if(button.getAttribute('aria-busy')==='true')return;
   button.setAttribute('aria-busy','true');
   try{
    const game=await import('/worker-jackpot-v1.4.270.js');
    if(button.isConnected&&button.getClientRects().length)game.openGame();
   }catch(_){alert('게임을 열 수 없습니다. 연결을 확인하고 화면을 새로고침하세요.')}
   finally{button.removeAttribute('aria-busy')}
  }
  const duel=()=>location.assign('/work/'+worker.split('/')[2]+'/duel');
  menuGroup('휴식 시간',[{text:'알파 잭팟',fn:playJackpot,icon:'arcade'},{text:'로봇 포격전',fn:duel,icon:'arcade'}]);
  if(isWork){
   const banner=action('',playJackpot,'jackpot-banner');
   banner.setAttribute('aria-label','빠칭코 잭팟머신 하러가기');
   banner.setAttribute('aria-haspopup','dialog');
   const reels=node('span','jackpot-reels');
   reels.setAttribute('aria-hidden','true');
   for(let i=0;i<3;i++)reels.append(node('i','','7'));
   const title=node('strong','','빠칭코 ');
   title.append(node('span','','잭팟머신'));
   banner.append(reels,title,node('span','jackpot-play','하러가기'));
   main.querySelector('.worker-top')?.after(banner);
   const match=action('',duel,'duel-banner');
   match.append(node('b','','1 VS 1'),node('strong','','로봇 포격전'),node('span','','온라인 대전  ›'));
   banner.after(match);
   classicBar.append(action('로봇 포격전',duel));
   classicBar.style.flexWrap='wrap';
   classicBar.append(action('알파 잭팟',playJackpot));
  }
  const admin=document.querySelector('header .mobile-admin-link');if(admin)menuGroup('화면 전환',[{text:admin.matches('.worker-login-button')?admin.textContent.trim():'관리자 모드',href:admin.getAttribute('href'),icon:'person'}]);
 }
  const themeKey='alpha-color-theme-v1';let theme='system';try{theme=localStorage.getItem(themeKey)||'system'}catch(_){}if(parent!==window&&['system','light','dark'].includes(html.dataset.alphaTheme))theme=html.dataset.alphaTheme;
 function setTheme(value){theme=['system','light','dark'].includes(value)?value:'system';html.dataset.alphaTheme=theme;try{localStorage.setItem(themeKey,theme)}catch(_){}for(const b of document.querySelectorAll('.design-theme-options button'))b.setAttribute('aria-pressed',String(b.dataset.theme===theme));document.dispatchEvent(new CustomEvent('alpha-theme-change',{detail:theme}))}
 document.addEventListener('alpha-set-theme',e=>{if(['system','light','dark'].includes(e.detail))setTheme(e.detail)});
 const themeBox=node('section','design-menu-group'),themeButtons=node('div','design-theme-options');themeBox.append(node('h2','','화면 밝기'));for(const [value,label]of [['system','기기 설정'],['light','밝게'],['dark','어둡게']]){const b=action(label,()=>setTheme(value));b.dataset.theme=value;themeButtons.append(b)}themeBox.append(themeButtons);menu.append(themeBox);setTheme(theme);
 menuGroup('화면 설정',[{text:'기존 화면으로 돌아가기',fn:()=>setDesign(false),icon:'arrow'}]);main.append(menu);
 const nav=node('nav','design-bottom-nav design-only');nav.setAttribute('aria-label',isAdmin?'관리자 주요 메뉴':'작업자 주요 메뉴');
 const navItems=isAdmin?[['home','홈','home'],['orders','수주','orders'],['inspection','검사','check'],['menu','전체','menu']]:[['work','작업','check'],['calendar','출고 일정','calendar'],['directory','업체 특이사항','notes'],['community','토크','chat'],['menu','전체','menu']];
 for(const [tab,label,i]of navItems){const a=node('a','design-nav-item');a.dataset.tab=tab;a.href=tab==='community'?'/community/'+encodeURIComponent(board):tab==='directory'?'/client-directory/'+encodeURIComponent(board):tab==='inspection'?'/inspection-requests':route(tab);a.append(icon(i),node('span','',label));a.addEventListener('click',e=>{if((isHome&&['home','orders','inspection','menu'].includes(tab))||(isWork&&['work','calendar','menu'].includes(tab))||(isDirectory&&tab==='directory')||tab==='menu'){e.preventDefault();setTab(tab)}});nav.append(a)}body.append(nav);
 let home=null;
 if(isHome||isQueue){home=node('section','design-home design-only');home.append(node('h1','','지금 확인할 검사가 있어요'));const summary=node('div','design-summary-card');const pending=node('a','design-pending');pending.href='/inspection-requests';pending.append(node('strong','design-pending-count','0'),node('span','','건 검사 신청 대기'),icon('arrow'));summary.append(pending);const stats=node('div','design-stats');for(const [name,title]of [['due','오늘 출고'],['active','진행 중']]){const b=action('',()=>name==='due'?openCalendar():isHome?setTab('orders'):location.assign(route('orders')));b.dataset.stat=name;b.append(node('span','',title),node('strong','','0건'));stats.append(b)}summary.append(stats);home.append(summary);const cal=action('',openCalendar,'design-calendar-shortcut');cal.append(icon('calendar'),node('strong','','출고 일정'),node('span','','날짜별 수주를 확인해요'),icon('arrow'));home.append(cal);main.prepend(home);
  const ordersTitle=node('div','design-orders-title design-only');ordersTitle.append(node('h1','','수주 목록'));const add=node('a','design-blue','＋ 수주 등록');add.href='/projects/new';ordersTitle.append(add);if(isHome)main.prepend(ordersTitle);
 }
 if(isHome)main.addEventListener('click',e=>{const link=e.target.closest('a[href="/inspection-requests"]');if(modern&&link){e.preventDefault();if(body.dataset.designTab!=='inspection')setTab('inspection')}});
 // The standalone notification URL remains valid and shows the same summary.
 // It has no order DOM, so refresh its summary from the existing read-only panel.
 if(isQueue){let busy=false;async function refreshCounts(){if(busy||!modern||document.hidden||body.dataset.designTab!=='inspection')return;busy=true;const controller=new AbortController(),timeout=setTimeout(()=>controller.abort(),8000);try{const r=await fetch('/orders/panel',{credentials:'same-origin',cache:'no-store',signal:controller.signal});if(!r.ok)return;const doc=new DOMParser().parseFromString(await r.text(),'text/html'),list=doc.getElementById('order-items');if(!list)return;const active=[...list.querySelectorAll('.admin-project[data-status="active"]')];meta.dataset.activeCount=String(active.length);meta.dataset.dueCount=String(active.filter(c=>c.dataset.due===list.dataset.day).length);updateSummary()}catch(_){}finally{clearTimeout(timeout);busy=false}}setInterval(refreshCounts,5000);document.addEventListener('visibilitychange',()=>{if(!document.hidden)refreshCounts()})}
 function modernLabel(el,text){if(!el)return;const old=node('span','design-classic-label');old.append(...el.childNodes);const next=node('span','design-only design-modern-label',text);el.append(old,next)}
 for(const b of document.querySelectorAll('.stage-filters>button,.admin-order-filters>button')){const labels={all:'전체',setting:'세팅',shipping:'출하',today:'금일 완료',hidden:'숨김'},label=labels[b.dataset.filter||b.dataset.orderFilter];if(!label)continue;for(const text of [...b.childNodes].filter(n=>n.nodeType===Node.TEXT_NODE)){const old=node('span','design-classic-label',text.textContent);text.replaceWith(old)}b.prepend(node('span','design-only design-modern-label',label+' '))}
 if(isDirectory){main.prepend(node('h1','design-only','업체 특이사항'))}
 if(isWork){const section=node('h2','design-list-title design-only','진행 중인 수주');document.querySelector('.work-list')?.before(section);
  const market=document.querySelector('.market-context');if(market){const expand=action('시장 정보 자세히',()=>{const expanded=market.classList.toggle('design-market-expanded');expand.textContent=expanded?'시장 정보 접기':'시장 정보 자세히';expand.setAttribute('aria-expanded',String(expanded))},'design-market-toggle design-only');expand.setAttribute('aria-expanded','false');market.append(expand)}
 }
 function defaultTab(){if(page==='shipping-records.html')return isAdmin?'detail':'shipping-archive';if(page.startsWith('community')&&!isAdmin)return 'community';return isHome?'home':isWork?'work':isDirectory?'directory':page==='inspection-queue.html'||page==='inspection-review.html'?'inspection':'detail'}
 function currentTab(){return new URL(location.href).searchParams.get('design-tab')||defaultTab()}
 function setTab(tab,history=true){if(isHome&&tab==='tools')tab='home';const allowed=isHome?['home','orders','inspection','calendar','menu','tools']:isWork?['work','calendar','menu']:['detail','directory','inspection','community','menu',...(page==='shipping-records.html'?['shipping-archive']:[])];if(!allowed.includes(tab))tab=defaultTab();body.dataset.designTab=tab;for(const a of nav.querySelectorAll('a')){if(a.dataset.tab===tab||(page==='shipping-records.html'&&tab==='shipping-archive'&&a.dataset.tab===(document.querySelector('[data-shipping-pending-page]')?'work':'calendar')))a.setAttribute('aria-current','page');else a.removeAttribute('aria-current')}
  if(history){const u=new URL(location.href);u.searchParams.set('design-tab',tab);window.history.pushState({},'',u)}
  if(tab==='inspection'&&history){const search=document.getElementById('inspection-request-search'),kind=document.getElementById('inspection-request-kind');if(search){search.value='';search.dispatchEvent(new Event('input',{bubbles:true}))}if(kind){kind.value='all';kind.dispatchEvent(new Event('change',{bubbles:true}))}}
  if(tab==='calendar'&&page!=='shipping-records.html')openCalendar();else closeInlineCalendar();if(history)window.scrollTo({top:0,behavior:'instant'});
 }
 const calendar=document.getElementById('shipping-calendar');
 if(calendar){main.append(calendar);modernLabel(calendar.querySelector('.calendar-close'),'목록으로');}
 function closeInlineCalendar(){if(calendar?.dataset.inline==='true'&&calendar.open)calendar.close()}
 function openCalendar(){const trigger=document.getElementById('shipping-calendar-open');if(trigger){if(modern&&body.dataset.designTab!=='calendar'){setTab('calendar');return}if(!calendar?.open)trigger.click()}else location.href=route('calendar')}
 document.addEventListener('alpha-inline-calendar-close',event=>{if(modern&&body.dataset.designTab==='calendar')setTab(isHome?'home':'work',event.detail?.inspection!==true)});
 document.addEventListener('alpha-return-to-calendar',()=>{if(modern)setTab('calendar',false)});
 calendar?.addEventListener('close',()=>{if(modern&&!calendar.open&&body.dataset.designTab==='calendar')setTab(isHome?'home':'work');});
 function setDesign(on){modern=on;try{localStorage.setItem(key,on?'modern':'classic')}catch(_){}if(on){html.dataset.alphaDesign='modern';if(calendar)main.append(calendar);setTab(currentTab(),false);enhanceDialogs();updateSummary()}else{restoreOrderCards();delete html.dataset.alphaDesign;for(const d of document.querySelectorAll('dialog[open]'))d.close();if(calendar){calendar.removeAttribute('data-inline');calendar.removeAttribute('role');body.append(calendar)}}classicBar.hidden=on;header.hidden=!on;nav.hidden=!on;if(!on)classicBar.querySelector('button').focus({preventScroll:true})}
 function updateSummary(){if(!home)return;const count=document.getElementById('inspection-request-count')?.textContent||'0';const n=home.querySelector('.design-pending-count');if(n.textContent!==count)n.textContent=count;for(const [key,filter]of [['due','due_today'],['active','all']]){const text=(document.querySelector(`[data-order-filter="${filter}"] .filter-count`)?.textContent||(key==='due'?meta.dataset.dueCount:meta.dataset.activeCount)||'0')+'건';const el=home.querySelector(`[data-stat="${key}"] strong`);if(el.textContent!==text)el.textContent=text}}
 function orderSlot(grid,kind,element){const slot=node('div','design-order-slot design-slot-'+kind);if(element)slot.append(element);else{const blank=node('span','design-empty-slot','—');blank.setAttribute('aria-label',kind==='designer'?'설계담당자 미등록':kind==='material'?'사급품 정보 미등록':'등록된 특이사항 없음');slot.append(blank)}grid.append(slot)}
 function enhanceOrderCards(){for(const card of document.querySelectorAll('.work-item:not([data-layout-ready]),.admin-project:not([data-layout-ready])')){
  card.dataset.layoutReady='true';const admin=card.classList.contains('admin-project'),top=admin?card.querySelector('summary'):card.querySelector('.project-topline');if(!top)continue;
  const grid=node('div','design-order-meta design-only'),designer=top.querySelector('.designer-call,.designer-label'),material=top.querySelector('.supplied-materials'),special=top.querySelector('.special-info-link');
  for(const el of [designer,material,special])if(el){const place=document.createElement('span');place.className='design-original-position';el.before(place);el._designOriginal=place;el.title=el.textContent.trim()}
  orderSlot(grid,'designer',designer);orderSlot(grid,'material',material);orderSlot(grid,'special',special);
  if(admin){const info=top.querySelector('div');if(info&&!info.querySelector('.shipping-due-chip'))info.querySelector('h3')?.after(node('span','shipping-due-chip design-only design-generated','출고 예정일 미정'));info?.append(grid)}else{
   const details=card.querySelector('.project-details'),footer=node('div','design-order-footer design-only'),due=details?.querySelector('.shipping-due-chip'),hint=details?.querySelector('.expand-hint'),workerLine=details?.querySelector('.summary-worker');
   for(const el of [due,hint,workerLine])if(el){const place=node('span','design-original-position');el.before(place);el._designOriginal=place}
   footer.append(due||node('span','shipping-due-chip','출고 예정일 미정'),hint||node('span','expand-hint','검사 화면 열기 ↗'));card.append(grid,footer);if(workerLine){const workers=node('div','design-order-workers design-only');workers.append(workerLine);card.append(workers)}
  }
  for(const h of card.querySelectorAll('h2,h3'))h.title=h.textContent;
 }}
 function restoreOrderCards(){for(const card of document.querySelectorAll('[data-layout-ready]')){for(const el of card.querySelectorAll('.design-order-meta a,.design-order-meta button,.design-order-meta .designer-label,.design-order-footer>*,.design-order-workers>*'))if(el._designOriginal){el._designOriginal.replaceWith(el);delete el._designOriginal}card.querySelectorAll('.design-order-meta,.design-order-footer,.design-order-workers,.design-original-position,.design-generated').forEach(n=>n.remove());delete card.dataset.layoutReady}}
 // Worker inspection entry is handled only by the explicit action in worker-dialog.
 function enhanceDirectory(){for(const row of document.querySelectorAll('#worker-client-list details:not([data-design-enhanced])')){row.dataset.designEnhanced='true';const summary=row.querySelector('summary'),text=row.querySelector('p.special-instructions')?.textContent||'',badge=summary?.querySelector('.badge');if(summary&&text)summary.append(node('span','design-only design-directory-preview',text));if(badge&&/^사진\s*0장$/.test(badge.textContent.trim()))badge.dataset.designNoPhotos='true'}}
 function enhanceDialogs(){enhanceOrderCards();enhanceDirectory();for(const d of document.querySelectorAll('.worker-inspection-dialog:not([data-design-enhanced])')){d.dataset.designEnhanced='true';if(d.querySelector('.split-shipping-controls')){delete d.dataset.requestMode;continue;}const setting=d.querySelector('.stage-setting'),shipping=d.querySelector('.stage-shipping');const form=setting?.querySelector('form');const settingAvailable=!!form&&!form.querySelector('fieldset')?.disabled,shippingAvailable=!!shipping?.querySelector('form')&&!shipping.querySelector('fieldset')?.disabled;if(!settingAvailable&&!shippingAvailable)continue;
   modernLabel(setting?.querySelector('.stage-title h3'),'세팅·출하 통합검사');modernLabel(setting?.querySelector('.combined-request'),'세팅·출하 검사 신청');
   const selector=node('section','design-request-selector design-only');selector.append(node('h3','','어떤 검사를 신청할까요?'));const group=node('div','design-request-options');group.setAttribute('role','group');group.setAttribute('aria-label','검사 신청 종류');
   for(const [mode,label,available]of [['combined','세팅·출하 함께 신청',settingAvailable],['setting','세팅검사만 신청',settingAvailable],['shipping','출하검사 신청',shippingAvailable]]){const b=action('',()=>{d.dataset.requestMode=mode;for(const child of group.children)child.setAttribute('aria-pressed',String(child===b))},'design-request-choice');b.dataset.mode=mode;b.disabled=!available;b.setAttribute('aria-pressed','false');b.append(node('span','design-radio'),node('span','',label));if(!available&&mode==='shipping')b.append(node('small','','세팅검사 완료 후'));group.append(b)}
   selector.append(group);d.querySelector('.inspection-list')?.before(selector);const wanted=d.dataset.requestMode,defaultMode=settingAvailable&&['setting','combined'].includes(wanted)?wanted:shippingAvailable&&wanted==='shipping'?'shipping':settingAvailable?'setting':'shipping';d.dataset.requestMode=defaultMode;group.querySelector(`[data-mode="${defaultMode}"]`).setAttribute('aria-pressed','true');
  }}
 let queued=false;const observer=new MutationObserver(()=>{if(queued)return;queued=true;requestAnimationFrame(()=>{queued=false;if(modern){enhanceDialogs();updateSummary()}})});observer.observe(main,{childList:true,subtree:true});
 window.addEventListener('popstate',()=>{if(modern)setTab(currentTab(),false)});window.addEventListener('storage',e=>{if(e.key===key)setDesign(e.newValue!=='classic');if(e.key===themeKey)setTheme(e.newValue||'system')});
 setTheme(theme);let saved=true;try{saved=localStorage.getItem(key)!=='classic'}catch(_){}setDesign(saved);
})();
