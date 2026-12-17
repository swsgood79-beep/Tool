const {chromium}=require('playwright'), assert=require('node:assert/strict');
const [origin,name,value,board,legacy]=process.argv.slice(2);
(async()=>{
 const browser=await chromium.launch({headless:true,executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
 try {
  const ctx=await browser.newContext({viewport:{width:980,height:1080}});
  await ctx.addCookies([{name,value,url:origin}]);
  const page=await ctx.newPage(), editor=await ctx.newPage();
  const worker=await browser.newPage({viewport:{width:390,height:810}});
  for(const p of [page,worker,editor])p.setDefaultTimeout(8000);
  const adminInfo=id=>origin+'/projects/'+id+'/info';
  const workerInfo=id=>origin+'/project-info/'+board+'/'+id;
  await page.goto(adminInfo(1));
  await worker.goto(workerInfo(1));
  for(const p of [page,worker]){
    await p.getByText('공통 포장 지시',{exact:true}).waitFor();
    assert.equal(await p.locator('.order-note-clear').count(),0);
  }
  await editor.goto(origin+'/client-notes/example/edit');
  assert((await editor.locator('body').innerText()).includes('이 업체의 글과 사진이 사라집니다'));
  await editor.getByRole('button',{name:'업체 원본 삭제'}).click();
  await editor.waitForURL(origin+'/client-notes');
  assert(!(await editor.locator('body').innerText()).includes('마지막 내용이 남습니다'));
  for(const p of [page,worker]){
    await p.getByText('공통 포장 지시',{exact:true}).waitFor({state:'detached'});
    await p.getByText('출고 전 라벨 확인',{exact:true}).waitFor();
  }
  console.log('PASS company removal updates open admin and worker views and keeps order memo');
  await worker.goto(workerInfo(legacy));
  await worker.getByText('이전에 복사된 포장 지시',{exact:true}).waitFor();
  assert.equal(await worker.locator('.order-note-clear').count(),0);
  await page.goto(adminInfo(legacy));
  await page.locator('.order-note-clear summary').click();
  const save=page.getByRole('button',{name:'특이사항 글 지우기'});
  await save.waitFor();
  await page.locator('.special-info-card').screenshot({path:'audit/client-cleanup-v1.4.248.png'});
  for(const width of [320,390,800]){
    await page.setViewportSize({width,height:810});
    assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));
    const box=await save.boundingBox();
    assert(box.x>=0 && box.x+box.width<=width+1);
  }
  await save.click();
  for(const p of [page,worker]){
    await p.getByText('이전에 복사된 포장 지시',{exact:true}).waitFor({state:'detached'});
    await p.getByText('출고 전 라벨 확인',{exact:true}).waitFor();
    assert.equal(await p.locator('.order-note-clear').count(),0);
  }
  await page.locator('.special-info-card').screenshot({path:'audit/client-after-v1.4.248.png'});
  console.log('PASS explicit admin cleanup, worker read-only and mobile widths');
 }finally{await browser.close()}
})().catch(err=>{console.error(err);process.exitCode=1});
