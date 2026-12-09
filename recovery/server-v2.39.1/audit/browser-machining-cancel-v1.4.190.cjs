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
    await page.locator('.machining-open').first().click();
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
    assert.equal(await page.locator('#history-rows').getByText('가공 2차 · 관리자 취소',{exact:true}).count(),0);
    console.log('PASS: received work is cancellable without a reason or new cancellation history');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
