const {chromium}=require('playwright'), assert=require('node:assert/strict');
const [base,path]=process.argv.slice(2);
(async()=>{
 const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox','--disable-dev-shm-usage']});
 const errors=[];
 try{
 const open=async(width,nick)=>{
  const p=await browser.newPage({viewport:{width,height:820},hasTouch:true,isMobile:true});
  p.setDefaultTimeout(60000);
  p.on('pageerror',e=>errors.push(e.message));
  p.on('console',m=>{if(m.type()==='error')console.log('console',m.text().slice(0,90),m.location().url.split(':')[0].slice(0,12),p.url().endsWith('duel')?'game':'home')});
  await p.addInitScript(()=>{
   const draw=CanvasRenderingContext2D.prototype.fillText;
   window.tags=new Set();
   CanvasRenderingContext2D.prototype.fillText=function(s,...args){
    if(this.canvas.id==='world')window.tags.add(s);
    return draw.call(this,s,...args)
   };
   const start=AudioBufferSourceNode.prototype.start;
   AudioBufferSourceNode.prototype.start=function(...args){
    const result=start.apply(this,args);
    if(this.loop&&this.buffer?.duration>30)window.duelMusic=this;
    return result
   }
  });
  await p.goto(base+path+'?entry=skip');
  let entry=p.locator('.jackpot-banner + .duel-banner');
  await entry.waitFor();
  assert(await entry.evaluate(el=>el.scrollWidth<=el.clientWidth+1));
  assert(!await p.evaluate(()=>performance.getEntriesByType('resource').some(x=>x.name.endsWith('/duel'))));
  await entry.click();
  await p.locator('#nick').fill(nick);
  await p.setViewportSize({width:840,height:390});
  return p
 };
 const a=await open(320,'하늘'), b=await open(390,'바다');
 await a.click('#start');
 await a.locator('#roomCode').waitFor();
 const code=await a.textContent('#roomCode');assert.match(code,/^[A-Z2-9]{6}$/);
 await b.fill('#code',code);await b.click('#join');
 await Promise.all([a,b].map(p=>p.locator('#battle').waitFor()));
 // Hold the first movement response while further controls are used.
 await a.locator('#fire:enabled').waitFor();
 await a.waitForFunction(()=>window.duelMusic?.context.state==='running'&&window.duelMusic.context.currentTime>0);
 for(const p of [a,b])await p.waitForFunction(()=>tags.has('하늘')&&tags.has('바다'));
 console.log('PASS online nameplates');
 const bar=await a.locator('#powerBar').boundingBox();
 const init=await a.evaluate(()=>aim.power);
 await a.touchscreen.tap(bar.x+bar.width*.68,bar.y+bar.height/2);
 const mark=await a.evaluate(()=>marks[0]);
 assert(Math.abs(mark-68)<=2);
 assert.equal(await a.evaluate(()=>aim.power),init);
 assert(await a.locator('#powerPin').isVisible());
 await a.keyboard.down('Space');
 await a.waitForFunction(()=>charge&&aim.power>=5&&aim.power<35);
 const chargeResult=await a.evaluate(()=>{
  const partial=aim.power, t=performance.now();
  charge=t-holdMs-rampMs*.5; sampleCharge();const half=aim.power;
  charge=t-holdMs-rampMs*1.4; sampleCharge();const full=aim.power;
  window.dispatchEvent(new Event('blur'));
  return [partial,half,full,aim.power,game.turn,marks[0]]
 });
 await a.keyboard.up('Space');
 assert(chargeResult[0]<chargeResult[1]);
 assert.deepEqual(chargeResult.slice(1),[50,100,init,1,mark]);
 console.log('PASS duel charge and music');
 await a.route('**/worker-duel',async route=>{
  if(route.request().postDataJSON().action==='move')await new Promise(resolve=>setTimeout(resolve,250));
  await route.continue()
 });
 assert.deepEqual(await a.evaluate(()=>[W,H,current().x,game.players[1].x,E.budget(game,current())]),[2520,1260,220,2300,360]);
 await a.click('#camera');
 await a.waitForFunction(()=>viewMode==='full'&&cam.z===1);
 await a.click('#camera');
 await a.waitForFunction(()=>viewMode==='follow'&&cam.z>1.45);
 const rect=await a.locator('#world').boundingBox();
 await a.touchscreen.tap(rect.x+.62*rect.width,rect.y+.065*rect.height);
 await a.waitForFunction(()=>viewMode==='manual'&&cam.x>700);
 assert.equal(await a.evaluate(()=>aim.power),init);
 await a.click('#locate');
 await a.waitForFunction(()=>viewMode==='follow'&&cam.x<10);
 const x=await a.evaluate(()=>{move(1);return current().x});
 assert.equal(x,240);
 await a.waitForFunction(()=>movingNet);
 assert.equal(await a.evaluate(()=>{for(let i=0;i<17;i++)move(1);return current().x}),580);
 await a.evaluate(()=>shoot());
 console.log('PASS immediate local movement, 18 moves then fire');
 for(const p of [a,b])await p.waitForFunction(()=>game.turn===2);
 assert.deepEqual(await a.evaluate(()=>game),await b.evaluate(()=>game));
 assert.equal(await b.evaluate(()=>game.last.before.players[0].x),580);
 await a.waitForFunction(()=>!trackedShot&&viewMode==='follow'&&cam.x<10&&now()>game.start);
 console.log('PASS local camera and shot return');
 // Simulate lost contact without forfeiting, then reconnect and explicitly leave.
 await b.evaluate(()=>{Object.defineProperty(document,'hidden',{configurable:true,value:true});clearTimeout(timer)});
 await a.locator('#linkState').waitFor();
 assert.match(await a.textContent('#linkState'),/통신이 끊/);
 await b.evaluate(()=>{delete document.hidden;scheduleRead()});
 await a.locator('#linkState').waitFor({state:'hidden'});
 assert.equal(await a.evaluate(()=>game.winner),-1);
 console.log('PASS absent player warning and recovery');
 console.log('PASS coworker match, mobile 320/390, same shot on both clients');
 await b.click('#back');await b.click('#quit');
 await a.locator('#done').waitFor();
 assert.equal(await a.textContent('#dTitle'),'하늘 승리');
 assert.match(await a.textContent('.leftNotice'),/상대방이 대전에서 나가/);
 console.log('PASS opponent exit notice');
 await a.click('#done');await a.click('#rank');
 await a.waitForFunction(()=>document.querySelector('#rankRows')?.textContent.includes('1승'));
 await a.click('#closeDialog');await a.click('#backWork');
 await a.locator('.duel-banner').waitFor();
 assert.deepEqual(errors,[]);console.log('PASS results, rankings, return to work');
 } finally {await browser.close()}
})().catch(e=>{console.error(e.message.slice(0,480));process.exitCode=1})
