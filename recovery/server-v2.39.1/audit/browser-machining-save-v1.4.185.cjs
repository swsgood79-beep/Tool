const {chromium} = require('playwright');
const assert = require('node:assert/strict');

(async () => {
  const [base, name, value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    const context = await browser.newContext({viewport:{width:390,height:850}});
    await context.addCookies([{name,value,url:base}]);
    const page = await context.newPage();
    await page.goto(base+'/machining');
    await page.locator('.machining-flat-table tr[data-job]').first().click();
    await page.locator('#summary-work').click();
    // The visible detail updates from each successful save. The table is
    // rebuilt only after closing the dialog.
    const listRow = await page.locator('.machining-flat-table tr[data-job]').first().elementHandle();
    for (const [index,phase] of ['cutting','milling1','milling2'].entries()) {
      const cell = page.locator('#detail-rows td').nth(index+2);
      const start = cell.getByRole('button',{name:'시작',exact:true});
      await start.waitFor();
      const startResponse = page.waitForResponse(r => new URL(r.url()).pathname === '/machining/action' && r.request().postData()?.includes('action=start'));
      await start.click();
      const response = await startResponse;
      assert.equal(response.status(),200);
      assert(response.request().postData().includes('phase='+phase));
      const quantity = cell.locator('.completion-quantity');
      await quantity.waitFor();
      assert(await listRow.evaluate(row=>row.isConnected));
      if (index === 2) {
        await page.screenshot({path:'audit/machining-start-phone-v1.4.185.png'});
        break;
      }
      await quantity.fill('2');
      await cell.getByRole('button',{name:'완료',exact:true}).click();
      await quantity.waitFor({state:'detached'});
    }
    await page.keyboard.press('Escape');
    await page.waitForFunction(()=>document.querySelector('.machining-flat-table tr[data-job]')?.dataset.state==='working');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
