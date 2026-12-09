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
    let polls = 0;
    await page.route('**/team-alerts', async route => {
      if (route.request().method() === 'GET') {
        polls++;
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
    await page.screenshot({path:'audit/alert-confirm-saving-v1.4.189.png'});
    await dialog.getByText('다른 작업을 저장 중입니다. 잠시 후 다시 확인해 주세요.').waitFor();
    assert(await confirm.isEnabled());
    fail = false;
    const before = polls;
    await confirm.click();
    await dialog.waitFor({state:'hidden'});
    await page.waitForFunction(()=>document.getElementById('team-alert-button').textContent==='가공 완료 알림 0');
    assert.equal(polls,before);
    console.log('PASS: instant saving feedback, retry on server busy, and saved badge update without polling');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
