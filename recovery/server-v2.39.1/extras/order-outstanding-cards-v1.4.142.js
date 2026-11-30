(() => {
  'use strict';
  const config = document.getElementById('order-outstanding-config');
  if (!config) return;
  const endpoint = config.dataset.endpoint;
  const showPurchase = config.dataset.showPurchase === 'true';
  const latest = new Map();
  const selector = '.work-item[data-project],.admin-project[data-status="active"][data-project],.calendar-order[data-project]';
  const ui=(key,fallback)=>window.AlphaDisplay?.text(key,fallback)??fallback;
  const mark=(element,key,fallback)=>{element.dataset.uiText=key;element.dataset.uiDefault=fallback;element.textContent=ui(key,fallback);return element};
  const node = (tag, text) => {
    const element = document.createElement(tag);
    if (text !== undefined) element.textContent = text;
    return element;
  };
  const cards = () => [...document.querySelectorAll(selector)];
  const visible = card => !card.hidden && !card.closest('[hidden]') && card.getClientRects().length > 0;
  let refreshTimer;
  let refreshing = false;
  let frameQueued = false;

  function paint(card, value) {
    const button = card.querySelector('.order-outstanding-button');
    if (!button) return;
    const state = value?.state || 'pending';
    const hidden = state === 'ready' && value.count === 0;
    if(state==='ready'){button.dataset.uiText='out.open';button.dataset.uiDefault='미입고 현황 보기'}else{delete button.dataset.uiText;delete button.dataset.uiDefault}
    button.hidden = hidden;
    button.disabled = state === 'pending';
    button.dataset.state = state;
    const label = state === 'pending' ? '미입고 확인 중…' : state === 'error' ? '미입고 조회 재시도' : ui('out.open','미입고 현황 보기');
    if (button.textContent !== label) button.textContent = label;
    button.title = value?.error || '';
    button.setAttribute('aria-label', `${card.dataset.order} ${label}`);
    card.classList.toggle('has-order-outstanding', !hidden);
  }
  function install() {
    let added = false;
    const modern = document.documentElement.dataset.alphaDesign === 'modern';
    for (const card of cards()) {
      const admin = card.classList.contains('admin-project');
      const calendar = card.classList.contains('calendar-order');
      const target = calendar ? (modern ? card.querySelector('.design-order-footer') : card) : modern
        ? card.querySelector(admin ? '.e-admin-footer' : '.design-order-footer')
        : card.querySelector(admin ? ':scope > summary > div:first-child' : '.summary-status');
      if (!target) continue;
      let button = card.querySelector('.order-outstanding-button');
      if (!button) {
        button = node('button', '미입고 확인 중…');
        button.type = 'button';
        button.className = 'order-outstanding-button';
        button.setAttribute('aria-haspopup', 'dialog');
        button.addEventListener('click', event => {
          event.preventDefault();
          event.stopPropagation();
          open(card, button);
        });
        added = true;
      }
      const inspection = target.querySelector('.e-action,.expand-hint,.calendar-open-work');
      if (inspection && (button.parentElement !== target || button.nextElementSibling !== inspection)) inspection.before(button);
      else if (!inspection && button.parentElement !== target) target.append(button);
      const value = latest.get(card.dataset.project);
      paint(card, value?.number === card.dataset.order ? value : null);
    }
    return added;
  }
  function schedule(delay = 0) {
    clearTimeout(refreshTimer);
    refreshTimer = setTimeout(refreshCards, delay);
  }
  async function refreshCards() {
    if (refreshing || document.hidden) { schedule(5000); return; }
    refreshing = true;
    let pending = false;
    try {
      const selected = cards().filter(visible);
      const unique = [...new Map(selected.map(card => [card.dataset.project, card])).values()];
      for (let offset = 0; offset < unique.length; offset += 10) {
        const group = unique.slice(offset, offset + 10);
        const ids = group.map(card => card.dataset.project).join(',');
        let values;
        try {
          const response = await fetch(`${endpoint}?projects=${encodeURIComponent(ids)}${group.some(card=>card.classList.contains('calendar-order'))?'&calendar=1':''}`, {cache: 'no-store'});
          if (!response.ok) throw Error('미입고 현황을 조회하지 못했습니다');
          const result = await response.json();
          if (!result.ok || !result.projects) throw Error('조회 결과를 확인할 수 없습니다');
          values = result.projects;
        } catch (error) {
          values = Object.fromEntries(group.map(card => [card.dataset.project, {state: 'error', error: error.message}]));
        }
        for (const card of group) {
          const id = card.dataset.project;
          let value = values[id] || {state: 'error', error: '수주 조회 결과를 확인할 수 없습니다'};
          if (value.number && value.number !== card.dataset.order) value = {state: 'error', error: '수주 정보가 변경됐습니다. 목록을 새로고침해 주세요'};
          latest.set(id, {...value, number: card.dataset.order});
          if (value.state === 'pending') pending = true;
        }
      }
      for (const card of cards()) {
        const value = latest.get(card.dataset.project);
        if (value?.number === card.dataset.order) paint(card, value);
      }
    } finally {
      refreshing = false;
      schedule(pending ? 1500 : 15000);
    }
  }

  const dialog = node('dialog');
  dialog.className = 'outstanding-dialog';
  dialog.setAttribute('aria-label', '수주 미입고 현황');
  const title = node('h2');
  const toolbar = node('div');
  toolbar.className = 'outstanding-toolbar';
  const refresh = node('button', '새로고침');
  const close = node('button', '닫기');
  refresh.type = close.type = 'button';
  const sizeToggle=node('button','큰 글씨로 보기');sizeToggle.type='button';sizeToggle.className='outstanding-size-toggle';
  const mobileView=matchMedia('(max-width:600px)');let manualView=false;
  dialog.dataset.tableView=mobileView.matches?'fit':'wide';sizeToggle.hidden=!mobileView.matches;
  mark(refresh,'out.refresh','새로고침');mark(close,'out.close','닫기');mark(sizeToggle,'out.wide','큰 글씨로 보기');
  toolbar.append(refresh,close,sizeToggle);
  const stamp = node('p');
  const status = node('p');
  status.setAttribute('role', 'status');
  const header = node('div'); header.className='outstanding-header';
  const search = node('form');search.className='outstanding-search';search.setAttribute('role','search');
  const searchInput=node('input');searchInput.type='search';searchInput.enterKeyHint='search';
  searchInput.placeholder=showPurchase ? '품명·품번·거래처·발주번호 검색' : '품명·품번·거래처 검색';
  searchInput.setAttribute('aria-label',searchInput.placeholder);
  const searchButton=mark(node('button'),'out.search','검색');searchButton.type='submit';searchButton.disabled=true;
  search.append(searchInput,searchButton);
  header.append(title, toolbar, search, stamp, status);
  const content = node('div'); content.className='outstanding-body'; content.tabIndex=0;
  content.setAttribute('role','region');content.setAttribute('aria-label','미입고 품목 목록');
  const scrollHint=node('p','표를 좌우로 밀어 확인');scrollHint.className='outstanding-scroll-hint';scrollHint.hidden=true;
  dialog.append(header, content, scrollHint);
  document.body.append(dialog);
  let selected;
  let opener;
  let generation = 0;
  let controller;
  let detailTimer;
  let allRows=null;
  let filterTimer;
  const dateParts=value=>/^(\d{4})-?(\d{2})-?(\d{2})$/.exec(value||'');
  const date = value => {const parts=dateParts(value);return parts?`${parts[1].slice(2)}.${parts[2]}.${parts[3]}`:value||'확인 불가'};
  function render(rows) {
    const groups = new Map();
    for (const row of rows) {
      const robot = row.robot || '로봇품번 확인 불가';
      if (!groups.has(robot)) groups.set(robot, []);
      groups.get(robot).push(row);
    }
    content.replaceChildren();
    for (const [robot, items] of groups) {
      const section = node('section');
      const heading = node('h3', robot);
      section.append(heading);
      const batches = new Map();
      for (const item of items) {
        const purchase = showPurchase ? (item.purchase || '').trim() : '';
        if (!batches.has(purchase)) batches.set(purchase, []);
        batches.get(purchase).push(item);
      }
      for (const [purchase, lines] of batches) {
        const table=node('table');
        if(showPurchase){
          table.className='outstanding-purchase-table';
          const caption=node('caption');caption.className='outstanding-purchase';
          caption.append(node('strong',purchase ? `발주번호 ${purchase}` : '발주번호 확인 불가'));
          table.append(caption);
        }
        const head=node('thead'),labels=node('tr'),body=node('tbody');
        for(const [index,label] of ['품명','품번','수량','거래처','입고예정'].entries()) labels.append(mark(node('th'),['out.item','out.part','out.qty','out.vendor','out.due'][index],label));
        head.append(labels);
        for (const item of lines) {
          const row=node('tr');row.className='outstanding-item';
          for(const value of [item.item || '확인 불가', item.part || '확인 불가', item.quantity.toLocaleString('ko-KR'), item.customer || '확인 불가']) row.append(node('td',value));
          const due=node('td'),parts=dateParts(item.due);
          if(parts){const time=node('time',date(item.due));time.dateTime=`${parts[1]}-${parts[2]}-${parts[3]}`;time.title=time.dateTime;due.append(time)}else due.textContent=date(item.due);
          row.append(due);
          body.append(row);
        }
        table.append(head,body);section.append(table);
      }
      content.append(section);
    }
    // Measure intrinsic content, not unused dialog width. Use the same actual
    // column widths for every robot so a shared horizontal scroll stays aligned.
    const tables=[...content.querySelectorAll('table')];
    if(tables.length&&mobileView.matches&&dialog.dataset.tableView==='fit'){
      // Reserve the actual rendered width of YY.MM.DD, including cell padding.
      // Other columns share the remaining width; dates never need tiny text.
      const available=content.querySelector('section').getBoundingClientRect().width;
      const dateCell=content.querySelector('.outstanding-item td:last-child');
      const style=getComputedStyle(dateCell);
      const padding=parseFloat(style.paddingLeft)+parseFloat(style.paddingRight);
      const labelRange=document.createRange();labelRange.selectNodeContents(content.querySelector('thead th:last-child'));
      const dateWidth=Math.ceil(Math.max(48,labelRange.getBoundingClientRect().width,...[...content.querySelectorAll('.outstanding-item time')].map(time=>time.getBoundingClientRect().width))+padding+2);
      const widths=[21,29,10,23].map(weight=>(available-dateWidth)*weight/83).concat(dateWidth);
      for(const table of tables){
        const columns=node('colgroup');for(const width of widths){const col=node('col');col.style.width=width+'px';columns.append(col)}
        table.insertBefore(columns,table.querySelector('thead'));table.style.tableLayout='fixed';table.style.width='100%';
      }
      return;
    }
    const widths=Array(5).fill(0);
    for(const table of tables){
      for(const row of table.querySelectorAll('thead tr,.outstanding-item')){
        [...row.children].forEach((cell,index)=>{widths[index]=Math.max(widths[index],Math.ceil(cell.getBoundingClientRect().width));});
      }
    }
    for(const table of tables){
      const columns=node('colgroup');
      for(const width of widths){const col=node('col');col.style.width=width+'px';columns.append(col);}
      table.insertBefore(columns,table.querySelector('thead'));table.style.tableLayout='fixed';table.style.width=widths.reduce((sum,width)=>sum+width,0)+'px';
    }
  }
  function updateScrollHint(){scrollHint.hidden=!dialog.open||content.scrollWidth<=content.clientWidth+1;}
  function applyFilter(){
    if(!Array.isArray(allRows)) return;
    const query=searchInput.value.trim().toLocaleLowerCase('ko-KR');
    const rows=allRows.filter(row=>{
      const fields=[row.robot,row.item,row.part,row.customer,showPurchase?row.purchase:''];
      return !query||fields.some(value=>String(value||'').toLocaleLowerCase('ko-KR').includes(query));
    });
    status.className='';status.textContent=query.length ? `${allRows.length}품목 중 ${rows.length}품목` : allRows.length ? `${allRows.length}품목` : '미입고 없음';
    render(rows);
    if(query.length&&!rows.length) content.append(node('p','검색 결과가 없습니다'));
    content.scrollTop=0;content.scrollLeft=0;
    requestAnimationFrame(updateScrollHint);
  }
  function changeTableView(){
    sizeToggle.hidden=!mobileView.matches;mark(sizeToggle,dialog.dataset.tableView==='fit'?'out.wide':'out.fit',dialog.dataset.tableView==='fit'?'큰 글씨로 보기':'한눈에 보기');
    if(Array.isArray(allRows)){const y=content.scrollTop;applyFilter();content.scrollTop=y;}
  }
  sizeToggle.addEventListener('click',()=>{manualView=true;dialog.dataset.tableView=dialog.dataset.tableView==='fit'?'wide':'fit';changeTableView()});
  mobileView.addEventListener('change',()=>{if(!manualView)dialog.dataset.tableView=mobileView.matches?'fit':'wide';changeTableView()});

  let overlayHistory=null;
  const overlayKey='alphaOutstandingDialog140';
  function enterOverlayHistory(){
    if(overlayHistory)return;
    const token=Date.now().toString(36)+Math.random().toString(36).slice(2);
    overlayHistory={token,x:scrollX,y:scrollY,restoration:history.scrollRestoration};
    const original=history.state;
    history.pushState({...((original&&typeof original==='object')?original:{}),[overlayKey]:token},'',location.href);
    history.scrollRestoration='manual';
  }
  window.addEventListener('popstate',event=>{
    if(!overlayHistory||history.state?.[overlayKey]===overlayHistory.token)return;
    const previous=overlayHistory;overlayHistory=null;event.stopImmediatePropagation();
    if(dialog.open)dialog.close();
    history.scrollRestoration=previous.restoration;
    requestAnimationFrame(()=>scrollTo({left:previous.x,top:previous.y,behavior:'instant'}));
  },true);

  search.addEventListener('submit',event=>{event.preventDefault();clearTimeout(filterTimer);applyFilter();});
  searchInput.addEventListener('input',()=>{clearTimeout(filterTimer);filterTimer=setTimeout(applyFilter,120);});
  let lastContentWidth=0;
  new ResizeObserver(()=>{
    const width=content.clientWidth,changed=lastContentWidth>0&&width>0&&width!==lastContentWidth;
    lastContentWidth=width;
    if(changed&&dialog.open&&mobileView.matches&&dialog.dataset.tableView==='fit'&&Array.isArray(allRows)){
      const y=content.scrollTop;applyFilter();content.scrollTop=y;
    }
    updateScrollHint();
  }).observe(content);
  function open(card, button) {
    selected = {id: card.dataset.project, number: card.dataset.order, calendar: card.classList.contains('calendar-order')};
    opener = button;
    searchInput.value='';
    title.replaceChildren(document.createTextNode(`수주 ${selected.number} · `),mark(node('span'),'out.title','미입고 현황'));
    if (!dialog.open) {enterOverlayHistory();dialog.showModal();}
    load(true);
  }
  function load(force) {
    ++generation;
    controller?.abort();
    clearTimeout(detailTimer);
    clearTimeout(filterTimer);allRows=null;searchButton.disabled=true;scrollHint.hidden=true;
    content.replaceChildren();
    content.scrollTop=0;
    stamp.textContent = '';
    status.textContent = '조회 중…';
    status.className = '';
    refresh.disabled = true;
    pollDetail(generation, force);
  }
  async function pollDetail(current, force) {
    controller = new AbortController();
    try {
      const response = await fetch(`${endpoint}?projects=${encodeURIComponent(selected.id)}&detail=1${selected.calendar?'&calendar=1':''}${showPurchase ? '&purchase=1' : ''}${force ? '&refresh=1' : ''}`, {cache: 'no-store', signal: controller.signal});
      if (!response.ok) throw Error('미입고 조회를 완료하지 못했습니다');
      const result = await response.json();
      if (current !== generation) return;
      const value = result.projects?.[selected.id];
      if (!result.ok || !value) throw Error('수주 조회 결과를 확인할 수 없습니다');
      if (value.number !== selected.number) throw Error('수주 정보가 변경됐습니다. 목록을 새로고침해 주세요');
      latest.set(selected.id, {...value, number: selected.number});
      for (const card of cards().filter(card => card.dataset.project === selected.id)) paint(card, value);
      if (value.state === 'pending') {
        detailTimer = setTimeout(() => pollDetail(current, false), 750);
        return;
      }
      if (value.state !== 'ready') throw Error(value.error || '미입고 조회에 실패했습니다');
      if (value.count > 0 && !Array.isArray(value.rows)) throw Error('미입고 품목을 확인할 수 없습니다');
      const rows = value.rows || [];
      status.textContent = rows.length ? `${rows.length}품목` : '미입고 없음';
      stamp.textContent = '조회 시각 ' + new Date(value.at).toLocaleString('ko-KR', {timeZone: 'Asia/Seoul'});
      allRows=rows;searchButton.disabled=false;applyFilter();
      refresh.disabled = false;
    } catch (error) {
      if (current !== generation || error.name === 'AbortError') return;
      status.className = 'outstanding-error';
      status.textContent = error.message || '조회에 실패했습니다. 새로고침해 주세요';
      refresh.disabled = false;
    }
  }
  refresh.addEventListener('click', () => load(true));
  close.addEventListener('click', () => dialog.close());
  dialog.addEventListener('close', () => {
    if(overlayHistory&&history.state?.[overlayKey]===overlayHistory.token)history.back();
    ++generation;
    controller?.abort();
    clearTimeout(detailTimer);clearTimeout(filterTimer);allRows=null;
    if (opener?.isConnected && !opener.hidden) opener.focus({preventScroll: true});
  });
  new MutationObserver(() => {
    if (frameQueued) return;
    frameQueued = true;
    requestAnimationFrame(() => {
      frameQueued = false;
      if (install()) schedule(100);
    });
  }).observe(document.querySelector('main'), {childList: true, subtree: true});
  new MutationObserver(() => { install(); schedule(100); }).observe(document.documentElement, {attributes: true, attributeFilter: ['data-alpha-design']});
  new MutationObserver(() => schedule(100)).observe(document.body, {attributes: true, attributeFilter: ['data-design-tab']});
  document.addEventListener('input', event => {
    if (event.target.matches('#project-search,#admin-order-search')) schedule(300);
  });
  document.addEventListener('click', event => {
    if (event.target.closest('[data-filter],[data-order-filter],#order-prev,#order-next')) schedule(100);
  });
  document.addEventListener('visibilitychange', () => { if (!document.hidden) schedule(); });
  document.addEventListener('alpha-calendar-cards-rendered',()=>{install();schedule(100);});
  document.addEventListener('alpha-display-change',()=>{if(Array.isArray(allRows)){const y=content.scrollTop;applyFilter();content.scrollTop=y}install()});
  install();
  schedule();
})();
