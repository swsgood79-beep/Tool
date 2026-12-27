const {chromium}=require('playwright'),fs=require('node:fs'),assert=require('node:assert/strict')
const read=(n,enc='utf8')=>fs.readFileSync('duel/'+n,enc)
const src=read('game.html').replace('/*CONSOLE*/',()=>read('console.css')).replace('/*ENGINE*/',()=>read('engine.js')).replace('/*CLIENT*/',()=>['client','ammo','sound'].map(n=>read(n+'.js')).join('\n')).replace('BGM_BASE64',read('music.mp3','base64')).replace('FX_BASE64',read('effects.mp3','base64')).replace('SPRITES_BASE64',read('robots.webp','base64'))
;(async()=>{
 const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox','--disable-dev-shm-usage']})
 try{
 const lobby=await browser.newPage()
 lobby.on('pageerror',e=>{throw e})
 await lobby.route('http://test.local/',route=>route.fulfill({contentType:'text/html',body:src}))
 await lobby.goto('http://test.local/')
 await lobby.waitForFunction(()=>art.complete&&art.naturalWidth>0)
 for(const width of [320,390,540,730,760,775,776,840,980,1024,1280]){
  await lobby.setViewportSize({width,height:840})
  assert.equal(await lobby.evaluate(()=>{
   const bounds=s=>document.querySelector(s).getBoundingClientRect()
   const scene=bounds('.spec .scene'),stats=bounds('#stats')
   return document.documentElement.scrollWidth<=innerWidth&&scene.right<=stats.left+1&&
    [...document.querySelectorAll('#picker .card,#shuffle')].every(b=>b.getBoundingClientRect().top===bounds('#shuffle').top)&&
    [0,1,2].every(i=>{
     modeSet(i)
     return bounds('#go').height<=bounds('#start').height&&$('start').getBoundingClientRect().right<=bounds('.setup').right+1
    })
  }),true,'layout '+width)
  if(process.argv[2]&&[320,390,760,1280].includes(width))await lobby.screenshot({path:process.argv[2]+'/picker'+width+'.jpg',quality:80,fullPage:true})
 }
 for(const [index,model] of ['ACR-S','AR-S','BR-S','MR-S'].entries()){
  await lobby.locator('#picker button').nth(index).click()
  assert.deepEqual(await lobby.evaluate(()=>[$('model').textContent,document.querySelector('#picker [aria-pressed=true]').textContent,$('stats').childElementCount]),[model,model,6])
  await lobby.click('#passive')
  assert.match(await lobby.textContent('#dialog'),/고유 패시브/)
  await lobby.click('#closeDialog')
 }
 await lobby.click('#shuffle')
 assert.notEqual(await lobby.textContent('#model'),'MR-S')
 await lobby.close()
 console.log('PASS roster widths 320–1280, modes, stats, details and random')
 for(const [width,height,touch] of [[1280,820,false],[840,390,true],[390,840,true]]){
  const p=await browser.newPage({viewport:{width,height},isMobile:touch,hasTouch:touch})
  const errors=[]
  p.on('pageerror',e=>{errors.push(e.message);console.log('pageerror',e.message)})
  p.setDefaultTimeout(30000)
  await p.route('http://test.local/',route=>route.fulfill({contentType:'text/html',body:src}))
  await p.goto('http://test.local/')
  await p.evaluate(()=>{modeSet(1);document.documentElement.requestFullscreen=null;screen.orientation.lock=null})
  await p.click('#start')
  await p.locator('#fire:enabled').waitFor()
  await p.evaluate(()=>game.end+=90000)
  await p.waitForFunction(()=>cam.z>1.48&&radarVisible)
  const rect=await p.locator('#world').boundingBox(),rot=await p.evaluate(()=>rotated())
  const point=(x,y)=>rot?{x:rect.x+(1-y)*rect.width,y:rect.y+x*rect.height}:{x:rect.x+x*rect.width,y:rect.y+y*rect.height}
  const session=await p.context().newCDPSession(p)
  const evt=(type,...pts)=>session.send('Input.dispatchTouchEvent',{type:'touch'+type,touchPoints:pts.map(([x,y],id)=>({...point(x,y),id}))})
  const state=()=>p.evaluate(()=>[aim.angle,aim.power,aim.target,current().x,current().spent])
  const init=await state()
  if(touch){
   await evt('Start',[.65,.6]);await evt('Move',[.3,.6]);await evt('End')
  }else{
   const a=point(.65,.6),b=point(.3,.6)
   await p.mouse.move(a.x,a.y);await p.mouse.down();await p.mouse.move(b.x,b.y);await p.mouse.up()
  }
  await p.waitForFunction(()=>cam.x>100&&viewMode==='manual')
  const radar=point(.62,.065)
  await (touch?p.touchscreen.tap(radar.x,radar.y):p.mouse.click(radar.x,radar.y))
  await p.waitForFunction(()=>cam.x>700)
  await p.click('#locate')
  await p.waitForFunction(()=>cam.x===0&&viewMode==='follow')
  if(touch){
   await evt('Start',[.4,.6],[.55,.6]);await evt('Move',[.3,.6],[.65,.6]);await evt('End')
  }else{
   const a=point(.5,.6)
   await p.mouse.move(a.x,a.y);await p.mouse.wheel(0,-140)
  }
  await p.waitForFunction(()=>cam.z>1.8)
  assert.deepEqual(await state(),init)
  await p.click('#locate')
  const result=await p.evaluate(()=>{
   const orig=AudioContext.prototype.createOscillator,adjust=AudioParam.prototype.setTargetAtTime
   let beeps=0,gainChanges=0
   AudioContext.prototype.createOscillator=function(){beeps++;return orig.call(this)}
   AudioParam.prototype.setTargetAtTime=function(...args){gainChanges++;return adjust.apply(this,args)}
   const end=game.end
   const log=[]
   for(let n=11;n>=0;n--){
    hud(end-n*1000);hud(end-n*1000)
    log.push([$('seconds').textContent,$('clock').classList.contains('urgent'),beeps,gainChanges])
   }
   AudioContext.prototype.createOscillator=orig
   AudioParam.prototype.setTargetAtTime=adjust
   game.end=now()+9800
   return log
  })
  assert.deepEqual(result,Array.from({length:12},(_,i)=>[String(11-i),i>0,Math.min(10,i)+Math.max(0,Math.min(i,10)-7),0]))
  if(process.argv[2])await p.screenshot({path:process.argv[2]+'/clock'+width+'.jpg',quality:75})
  const tones=await p.evaluate(()=>{
   const orig=AudioContext.prototype.createOscillator
   let count=0
   AudioContext.prototype.createOscillator=function(){count++;return orig.call(this)}
   game.turn++;game.end=now()+8500
   mode=2;room={me:1,code:'TEST'}
   hud(now())
   const opponent=count
   room.me=-1;hud(now())
   const spectator=count
   room.me=0;$('sound').click();$('mute1').click()
   hud(now())
   const muted=count
   $('mute1').click();hud(now()+1000)
   AudioContext.prototype.createOscillator=orig
   return [opponent,spectator,muted,count]
  })
  assert.deepEqual(tones,[0,0,0,1])
  assert.deepEqual(errors,[])
  console.log('PASS',width,height,'pan, radar, return, zoom, unchanged aim & move, clock 10–1, last 3 double, no music adjustment, mute and opponent silence')
  await p.close()
 }
 } finally {await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
