const {chromium}=require('playwright'),assert=require('assert/strict'),fs=require('fs');
(async()=>{const[origin,raw]=process.argv.slice(2),cfg=JSON.parse(raw),browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']}),results=[],errors=[];
try{for(const width of [390,1100])for(const [system,manual,expected] of [['dark','system','dark'],['light','dark','dark'],['dark','light','light'],['light','system','light']]){
 const ctx=await browser.newContext({viewport:{width,height:1000},colorScheme:system});await ctx.addCookies([{...cfg.cookie,url:origin}]);const page=await ctx.newPage();page.on('pageerror',e=>errors.push(e.message));
 for(const role of ['worker','admin']){
  await page.goto(origin+(role==='admin'?'/shipping-archive-admin':'/shipping-records/'+cfg.board)+'/'+cfg.record);
  await page.evaluate(theme=>document.documentElement.setAttribute('data-alpha-theme',theme),manual);
  assert.equal(await page.locator('.shipment-receipts tbody tr').count(),3);
  const colors=await page.locator('.shipment-receipts').evaluate(box=>{
   const color=s=>(s.match(/[\d.]+/g)||[]).slice(0,3).map(Number),lum=c=>c.map(n=>{n/=255;return n<=.04045?n/12.92:((n+.055)/1.055)**2.4}).reduce((s,n,i)=>s+n*[.2126,.7152,.0722][i],0);
   return [...box.querySelectorAll('th,td')].map(cell=>{const s=getComputedStyle(cell),bg=color(s.backgroundColor),fg=color(s.color),a=lum(bg),b=lum(fg);return {background:s.backgroundColor,foreground:s.color,contrast:(Math.max(a,b)+.05)/(Math.min(a,b)+.05),luminance:a}})
  });assert(colors.every(c=>c.contrast>=4.5),JSON.stringify(colors));assert(colors.every(c=>expected==='dark'?c.luminance<.15:c.luminance>.7));
  assert.equal(await page.locator('.shipment-receipts td').nth(6).innerText(),'TEST-MOTOR-02');
  if(role==='worker'&&manual==='system')await page.locator('.shipment-materials').screenshot({path:`audit/shipment-materials-${width}-${expected}-v1.4.157.png`});
  results.push({width,role,system,manual,effective:expected,minimum_contrast:Math.min(...colors.map(c=>c.contrast)),result:'pass'});
 }await ctx.close()
}assert.deepEqual(errors,[]);fs.writeFileSync('audit/browser-shipping-materials-v1.4.157.json',JSON.stringify({results,fixtures:'Synthetic rows and existing local Go server; no ERP/network data used'},null,2)+'\n');console.log('Shipment material contrast checks passed',results.length)}finally{await browser.close()}})().catch(e=>{console.error(e);process.exit(1)});
