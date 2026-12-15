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
    await mark.waitFor();
    const urgentHeader=manager.locator('th[data-column=action] + th[data-column=urgent]');
    const checkUrgentColumn=async width=>{
      await manager.setViewportSize({width,height:900});
      await manager.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))));
      assert.equal(await urgentHeader.innerText(),'긴급');
      const row=manager.locator('tr').filter({has:mark});
      assert.equal(await row.locator('td').count(),10);
      assert.equal(await row.locator('td:has(.machining-open) + td:last-child .machining-urgent-toggle').count(),1);
      const left=await row.locator('.machining-open').boundingBox(),right=await mark.boundingBox();
      assert(left.x+left.width<right.x && right.x+right.width<=width);
      assert(Math.abs(left.y+left.height/2-right.y-right.height/2)<1);
      assert(await manager.locator('.machining-list-scroll').evaluate(el=>el.scrollWidth<=el.clientWidth+1));
      assert(await row.evaluate(el=>[...el.querySelectorAll('button')].every(b=>b.scrollWidth<=b.clientWidth+1)));
    };
    for(const width of [700,1024,1280,1720,1920])await checkUrgentColumn(width);
    await manager.locator('th[data-column=project] .machining-resize').press('ArrowRight');
    await manager.reload();
    await mark.waitFor();
    await checkUrgentColumn(1280);
    await manager.locator('#machining-columns-reset').click();
    await checkUrgentColumn(1280);
    await other.setViewportSize({width:1280,height:900});
    assert.equal(await other.locator('th[data-column=urgent]').count(),0);
    const writes=[];
    for(const p of [manager,worker,other])p.on('request',r=>{if(r.method()==='POST')writes.push([p===manager,new URL(r.url()).pathname])});
    await mark.click();
    await clear.waitFor();
    assert.equal(await manager.locator('.machining-urgent-cell').filter({has:clear}).count(),1);
    assert.equal(await manager.locator('dialog[open]').count(),0);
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
    await marked.locator('.machining-part-link').waitFor();
    assert.equal(await manager.locator('th[data-column=urgent]').count(),0);
    await manager.locator('#machining-mobile-toggle').click();
    assert.equal(await marked.locator('td').count(),9);
    assert.equal(await marked.locator('td:last-child .machining-urgent-toggle').count(),1);
    await manager.locator('#machining-mobile-toggle').click();
    await marked.locator('.machining-part-link').click();
    await manager.locator('#summary-urgent button').click();
    await manager.locator('#summary-urgent button').getByText('긴급 표시',{exact:true}).or(manager.locator('#summary-urgent button:has-text("긴급 표시")')).first().waitFor();
    assert.equal(await manager.locator('.machining-pinned-badge').count(),0);
    await worker.reload();
    await worker.locator('.machining-flat-table').waitFor();
    assert.equal(await worker.locator('.machining-pinned-badge').count(),0);
    assert.deepEqual(writes,[[true,'/machining-admin/urgent'],[true,'/machining-admin/urgent']]);
    assert.deepEqual(errors,[]);
    console.log('PASS separate manager urgency column at 700 to 1920 px, resize and reset, desktop mark, shared exact job, mobile unmark, no cards, no worker submissions, polling, filtering, sorting, reload');
  } finally {await browser.close();}
})().catch(e=>{console.error(e);process.exit(1);});
