const {chromium}=require('playwright'), assert=require('node:assert/strict');
const [base,path]=process.argv.slice(2);
(async()=>{
 const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox','--disable-dev-shm-usage']});
 const errors=[];
 try{
 const open=async(width,nick)=>{
  const p=await browser.newPage({viewport:{width,height:820},hasTouch:true,isMobile:true});
  p.setDefaultTimeout(25000);
  p.on('pageerror',e=>errors.push(e.message));
  p.on('console',m=>{if(m.type()==='error')console.log('console',m.text().slice(0,90),m.location().url.split(':')[0].slice(0,12),p.url().endsWith('duel')?'game':'home')});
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
 await a.locator('#fire:enabled').tap();
 for(const p of [a,b])await p.waitForFunction(()=>game.turn===2);
 assert.deepEqual(await a.evaluate(()=>game),await b.evaluate(()=>game));
 console.log('PASS coworker match, mobile 320/390, same shot on both clients');
 await b.click('#back');await b.click('#quit');
 await a.locator('#done').waitFor();
 assert.equal(await a.textContent('#dTitle'),'하늘 승리');
 await a.click('#done');await a.click('#rank');
 await a.waitForFunction(()=>document.querySelector('#rankRows')?.textContent.includes('1승'));
 await a.click('#closeDialog');await a.click('#backWork');
 await a.locator('.duel-banner').waitFor();
 assert.deepEqual(errors,[]);console.log('PASS results, rankings, return to work');
 } finally {await browser.close()}
})().catch(e=>{console.error(e.message.slice(0,480));process.exitCode=1})
