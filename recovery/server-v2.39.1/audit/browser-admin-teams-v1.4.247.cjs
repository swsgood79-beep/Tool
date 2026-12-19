const {chromium}=require('playwright'), assert=require('node:assert/strict');
const [origin,name,owner,member,board]=process.argv.slice(2);
const ua='Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 Chrome/131.0 Mobile Safari/537.36 AlphaAdminAndroid/1.0.11';
(async()=>{
 const browser=await chromium.launch({headless:true,executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
  const pages=async(width,colorScheme,value,app=true)=>{
    const ctx=await browser.newContext({viewport:{width,height:840},...(app?{userAgent:ua,isMobile:true,hasTouch:true}:{}),colorScheme});
    await ctx.addCookies([{name,value,url:origin}]);
    const page=await ctx.newPage();
    page.setDefaultTimeout(5500);
    return page;
  };
  const selector='.design-orders-title #team-home-menu';
  const labels=['구매팀 메뉴','생산팀 메뉴','가공팀 메뉴','미입고 현황'];
  const paths=['/purchasing-admin','/','/machining-admin'];
  for(const [width,theme] of [[320,'light'],[390,'dark'],[430,'light'],[800,'dark']]){
    const page=await pages(width,theme,owner);
    await page.goto(origin+'/mobile-admin');
    const nav=page.locator(selector),links=nav.locator('a:visible');
    await nav.waitFor();
    assert.deepEqual(await links.allTextContents(),labels);
    assert.equal(await page.locator('#team-home-menu').count(),1);
    assert.equal(await page.locator('.team-home-settings:visible').count(),0);
    assert.equal(await page.locator('.design-nav-item:visible').count(),5);
    const boxes=await links.evaluateAll(els=>els.map(el=>el.getBoundingClientRect().toJSON()));
    assert(boxes.every(b=>b.y===boxes[0].y&&b.x>=0&&b.right<=width+1&&b.height>=44));
    assert(boxes[0].bottom<=(await page.locator('.design-orders-title h1').boundingBox()).y);
    assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
    if(width===390||width===320)await page.screenshot({path:'/workspace/work/pending249/admin-'+width+'.png'});
    await page.locator('.design-nav-item[data-tab=calendar]').click();
    await nav.waitFor({state:'hidden'});
    await page.locator('.design-nav-item[data-tab=orders]').click();
    await nav.waitFor();
    if(width===390){
      for(let i=0;i<3;i++){
        const resp=page.waitForResponse(r=>r.request().isNavigationRequest() && new URL(r.url()).pathname===paths[i]);
        await links.nth(i).click();
        assert.equal((await resp).status(),200);
        await page.waitForLoadState('domcontentloaded');
        await page.goto(origin+'/mobile-admin');
        await nav.waitFor();
      }
    }
    console.log('PASS admin teams',width,theme);
    await page.context().close();
  }
  const restricted=await pages(390,'dark',member);
  await restricted.goto(origin+'/mobile-admin');
  await restricted.locator(selector).waitFor();
  assert.deepEqual(await restricted.locator(selector+' a:visible').allTextContents(),['생산팀 메뉴','미입고 현황']);
  for(const path of [paths[0],paths[2]])assert.equal((await restricted.request.get(origin+path)).status(),403);
  const pc=await pages(1220,'light',owner,false);
  await pc.goto(origin+'/');
  await pc.locator('.team-home-toolbar #team-home-menu a').first().waitFor();
  assert.deepEqual(await pc.locator('.team-home-toolbar #team-home-menu a:visible').allTextContents(),labels);
  await pc.goto(origin+'/work/'+board+'?entry=skip');
  assert.equal(await pc.locator('#team-home-menu').count(),0);
  const worker=await pages(390,'dark',owner);
  await worker.goto(origin+'/native-admin/view?mode=worker');
  assert.equal(await worker.locator('#team-home-menu').count(),0);
  console.log('PASS permission filtering, original PC and worker navigation');
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exit(1)});
