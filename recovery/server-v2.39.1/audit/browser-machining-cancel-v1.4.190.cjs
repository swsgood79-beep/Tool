const {chromium} = require('playwright');
const assert = require('node:assert/strict');

(async () => {
  const [base,name,value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    const context = await browser.newContext({viewport:{width:1100,height:850}});
    await context.addCookies([{name,value,url:base}]);
    const page = await context.newPage();
    await page.goto(base+'/machining-admin');
    await page.locator('[data-job=received-order] .machining-open').click();
    const history = page.locator('#history-rows > .history-item');
    await page.locator('#detail-history summary').click();
    assert.deepEqual(await history.locator('b').allTextContents(), ['절단 완료 · 5개','가공 1차 완료 · 5개','가공 2차 완료 · 5개','ERP 입고 완료']);
    assert.match(await history.last().locator(':scope > div').innerText(), /^관리자 입고 담당자 · \d{2}\. \d{2}\. \d{2}:\d{2}$/);
    await page.setViewportSize({width:390,height:850});
    assert(await history.last().locator(':scope > div').isVisible());
    assert.equal(await history.last().evaluate(row=>getComputedStyle(row.previousElementSibling).borderBottomWidth),'1px');
    await page.setViewportSize({width:1100,height:850});
    await page.locator('#detail-history summary').click();
    const phase = page.locator('#detail-rows td').nth(4);
    await phase.getByRole('button',{name:'수정·취소'}).click();
    const edit = page.locator('#machining-stage-edit');
    await edit.locator('#stage-edit-action').selectOption('stage-cancel');
    assert(await edit.locator('#stage-edit-reason').isDisabled());
    await page.screenshot({path:'audit/machining-cancel-after-receipt-v1.4.190.png'});
    const reply = page.waitForResponse(r=>new URL(r.url()).pathname==='/machining-admin/action' && r.request().method()==='POST');
    await edit.locator('#stage-edit-save').click();
    assert.equal((await reply).status(),200);
    await edit.waitFor({state:'hidden'});
    await phase.getByText('대기',{exact:true}).waitFor();
    assert.equal(await history.getByText('ERP 입고 완료',{exact:true}).count(),0);
    assert.equal(await page.locator('#history-rows').getByText('가공 2차 · 관리자 취소',{exact:true}).count(),0);
    await page.keyboard.press('Escape');
    await page.locator('[data-job=bulk-received] .machining-open').click();
    assert.deepEqual((await history.locator('b').allTextContents()).slice(2), ['가공 2차 완료 · 2개','ERP 입고 완료','가공 2차 완료 · 3개','ERP 입고 완료']);
    assert.match(await history.last().locator(':scope > div').textContent(), /^관리자 이름 미기록 · /);
    await page.getByRole('button',{name:'전체 취소',exact:true}).click();
    const all = page.locator('#machining-action');
    await all.getByText('전 공정 전체 취소',{exact:true}).waitFor();
    await page.screenshot({path:'audit/machining-cancel-all-v1.4.190.png'});
    const wholeReply = page.waitForResponse(r=>new URL(r.url()).pathname==='/machining-admin/action' && r.request().postData()?.includes('action=stage-cancel-all'));
    await all.getByRole('button',{name:'전 공정 취소',exact:true}).click();
    assert.equal((await wholeReply).status(),200);
    await all.waitFor({state:'hidden'});
    await page.locator('#detail-rows td').nth(2).getByText('대기',{exact:true}).waitFor();
    assert.equal(await page.locator('#history-rows .history-item').count(),0);
    console.log('PASS: ERP receipts render as separate history entries on desktop and mobile, with correct per-run confirmer and time');
    console.log('PASS: received work and all three stages can be cancelled without a reason or new cancellation history');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
