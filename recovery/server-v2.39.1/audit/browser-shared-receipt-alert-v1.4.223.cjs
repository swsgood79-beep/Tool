const assert = require('node:assert/strict');
const {chromium} = require('playwright');

(async () => {
  const [origin, ownerName, ownerValue, managerName, managerValue] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium', args:['--no-sandbox']});
  try {
    const openManager = async (name, value) => {
      const context = await browser.newContext({viewport:{width:1280,height:900}});
      await context.addCookies([{name,value,url:origin}]);
      return context.newPage();
    };
    let owner = await openManager(ownerName, ownerValue);
    const manager = await openManager(managerName, managerValue);
    await manager.addInitScript(() => {
      window.browserAlerts = [];
      window.Notification = class {
        static permission = 'granted';
        constructor() {
          this.closed = false;
          window.browserAlerts.push(this);
        }
        close() {
          this.closed = true;
          this.onclose?.();
        }
      };
    });
    await Promise.all([owner.goto(origin+'/machining-admin'), manager.goto(origin+'/machining-admin')]);
    const managerAlert = manager.locator('#team-alert-dialog');
    await managerAlert.waitFor({state:'visible'});
    await manager.waitForFunction(() => window.browserAlerts.some(alert => !alert.closed));
    const [receipt]=await Promise.all([owner.context().waitForEvent('page'),owner.locator('#team-alert-dialog').getByRole('button', {name:'확인',exact:true}).click()]);
    owner=receipt;
    await owner.waitForURL(origin+'/machining-admin?filter=receipt');
    assert(await managerAlert.isVisible());

    await owner.getByRole('button', {name:'TEST-BASE-220L 작업 열기',exact:true}).click();
    await owner.getByRole('button', {name:'ERP 입고 처리 확인',exact:true}).click();
    await owner.locator('#action-confirm').click();
    await managerAlert.waitFor({state:'hidden',timeout:10000});
    await manager.getByRole('button', {name:'가공 완료 알림 0',exact:true}).waitFor();
    assert(await manager.evaluate(() => window.browserAlerts.every(alert => alert.closed)));

    await manager.reload();
    const response = await manager.request.get(origin+'/team-alerts');
    assert.deepEqual((await response.json()).notices, []);
    assert(!(await managerAlert.isVisible()));
    console.log('PASS: shared ERP receipt clears an open alert and prevents it from replaying after reload.');
  } finally {
    await browser.close();
  }
})().catch(error => {console.error(error); process.exitCode = 1;});
