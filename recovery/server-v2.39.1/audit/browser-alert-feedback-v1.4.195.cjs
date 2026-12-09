const assert = require('node:assert/strict');
const {chromium} = require('playwright');
const {setTimeout: delay} = require('node:timers/promises');

(async () => {
  const [origin,name,value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    const context = await browser.newContext({viewport:{width:1100,height:800}});
    await context.addCookies([{name,value,url:origin}]);
    const page = await context.newPage();
    let fail = true;
    await page.route('**/team-alerts', async route => {
      if (route.request().method() === 'GET') {
        return route.continue();
      }
      await delay(900);
      if (fail) return route.fulfill({status:503,body:'Synthetic server busy'});
      return route.continue();
    });
    await page.goto(origin+'/');
    const dialog = page.locator('#team-alert-dialog');
    const confirm = dialog.getByRole('button',{name:'확인',exact:true});
    await confirm.click();
    await dialog.getByRole('button',{name:'확인 저장 중…',exact:true}).waitFor();
    await dialog.getByText('다른 작업을 저장 중입니다. 잠시 후 다시 확인해 주세요.').waitFor();
    assert(await confirm.isEnabled());
    fail = false;
    await confirm.click();
    await page.waitForURL(origin+'/machining-admin?filter=receipt');
    await page.waitForFunction(() => document.querySelector('[data-filter=receipt]')?.getAttribute('aria-pressed') === 'true');
    await page.locator('#machining-orders .machining-receipt-needed').getByText('입고 확인 필요 · 8개').waitFor();
    await page.waitForFunction(()=>document.getElementById('team-alert-button')?.textContent==='가공 완료 알림 0');
    console.log('PASS: instant saving feedback, retry on server busy, and navigation to pending ERP receipts after saving');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
