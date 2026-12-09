const { chromium } = require('playwright');
const assert = require('node:assert/strict');

(async () => {
  const base = process.argv[2];
  const cookies = JSON.parse(process.argv[3]);
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    const desktop = await browser.newContext({ viewport: { width: 1382, height: 850 }, colorScheme: 'light' });
    const mobile = await browser.newContext({ viewport: { width: 390, height: 850 }, colorScheme: 'dark' });
    await desktop.addCookies([{ ...cookies.admin, url: base }]);
    await mobile.addCookies([{ ...cookies.worker, url: base }]);
    const admin = await desktop.newPage();
    const worker = await mobile.newPage();
    const period = '#machining-erp-period';
    const assertPeriod = (page, expected) => page.waitForFunction(
      ([selector, value]) => document.querySelector(selector)?.textContent === value, [period, expected]
    );

    await Promise.all([admin.goto(base + '/machining-admin'), worker.goto(base + '/machining')]);
    for (const page of [admin, worker]) {
      await assertPeriod(page, '2026-11-01 ~ 2026-12-31');
      assert(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1));
    }
    assert.equal(await worker.getByRole('link', { name: '기간 설정' }).count(), 0);
    await admin.screenshot({ path: 'audit/erp-period-admin-v1.4.194.png' });
    await worker.screenshot({ path: 'audit/erp-period-worker-v1.4.194.png' });

    await admin.getByRole('link', { name: '기간 설정' }).click();
    await admin.waitForURL('**/machining-admin/erp-settings#erp-db-sync-form');
    const form = admin.locator('#erp-db-sync-form');
    const from = form.locator('[name=from]');
    await admin.waitForFunction(() => document.querySelector('#erp-db-sync-form [name=from]').value === '2026-11-01');
    await from.fill('2026-12-01');
    await form.locator('[name=to]').fill('2027-01-15');
    const save = admin.waitForResponse(r => r.url().endsWith('/machining-admin/db-sync') && r.request().method() === 'POST');
    await form.getByRole('button', { name: '설정 적용 · 지금 갱신' }).click();
    assert.equal((await save).status(), 200);
    await worker.locator('#machining-refresh').click();
    await assertPeriod(worker, '2026-12-01 ~ 2027-01-15');

    const disable = admin.waitForResponse(r => r.url().endsWith('/machining-admin/db-sync') && r.request().method() === 'POST');
    await admin.locator('#erp-db-sync-stop').click();
    assert.equal((await disable).status(), 200);
    await admin.goto(base + '/machining-admin');
    await assertPeriod(admin, '2026-12-01 ~ 2027-01-15 · 자동 조회 꺼짐');
    console.log('PASS: owner changes ERP dates, worker sees the new range, and disabled sync is labeled');
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exit(1); });
