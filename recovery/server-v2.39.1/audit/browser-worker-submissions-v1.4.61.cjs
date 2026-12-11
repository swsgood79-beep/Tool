const{chromium}=require('playwright'),fs=require('fs'),path=require('path'),assert=require('assert/strict');const[origin,board,raw]=process.argv.slice(2),meta=JSON.parse(raw),work=origin+'/work/'+board,base=origin+'/community/'+board,results=[];
const photo=Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAgAAAAICAIAAABLbSncAAAAFElEQVR4nGPUqDjBgA0wYRUdtBIAHOcBeDC+JtEAAAAASUVORK5CYII=','base64');
(async()=>{const browser=await chromium.launch({executablePath:'/usr/bin/chromium',headless:true,args:['--no-sandbox']});try{
async function setup(mobile,scheme,baseline=false,native=false){const ctx=await browser.newContext({viewport:{width:mobile?390:1100,height:1000},isMobile:mobile,hasTouch:mobile,colorScheme:scheme}),p=await ctx.newPage(),dialogs=[],errors=[],requests=[];p.setDefaultNavigationTimeout(15000);p.on('pageerror',e=>errors.push(e.message));p.on('dialog',async d=>{dialogs.push({type:d.type(),message:d.message()});if(d.type()==='confirm')await d.accept();else await d.dismiss()});p.on('request',r=>{if(r.method()==='POST'&&[/complete\//,/combined\//,/note\//,/community\//].some(rx=>rx.test(new URL(r.url()).pathname)))requests.push({url:r.url(),body:r.postData()})});await p.addInitScript(()=>localStorage.setItem('alpha-speech-browser-enabled-v1','off'));if(baseline)await p.route('**/worker-reconnect-v1.4.61.js',r=>r.fulfill({contentType:'text/javascript',body:fs.readFileSync(path.join(__dirname,'../extras/worker-reconnect-v1.4.46.js'))}));if(native)await p.route(url=>url.pathname==='/worker-dialog-v1.4.41.js',r=>r.fulfill({contentType:'text/javascript',body:''}));return{ctx,p,dialogs,errors,requests}}
async function open(t,id){const card=t.p.locator('.work-item[data-project="'+id+'"]');await card.locator('.design-order-footer .expand-hint').click();const d=card.locator('.worker-inspection-dialog[open]');await d.waitFor();return d}
async function navigateSubmit(p,button){await Promise.all([p.waitForNavigation({waitUntil:'load'}),button.click()])}
function noLeave(t){assert.equal(t.dialogs.filter(d=>d.type==='beforeunload').length,0,'unexpected leave-site prompt')}
const before=await setup(true,'dark',true);await before.p.goto(work+'?entry=skip');const bd=await open(before,1);await bd.locator('.note-panel [name=worker]').fill('기존 증상');await bd.locator('.note-panel [name=note]').fill('비고 정상 전송에서 경고 재현');await bd.locator('.note-send').click({noWaitAfter:true});await before.p.waitForTimeout(100);assert.equal(before.dialogs.filter(d=>d.type==='beforeunload').length,1);assert.equal(before.requests.filter(r=>r.url.includes('/note/')).length,0);results.push({case:'baseline reproduced',result:'pass',detail:'v46 helper shows beforeunload and blocks normal note POST'});await before.ctx.close();
let index=0;
for(const mobile of [true,false])for(const scheme of ['light','dark']){
 const t=await setup(mobile,scheme),p=t.p,g=meta.groups[index++];await p.goto(work+'?entry=skip');
 for(const [kind,id] of [['setting',g.Setting],['shipping',g.Shipping],['combined',g.Combined]]){
  const d=await open(t,id),stage=kind==='shipping'?'shipping':'setting',form=d.locator('.stage-'+stage+' form');
  await d.locator('.design-request-choice[data-mode='+kind+']').click();
  await form.locator('[name=worker]').fill('전송 시험');
  const button=form.locator(kind==='combined'?'.combined-request':'button.primary');
  const requests=[];
  const record=request=>requests.push(request);
  p.on('request',record);
  const cardURL=url=>url.pathname==='/card/'+board+'/'+id;
  let releaseCard;
  const holdCard=new Promise(resolve=>{releaseCard=resolve});
  const failRefresh=index===1&&kind==='setting';
  await p.route(cardURL,async route=>{
   await holdCard;
   if(failRefresh)await route.fulfill({status:503,body:'Temporary test interruption'});
   else await route.continue();
  },{times:1});
  try{
   await Promise.all([p.waitForRequest(request=>cardURL(new URL(request.url()))),button.click()]);
   await d.locator('.worker-submit-status').filter({hasText:'신청이 접수되었습니다.'}).waitFor();
   assert(await button.isDisabled(),'already accepted form can be submitted again');
  }finally{releaseCard()}
  await p.waitForFunction(({id,stage})=>{
   const card=document.querySelector('.work-item[data-project="'+id+'"]');
   return card?.querySelector('.stage-'+stage+'.inspection-requested');
  },{id,stage});
  p.off('request',record);
  assert.equal(requests.filter(request=>request.method()==='POST').length,1);
  const post=requests.find(request=>request.method()==='POST');
  assert.equal(post.headers().accept,'application/json');
  assert.equal((await post.response()).status(),200);
  assert.equal(requests.some(request=>request.method()==='GET'&&new URL(request.url()).pathname===new URL(work).pathname),false);
  assert.equal(requests.some(request=>request.method()==='GET'&&cardURL(new URL(request.url()))),true);
  noLeave(t);
  await p.locator('.work-item[data-project="'+id+'"] .worker-dialog-close').click();
  results.push({device:mobile?'phone':'PC',scheme,case:kind+' receipt before card refresh with no list reload'+(failRefresh?' and polling recovery after 503':''),result:'pass'});
 }
 const d=await open(t,g.Note);await d.locator('.note-panel [name=worker]').fill('비고 시험');await d.locator('.note-panel [name=note]').fill('비고 정상 전송');await navigateSubmit(p,d.locator('.note-send'));noLeave(t);assert.equal(t.requests.filter(r=>r.url.includes('/note/')).length,1);results.push({device:mobile?'phone':'PC',scheme,case:'native note message',result:'pass'});
 await p.goto(base+'/new');await p.locator('#community-form [name=author]').fill('게시글 시험');await p.locator('#community-form [name=title]').fill('전송 확인 '+index);await p.locator('#community-form [name=text]').fill('글만 등록');await navigateSubmit(p,p.getByRole('button',{name:'공유하기',exact:true}));noLeave(t);await p.locator('.talk-title').filter({hasText:'전송 확인 '+index}).click();let id=new URL(p.url()).pathname.split('/').at(-1);results.push({device:mobile?'phone':'PC',scheme,case:'Talk text post',result:'pass'});
 await p.goto(base+'/'+id+'/edit');await p.locator('#community-files').setInputFiles({name:'현장.png',mimeType:'image/png',buffer:photo});await p.locator('#community-form [name=text]').fill('사진과 글 수정');await navigateSubmit(p,p.getByRole('button',{name:'수정 저장',exact:true}));await p.locator('.talk-title').filter({hasText:'전송 확인 '+index}).click();await p.waitForFunction(()=>document.querySelector('.talk-detail-photos img')?.naturalWidth>0);noLeave(t);results.push({device:mobile?'phone':'PC',scheme,case:'Talk photo upload and edit',result:'pass'});
 let comment=p.locator('.community-comment-form');await comment.locator('[name=author]').fill('댓글 시험');await comment.locator('[name=text]').fill('댓글 정상 등록');await navigateSubmit(p,comment.locator('button'));noLeave(t);assert((await p.locator('.talk-comment p').innerText()).includes('댓글 정상 등록'));results.push({device:mobile?'phone':'PC',scheme,case:'Talk comment',result:'pass'});
 for(const pressed of ['true','false']){await p.locator('.talk-like-button').click();await p.locator('.talk-like-button[aria-pressed="'+pressed+'"]').waitFor();noLeave(t)}results.push({device:mobile?'phone':'PC',scheme,case:'Talk like and unlike',result:'pass'});
 await navigateSubmit(p,p.locator('.talk-comment form button'));noLeave(t);assert.equal(await p.locator('.talk-comment').count(),0);results.push({device:mobile?'phone':'PC',scheme,case:'Talk comment delete',result:'pass'});
 await p.locator('.community-comment-form [name=text]').fill('전송하지 않은 댓글');await navigateSubmit(p,p.locator('.talk-owner-actions form button'));noLeave(t);assert.equal(t.dialogs.filter(d=>d.type==='confirm').length,1);assert(t.dialogs.find(d=>d.type==='confirm').message.includes('삭제'));assert.equal(await p.locator('.talk-row').count(),0);results.push({device:mobile?'phone':'PC',scheme,case:'Talk post delete; explicit delete confirm retained',result:'pass'});
 await p.locator('.talk-search [name=q]').fill('검색어');await navigateSubmit(p,p.locator('.talk-search button'));noLeave(t);await p.locator('.talk-search [name=q]').fill('다른 검색어');await Promise.all([p.waitForNavigation({waitUntil:'load'}),p.locator('.talk-tabs a').filter({hasText:'작업안내'}).click()]);noLeave(t);results.push({device:mobile?'phone':'PC',scheme,case:'search submit and category navigation after search input',result:'pass'});
 await p.goto(base+'/new');await p.locator('#community-form [name=author]').fill('미저장 시험');await p.locator('#community-form [name=text]').fill('유지해야 할 글');const count=t.requests.length;await p.getByRole('button',{name:'공유하기',exact:true}).click();assert.equal(t.requests.length,count);await p.evaluate(url=>{location.href=url},base);await p.waitForTimeout(100);assert.equal(t.dialogs.filter(d=>d.type==='beforeunload').length,1);assert.equal(await p.locator('#community-form [name=text]').inputValue(),'유지해야 할 글');
 await p.locator('#community-form [name=title]').fill('큰 사진 검증');await p.locator('#community-files').setInputFiles({name:'large.jpg',mimeType:'image/jpeg',buffer:Buffer.alloc(8*1024*1024+1)});await p.getByRole('button',{name:'공유하기',exact:true}).click();assert.equal(t.requests.length,count);assert((await p.locator('#community-form-status').innerText()).includes('8MB'));await p.evaluate(url=>{location.href=url},base);await p.waitForTimeout(100);assert.equal(t.dialogs.filter(d=>d.type==='beforeunload').length,2);results.push({device:mobile?'phone':'PC',scheme,case:'invalid and cancelled submit retains draft-exit guard',result:'pass'});
 assert.deepEqual(t.errors,[]);await t.ctx.close();
}
const fallback=await setup(true,'light',false,true);for(const[kind,id]of[['setting',meta.native.Setting],['shipping',meta.native.Shipping],['combined',meta.native.Combined]]){await fallback.p.goto(work+'?entry=skip');await fallback.p.locator('.work-item[data-project="'+id+'"] .worker-inspection-dialog').evaluate(d=>{d.closest('details').open=true;d.showModal()});const form=fallback.p.locator('.work-item[data-project="'+id+'"] .stage-'+(kind==='shipping'?'shipping':'setting')+' form');await fallback.p.locator('.work-item[data-project="'+id+'"] .design-request-choice[data-mode='+kind+']').click();await form.locator('[name=worker]').fill('기본 전송 시험');await navigateSubmit(fallback.p,form.locator(kind==='combined'?'.combined-request':'button.primary'));noLeave(fallback);results.push({device:'phone',case:kind+' native inspection fallback',result:'pass'})}assert.deepEqual(fallback.errors,[]);await fallback.ctx.close();
fs.writeFileSync(path.join(__dirname,'browser-worker-submissions-v1.4.230.json'),JSON.stringify({scope:'Actual temporary Go app, real Chromium native/fetch submissions; mobile/PC light/dark; no company data; physical Samsung not tested',results},null,2)+'\n');console.log('Worker submission checks passed:',results.length)
}finally{await browser.close()}})().catch(e=>{console.error(e);process.exit(1)});
