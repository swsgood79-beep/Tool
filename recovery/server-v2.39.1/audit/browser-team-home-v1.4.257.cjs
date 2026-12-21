const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [origin,name,owner,...accounts]=process.argv.slice(2);
const output=process.env.TEAM257_SCREENSHOTS;
(async()=>{
 const browser=await chromium.launch({headless:true,executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 for(const [device,width] of [['pc',1140],['phone',360],['app',390]]){
   const ctx=await browser.newContext({viewport:{width,height:840},...(device==='pc'?{}:{isMobile:true,hasTouch:true,userAgent:'Mozilla/5.0 (Linux; Android 14) Mobile'+(device==='app'?' AlphaAdminAndroid/1.0.11':'')})});
   const p=await ctx.newPage();
   p.setDefaultTimeout(4000);
   const menu=p.locator('#team-home-menu');
   const links=menu.locator('a:visible');
   const routes=['/purchasing-admin','/','/machining-admin','/pending-orders'];
   const labels=['구매팀 메뉴','생산팀 메뉴','가공팀 메뉴','미입고 현황'];
   for(const [i,value] of [...accounts,owner].entries()){
     await ctx.addCookies([{name,value,url:origin}]);
     const mask=i===9?7:i===8?6:i;
     const enabled=(_,index)=>index===3||!!(mask&(1<<index));
     const resp=await p.goto(origin+(device==='pc'?'/':'/mobile-admin'));
     assert.equal(resp.status(),200,device+' '+i);
     assert.equal(await menu.count(),1);
     const check=async()=>{
       assert.deepEqual(await links.allTextContents(),labels.filter(enabled),device+' '+i);
       assert.deepEqual(await links.evaluateAll(nodes=>nodes.map(a=>a.getAttribute('href'))),routes.filter(enabled));
       assert(await links.evaluateAll(nodes=>nodes.every(el=>{const b=el.getBoundingClientRect();return b.x>=0&&b.right<=innerWidth+1&&b.top>=0&&b.bottom<innerHeight})),device+' '+i+' clipped');
     };
     await check();
     if(i!==9)assert.equal(await p.locator('.team-home-settings').count(),0);
     if(output&&[2,4,5,8].includes(i))await p.screenshot({path:output+'/'+device+'-'+i+'.png',clip:{x:0,y:0,width,height:320}});
     if(i===2||i===4||i===5){
       for(const [j,route] of routes.entries()){
         if(j===1)continue;
         const result=await p.request.get(origin+route);
         assert.equal(result.status(),enabled(null,j)?200:403,device+' '+i+' '+route);
       }
     }
     if(device==='phone'&&i===2){
       await p.locator('.design-nav-item[data-tab="orders"]').click();
       await check();
     }
     if(device==='app'&&i===4){
       assert.equal((await p.goto(origin+'/')).status(),200);
       await check();
     }
   }
   console.log('PASS',device,'8 grants, legacy, owner');
   await ctx.close();
 }
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
