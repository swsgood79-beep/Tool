const {chromium}=require("playwright");
const assert=require("node:assert/strict");
const [base,profile,password]=process.argv.slice(2);
async function visit(step) {
 const context=await chromium.launchPersistentContext(profile,{executablePath:'/usr/bin/chromium',args:['--no-sandbox'],viewport:{width:390,height:750}});
 try {
   const page=context.pages()[0];
   await page.goto(base+(step===1?'/login':'/mobile-admin'));
   if(step===1){
     await page.locator('[name=username]').fill('mach242');
     await page.locator('[name=password]').fill(password);
     await page.locator('button[type=submit],form button.primary').first().click();
     await page.waitForURL('**/machining');
   } else if(step===2) {
     assert.equal(new URL(page.url()).pathname,'/machining');
     await page.locator('#open-menu').click();
     await page.locator('#machining-menu button').filter({hasText:'로그아웃'}).click();
     await page.waitForURL('**/login*');
   } else assert(new URL(page.url()).pathname.endsWith('/login'));
 } finally {await context.close()}
}
(async()=>{for(let step=1;step<=3;step++) await visit(step);console.log('PASS full Chromium close and reopen with same browser profile, logout survives reopen')})().catch(e=>{console.error(e);process.exit(1)});
