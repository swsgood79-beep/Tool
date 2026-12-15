const { chromium } = require('playwright');
const assert = require('node:assert/strict');
(async () => {
  const [base,raw] = process.argv.slice(2);
  const credentials = JSON.parse(raw);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  const errors=[];
  try {
    async function page(role) {
      const context = await browser.newContext({
        viewport:role==='manager'?{width:1280,height:900}:{width:420,height:730},locale:'ko-KR'
      });
      await context.addCookies([{name:'aw_recovered_session',value:credentials[role],url:base}]);
      const page=await context.newPage();
      page.on('pageerror',e=>errors.push(String(e)));
      return page;
    }
    const manager=await page('manager'), worker=await page('worker'), other=await page('other');
    await worker.goto(base+'/machining');
    await other.goto(base+'/machining');
    await manager.goto(base+'/machining-admin');
    const mark=manager.getByRole('button',{name:/2612-00069 .*긴급 표시/});
    const clear=manager.getByRole('button',{name:/2612-00069 .*긴급 해제/});
    const writes=[];
    for(const p of [manager,worker,other])p.on('request',r=>{if(r.method()==='POST')writes.push([p===manager,new URL(r.url()).pathname])});
    await mark.click();
    await clear.waitFor();
    const marked=manager.locator('.machining-pinned-row');
    const id=await marked.getAttribute('data-job');
    await worker.locator('.machining-pinned-badge').waitFor({timeout:24000});
    for (const p of [worker,other,manager]) {
      await p.locator('.machining-pinned-badge').waitFor({timeout:24000});
      assert.equal(await p.locator('.machining-pinned-badge').count(),1);
      assert.equal(await p.locator('.machining-pinned-row').getAttribute('data-job'),id);
      assert.equal(await p.locator('#machining-urgent-box, #machining-urgent-dialog, #machining-urgent-recipient, .machining-urgent-history, dialog[open]').count(),0);
      if(p!==manager)assert.equal(await p.locator('.machining-urgent-toggle').count(),0);
    }
    assert.deepEqual(writes,[[true,'/machining-admin/urgent']]);
    await worker.reload();
    await worker.locator('.machining-pinned-badge').waitFor();
    await worker.locator('#machining-search').fill('AR090');
    assert.equal(await worker.locator('.machining-pinned-badge').count(),0);
    await worker.locator('#machining-search').fill('');
    await worker.getByRole('button',{name:'내림차순',exact:false}).or(worker.locator('#machining-mobile-direction')).first().click();
    assert.equal(await worker.locator('.machining-pinned-row').getAttribute('data-job'),id);
    await manager.setViewportSize({width:390,height:760});
    await marked.locator('.machining-part-link').click();
    await manager.locator('#summary-urgent button').click();
    await manager.locator('#summary-urgent button').getByText('긴급 표시',{exact:true}).or(manager.locator('#summary-urgent button:has-text("긴급 표시")')).first().waitFor();
    assert.equal(await manager.locator('.machining-pinned-badge').count(),0);
    await worker.reload();
    await worker.locator('.machining-flat-table').waitFor();
    assert.equal(await worker.locator('.machining-pinned-badge').count(),0);
    assert.deepEqual(writes,[[true,'/machining-admin/urgent'],[true,'/machining-admin/urgent']]);
    assert.deepEqual(errors,[]);
    console.log('PASS desktop mark, shared exact job, mobile unmark, no cards, no worker submissions, polling, filtering, sorting, reload');
  } finally {await browser.close();}
})().catch(e=>{console.error(e);process.exit(1);});
