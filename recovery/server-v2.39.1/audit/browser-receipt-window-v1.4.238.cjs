const assert = require('node:assert/strict');
const {chromium} = require('playwright');

(async () => {
  const [origin, name, value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium', args:['--no-sandbox']});
  try {
    const context = await browser.newContext({viewport:{width:1100,height:850}});
    await context.addCookies([{name,value,url:origin}]);
    await context.addInitScript(() => {
      window.receiptFocusCalls = 0;
      const focus = window.focus.bind(window);
      window.focus = () => { window.receiptFocusCalls++; focus(); };
    });
    const page = await context.newPage();
    const target = origin + '/machining-admin?filter=receipt';
    await page.goto(origin + '/');
    const dialog = page.locator('#team-alert-dialog');
    const confirm = dialog.getByRole('button',{name:'확인',exact:true});
    await confirm.waitFor();
    const [first] = await Promise.all([context.waitForEvent('page'),confirm.click()]);
    await first.waitForURL(target);
    await first.waitForFunction(() => document.title.startsWith('알파 · 입고 확인 | '));

    const focusCalls = await first.evaluate(() => window.receiptFocusCalls);
    await dialog.getByText('두 번째 알림',{exact:true}).waitFor();
    await confirm.click();
    await first.waitForFunction(count => window.receiptFocusCalls > count, focusCalls);
    assert.equal(context.pages().length,2);
    assert.equal(first.url(),target);
    const remaining = await (await page.request.get(origin+'/team-alerts')).json();
    assert.equal(remaining.notices.length,1);
    assert.equal(remaining.notices[0].Order,'세 번째 알림');

    await first.close();
    await dialog.getByText('세 번째 알림',{exact:true}).waitFor();
    const [reopened] = await Promise.all([context.waitForEvent('page'),confirm.click()]);
    await reopened.waitForURL(target);
    assert.equal(context.pages().length,2);
    assert.deepEqual((await (await page.request.get(origin+'/team-alerts')).json()).notices,[]);
    console.log('PASS: confirmations mark alerts read, reuse the open receipt tab and reopen only after it closes');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exitCode=1});
