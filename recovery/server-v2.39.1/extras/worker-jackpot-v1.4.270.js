// Loaded only after the worker opens the game. All graphics and sounds are local.
const symbols=['체리','다이아몬드','별','세븐','클로버','왕관'];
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
 <symbol id="s4" viewBox="0 0 100 100">
 <path d="M48 45Q55 77 82 93" fill="none" stroke="#007143" stroke-width="6"/>
 <g id="leaf" fill="#11b65a" stroke="#046b47" stroke-width="3"><path d="M50 50C11 62 2 32 19 21C25 1 64 6 50 50Z"/><path d="M48 48 19 21Q49 0 48 48" fill="#9ee932" stroke="none"/></g>
 <use href="#leaf" transform="rotate(90 50 50)"/><use href="#leaf" transform="rotate(180 50 50)"/><use href="#leaf" transform="rotate(270 50 50)"/><circle cx="50" cy="50" r="7" fill="#ffe667"/></symbol>
 <symbol id="s5" viewBox="0 0 100 100">
 <g fill="url(#gold)" stroke="#95351d" stroke-width="4" stroke-linejoin="round"><path d="M8 28 32 49 50 14 69 49 92 28 80 83H20Z"/><path d="M18 71H82L80 84H20Z"/>
 <circle cx="9" cy="27" r="6"/><circle cx="50" cy="14" r="7"/><circle cx="91" cy="27" r="6"/></g>
 <path d="M50 38 61 52 50 65 39 52Z" fill="#e3005f" stroke="#ad0b33" stroke-width="2"/><path d="M50 38 50 52 39 52Z" fill="#ff9a86"/></symbol>
</defs></svg>`;
const glyph=n=>`<svg viewBox="0 0 100 100" aria-hidden="true"><use href="#s${n}"/></svg>`;
const bells=`<span class="lamps" aria-hidden="true">${'<i></i>'.repeat(15)}</span>`;
const html=`<dialog aria-label="알파 잭팟">
 ${art}
 <header><b><em>α</em> 알파 잭팟</b><button id="sound" type="button" aria-pressed="true">소리 켜짐</button><button id="close" aria-label="닫기">×</button></header>
 <main>
 <div class="sign" aria-hidden="true"><i>✦</i><strong>JACKPOT</strong><i>✦</i></div>
 <div class="meter">
  <div><i aria-hidden="true">α</i><span>보유 코인<b id="coins">–</b></span></div>
  <div><svg viewBox="0 0 40 40" aria-hidden="true"><path d="M11 9H4Q4 22 14 22M29 9H36Q36 22 26 22M20 25V32M12 35H28" fill="none" stroke="currentColor" stroke-linecap="round" stroke-width="3.4"/><path d="M9 5H31Q31 27 20 27Q9 27 9 5" fill="currentColor"/><path d="m20 9 2 4 4 .5-3 3 .7 4-3.7-2-3.7 2 .7-4-3-3 4-.5Z" fill="#065967"/></svg><span>최고 기록<b id="peak">–</b></span></div>
 </div>
 <div class="machine"><div class="case">${bells}<div class="wheels" role="img" aria-label="슬롯 릴">${'<div class="window"><div class="strip"></div></div>'.repeat(3)}</div>${bells}</div>
 <button type="button" id="spin" aria-label="손잡이를 아래로 당겨 돌리기" aria-describedby="how"><span class="hub"></span><span class="rod"></span><span class="knob"></span><span class="guide" aria-hidden="true">↓</span></button>
 </div>
 <div class="readout">
  <div class="message" role="status">코인 확인 중…</div>
  <div class="hint"><span id="how">빨간 손잡이를 아래로 당기세요</span><b>1회 1코인</b></div>
 </div>
 <button class="gold" id="table" aria-label="점수표 보기"><svg viewBox="0 0 24 24" aria-hidden="true"><rect x="2" y="4" width="20" height="16" rx="3"/><path d="M2 10H22M2 15H22M10 10V20"/></svg>점수표 보기<span>777 · 500코인</span><i aria-hidden="true">›</i></button>
 </main>
 <section id="payouts" hidden>
  <h2>잭팟 점수표</h2>
  <p>가운데 줄의 그림 3개로 당첨이 결정됩니다.</p>
  <div id="tiers"></div>
  <p>잔액 변화는 지급액에서 1회 비용 1코인을 뺀 값입니다.<br>랭킹은 역대 최고 보유 코인으로 정해집니다.</p>
  <button class="gold" id="back">게임으로 돌아가기</button>
 </section>
 <section id="ranking" hidden><h2>잭팟 랭킹</h2><p>역대 최고 보유 코인 · 상위 50명과 내 순위</p>
 <form><label for="nick">내 기록에 이름 붙이기</label><div><input id="nick" maxlength="10" autocomplete="off" placeholder="이름 또는 별명" required><button>저장</button></div>
 <small role="status">저장하면 이름과 최고 기록이 작업자에게 공개됩니다.</small></form><ol></ol></section>
 <footer><button id="rank">♛　랭킹 보기</button><button id="profile">내 이름 등록</button></footer>
 <canvas id="effects" aria-hidden="true"></canvas><div class="award" hidden aria-hidden="true"><strong></strong><b></b><span></span></div>
</dialog>`;
const reduced=()=>matchMedia('(prefers-reduced-motion: reduce)').matches;
const fmt=n=>n.toLocaleString('ko-KR');
let active=false;
export function openGame(){
 if(active)return;
 const board=document.getElementById('alpha-design').dataset.workerUrl.split('/')[2];
 const host=document.createElement('div'),root=host.attachShadow({mode:'open'});
 root.innerHTML='<link rel="stylesheet" href="/worker-jackpot-v1.4.270.css">'+html;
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
  el('#table').disabled=rank.disabled=profile.disabled=spin.disabled=el('form button').disabled=value;
  box.classList.toggle('busy',value);
 }
 function notice(error){
  const text=error.name==='Error'?error.message:'연결을 확인하고 다시 시도하세요.';
  (el('main').hidden?el('small'):msg).textContent=text;
 }
 function strip(node,start,end,steps=0){
  const items=[(end+5)%6,end,(end+1)%6];
  if(steps){
   for(let j=3;j<steps;j++)items.push(Math.floor(Math.random()*6));
   items.push((start+5)%6,start,(start+1)%6);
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
  spin.setAttribute('aria-label',g.coins?'손잡이를 아래로 당겨 돌리기':'코인 지급 확인');
  el('#how').textContent=g.coins?'빨간 손잡이를 아래로 당기세요':'다음 날 손잡이를 눌러 지급 확인';
  box.classList.toggle('won',g.added>=4);
  for(const n of [el('#coins'),el('#peak')])n.classList.toggle('long',n.textContent.length>5);
  const prize=g.added===500?'777 슈퍼 잭팟!':g.added===10?'이전 슈퍼 잭팟':g.added===4?'잭팟!':'두 개 일치!';
  msg.textContent=!g.coins?'코인 소진 · 내일 0시에 30개 지급':!g.turn?'무료 코인 30개로 시작하세요!':
   g.added?prize+' · '+fmt(g.added)+'코인 · '+fmt(g.added*100)+'점':
   '같은 그림 3개에 도전하세요!';
 }
 function paytable(rows){
  const examples={
   500:['슈퍼 잭팟','빨간 7 세 개',[3,3,3]],
   4:['잭팟','777 외 같은 그림 세 개',[0,0,0]],
   1:['두 개 일치','위치와 관계없이 두 개만 일치',[5,2,5]],
   0:['미당첨','모두 다른 그림',[4,1,2]]
  };
  const tiers=el('#tiers');
  tiers.replaceChildren();
  for(const {coins,tickets} of rows){
   const [label,description,icons]=examples[coins];
   const card=document.createElement('div');
   card.className='tier';
   const net=coins-1;
   card.innerHTML=`<div class="combo">${icons.map(glyph).join('')}</div>
    <div class="condition"><b>${label}</b><span>${description}</span></div>
    <strong>${(tickets/100).toFixed(2)}%</strong>
    <div class="values"><span>지급 <b>${fmt(coins)}코인</b></span><span>${fmt(coins*100)}점</span><span>잔액 <b>${net>0?'+':''}${net}코인</b></span></div>`;
   tiers.append(card);
  }
 }
 function showTable(show){
  if(busy||drag||!el('#ranking').hidden)return;
  el('main').hidden=el('footer').hidden=show;
  el('#payouts').hidden=!show;
  box.scrollTop=0;
  el(show?'#back':'#table').focus({preventScroll:true});
 }
 el('#table').onclick=()=>showTable(true);
 el('#back').onclick=()=>showTable(false);
 // One canvas, stopped on close. Draw fireworks, falling coins and confetti
 // against the cabinet without blocking the close and mute controls.
 function celebrate(added){
  if(!added||reduced())return Promise.resolve();
  if(added===1){
   msg.animate([{transform:'translateY(6px)'},{transform:'translateY(-3px)'},{transform:'none'}],{duration:420});
   return Promise.resolve();
  }
  const big=added===500,award=el('.award'),canvas=el('#effects'),ctx=canvas.getContext('2d');
  const duration=big?3900:1850;
  const w=canvas.clientWidth,h=canvas.clientHeight,dpr=Math.min(devicePixelRatio||1,2);
  canvas.width=w*dpr;canvas.height=h*dpr;
  ctx.scale(dpr,dpr);
  const events=big?[[0,.5,.41],[250,.18,.27],[500,.83,.31],[800,.25,.63],[1080,.82,.58],[1390,.44,.22],[1710,.17,.44],[2010,.79,.36],[2320,.48,.54],[2500,.16,.26],[2610,.84,.25]]:[[0,.28,.4],[260,.72,.36]];
  const colors=['#ffcf39','#ff446b','#52fcff','#c397ff','#fff49b','#72ffc5'];
  const sparks=[];
  award.hidden=false;
  award.classList.toggle('super',big);
  box.classList.toggle('super',big);
  el('.award strong').textContent=big?'슈퍼 잭팟!':'잭팟!';
  el('.award b').textContent='+'+fmt(added*100)+'점';
  el('.award span').textContent='코인 +'+added+'개';
  award.animate([{opacity:0,transform:'scale(.35)'},{opacity:1,transform:'scale(1.08)',offset:.12},{transform:'scale(1)',offset:.21},{opacity:1,transform:'scale(1.03)',offset:.85},{opacity:0,transform:'scale(1.14)'}],{duration,fill:'none'});
  const start=performance.now();
  function explode(x,y){
   const color=colors[Math.floor(Math.random()*colors.length)];
   const count=big?46:28;
   for(let i=0;i<count;i++){
    const a=i/count*2*Math.PI,v=75+Math.random()*160;
    sparks.push({x:x*w,y:y*h,vx:Math.cos(a)*v,vy:Math.sin(a)*v,life:.7+Math.random()*.45,t:0,color:i%4?color:'#fff'});
   }
   tone(76,.45,0,'triangle',.21);tone(1047,.25,.05,'sine',.05);
   if(big)el('.case').animate([{transform:'translateY(0)'},{transform:'translateY(-3px)'},{transform:'translateY(2px)'},{transform:'none'}],{duration:150});
  }
  let last=start,nextCoin=0;
  return new Promise(resolve=>{
   function finish(){
    award.hidden=true;box.classList.remove('super');ctx.clearRect(0,0,w,h);
    stop.signal.removeEventListener('abort',finish);resolve();
   }
   stop.signal.addEventListener('abort',finish,{once:true});
   function frame(now){
    if(stop.signal.aborted)return;
    const elapsed=now-start,dt=Math.min(.05,(now-last)/1000);
    last=now;
    if(elapsed>=duration||document.hidden){finish();return}
    while(events.length&&events[0][0]<=elapsed){const [,x,y]=events.shift();explode(x,y)}
    if(elapsed>=nextCoin&&elapsed<duration-800){
     nextCoin=elapsed+(big?40:100);
     sparks.push({x:w*Math.random(),y:-12,vx:70*(Math.random()-.5),vy:170+150*Math.random(),life:1.65,t:0,coin:true});
    }
    ctx.clearRect(0,0,w,h);
    for(let i=sparks.length-1;i>=0;i--){
     const p=sparks[i];p.t+=dt;
     if(p.t>=p.life){sparks.splice(i,1);continue}
     ctx.globalAlpha=Math.min(1,(duration-elapsed)/300,1.7*(1-p.t/p.life));
     p.x+=p.vx*dt;p.y+=p.vy*dt;p.vy+=(p.coin?330:164)*dt;
     if(p.coin){
      ctx.save();ctx.translate(p.x,p.y);ctx.rotate(p.t*2);
      ctx.scale(.2+.8*Math.abs(Math.cos(p.t*8)),1);
      ctx.beginPath();ctx.arc(0,0,10,0,Math.PI*2);
      ctx.fillStyle='#ffbb26';ctx.fill();ctx.strokeStyle='#fff0a0';ctx.lineWidth=2;ctx.stroke();
      ctx.fillStyle='#a9560d';ctx.font='bold 15px Georgia';ctx.fillText('α',-5,4);ctx.restore();
     }else{
      ctx.beginPath();ctx.moveTo(p.x,p.y);ctx.lineTo(p.x-p.vx*.06,p.y-p.vy*.06);
      ctx.lineWidth=2.3;ctx.strokeStyle=p.color;ctx.stroke();
      ctx.fillStyle='#fff';ctx.fillRect(p.x-1,p.y-1,2,2);
     }
    }
    requestAnimationFrame(frame);
   }
   requestAnimationFrame(frame);
  });
 }
 async function animate(g){
  if(!reduced()){
   const suspense=g.icons[0]===g.icons[1];
   const times=[1600,2600,suspense?5000:3800];
   for(let ms=0;ms<times[2]-180;ms+=65+ms*.027)tone(500+Math.random()*85,.045,ms/1000,'triangle',.035);
   if(suspense)for(let i=0;i<16;i++)tone(100+i*5,.16,2.65+i*.14,'triangle',.075);
   await Promise.all(strips.map(async(s,j)=>{
    const steps=Math.round(times[j]/125);
    strip(s,game.icons[j],g.icons[j],steps);
    const anim=s.animate([{transform:'translateY(-'+(steps+1)*68+'%)',easing:'cubic-bezier(.24,.05,.36,.94)'},{transform:'translateY(-63%)',offset:.96},{transform:'translateY(-68%)'}],{duration:times[j]});
    await anim.finished;
    if(!box.open)return;
    tone(215+65*j,.18,0,'triangle',.16);
    if(j===1&&suspense){
     msg.textContent='두 개 일치! 마지막 릴은…';
     s.parentNode.nextElementSibling.classList.add('last');
    }
   }));
  }
  if(!box.open)return;
  strips[2].parentNode.classList.remove('last');
  render(g);
  if(!g.added&&g.coins)msg.textContent='미당첨 · 잔액 −1코인';
  const song=g.added===500?[523,659,784,1047,784,1047,1319,1568,2093,1568,1319,1568,2093,1568,2093,2637,2093,1568,2093,2637,3136,2637,2093,1568,2093,2637,3136]:g.added===4?[523,659,784,1047,1319,1047,1568]:g.added?[659,784]:[220];
  song.forEach((n,i)=>tone(n,.4,.08+i*.105));
  await celebrate(g.added);
 }
 async function load(){
  const data=await request();
  if(!box.open)return;
  paytable(data.paytable);render(data.game);nick.value=game.name;
  const list=el('ol');list.replaceChildren();
  for(const row of data.ranks){
   const li=document.createElement('li'),b=document.createElement('b'),name=document.createElement('span');
   if(row.me)li.className='me';
   b.textContent=row.rank+'위';name.textContent=row.name+(row.me?' (나)':'');
   li.append(b,name,fmt(row.peak)+'개');list.append(li);
  }
  if(!data.ranks.length)list.textContent='아직 등록된 기록이 없습니다.';
 }
 // Capture the pointer so pulling past the edge still completes one stroke.
 let drag=null;
 function release(){
  const id=drag?.id;drag=null;
  if(id!==undefined&&spin.hasPointerCapture(id))spin.releasePointerCapture(id);
  spin.classList.remove('drag');spin.style.setProperty('--pull','0');
 }
 spin.onpointerdown=e=>{
  if(busy||drag||!e.isPrimary||e.button!==0)return;
  enableAudio();
  const ball=el('.knob').getBoundingClientRect();
  if(e.clientY>ball.bottom+10)return;
  spin.setPointerCapture(e.pointerId);
  spin.classList.add('drag');
  drag={id:e.pointerId,y:e.clientY,travel:Math.max(32,spin.clientHeight-ball.height-4)};
  tone(125,.08,0,'triangle');
 };
 function pull(e){
  if(drag?.id!==e.pointerId)return;
  const progress=Math.max(0,Math.min(1,(e.clientY-drag.y)/drag.travel));
  spin.style.setProperty('--pull',String(progress));
  if(progress>=.76){
   spin.style.setProperty('--pull','1');drag=null;
   if(spin.hasPointerCapture(e.pointerId))spin.releasePointerCapture(e.pointerId);
   setTimeout(release,140);
   spinOnce();
  }
 }
 spin.onpointermove=pull;
 spin.onpointerup=e=>{pull(e);if(drag?.id===e.pointerId)release()};
 spin.onlostpointercapture=spin.onpointercancel=e=>{if(drag?.id===e.pointerId)release()};
 spin.onclick=e=>{if(!busy&&(e.detail===0||!game?.coins))spinOnce()};
 spin.onkeydown=e=>{if(e.key==='ArrowDown'&&!e.repeat){e.preventDefault();spinOnce()}};
 async function spinOnce(){
  if(busy||drag||el('main').hidden)return;
  enableAudio();lock(true);
  try{
   if(!game?.coins){await load();if(game.coins)msg.textContent='코인 30개가 지급되었습니다!';return}
   msg.textContent='릴이 돌아갑니다…';box.classList.remove('won');
   tone(146,.22,0,'triangle',.15);
   const g=await request({action:'spin',turn:game.turn+1});
   if(!box.open)return;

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
 box.showModal();active=true;lock(true);
 load().catch(e=>{notice(e);el('#how').textContent='손잡이를 눌러 다시 연결하세요'}).finally(()=>lock(false));
}
