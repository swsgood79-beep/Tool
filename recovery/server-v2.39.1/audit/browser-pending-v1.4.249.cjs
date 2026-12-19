const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [origin,name,owner,member]=process.argv.slice(2);
(async()=>{
 const b=await chromium.launch({headless:true,executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 for(const [width,value,native] of [[390,owner,true],[320,member,true],[390,member,false],[1000,owner,false]]){
  const ctx=await b.newContext({viewport:{width,height:830},...(native?{userAgent:'Mozilla/5.0 (Linux; Android 14) Mobile AlphaAdminAndroid/1.0.11',isMobile:true,hasTouch:true}:{})});
  await ctx.addCookies([{name,value,url:origin}]);
  const p=await ctx.newPage();
  p.setDefaultTimeout(4500);
  p.on('pageerror',e=>console.log('error',e.message));
  await p.goto(origin+'/mobile-admin');
  const link=p.locator('a[href="/pending-orders"]:visible').first();
  await p.screenshot({path:'/workspace/work/pending249/nav-'+width+'-'+native+'.png'});
  await link.click();
  await p.getByText('미입고 54건',{exact:true}).waitFor();
  assert.equal(await p.locator('article').count(),50);
  await p.screenshot({path:'/workspace/work/pending249/list-'+width+'.png'});
  assert(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
  await p.locator('#more').click();
  assert.equal(await p.locator('article').count(),54);
  await p.locator('#late').click();
  assert.equal(await p.locator('article').count(),2);
  await p.selectOption('#vendor','한빛테크');
  assert.equal(await p.locator('article').count(),1);
  await p.fill('#query','시범 ax-000');
  assert.equal(await p.locator('article').count(),1);
  await p.locator('#refresh').click();
  await p.locator('#refresh:enabled').waitFor();
  assert.equal(await p.locator('article').count(),1);
  await p.fill('#query','푸른정밀');
  assert.equal(await p.locator('article').count(),0);
  await p.locator('#clear').click();
  assert.equal(await p.locator('article').count(),50);
  await p.route('**/pending-orders/data',r=>r.fulfill({status:403,body:'denied'}));
  await p.locator('#refresh').click();
  await p.locator('#warning:visible').waitFor();
  assert.equal(await p.locator('article').count(),0);
  console.log('PASS',width,native?'app':'browser',value===owner?'owner':'inspector');
  await ctx.close();
 }
 }finally{await b.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
