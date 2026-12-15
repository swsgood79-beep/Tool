const {chromium}=require('playwright'),assert=require('node:assert/strict'),fs=require('node:fs'),path=require('node:path');
const [base,profile,password,board,pin]=process.argv.slice(2);
const home='https://swsgood79-beep.github.io/Tool/app/',target='https://pwa-fixture.trycloudflare.com';
async function visit(step) {
 const ctx=await chromium.launchPersistentContext(profile,{executablePath:'/usr/bin/chromium',args:['--no-sandbox','--no-proxy-server','--host-resolver-rules=MAP pwa-fixture.trycloudflare.com '+new URL(base).host,'--ignore-certificate-errors-spki-list='+pin],viewport:{width:390,height:790},isMobile:true,serviceWorkers:'block'});
 try {
  await ctx.grantPermissions(['local-network-access'],{origin:new URL(home).origin});
  const page=await ctx.newPage();for(const old of ctx.pages())if(old!==page) await old.close();await page.bringToFront();page.setDefaultTimeout(9000);
  const posts=[];
  await ctx.route('**/*',async route=>{
   const req=route.request(),url=new URL(req.url());
   if(url.href.startsWith(home)){
    const file=path.basename(url.pathname.endsWith('/')?'index.html':url.pathname);
    const filePath=path.join(__dirname,'../worker-pwa-v1.4.101',file);
    if(!fs.existsSync(filePath))return route.abort();
    return route.fulfill({body:fs.readFileSync(filePath),contentType:({'html':'text/html','js':'application/javascript','css':'text/css','webmanifest':'application/manifest+json'})[file.split('.').pop()]||'application/octet-stream'});
   }
   if(['api.github.com','raw.githubusercontent.com'].includes(url.host)){
     const json=url.host==='api.github.com'?[{sha:'a'.repeat(40)}]:{application:'wanryotalk',version:1,online:true,endpoint:target};
     return route.fulfill({json,headers:{'Access-Control-Allow-Origin':'*'}});
   }
   if(url.origin!==target)return route.abort();
   if(req.method()==='POST')posts.push(url.pathname);
   return route.continue();
  });
  await page.goto(home+(step===1?'#k='+board:''));
  const entry=page.frameLocator('#workspace').locator('.design-header .worker-login-button').first();
  await entry.waitFor();
  assert.equal(await entry.getAttribute('target'),'_top');
  await page.locator('#update').waitFor({state:'hidden'});await page.waitForTimeout(400);await page.bringToFront();await entry.click();
  if(step===1){
    await page.locator('[name=username]').fill('mach242');
    await page.locator('[name=password]').fill(password);
    await page.locator('form button.primary').click();
    await page.waitForURL(target+'/machining');
  }else if(step===2){
    await page.waitForURL(target+'/machining');
    assert(!posts.includes('/login'));
    await page.locator('#open-menu').click();
    await page.locator('#machining-menu button').filter({hasText:'로그아웃'}).click();
    await page.waitForURL(target+'/login*');
  }else await page.locator('[name=username]').waitFor();
 }finally{await ctx.close()}
}
(async()=>{for(let step=1;step<=3;step++)await visit(step);console.log('PASS worker PWA shell, cross-site frame to top-level login, Chromium restart without QR or password, manual logout; simulated HTTPS and endpoint, service worker disabled')})().catch(error=>{console.error(error);process.exit(1)});
