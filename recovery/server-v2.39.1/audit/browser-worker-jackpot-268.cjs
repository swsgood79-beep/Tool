const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [base,path]=process.argv.slice(2);
(async()=>{
 const b=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 for(const width of [390,320,1080]){
  const ctx=await b.newContext({viewport:{width,height:width===320?650:850},isMobile:width<500,hasTouch:width<500,reducedMotion:width===320?'reduce':'no-preference'});
  const p=await ctx.newPage();p.setDefaultTimeout(4500);
  const errors=[];p.on('pageerror',e=>errors.push(e.message));
  const shot=async name=>{if(process.env.GAME_SHOTS)await p.screenshot({path:process.env.GAME_SHOTS+'/'+name+width+'.png'})};
  try{
   await p.goto(base+path+'?entry=skip');
   await p.locator('.design-nav-item[data-tab=menu]').click();
   const open=p.getByRole('button',{name:'알파 잭팟',exact:true});
   await open.scrollIntoViewIfNeeded();await shot('menu');await open.click();
   const spin=p.locator('#spin');
   await p.getByText('무료 코인 30개로 시작하세요!').waitFor();
   await p.waitForTimeout(250);await shot('game');
   const dialog=p.getByRole('dialog',{name:'알파 잭팟'});
   assert(await dialog.evaluate(d=>d.scrollWidth<=d.clientWidth+1));
   await spin.click();await p.waitForTimeout(360);await shot('spin');
   await p.locator('#spin:enabled').waitFor();
   const balance=await p.locator('#coins').innerText();
   assert(['29','30','33','39'].includes(balance));
   await p.locator('#sound').click();assert.equal(await p.locator('#sound').innerText(),'소리 꺼짐');
   await p.locator('#profile').click();
   const me='시범'+width;
   await p.locator('#nick').fill(me);
   await dialog.getByRole('button',{name:'저장',exact:true}).click();
   await p.getByText(me+' (나)',{exact:true}).waitFor();await shot('rank');
   await p.locator('#close').click();
   await dialog.waitFor({state:'detached'});
   await open.click();await p.locator('#spin:enabled').waitFor();
   assert.equal(await p.locator('#coins').innerText(),balance);
   await p.locator('#rank').click();
   await p.getByText(me+' (나)',{exact:true}).waitFor();
   if(width!==390)assert.equal(await dialog.getByText('시범390',{exact:true}).count(),1);
   await p.locator('#rank').click();
   if(width===390){
    await p.route('**/worker-jackpot',r=>r.fulfill({json:{name:me,turn:2,icons:[3,3,3],coins:balance*1+9,peak:balance*1+9,added:10}}));
    await spin.click();
    await p.getByText('777 슈퍼 잭팟!  +10개').waitFor();
    await p.waitForTimeout(335);await shot('win');
    await p.unroute('**/worker-jackpot');
   }
   await p.keyboard.press('Escape');await dialog.waitFor({state:'detached'});
   await p.locator('.design-nav-item[data-tab=work]').click();
   assert.deepEqual(errors,[]);console.log('PASS worker',width);
  }catch(e){await shot('error');console.log(errors);throw e}
  finally{await ctx.close()}
 }
 }finally{await b.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
