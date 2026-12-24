const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [base,path]=process.argv.slice(2);
(async()=>{
 const b=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 for(const width of [390,320,1080]){
  const ctx=await b.newContext({viewport:{width,height:width===320?650:850},isMobile:width<500,hasTouch:width<500,reducedMotion:width===320?'reduce':'no-preference'});
  const p=await ctx.newPage();p.setDefaultTimeout(12500);
  const errors=[];p.on('pageerror',e=>errors.push(e.message));
  const shot=async name=>{if(process.env.GAME_SHOTS)await p.screenshot({path:process.env.GAME_SHOTS+'/'+name+width+'.png'})};
  try{
   await p.goto(base+path+'?entry=skip');
   const spin=p.locator("#spin");
   const banner=p.getByRole('button',{name:'빠칭코 잭팟머신 하러가기',exact:true});
   await banner.waitFor();
   const panels=p.locator('.worker-top + .jackpot-banner + .duel-banner + #worker-announcements');
   await panels.waitFor();
   const m=await p.locator('.market-context').boundingBox(),b=await banner.boundingBox(),n=await panels.boundingBox();
   assert(b.y>=m.y+m.height-1 && b.y+b.height<=n.y+1 && b.height>=64 && Math.abs(b.width-m.width)<2);
   assert(await banner.evaluate(e=>e.scrollWidth<=e.clientWidth+1 && e.getBoundingClientRect().bottom<=innerHeight));
   assert(!(await p.evaluate(()=>performance.getEntriesByType('resource').some(x=>x.name.includes('worker-jackpot-v')))));
   await shot('home');
   await banner.click({position:{x:20,y:35}});
   await p.getByText('무료 코인 30개로 시작하세요!').waitFor();
   await p.waitForTimeout(250);await shot('game');
   const dialog=p.getByRole('dialog',{name:'알파 잭팟'});
   assert(await dialog.evaluate(d=>d.scrollWidth<=d.clientWidth+1));
   await p.getByRole('button',{name:'점수표 보기'}).click();
   await p.locator('#tiers').waitFor();
   assert(!await spin.isVisible());
   assert.deepEqual(await p.locator('.tier strong').allTextContents(),['0.01%','2.31%','41.67%','56.01%']);
   assert.deepEqual(await p.locator('.values span:last-child b').allTextContents(),['+499코인','+3코인','0코인','-1코인']);
   assert(await dialog.evaluate(d=>d.scrollWidth<=d.clientWidth+1));
   await shot('table');
   await p.getByRole('button',{name:'게임으로 돌아가기'}).click();
   assert.equal(await p.locator('#coins').innerText(),'30');
   const pull=async full=>{
    const knob=await p.locator('.knob').boundingBox(),lever=await spin.boundingBox();
    const x=knob.x+knob.width/2,y=knob.y+knob.height/2,end=y+(lever.height-knob.height)*(full?.94:.3);
    if(width===390){
     const c=await ctx.newCDPSession(p);
     const ev=(type,yy)=>c.send('Input.dispatchTouchEvent',{type,touchPoints:yy?[{x,y:yy}]:[]});
     await ev('touchStart',y);await ev('touchMove',end);await ev('touchEnd');
     await c.detach();
    }else{
     await p.mouse.move(x,y);await p.mouse.down();await p.mouse.move(x,end,{steps:6});await p.mouse.up();
    }
   };
   await pull(false);await p.waitForTimeout(375);
   assert.equal(await p.locator('#coins').innerText(),'30');assert(!await spin.isDisabled());
   const started=Date.now();
   await pull(true);await p.waitForTimeout(360);await shot('spin');
   await p.locator('#spin:enabled').waitFor();
   if(width!==320)assert(Date.now()-started>=3700);
   const balance=await p.locator('#coins').innerText();
   assert(['29','30','33','529'].includes(balance));
   await p.locator('#sound').click();assert.equal(await p.locator('#sound').innerText(),'소리 꺼짐');
   await p.locator('#profile').click();
   const me='시범'+width;
   await p.locator('#nick').fill(me);
   await dialog.getByRole('button',{name:'저장',exact:true}).click();
   await p.getByText(me+' (나)',{exact:true}).waitFor();await shot('rank');
   await p.locator('#close').click();
   await dialog.waitFor({state:'detached'});
   await p.locator('.design-nav-item[data-tab=menu]').click();
   assert(!await banner.isVisible());
   await p.getByRole('button',{name:'알파 잭팟',exact:true}).click();
   await p.locator('#spin:enabled').waitFor();
   assert.equal(await p.locator('#coins').innerText(),balance);
   await p.locator('#rank').click();
   await p.getByText(me+' (나)',{exact:true}).waitFor();
   if(width!==390)assert.equal(await dialog.getByText('시범390',{exact:true}).count(),1);
   await p.locator('#rank').click();
   if(width===390){
    await p.route('**/worker-jackpot',r=>r.fulfill({json:{name:me,turn:2,icons:[3,3,3],coins:balance*1+499,peak:balance*1+499,added:500}}));
    const began=Date.now();
    await pull(true);
    await p.getByText('두 개 일치! 마지막 릴은…').waitFor();
    await p.getByText('777 슈퍼 잭팟! · 500코인 · 50,000점').waitFor();
    assert(Date.now()-began>=4900);
    await p.waitForTimeout(905);await shot('win');
    assert(await p.locator('.award.super').isVisible());
    await p.locator('#spin:enabled').waitFor();
    assert(!await p.locator('.award').isVisible());
    assert.equal(await p.locator('#coins').innerText(),String(Number(balance)+499));
    await shot('postwin');
    await p.unroute('**/worker-jackpot');
   }
   await p.keyboard.press('Escape');await dialog.waitFor({state:'detached'});
   await p.locator('.design-nav-item[data-tab=work]').click();
   await banner.waitFor();
   assert.equal(await banner.count(),1);
   await p.evaluate(()=>localStorage.setItem('alpha-design-default-v2','classic'));
   await p.reload();await banner.waitFor();await banner.click();
   await p.locator('#spin:enabled').waitFor();
   await p.locator('#close').click();
   assert.deepEqual(errors,[]);console.log('PASS worker',width);
  }catch(e){await shot('error');console.log(errors);throw e}
  finally{await ctx.close()}
 }
 }finally{await b.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
