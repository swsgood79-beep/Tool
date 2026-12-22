// Loaded only after the worker opens the game. All graphics and sounds are local.
const symbols=['체리','다이아몬드','별','세븐'];
const art=`<svg width="0" height="0" style="position:absolute" aria-hidden="true" xmlns="http://www.w3.org/2000/svg">
<defs>
 <linearGradient id="red" x2="0" y2="1"><stop stop-color="#ffb291"/><stop offset=".17" stop-color="#ff5031"/><stop offset=".5" stop-color="#ef0734"/><stop offset=".54" stop-color="#b10027"/><stop offset=".9" stop-color="#ff2141"/><stop offset="1" stop-color="#8d0022"/></linearGradient>
 <radialGradient id="berry" cx=".33" cy=".23" r=".78"><stop stop-color="#ff9b8d"/><stop offset=".34" stop-color="#ff2144"/><stop offset=".72" stop-color="#ba002d"/><stop offset="1" stop-color="#60012c"/></radialGradient>
 <linearGradient id="gold" x2=".25" y2="1"><stop stop-color="#fffe9c"/><stop offset=".46" stop-color="#ffca29"/><stop offset="1" stop-color="#eb6800"/></linearGradient>
 <symbol id="s0" viewBox="0 0 100 100">
 <path d="M26 61Q61 38 54 12Q75 24 70 64" fill="none" stroke="#473111" stroke-width="6"/><path d="M26 59Q61 38 54 12Q75 24 70 64" fill="none" stroke="#7da61d" stroke-width="3"/>
 <path d="M55 15Q33 2 11 28Q36 40 55 15" fill="#008d4a" stroke="#074f3a" stroke-width="3"/><path d="M55 15L12 28Q29 10 55 15" fill="#8fe430"/>
 <g fill="url(#berry)" stroke="#73002d" stroke-width="2"><circle cx="31" cy="65" r="22"/><circle cx="69" cy="69" r="22"/></g>
 <path d="M17 61q2-8 10-9m28 13q2-8 10-9" fill="none" stroke="white" stroke-width="5" stroke-linecap="round"/></symbol>
 <symbol id="s1" viewBox="0 0 100 100">
 <path d="M6 38 24 15H76L94 38 50 88Z" stroke="#12347f" stroke-linejoin="round" stroke-width="6" fill="#085ad8"/>
 <path fill="#48dfff" d="M6 38 24 15H76L94 38Z"/><path fill="#aeffff" d="m24 15 7 23 19-23 19 23 7-23Z"/>
 <path fill="#fff" d="m31 38 19-23 19 23Z"/><path fill="#009fff" d="M6 38H31L50 88 18 43ZM69 38H94L50 88Z"/>
 <path fill="#153fbb" d="M69 38H94L50 88Z"/><path fill="#59eaff" d="M31 38H69L50 88Z"/><path fill="#1fafff" d="M50 38H69L50 88Z"/>
 <path stroke="#eefeff" stroke-width="2" fill="none" d="M6 38H94M24 15 31 38 50 88 69 38 76 15"/><path fill="white" d="M21 11 25 26 39 30 25 33 21 48 18 33 4 30 18 26Z"/></symbol>
 <symbol id="s2" viewBox="0 0 100 100">
 <path d="M50 7 63 34 94 38 72 60 77 90 50 76 23 90 28 60 6 38 37 34Z" fill="url(#gold)" stroke="#974005" stroke-width="5" stroke-linejoin="round"/>
 <path d="M50 7 50 52 37 34 6 38 28 60 50 52 23 90 28 60 50 52 77 90 72 60 50 52 94 38 63 34Z" fill="#ffe448"/>
 <path d="M50 7 37 34 6 38 50 52Z" fill="#fff6b0"/><path fill="#f49300" d="M50 52 94 38 72 60ZM50 52 50 76 23 90Z"/></symbol>
 <symbol id="s3" viewBox="0 0 100 100">
 <path id="seven" d="M12 13H27V17Q41 10 58 16Q72 21 78 11L91 25C68 50 62 68 64 88H28Q30 61 62 36Q53 39 42 36Q28 32 27 46H12Z" stroke-linejoin="round"/>
 <use href="#seven" fill="#87201a" stroke="#782615" stroke-width="9" y="3"/>
 <use href="#seven" stroke="#ffcf50" stroke-width="7"/><use href="#seven" stroke="#8b1325" stroke-width="2" fill="url(#red)"/>
 <path d="M18 37V20M29 23Q42 16 58 22Q72 26 79 19M41 71Q47 56 59 45" stroke="#fff8d3" stroke-width="3.5" fill="none" stroke-linecap="round"/></symbol>
</defs></svg>`;
const glyph=n=>`<svg viewBox="0 0 100 100" aria-hidden="true"><use href="#s${n}"/></svg>`;
const bells=`<span class="lamps" aria-hidden="true">${'<i></i>'.repeat(15)}</span>`;
const html=`<dialog aria-label="알파 잭팟">
 ${art}
 <header><b><em>α</em> 알파 잭팟</b><button id="sound" type="button" aria-pressed="true">소리 켜짐</button><button id="close" aria-label="닫기">×</button></header>
 <main>
 <div class="sign" aria-hidden="true"><i>✦</i><strong>JACKPOT</strong><i>✦</i></div>
 <div class="meter"><div>보유 코인 <b id="coins">–</b></div><div>최고 기록 <b id="peak">–</b></div></div>
 <div class="case">${bells}<div class="wheels" role="img" aria-label="슬롯 릴">${'<div class="window"><div class="strip"></div></div>'.repeat(3)}</div>${bells}</div>
 <div class="message" role="status">같은 그림 3개를 맞춰 보세요!</div>
 <div class="pay"><span>2개 일치 <b>+1</b></span><span>3개 일치 <b>+4</b></span><span>777 <b>+10</b></span></div>
 <button id="spin" autofocus>돌리기</button>
 </main>
 <section id="ranking" hidden><h2>잭팟 랭킹</h2><p>역대 최고 보유 코인 · 상위 50명과 내 순위</p>
 <form><label for="nick">내 기록에 이름 붙이기</label><div><input id="nick" maxlength="10" autocomplete="off" placeholder="이름 또는 별명" required><button>저장</button></div>
 <small role="status">저장하면 이름과 최고 기록이 작업자에게 공개됩니다.</small></form><ol></ol></section>
 <footer><button id="rank">♛　랭킹 보기</button><button id="profile">내 이름 등록</button></footer>
 <div class="particles" aria-hidden="true"></div>
</dialog>`;
const reduced=()=>matchMedia('(prefers-reduced-motion: reduce)').matches;
const fmt=n=>n.toLocaleString('ko-KR');
let active=false;
export function openGame(){
 if(active)return;
 const board=document.getElementById('alpha-design').dataset.workerUrl.split('/')[2];
 const host=document.createElement('div'),root=host.attachShadow({mode:'open'});
 root.innerHTML='<link rel="stylesheet" href="/worker-jackpot-v1.4.268.css">'+html;
 const el=selector=>root.querySelector(selector);
 boxStyle();
 function boxStyle(){
  const sheet=el('link'),dialog=el('dialog');
  dialog.style.visibility='hidden';
  sheet.onload=()=>dialog.style.removeProperty('visibility');
  sheet.onerror=()=>{dialog.close();alert('게임 화면을 불러오지 못했습니다. 다시 열어 주세요.')};
 }
 const box=el('dialog'),spin=el('#spin'),rank=el('#rank'),profile=el('#profile'),sound=el('#sound'),nick=el('#nick'),msg=el('.message');
 const strips=[...root.querySelectorAll('.strip')];
 let audio,game,busy=false,muted=false;
 try{muted=localStorage.getItem('alpha-jackpot-mute')==='1'}catch{}
 const stop=new AbortController();
 function enableAudio(){
  if(muted)return;
  try{
   audio??=new (window.AudioContext||window.webkitAudioContext)();
   audio.resume().catch(()=>{});
  }catch{}
 }
 function tone(hz,duration=.1,delay=0,type='sine',level=.075){
  if(!audio||muted||audio.state==='closed'||document.hidden)return;
  const o=audio.createOscillator(),gain=audio.createGain(),t=audio.currentTime+delay;
  o.type=type;o.frequency.value=hz;
  gain.gain.setValueAtTime(0,t);gain.gain.linearRampToValueAtTime(level,t+.005);gain.gain.exponentialRampToValueAtTime(.0001,t+duration);
  o.connect(gain).connect(audio.destination);o.start(t);o.stop(t+duration);
 }
 function audioLabel(){sound.textContent=muted?'소리 꺼짐':'소리 켜짐';sound.setAttribute('aria-pressed',String(!muted))}
 sound.onclick=()=>{
  muted=!muted;audioLabel();
  try{localStorage.setItem('alpha-jackpot-mute',muted?'1':'0')}catch{}
  if(muted){audio?.close().catch(()=>{});audio=null}else{enableAudio();tone(880)}
 };
 audioLabel();
 async function request(params){
  const controller=new AbortController(),cancel=()=>controller.abort();
  const timer=setTimeout(cancel,12000);
  stop.signal.addEventListener('abort',cancel);
  try{
   const res=await fetch('/worker-jackpot',{method:params?'POST':'GET',body:params?new URLSearchParams(params):undefined,headers:{'X-Alpha-Board':board},signal:controller.signal,cache:'no-store',redirect:'error'});
   if(!res.ok)throw new Error((await res.text()).trim());
   return await res.json();
  }finally{clearTimeout(timer);stop.signal.removeEventListener('abort',cancel)}
 }
 function lock(value){
  busy=value;
  rank.disabled=profile.disabled=spin.disabled=el('form button').disabled=value;
  box.classList.toggle('busy',value);
 }
 function notice(error){
  const text=error.name==='Error'?error.message:'연결을 확인하고 다시 시도하세요.';
  (el('main').hidden?el('small'):msg).textContent=text;
 }
 function strip(node,start,end,steps=0){
  const items=[(end+3)%4,end,(end+1)%4];
  if(steps){
   for(let j=3;j<steps;j++)items.push(Math.floor(Math.random()*4));
   items.push((start+3)%4,start,(start+1)%4);
  }
  node.innerHTML=items.map(n=>'<div>'+glyph(n)+'</div>').join('');
  node.style.transform='translateY(-68%)';
 }
 function render(g){
  game=g;
  el('#coins').textContent=fmt(g.coins);el('#peak').textContent=fmt(g.peak);
  el('.wheels').setAttribute('aria-label',g.icons.map(n=>symbols[n]).join(', '));
  strips.forEach((s,j)=>strip(s,null,g.icons[j]));
  profile.textContent=g.name?'내 이름 변경':'내 이름 등록';
  spin.textContent=g.coins?'돌리기  ·  코인 1개':'코인 지급 확인';
  box.classList.toggle('won',g.added>=4);
  msg.textContent=!g.coins?'코인 소진 · 내일 0시에 30개 지급':!g.turn?'무료 코인 30개로 시작하세요!':
   g.added===10?'777 슈퍼 잭팟!  +10개':g.added===4?'잭팟!  +4개':g.added===1?'두 개 일치!  +1개':'같은 그림 3개를 맞춰 보세요!';
 }
 function burst(){
  if(reduced())return;
  for(let i=0;i<48;i++){
   const dot=document.createElement('i');
   dot.style.background=['#fff487','#ff4577','#69edff','#ffbd23'][i%4];
   el('.particles').append(dot);
   const x=Math.random()*440-220;
   dot.animate([{transform:'translate(0,0)'},{transform:'translate('+x+'px,-'+(120+Math.random()*180)+'px) rotate(270deg)',offset:.4},{transform:'translate('+x*1.25+'px,390px) rotate(800deg)',opacity:0}],{duration:1200+Math.random()*550}).onfinish=()=>dot.remove();
  }
 }
 async function animate(g){
  if(!reduced()){
   await Promise.all(strips.map(async(s,j)=>{
    const steps=12+j*3;
    strip(s,game.icons[j],g.icons[j],steps);
    const anim=s.animate([{transform:'translateY(-'+(steps+1)*68+'%)',easing:'cubic-bezier(.32,.02,.27,1)'},{transform:'translateY(-63%)',offset:.93},{transform:'translateY(-68%)'}],{duration:940+j*350});
    await anim.finished;
    if(box.open)tone(215+65*j,.18,0,'triangle',.16);
   }));
  }
  if(!box.open)return;
  render(g);
  if(g.added>=4)burst();
  const song=g.added===10?[523,659,784,1047,784,1047,1319,1568,2093]:g.added===4?[523,659,784,1047,1319]:g.added?[659,784]:[220];
  song.forEach((n,i)=>tone(n,.4,.08+i*.105));
 }
 async function load(){
  const data=await request();
  if(!box.open)return;
  render(data.game);nick.value=game.name;
  const list=el('ol');list.replaceChildren();
  for(const row of data.ranks){
   const li=document.createElement('li'),b=document.createElement('b'),name=document.createElement('span');
   if(row.me)li.className='me';
   b.textContent=row.rank+'위';name.textContent=row.name+(row.me?' (나)':'');
   li.append(b,name,fmt(row.peak)+'개');list.append(li);
  }
  if(!data.ranks.length)list.textContent='아직 등록된 기록이 없습니다.';
 }
 spin.onclick=async()=>{
  if(busy)return;
  enableAudio();lock(true);
  try{
   if(!game?.coins){await load();if(game.coins)msg.textContent='코인 30개가 지급되었습니다!';return}
   msg.textContent='릴이 돌아갑니다…';box.classList.remove('won');
   tone(146,.22,0,'triangle',.15);
   const g=await request({action:'spin',turn:game.turn+1});
   if(!box.open)return;
   for(let j=0;j<18;j++)tone(550+j%4*46,.04,.052*j+.002*j*j,'triangle',.035);
   await animate(g);
  }catch(e){notice(e)}finally{lock(false)}
 };
 async function rankings(edit){
  if(busy)return;
  const show=el('#ranking').hidden;
  if(show){
   lock(true);
   try{await load()}catch(e){notice(e);return}finally{lock(false)}
   el('small').textContent='저장하면 이름과 최고 기록이 작업자에게 공개됩니다.';
  }
  el('#ranking').hidden=!show;el('main').hidden=show;profile.hidden=show;
  rank.textContent=show?'게임으로 돌아가기':'♛　랭킹 보기';
  box.scrollTop=0;
  if(show&&edit)nick.focus();
 }
 rank.onclick=()=>rankings(false);profile.onclick=()=>rankings(true);
 el('form').onsubmit=async e=>{
  e.preventDefault();if(busy)return;
  lock(true);
  try{await request({action:'save',name:nick.value});await load();el('small').textContent='저장했습니다. 최고 기록은 자동으로 갱신됩니다.'}
  catch(err){notice(err)}finally{lock(false)}
 };
 el('#close').onclick=()=>box.close();
 box.onclose=()=>{
  stop.abort();audio?.close().catch(()=>{});host.remove();active=false;
 };
 window.addEventListener('pagehide',()=>box.close(),{signal:stop.signal});
 document.body.append(host);
 box.showModal();active=true;lock(true);spin.textContent='불러오는 중…';
 load().catch(e=>{notice(e);spin.textContent='다시 연결'}).finally(()=>lock(false));
}
