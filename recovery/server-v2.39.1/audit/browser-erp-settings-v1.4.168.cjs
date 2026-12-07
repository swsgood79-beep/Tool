const {chromium}=require('playwright');
const fs=require('fs');const assert=require('assert');
(async()=>{const base=process.argv[2],cfg=JSON.parse(process.argv[3]);const browser=await chromium.launch({executablePath:'/usr/bin/chromium',headless:true,args:['--no-sandbox']});const results=[];
for(const width of [390,1100])for(const colorScheme of ['light','dark']){
 const context=await browser.newContext({viewport:{width,height:950},colorScheme});await context.addCookies([{...cfg.admin,url:base}]);const page=await context.newPage();const errors=[];page.on('pageerror',e=>errors.push(e.message));
 await page.goto(base+'/machining-admin');await page.waitForSelector('#machining-orders');assert.equal(await page.locator('#erp-db-sync-form').count(),0);
 await page.screenshot({path:`audit/erp-machining-${width}-${colorScheme}-v1.4.168.png`,fullPage:true});
 await page.goto(base+'/machining-admin/erp-settings');await page.waitForFunction(()=>document.querySelector('#erp-db-sync-form input[name=from]').value!=='');await page.waitForTimeout(300);
 assert.equal(await page.locator('#erp-db-check-form').count(),1);assert.equal(await page.locator('#machining-orders').count(),0);assert.equal(await page.locator('script[src="/machining-v1.4.119.js"]').count(),0);
 assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
 await page.screenshot({path:`audit/erp-settings-${width}-${colorScheme}-v1.4.168.png`,fullPage:true});
 await page.getByRole('link',{name:'가공 작업 관리 →'}).click();await page.waitForSelector('#machining-orders');
 await page.goto(base+'/');await page.waitForSelector('.design-menu-links a[href="/machining-admin/erp-settings"]',{state:'attached'});assert.equal(errors.length,0,errors.join('\n'));results.push({width,colorScheme,result:'pass'});await context.close();
}await browser.close();fs.writeFileSync('audit/browser-erp-settings-v1.4.168.json',JSON.stringify({synthetic:true,live_erp:'not_contacted',results},null,2));console.log('ERP168 Chromium settings/machining separation + owner menu: pass')})().catch(e=>{console.error(e);process.exit(1)});
