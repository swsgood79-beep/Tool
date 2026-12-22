const {chromium}=require('playwright'),assert=require('node:assert/strict');
const url=process.argv[2];
const buffer=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAFElEQVR4nGPUqDjBgA0wYRUdtBIAHOcBeDC+JtEAAAAASUVORK5CYII=','base64');
const file=name=>({name,mimeType:'image/png',buffer});
const bad={...file('bad.png'),buffer:buffer.subarray(0,9)};
const invalid={...file('test.heic'),mimeType:'image/heic'};
(async()=>{
 const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try{
 const p=await browser.newPage({isMobile:true,hasTouch:true,viewport:{width:390,height:840},userAgent:'Mozilla/5.0 (Linux; Android 14) Chrome/131 Mobile Safari/537.36'});
 p.setDefaultTimeout(10000);
 const errors=[],posts=[];p.on('pageerror',e=>errors.push(e.message));
 p.on('request',r=>{if(r.method()==='POST'&&/\/(save|add-photos)$/.test(r.url()))posts.push(r.url().split('/').at(-1))});
 await p.addInitScript(()=>{
  const encode=HTMLCanvasElement.prototype.toBlob;
  window.encoding=window.maxEncoding=window.encoded=0;
  HTMLCanvasElement.prototype.toBlob=function(callback,...args){
   window.maxEncoding=Math.max(window.maxEncoding,++window.encoding);
   encode.call(this,b=>setTimeout(()=>{window.encoding--;window.encoded++;callback(b)},15),...args)
  };
  const send=window.fetch;
  window.sent=[];
  window.fetch=(url,opts)=>{
   if(opts?.body instanceof FormData)window.sent.push(opts.body.getAll('photos').map(f=>[f.name,f.type]));
   return send(url,opts)
  };
 });
 await p.goto(url);
 const album=p.locator('#shipment-album'),finish=p.locator('#shipment-finish');
 const ready=p.locator('.shipment-preview-item[data-state=ready]'),failed=p.locator('.shipment-preview-item[data-state=failed]');
 const settle=()=>p.waitForFunction(()=>!document.querySelector('.shipment-preview-item:is([data-state=processing],[data-state=queued])'));
 const replace=async(file)=>{
  const [dialog]=await Promise.all([p.waitForEvent('filechooser'),failed.locator('.primary').first().click()]);
  assert.equal(dialog.isMultiple(),false);await dialog.setFiles(file);await settle()
 };
 await album.setInputFiles([file('first.png'),bad,file('third.png')]);
 await settle();assert.equal(await ready.count(),2);assert.equal(await failed.count(),1);
 assert.equal(await finish.isDisabled(),true);assert.equal(posts.length,0);
 assert.equal(await p.locator('.shipment-preview-item img').evaluateAll(imgs=>imgs.every(i=>i.naturalWidth>0&&i.src.startsWith('data:image/jpeg'))),true);
 await p.evaluate(()=>window.kept=[...document.querySelectorAll('.shipment-preview-item img')]);
 if(process.env.SHIPPING_SHOT)await p.locator('#shipment-photo-form').screenshot({path:process.env.SHIPPING_SHOT});
 await replace(invalid);assert.match(await failed.innerText(),/HEIC/);
 await replace(file('second.png'));
 assert.equal(await ready.count(),3);assert.equal(await p.evaluate(()=>window.encoded),3);
 assert.equal(await p.evaluate(()=>window.kept.every(n=>n.isConnected)),true);
 // A failed network send must keep the already compressed blobs.
 await p.route('**/save',route=>route.fulfill({status:400,body:'temporary'}),{times:1});
 await finish.click();await p.locator('#shipment-photo-error').waitFor({state:'visible'});
 assert.equal(await p.evaluate(()=>window.encoded),3);
 assert.deepEqual(await p.evaluate(()=>window.sent[0]),['first.jpg','second.jpg','third.jpg'].map(x=>[x,'image/jpeg']));
 await finish.click();await p.waitForURL('**saved=1');
 assert.equal(await p.locator('.shipment-gallery figure').count(),3);
 console.log('PASS initial, broken input, replacement, retained previews, order and retry');
 await p.locator('#shipment-add-open').click();
 await album.setInputFiles(Array.from({length:47},(_,i)=>file('p'+i+'.png')));
 await album.setInputFiles(file('over.png'));await p.locator('#shipment-photo-error').waitFor({state:'visible'});
 await settle();assert.equal(await ready.count(),47);
 assert.equal(await p.evaluate(()=>window.maxEncoding),1);
 assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),true);
 await p.locator('#shipment-add-cancel').click();
 await p.locator('#shipment-add-open').click();
 await album.setInputFiles([bad,file('abandoned.png')]);
 await p.locator('#shipment-add-cancel').click();
 await p.locator('#shipment-add-open').click();
 await album.setInputFiles([invalid,file('last.png')]);await settle();
 assert.equal(await failed.count(),1);assert.equal(await ready.count(),1);
 await failed.locator('.quiet').click();await finish.click();await p.waitForURL('**photos_added=1');
 assert.equal(await p.locator('.shipment-gallery figure').count(),4);
 assert.deepEqual(errors,[]);assert.deepEqual(posts,['save','save','add-photos']);
 console.log('PASS 50 photo boundary, sequential encoding, cancel, failed photo deletion and append');
 }finally{await browser.close()}
})().catch(e=>{console.error(e);process.exitCode=1})
