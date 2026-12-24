// Two original recordings. All cue positions are in seconds within the effects track.
const mix=(()=>{
 const clips={pulse:[0,.39],vacuum:[.47,.93],rail:[.48,.89,1.35],shell:[1.98,.96],drill:[5.97,1],heavy:[1.98,.98,.76],
 twin:[2.98,.65,1.28],cluster:[2.98,.7],guided:[.48,.88,1.24],elbow:[0,.4,.78],sync:[5.98,.98,1.28],beam:[5.98,.97,1.6],
 charge:[10.32,1.73],super:[11.25,.76,1.38],click:[12.71,.14],ready:[12.97,.48],impact:[13.97,1.61],step:[7.01,.62,1.43]}
 const volume=['music','effects'].map(k=>clamp(+store.read(k,k==='music'?60:74),0,100))
 let ctx,buses=[],song,fx,active=false,playing,shotAt=-1,heard=new Set(),nodes=new Set(),whir
 function refresh(){
  if(!ctx)return
  buses.forEach((g,j)=>g.gain.setTargetAtTime(volume[j]/100,ctx.currentTime,.02))
  if(active&&song&&!playing){
   playing=ctx.createBufferSource();playing.buffer=song;playing.loop=true;playing.connect(buses[0]);playing.start()
  }
  if(!active&&playing){playing.stop();playing=null}
 }
 function unlock(){
  const AC=window.AudioContext||window.webkitAudioContext
  if(!AC)return
  try{
   if(!ctx){
    ctx=new AC()
    buses=volume.map(v=>{const g=ctx.createGain();g.gain.value=v/100;g.connect(ctx.destination);return g})
    const load=(data,done)=>ctx.decodeAudioData(Uint8Array.from(atob(data),b=>b.charCodeAt(0)).buffer).then(done).catch(()=>toast('소리를 불러오지 못했습니다.'))
    load('FX_BASE64',b=>fx=b)
    load('BGM_BASE64',b=>{song=b;refresh()})
   }
   if(ctx.state!=='running'&&!document.hidden)ctx.resume().catch(()=>{})
  }catch{}
 }
 function play(key,level=.7){
  if(!fx||!volume[1]||document.hidden||!clips[key])return
  const [offset,length,speed=1]=clips[key],b=ctx.createBufferSource(),g=ctx.createGain(),t=ctx.currentTime
  b.buffer=fx;b.playbackRate.value=speed
  g.gain.setValueAtTime(level,t);g.gain.setValueAtTime(level,t+length/speed-.032);g.gain.linearRampToValueAtTime(0,t+length/speed)
  b.connect(g);g.connect(buses[1]);nodes.add(b);b.onended=()=>nodes.delete(b)
  b.start(t,offset,length);return b
 }
 function shot(at,ms,rounds,ss){
  if(shotAt!==at){heard.clear();shotAt=at}
  function cue(id,when,key,level){
   if(ms<when||heard.has(id))return
   heard.add(id)
   if(ms-when<(room?560:260))play(key,level)
  }
  if(ss)cue('ss',0,'super',.68)
  rounds.forEach((z,j)=>{
   if(z.kind!=='pellet')cue('launch'+z.from,z.from,z.kind,j?.36:.86)
   if(!z.out)cue('hit'+Math.round(z.until/75),z.until,z.apex?'step':z.kind==='vacuum'?'charge':'impact',z.kind==='heavy'?.96:rounds.length>1?.28:.55)
  })
 }
 function settings(){
  unlock()
  modal('소리 설정',['배경음악','효과음'].map((name,j)=>'<label class="volume">'+name+'<input type="range" min="0" max="100" id="vol'+j+'" value="'+volume[j]+'"><b id="volLabel'+j+'">'+volume[j]+'%</b><button id="mute'+j+'">'+(volume[j]?'끄기':'켜기')+'</button></label>').join('')+'<p>배경음악은 대전 중에 재생됩니다.</p>')
  volume.forEach((v,j)=>{
   const bar=$('vol'+j),name=j?'effects':'music'
   let prior=v|| (j?74:60)
   bar.oninput=()=>{
    volume[j]=+bar.value;store.save(name,volume[j]);refresh()
    if(volume[j])prior=volume[j]
    txt('volLabel'+j,volume[j]+'%');txt('mute'+j,volume[j]?'끄기':'켜기')
   }
   bar.onchange=()=>{if(j)play('ready')}
   $('mute'+j).onclick=()=>{bar.value=volume[j]?0:prior;bar.oninput();bar.onchange()}
  })
 }
 window.addEventListener('pointerdown',unlock)
 window.addEventListener('click',unlock)
 window.addEventListener('keydown',unlock)
 document.addEventListener?.('visibilitychange',()=>{if(ctx)(document.hidden?ctx.suspend():ctx.resume()).catch(()=>{})})
 $('sound').onclick=$('soundTop').onclick=settings
 return {play,shot,start(){unlock();active=true;shotAt=-1;refresh()},end(){whir=null;active=false;refresh();for(const n of nodes)n.stop()},
  charging(on){if(on&&!whir)whir=play('charge',.45);if(!on&&whir){whir.stop();whir=null}}}
})()
