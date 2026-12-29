const {chromium}=require('playwright'),assert=require('node:assert/strict');
const [base,raw]=process.argv.slice(2),cfg=JSON.parse(raw);
const photo={name:'test.png',mimeType:'image/png',buffer:Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAFElEQVR4nGPUqDjBgA0wYRUdtBIAHOcBeDC+JtEAAAAASUVORK5CYII=','base64')};
const files=['축 설정.prm2','설치 확인서.txt'].map(name=>({name,mimeType:'application/octet-stream',buffer:Buffer.from(name+' sample')}))
;(async()=>{
 const b=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 let id=9100;
 for(const width of [390,320,1100]){
  id++;
  const settings={viewport:{width,height:900},colorScheme:width===320?'dark':'light',hasTouch:width<500,isMobile:width<500};
  const ctx=await b.newContext(settings),worker=await b.newContext(settings);
  await ctx.addCookies([{...cfg.cookie,url:base}]);
  const p=await ctx.newPage(),wp=await worker.newPage(),errors=[];
  for(const page of [p,wp]){page.setDefaultTimeout(10000);page.on('pageerror',e=>errors.push(e.message))}
  const shot=async name=>{if(process.env.FILE_SHOTS)await p.screenshot({path:process.env.FILE_SHOTS+'/'+name+width+'.png',fullPage:false})};
  const rows='#shipment-attachment-list [data-attachment-row]';
  async function verify(page,n){
   assert.equal(await page.locator(rows).count(),n);
   for(const file of files.slice(0,n)){
    const row=page.locator(rows).filter({hasText:file.name});
    const res=await page.request.get(await row.locator('a').evaluate(a=>a.href));
    assert.equal(res.status(),200);assert.deepEqual(await res.body(),file.buffer);
   }
  }
  try{
   await p.goto(base+'/');
   await p.locator('.admin-project[data-project="'+id+'"] .shipping-photo-early-button').click();
   const chooser=p.locator('#shipment-attachment-form input[type=file]');
   await chooser.setInputFiles(files[0]);await p.locator('#shipment-attachment-save').click();
   await p.getByText('파일을 저장했습니다.',{exact:true}).waitFor();
   await p.reload();await verify(p,1);
   await chooser.setInputFiles(files[1]);
   await p.locator('#shipment-album').setInputFiles(photo);
   await p.locator('#shipment-photo-preview img').waitFor();
   await p.locator('#shipment-finish').click();
   await p.waitForURL('**?saved=1');await verify(p,2);
   assert(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
   await shot('early');
   const res=await ctx.request.post(base+'/__approve?id='+id);
   assert.equal(res.status(),200);
   const record=(await res.json()).id;
   await p.reload();await verify(p,2);
   await wp.goto(base+'/shipping-records/'+cfg.board+'/'+record);
   await verify(wp,2);
   assert((await wp.locator('.shipment-state').innerText()).includes('완료 · 보관'));
   assert.equal(await wp.locator('[data-shipment-photo-group=shipping] img').count(),1);
   await wp.reload();
   await verify(wp,2);assert.deepEqual(errors,[]);
   if(process.env.FILE_SHOTS)await wp.locator('#shipment-attachment-list').screenshot({path:process.env.FILE_SHOTS+'/archived'+width+'.png'});
   console.log('PASS early files',width);
  }catch(e){await shot('error');console.log(errors);throw e}
  finally{await ctx.close();await worker.close()}
 }
 }finally{await b.close()}
})().catch(e=>{console.error(e);process.exitCode=1});
