(()=>{'use strict';
 const studio=document.querySelector('.display-studio');if(!studio||!window.AlphaDisplay)return;
 let config=window.AlphaDisplay.payload,revision=config.revision,prefs=structuredClone(config.preferences||{}),mode='light',selected='out.due';
 const texts=document.getElementById('studio-texts'),fonts=document.getElementById('studio-fonts'),colors=document.getElementById('studio-colors'),preview=document.getElementById('studio-preview'),status=document.getElementById('studio-status');
 const group=document.getElementById('studio-group'),find=document.getElementById('studio-find'),size=document.getElementById('studio-item-size'),itemLight=document.getElementById('studio-item-light'),itemDark=document.getElementById('studio-item-dark');
 const label=(parent,def,input)=>{const row=document.createElement('label'),caption=document.createElement('span');caption.textContent=def.Label;row.append(caption,input);parent.append(row);return row};
 function controls(){texts.replaceChildren();fonts.replaceChildren();colors.replaceChildren();
  const current=group.value||'미입고 현황';group.replaceChildren();for(const name of ['전체',...new Set(Object.values(config.groups||{}))]){const option=document.createElement('option');option.value=name;option.textContent=name;group.append(option)}group.value=current;

  for(const d of config.texts){const input=document.createElement('input');input.id='edit-'+d.Key;input.maxLength=d.Max;input.value=prefs.texts?.[d.Key]??d.Default;input.addEventListener('input',()=>{prefs.texts??={};if(input.value===d.Default)delete prefs.texts[d.Key];else prefs.texts[d.Key]=input.value;render()});const row=label(texts,d,input);row.dataset.key=d.Key;row.dataset.group=config.groups?.[d.Key]||'공통 제목';row.dataset.search=[d.Label,d.Default,row.dataset.group].join(' ').toLowerCase();input.addEventListener('focus',()=>select(d.Key));}filter();itemControls();
  for(const d of config.fonts){const input=document.createElement('input');input.type='number';input.min=d.Min;input.max=d.Max;input.step='.5';input.placeholder='기본';input.value=prefs.fonts?.[d.Key]??'';input.addEventListener('input',()=>{prefs.fonts??={};if(input.value==='')delete prefs.fonts[d.Key];else prefs.fonts[d.Key]=Number(input.value);render()});label(fonts,d,input)}
  for(const d of config.colors){const input=document.createElement('input');input.type='color';input.value=prefs.colors?.[mode]?.[d.Key]??d[mode==='dark'?'Dark':'Light'];input.addEventListener('input',()=>{prefs.colors??={};prefs.colors[mode]??={};prefs.colors[mode][d.Key]=input.value;render()});label(colors,d,input)}render();
 }
 function span(key,tag='span',className=''){const e=document.createElement(tag),def=config.texts.find(d=>d.Key===key);e.dataset.previewKey=key;e.textContent=prefs.texts?.[key]??def?.Default??key;e.className=className;e.tabIndex=0;const style=prefs.styles?.[key]||{};if(style.size)e.style.setProperty('font-size',style.size+'px','important');if(style[mode])e.style.setProperty('color',style[mode],'important');const edit=()=>{group.value=config.groups?.[key]||'공통 제목';find.value='';filter();const input=document.getElementById('edit-'+key);if(input){input.closest('details').open=true;input.focus();input.select()}};e.onclick=edit;e.onkeydown=ev=>{if(ev.key==='Enter')edit()};return e}
 function visibleDefinitions(){return [...texts.children].filter(row=>!row.hidden).map(row=>config.texts.find(d=>d.Key===row.dataset.key)).filter(Boolean)}
 function filter(){const query=find.value.trim().toLowerCase();let visible=0;for(const row of texts.children){row.hidden=(group.value!=='전체'&&row.dataset.group!==group.value)||(query&&!row.dataset.search.includes(query)&&!row.querySelector('input').value.toLowerCase().includes(query));if(!row.hidden)visible++}document.getElementById('studio-text-count').textContent=`전체 ${config.texts.length}개 항목 중 ${visible}개 표시`;const definitions=visibleDefinitions();if(!definitions.some(d=>d.Key===selected))selected=definitions[0]?.Key||null;itemControls();render();}
 function select(key){selected=key;itemControls();render()}
 function itemControls(){const def=config.texts.find(d=>d.Key===selected),style=prefs.styles?.[selected]||{};document.getElementById('studio-selected-title').textContent=def?'선택: '+def.Label:'검색 결과가 없습니다';for(const input of [size,itemLight,itemDark,document.getElementById('studio-item-reset')])input.disabled=!def;size.value=style.size||'';itemLight.value=style.light||'#172030';itemDark.value=style.dark||'#f1f5fc'}
 for(const [input,key]of [[size,'size'],[itemLight,'light'],[itemDark,'dark']])input.addEventListener('input',()=>{if(!selected)return;prefs.styles??={};prefs.styles[selected]??={};if(input.value==='')delete prefs.styles[selected][key];else prefs.styles[selected][key]=key==='size'?Number(input.value):input.value;render()});
 document.getElementById('studio-item-reset').onclick=()=>{if(prefs.styles)delete prefs.styles[selected];itemControls();render()};group.onchange=filter;find.oninput=filter;
 function render(){
  for(const d of config.colors)preview.style.setProperty('--sample-'+d.Key,prefs.colors?.[mode]?.[d.Key]??d[mode==='dark'?'Dark':'Light']);for(const d of config.fonts)preview.style.setProperty('--sample-'+d.Key,(prefs.fonts?.[d.Key]??d.Default)+'px');
  const definitions=visibleDefinitions(),category=group.value==='전체'?(config.groups?.[selected]||'전체'):group.value;preview.dataset.previewGroup=category;preview.replaceChildren();
  const heading=document.getElementById('studio-preview-heading');if(heading)heading.textContent='미리보기 · '+category;
  if(!selected){const empty=document.createElement('p');empty.textContent='검색 결과가 없습니다. 검색어나 화면 분류를 바꿔 주세요.';preview.append(empty);return}
  if(category==='하단 메뉴'){
   const title=document.createElement('div');title.className='sample-title';title.textContent='하단 메뉴';const note=document.createElement('p');note.textContent='관리자·작업자 메뉴 이름과 글씨를 확인하세요.';preview.append(title,note);
   for(const [caption,keys]of [['관리자',['nav.home','nav.orders','nav.inspection','nav.community','nav.menu']],['작업자',['nav.work','nav.calendar','nav.directory','nav.community','nav.menu']],['관리자 앱',['nav.work','nav.calendar','nav.inspection','nav.community','nav.menu']]]){
    const label=document.createElement('p');label.className='sample-caption';label.textContent=caption;const nav=document.createElement('div');nav.className='sample-nav';for(const key of keys)nav.append(span(key));preview.append(label,nav);
   }return;
  }
  if(category==='미입고 현황'){
   const card=document.createElement('div');card.className='sample-card';const title=document.createElement('div');title.className='sample-title';title.append(document.createTextNode('수주 TEST-001 · '),span('out.title'));card.append(title);
   for(const key of ['out.refresh','out.close','out.wide'])card.append(span(key,'span','sample-button'));
   const robot=document.createElement('div');robot.className='sample-robot';robot.textContent='TEST-ROBOT-120-S1-200N-V3';card.append(robot);
   const table=document.createElement('table');table.className='sample-table';const head=document.createElement('thead'),tr=document.createElement('tr');for(const key of ['out.item','out.part','out.qty','out.vendor','out.due'])tr.append(span(key,'th'));head.append(tr);table.append(head);const body=document.createElement('tbody'),row=document.createElement('tr');for(const value of ['BASE','TEST-PART-001','8','가상 거래처','26.12.02']){const td=document.createElement('td');td.textContent=value;row.append(td)}body.append(row);table.append(body);card.append(table);preview.append(card);return;
  }
  const card=document.createElement('div');card.className='sample-card';const title=document.createElement('div');title.className='sample-title';title.textContent=category;card.append(title);
  const note=document.createElement('p');note.className='sample-caption';note.textContent='이 분류의 문구·크기·색상 예시입니다. 실제 메뉴 배치는 다를 수 있습니다.';card.append(note);
  const matching=definitions.filter(d=>config.groups?.[d.Key]===category),keys=[selected,...matching.map(d=>d.Key).filter(key=>key!==selected)].slice(0,8);
  for(const key of keys){const row=document.createElement('div');row.className='sample-wording-row';row.append(span(key,'p'));card.append(row)}preview.append(card);
 }
 async function save(action){for(const input of studio.querySelectorAll('input'))if(!input.reportValidity())return;
  const buttons=[...studio.querySelectorAll('button')];buttons.forEach(b=>b.disabled=true);status.textContent='저장 중…';status.dataset.error='false';
  try{const response=await fetch('/ui-display-settings',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded','Accept':'application/json'},body:new URLSearchParams({csrf:studio.dataset.csrf,revision:String(revision),action,preferences:JSON.stringify(prefs)})});let data;try{data=await response.json()}catch{throw Error('로그인과 연결 상태를 확인해 주세요. 입력 내용은 유지됩니다.')}if(!response.ok||!data.ok)throw Error(data.error||'저장하지 못했습니다.');config=data;revision=data.revision;prefs=structuredClone(data.preferences||{});controls();status.textContent=action==='undo'?'이전 저장으로 복원했습니다.':'저장했습니다. 공용 화면에도 적용됩니다.';try{localStorage.setItem('alpha-display-saved',String(Date.now()))}catch{}document.dispatchEvent(new Event('alpha-display-saved'));
  }catch(e){status.textContent=e.message;status.dataset.error='true'}finally{buttons.forEach(b=>b.disabled=false);itemControls()}}
 document.getElementById('studio-save').onclick=()=>save('save');document.getElementById('studio-undo').onclick=()=>save('undo');document.getElementById('studio-reset').onclick=()=>{prefs={};controls();status.textContent='기본값을 미리 보고 있습니다. 변경 저장을 눌러야 적용됩니다.'};
 for(const name of ['light','dark'])document.getElementById('studio-'+name).onclick=()=>{mode=name;controls();for(const n of ['light','dark'])document.getElementById('studio-'+n).classList.toggle('secondary',n!==mode)};
 controls();
})();
