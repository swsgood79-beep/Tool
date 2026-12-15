const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [base,profile,password,board,pin,stage]=process.argv.slice(2);
const home='https://swsgood79-beep.github.io/Tool/app/',target='https://pwa-'+stage+'.trycloudflare.com';
async function visit(step) {
 const ctx=await chromium.launchPersistentContext(profile,{executablePath:'/usr/bin/chromium',args:['--no-sandbox','--no-proxy-server','--host-resolver-rules=MAP pwa-'+stage+'.trycloudflare.com '+new URL(base).host+', MAP swsgood79-beep.github.io '+new URL(base).host+', MAP * ~NOTFOUND','--ignore-certificate-errors-spki-list='+pin],viewport:{width:390,height:790},isMobile:true,serviceWorkers:'allow'});
 try {
  await ctx.grantPermissions(['local-network-access'],{origin:new URL(home).origin});
  const page=await ctx.newPage();for(const old of ctx.pages())if(old!==page) await old.close();await page.bringToFront();page.setDefaultTimeout(9000);
  const posts=[];
  page.on('console',msg=>{if(msg.type()==='error' && !msg.text().startsWith('Failed to load resource:'))console.error(msg.text().replaceAll(board,'<board>'))});
  page.on('pageerror',e=>console.error(e.message));
  page.on('response',r=>{if(r.status()>=400)console.error(r.status(),new URL(r.url()).pathname.replaceAll(board,'<board>'))});
  await ctx.route('**/*',async route=>{
   const req=route.request(),url=new URL(req.url());
   if(url.origin===new URL(home).origin)return route.continue();
   if(['api.github.com','raw.githubusercontent.com'].includes(url.host)){
     const json=url.host==='api.github.com'?[{sha:'a'.repeat(40)}]:{application:'wanryotalk',version:1,online:true,endpoint:target};
     return route.fulfill({json,headers:{'Access-Control-Allow-Origin':'*'}});
   }
   if(url.origin!==target)return route.abort();
   if(req.method()==='POST')posts.push(url.pathname);
   return route.continue();
  });
  if(step===3){
    await page.goto(target+'/work/'+board+'?entry=skip');
    await page.waitForTimeout(650);
    await page.locator('a.worker-login-button:visible').first().click();
  }else{
  await page.goto(home+(step===1?'#k='+board:''));
  const entry=page.frameLocator('#workspace').locator('.design-header .worker-login-button').first();
  await entry.waitFor();
  await page.waitForFunction(()=>!!navigator.serviceWorker.controller);
  assert(await page.evaluate(async()=> (await caches.keys()).includes('alpha-worker-app-v1.4.243')));
  if(step!==1){
    assert(await page.evaluate(board=>new Promise((resolve,reject)=>{
      const db=indexedDB.open('alpha-machining-keys-v1');
      db.onerror=reject;
      db.onsuccess=()=>{
        const req=db.result.transaction('devices').objectStore('devices').get(board);
        req.onsuccess=()=>{db.result.close();resolve(req.result?.key?.extractable===false && req.result.key.type==='private')};
        req.onerror=reject;
      };
    }),board));
  }
  assert.equal(await entry.getAttribute('target'),'_top');
  await page.locator('#update').waitFor({state:'hidden'});await page.waitForTimeout(400);await page.bringToFront();await entry.click();
  }
  try{
    if(step===5){
      await page.locator('#update').filter({hasText:'등록한 회사 PC와 인증 정보가 다릅니다'}).waitFor();
      assert(!posts.includes('/machining-device/open')&&!posts.includes('/login'));
      console.log('PASS 5 different PC key rejected before signing');
      return;
    }
    if(step===1||step===4){
      await page.locator('[name=username]').waitFor();
      assert.equal(page.url(),target+'/machining-device/open');
      if(step===1){
        await page.locator('[name=username]').fill('mach242');
        await page.locator('[name=password]').fill(password);
        await page.locator('form button.primary').click();
        await page.waitForURL(target+'/machining');
      }
    }else{
      await page.waitForURL(target+'/machining');
      assert(!posts.includes('/login'));
      if(step===3){
        await page.locator('#open-menu').click();
        await page.locator('#machining-menu button').filter({hasText:'로그아웃'}).click();
        await page.waitForURL(target+'/login*');
      }
    }
    assert.equal(posts.filter(p=>p==='/machining-device/open').length,1);
    assert.equal(posts.filter(p=>p==='/machining-device/challenge').length,1);
    console.log('PASS',step,['','first password enrollment','new PC hostname and profile restart, no password','browser QR via stable home on third hostname, no password, then logout','fourth hostname requires password again'][step]);
  }catch(e){
    console.error(posts,new URL(page.url()).pathname.replaceAll(board,'<board>'),(await page.locator('body').innerText()).slice(0,170).replaceAll(board,'<board>'));throw e;
  }
 }finally{await pageClose(ctx)}
}
async function pageClose(ctx){for(const p of ctx.pages())await p.close();await ctx.close()}
visit(Number(stage)).catch(error=>{console.error(error);process.exit(1)});
