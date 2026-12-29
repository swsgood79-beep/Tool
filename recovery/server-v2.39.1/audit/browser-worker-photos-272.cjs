const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [base,raw]=process.argv.slice(2),cfg=JSON.parse(raw);
const photo={name:'test.png',mimeType:'image/png',buffer:Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAFElEQVR4nGPUqDjBgA0wYRUdtBIAHOcBeDC+JtEAAAAASUVORK5CYII=','base64')};

;(async()=>{
 const b=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 let id=9100;
 for(const width of [390,320,1100]){
  id++;
  const settings={viewport:{width,height:900},colorScheme:width===320?'dark':'light',hasTouch:width<500,isMobile:width<500};
  const ctx=await b.newContext(settings);

  const p=await ctx.newPage(),errors=[];
  for(const page of [p]){page.setDefaultTimeout(10000);page.on('pageerror',e=>errors.push(e.message))}
  const shot=async name=>{if(process.env.FILE_SHOTS)await p.screenshot({path:process.env.FILE_SHOTS+'/'+name+width+'.png',fullPage:false})};
  try{
   await p.goto(base+'/work/'+cfg.board+'?entry=skip');
   const link=p.locator('.work-list [data-project="'+id+'"] .worker-early-link');
   await link.scrollIntoViewIfNeeded();if(width===390)await shot('orders');
   await link.click();
   await p.waitForURL('**/shipping-early/'+id);
   assert.equal(await p.locator('#shipment-attachment-form').count(),0);
   assert.equal(await p.locator('script[src],link[rel=stylesheet]').count(),2);
   assert(await p.locator('#shipment-album').count()===1);
   await p.locator('#shipment-album').setInputFiles(photo);
   await p.locator('#shipment-photo-preview img').waitFor();
   await p.locator('#shipment-finish').click();
   await p.waitForURL('**?saved=1');
   await p.reload();
   const image=p.locator('[data-shipment-photo-group="shipping"] img');
   assert.equal(await image.count(),1);
   await image.scrollIntoViewIfNeeded();
   await image.evaluate(img=>img.decode());
   assert(await image.evaluate(img=>img.naturalWidth>0));
   assert(await p.evaluate(()=>document.querySelector('#shipment-photo-form').getBoundingClientRect().top<document.querySelector('[data-shipment-photo-group]').getBoundingClientRect().top));
   assert(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
   if(width===390)await shot('saved');
   const res=await ctx.request.post(base+'/__approve?id='+id);
   assert.equal(res.status(),200);
   const record=(await res.json()).id;
   await p.goto(base+'/shipping-records/'+cfg.board+'/'+record);
   assert((await p.locator('.shipment-state').innerText()).includes('완료 · 보관'));
   assert.equal(await p.locator('[data-shipment-photo-group=shipping] img').count(),1);
   const list=base+'/shipping-records/'+cfg.board;
   await p.goto(list+'?pending=1');
   assert.equal(await p.locator('.shipment-row').count(),0);
   assert.equal(await p.locator('a[aria-current=page]').filter({hasText:'출하사진 필요'}).locator('b').innerText(),'0');
   await p.goto(list);
   assert.equal(await p.locator('.shipment-row').count(),id-9100);
   assert.equal(await p.locator('a[aria-current=page]').filter({hasText:'보관 완료'}).locator('b').innerText(),String(id-9100));
   const saved=p.locator('.shipment-row[href$="/'+record+'"]');
   assert.equal(await saved.count(),1);
   await saved.locator('img').evaluate(el=>el.decode());
   assert((await saved.innerText()).includes('사진 1장'));
   if(width!==320)await shot('auto');
   assert.deepEqual(errors,[]);
   console.log('PASS worker photos',width);
  }catch(e){await shot('error');console.log(errors);throw e}
  finally{await ctx.close()}
 }
 }finally{await b.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
