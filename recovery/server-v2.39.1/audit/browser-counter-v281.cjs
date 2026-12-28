const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [origin,raw]=process.argv.slice(2),cfg=JSON.parse(raw);
(async()=>{
for(const gpu of [true,false]){
 const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox',...(gpu?['--use-angle=swiftshader','--enable-unsafe-swiftshader']:['--disable-webgl'])]});
 try{
 for(const [width,admin] of (gpu?[[390,false],[1140,true],[360,true]]:[[320,false]])){
 const native=admin&&width<500;
 const context=await browser.newContext({viewport:{width,height:840},isMobile:width<500,hasTouch:width<500,...(native?{userAgent:'Mozilla/5.0 (Linux; Android 14) Chrome/131 Mobile Safari/537.36 AlphaAdminAndroid/1.0.12'}:{})});
 if(admin)await context.addCookies([{...cfg.cookie,url:origin}]);
 const page=await context.newPage(),errors=[];
 page.on('pageerror',e=>{console.error(e.message);errors.push(e.message)});
 page.on('requestfailed',req=>{
  const url=new URL(req.url());
  if(url.origin===origin && req.failure().errorText!=='net::ERR_ABORTED'){
   console.log(req.resourceType(),url.pathname.split('/')[1],req.failure().errorText);
   if(/parts-counter|orbit-r128|three-r128|work-tools/.test(url.pathname))errors.push('counter resource');
  }
 });
 page.setDefaultTimeout(8500);
 await page.goto(origin+(admin?'/?design-tab=menu':'/work/'+cfg.board+'?entry=skip&design-tab=menu'));
 const link=page.locator('.design-menu a[href^="/parts-counter"]');
 await link.waitFor();
 assert.match(await link.locator('xpath=ancestor::section[1]').innerText(),/벨트텐션값 확인 프로그램/);
 await link.click();
 await page.locator('#count').waitFor();
 const check=async n=>assert.equal(await page.textContent('#count'),n.toLocaleString('ko-KR'));
 await check(167);
 assert(await page.locator('#currentBin').innerText().then(t=>t.includes('210 × 350 mm')));
 assert.equal(await page.locator('header nav a').first().getAttribute('href'),admin?(native?'/mobile-admin?design-tab=menu':'/?design-tab=menu'):'/work/'+cfg.board+'?entry=skip&design-tab=menu');
 if(gpu)await page.waitForSelector('#canvas-wrapper canvas');
 else await page.getByText(/3D를 표시할 수/).waitFor();
 await page.waitForTimeout(350);
 assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
 const guide=page.locator('#measure');
 const visibleField=async id=>{
  assert.equal(await guide.locator('.active').getAttribute('data-field'),id);
  assert.equal(await page.evaluate(()=>document.activeElement.id),id);
 };
 const snap=async(name)=>{
  if(!process.env.COUNT_SCREEN||width!==390)return;
  await page.evaluate(()=>window.scrollTo(0,document.querySelector('.bin-link').getBoundingClientRect().top+scrollY-document.querySelector('.result').offsetHeight-15));
  await page.waitForTimeout(150);
  await page.screenshot({path:process.env.COUNT_SCREEN+'/'+name+'.jpg',quality:88});
 };
 for(const [index,id,file] of [[0,'d2','ring'],[1,'d3','block'],[1,'d4','frame'],[2,'d3','bolt'],[3,'d1','nut']]){
  await page.click('[data-index="'+index+'"]');
  if(file==='frame')await page.fill('#d4','3');
  assert.equal(await guide.locator('[data-field]').count(),[3,4,4,3][index]);
  for(const input of await page.locator('#dims input').all()){
   await input.focus();await visibleField(await input.getAttribute('id'));
  }
  await guide.evaluate(el=>el.scrollIntoView({block:'center'}));
  await guide.locator('[data-field="'+id+'"] text').click();
  await visibleField(id);
  if(file==='frame')assert.match(await guide.innerText().catch(()=>'' )||await guide.textContent(),/벽 두께/);
  await snap(file);
 }
 await page.click('#reset');await check(167);
 await page.fill('#fill','55');await check(152);
 await page.fill('#fill','65');await check(181);
 await page.fill('#fill','60');await page.click('[data-pct="50"]');await check(139);
 await page.click('[data-pct="60"]');await page.click('[data-dist=mound]');await check(142);
 await page.click('[data-dist=tilt]');await check(133);
 await page.click('[data-dist=flat]');await page.click('[data-unit=cm]');await check(167);
 assert.equal(await page.inputValue('#d3'),'1.85');
 await page.fill('#d2','4');await check('—');await page.fill('#d2','1.9');await check(167);
 await page.click('[data-unit=mm]');await page.selectOption('#bin','2');
 await page.click('[data-index="1"]');await page.fill('#d1','30');await page.fill('#d2','10');await page.fill('#d3','10');
 await check(465);
 await page.click('summary');await page.fill('#known','400');await page.click('#apply');await check(400);
 await page.fill('#fill','90');await check(600);
 await page.fill('#d4','1');assert(await page.isEnabled('#packing'));
 await page.fill('#d4','8');await check('—');
 await page.click('[data-index="2"]');assert(await page.isVisible('#d4'));
 await page.waitForTimeout(250);await page.click('[data-index="3"]');assert(!await page.isVisible('#d4'));
 await page.waitForTimeout(250);await page.fill('#fill','0');await check(0);
 await page.fill('#fill','140');await check('—');
 await page.fill('#fill','100');await page.reload();await check(167);
 assert.equal(await page.inputValue('#fill'),'60');
 assert.equal(await page.inputValue('#known'),'');
 assert.deepEqual(errors,[]);
 console.log('PASS',width,admin?'admin':'worker',gpu?'3D':'fallback');
 await context.close();
 }
 }finally{await browser.close()}
}
})().catch(e=>{console.error(e);process.exitCode=1});
