const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [origin,raw]=process.argv.slice(2),cfg=JSON.parse(raw);
(async()=>{
const names={Part:'센서브라켓',Bin:'A박스'};
let savedPart,savedBin,savedCount,baseline;
for(const gpu of [true,false]){
 const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox',...(gpu?['--use-angle=swiftshader','--enable-unsafe-swiftshader']:['--disable-webgl'])]});
 try{
 for(const [width,admin] of (gpu?[[1140,true],[390,false],[360,true]]:[[320,false]])){
 const native=admin&&width<500;
 const context=await browser.newContext({viewport:{width,height:width===390?950:840},isMobile:width<500,hasTouch:width<500,...(native?{userAgent:'Mozilla/5.0 (Linux; Android 14) Chrome/131 Mobile Safari/537.36 AlphaAdminAndroid/1.0.12'}:{})});
 if(admin)await context.addCookies([{...cfg.cookie,url:origin}]);
 const page=await context.newPage(),errors=[];
 page.on('pageerror',e=>{console.error(e.message);errors.push(e.message)});
 page.on('requestfailed',req=>{
  const url=new URL(req.url());
  if(url.origin===origin && req.failure().errorText!=='net::ERR_ABORTED'){
   if(req.resourceType()!=='media')console.log(req.resourceType(),url.pathname.split('/')[1],req.failure().errorText);
   if(/parts-counter|orbit-r128|three-r128|work-tools/.test(url.pathname))errors.push('counter resource');
  }
 });
 page.setDefaultTimeout(14000);
 await page.goto(origin+(admin?'/?design-tab=menu':'/work/'+cfg.board+'?entry=skip&design-tab=menu'));
 const link=page.locator('.design-menu a[href^="/parts-counter"]');
 await link.waitFor();
 assert.match(await link.locator('xpath=ancestor::section[1]').innerText(),/벨트텐션값 확인 프로그램/);
 await link.click();
 await page.locator('#count').waitFor();
 const check=async n=>assert.equal(await page.textContent('#count'),n.toLocaleString('ko-KR'));
 const rate=async()=>page.textContent('#percent');
 const auto=async()=>assert.equal(await page.textContent('#packMode'),'자동 충전율');
 const noScroll=async()=>assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));
 // Use the rendered count and the numeric value, so an invalid calculation
 // cannot accidentally pass a comparison of two unrelated strings.
 const quantity=async()=>{
  const value=await page.getAttribute('#count','data-n');
  assert.match(value||'',/^[1-9]\d*$/);
  const n=Number(value);assert(Number.isSafeInteger(n));await check(n);
  return n;
 };
 const percent=async()=>{
  const text=await rate();assert.match(text,/^\d+(?:\.\d+)?%$/);
  const n=Number.parseFloat(text);assert(n>0&&n<=100);return n;
 };
 const initial=await quantity(),initialRate=await percent();
 await auto();
 if(!baseline)baseline=[initial,initialRate];
 assert.deepEqual([initial,initialRate],baseline,'same result across sessions and render modes');
 assert.equal(await page.locator('#packing,[data-pct]').count(),0);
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
 await page.click('#reset');await check(initial);
 await page.fill('#fill','55');assert(await quantity()<initial);
 await page.fill('#fill','65');assert(await quantity()>initial);
 await page.fill('#fill','60');await page.click('[data-dist=mound]');const mound=await quantity();assert(mound<initial);
 await page.click('[data-dist=tilt]');assert(await quantity()<mound);
 await page.click('[data-dist=flat]');await page.click('[data-unit=cm]');await check(initial);
 assert.equal(await page.inputValue('#d3'),'1.85');
 assert.equal(await percent(),initialRate);
 await page.fill('#d2','4');await check('—');assert.equal(await rate(),'—');
 await page.fill('#d2','1.9');await check(initial);
 await page.click('[data-unit=mm]');
 for (const [i,key,newValue] of [[0,'d2','0'],[1,'d4','3'],[2,'d3','80'],[3,'d3','14']]){
  await page.click('[data-index="'+i+'"]');
  await auto();
  const base=await quantity(),original=await percent();
  await page.fill('#'+key,newValue);
  const changed=await quantity(),revised=await percent();
  // Holes change the solid fraction even when the outer envelope controls count.
  if(i===0)assert(revised>original);
  if(i===1)assert(revised<original);
  if(i>=2)assert(changed<base);
  if(i===2){
   assert(revised<original);
   if(process.env.COUNT_SCREEN){
    await page.evaluate(()=>scrollTo(0,0));await page.waitForTimeout(240);
    await page.screenshot({path:process.env.COUNT_SCREEN+'/auto-'+width+'.png'});
   }
  }
  await noScroll();
 }
 await page.click('[data-index="1"]');
 const large=Number.parseFloat(await rate());
 await page.selectOption('#bin','2');
 assert(Number.parseFloat(await rate())<large);
 await page.fill('#d1','30');await page.fill('#d2','10');await page.fill('#d3','10');
 const autoAt60=await quantity();await percent();
 await page.click('#cal summary');await page.fill('#known','400');await page.click('#apply');await check(400);
 assert.equal(await page.textContent('#packMode'),'표본 기준');
 await page.fill('#fill','90');await check(600);
 assert.equal(await page.textContent('#full'),'800개');
 await page.click('#release');await auto();const autoAt90=await quantity();assert(Math.abs(autoAt90-1.5*autoAt60)<=1,'straight bin at 1.5x fill');
 await page.fill('#known','600');await page.click('#apply');await check(600);
 await page.fill('#d4','1');await auto();assert.equal(await page.inputValue('#known'),'');
 await page.fill('#d4','8');await check('—');
 await page.click('[data-index="2"]');assert(await page.isVisible('#d4'));
 await page.fill('#d2','18');await check('—');
 await page.waitForTimeout(180);await page.click('[data-index="3"]');assert(!await page.isVisible('#d4'));
 await page.waitForTimeout(180);await page.fill('#fill','0');await check(0);
 assert(await page.isDisabled('#apply'));
 await page.fill('#fill','140');await check('—');
 await page.fill('#fill','100');await page.reload();await check(initial);await auto();
 assert.equal(await page.inputValue('#fill'),'60');
 assert.equal(await page.inputValue('#known'),'');
 // The desktop admin creates both kinds, then updates the part after
 // selecting the bin. Every subsequent context starts without browser storage.
 assert.equal(await page.locator('#favPart,#favBin').count(),2);
 if(!admin){
  assert.equal(await page.locator('#savePart,#saveBin,#favForm,#favCreate,#favUpdate,#favorites[data-csrf]').count(),0);
 }
 if(width===1140){
  const save=async (kind,previous)=>{
   await page.click('#save'+kind);
   assert.equal(await page.inputValue('#favName'),previous?names[kind]:'');
   assert.equal(await page.isVisible('#favUpdate'),Boolean(previous));
   if(!previous)await page.fill('#favName',names[kind]);
   const [response]=await Promise.all([
    page.waitForResponse(r=>new URL(r.url()).pathname==='/parts-counter/favorites'&&r.request().method()==='POST'),
    page.click(previous?'#favUpdate':'#favCreate')
   ]);
   assert.equal(response.status(),200);
   const submitted=JSON.parse(new URLSearchParams(response.request().postData()).get('favorite'));
   const key=kind.toLowerCase();
   assert.deepEqual(Object.keys(submitted).sort(),['name',key,...(previous?['id','revision']:[])].sort());
   assert.equal(submitted.name,names[kind]);
   if(previous){
    assert.equal(submitted.id,previous.id);
    assert.equal(submitted.revision,previous.revision);
   }
   const {favorites,savedId}=await response.json(),entry=favorites.find(f=>f.id===savedId);
   assert(entry);
   assert.equal(entry.name,names[kind]);assert.deepEqual(entry[key],submitted[key]);
   assert.equal(entry.revision,previous?previous.revision+1:1);
   if(previous)assert.equal(savedId,previous.id);
   assert.equal(favorites.filter(f=>f[key]&&f.name===names[kind]).length,1);
   await page.locator('#favForm').waitFor({state:'hidden'});
   assert.equal(await page.inputValue('#fav'+kind),savedId);
   return entry;
  };
  await page.click('[data-index="1"]');
  await page.click('[data-unit=cm]');
  for(const [id,value] of Object.entries({d1:'2',d2:'1.6',d3:'1.2',d4:'0.25'}))await page.fill('#'+id,value);
  const first=await save('Part');
  assert.deepEqual(first.part,{shape:'box',d1:20,d2:16,d3:12,d4:2.5,color:'#3b82f6'});
  for(const [id,value] of Object.entries({wb:'22',lb:'35',wt:'24',lt:'38',H:'19'}))await page.fill('#'+id,value);
  savedBin=await save('Bin');
  assert.deepEqual(savedBin.bin,{wb:220,lb:350,wt:240,lt:380,H:190,isTapered:true});
  assert.equal(await page.inputValue('#favPart'),first.id);
  await page.fill('#d1','2.2');
  savedPart=await save('Part',first);
  assert.equal(savedPart.part.d1,22);
  assert.equal(await page.inputValue('#favBin'),savedBin.id);
  await page.fill('#fill','14');
  savedCount=await quantity();
  await auto();
  await page.click('#reset');
  await check(initial);
  assert.equal(await page.inputValue('#favPart'),'');
  assert.equal(await page.inputValue('#favBin'),'');
 }else{
  assert(savedPart&&savedBin&&savedCount);
  await page.waitForSelector('#favPart:enabled');
  await page.waitForSelector('#favBin:enabled');
  assert.equal(await page.inputValue('#favPart'),'');
  assert.equal(await page.inputValue('#favBin'),'');
  const calibrate=async()=>{
   await page.click('#cal summary');
   await page.fill('#known','123');
   await page.click('#apply');await check(123);
   assert.equal(await page.textContent('#packMode'),'표본 기준');
  };
  const load=async kind=>{
   await page.selectOption('#fav'+kind,{label:names[kind]});
   await auto();await check(0);
   assert.equal(await page.inputValue('#fill'),'0');
   assert.equal(await page.inputValue('#height'),'0');
   assert.equal(await page.inputValue('#known'),'');
   assert.equal(await page.isDisabled('#known'),false);
   assert(await page.isDisabled('#apply'));
   assert.equal(await page.getAttribute('#cal','open'),null);
  };
  await page.evaluate(()=>window.scrollTo(0,0));
  await page.locator('[data-unit=cm]').tap();
  assert.equal(await page.inputValue('#wb'),'21','cm before calibration');
  await calibrate();
  assert.equal(await page.inputValue('#wb'),'21','cm after calibration');
  await load('Part');
  assert.equal(await page.inputValue('#favPart'),savedPart.id);
  assert.equal(await page.inputValue('#wb'),'21');
  assert.equal(await page.inputValue('#d1'),'2.2');
  assert.equal(await page.inputValue('#d4'),'0.25');
  assert.equal(await page.inputValue('#color'),savedPart.part.color);
  await page.fill('#fill','6');await calibrate();await load('Bin');
  assert.equal(await page.inputValue('#favBin'),savedBin.id);
  assert.equal(await page.inputValue('#favPart'),savedPart.id);
  assert.equal(await page.inputValue('#d1'),'2.2');
  assert.equal(await page.inputValue('#wb'),'22');
  assert.equal(await page.inputValue('#H'),'19');
  assert(await page.isChecked('#taper'));
  await page.fill('#fill','14');await check(savedCount);
  await page.click('[data-unit=mm]');await check(savedCount);
  for(const [id,expected] of Object.entries({d1:22,d2:16,d3:12,d4:2.5,wb:220,lb:350,wt:240,lt:380,H:190,fill:140})){
   assert.equal(await page.inputValue('#'+id),String(expected));
  }
  await percent();await noScroll();
  if(admin){
   await page.click('#savePart');
   assert.equal(await page.inputValue('#favName'),names.Part);
   assert(await page.isVisible('#favUpdate'));
   await noScroll();await page.click('#favCancel');await check(savedCount);
  }
  if(width===390&&process.env.COUNT_SCREEN){
   await page.evaluate(()=>{document.activeElement.blur();window.scrollTo(0,0)});
   await page.waitForTimeout(300);
   await check(savedCount);await noScroll();
   assert(await page.locator('#favorites').evaluate(el=>{
    const box=el.getBoundingClientRect();
    return box.top>=document.querySelector('.result').getBoundingClientRect().bottom&&box.bottom<=innerHeight;
   }));
   await page.screenshot({path:process.env.COUNT_SCREEN+'/autofav.png'});
  }
  // Reverse the selection order to catch one side resetting the other.
  await page.click('#reset');await load('Bin');
  await page.fill('#fill','75');await load('Part');
  assert.equal(await page.inputValue('#favBin'),savedBin.id);
  assert.equal(await page.inputValue('#H'),'190');
  await page.fill('#fill','140');await check(savedCount);
 }
 assert.deepEqual(errors,[]);
 console.log('PASS',width,admin?'admin':'worker',gpu?'3D':'fallback');
 await context.close();
 }
 }finally{await browser.close()}
}
})().catch(e=>{console.error(e);process.exitCode=1});
