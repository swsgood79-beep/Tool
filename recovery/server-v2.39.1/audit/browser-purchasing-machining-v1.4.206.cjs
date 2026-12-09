const { chromium } = require('playwright');
const assert = require('node:assert/strict');

(async () => {
  const [base, name, value] = process.argv.slice(2);
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    const context = await browser.newContext({ viewport: { width: 1240, height: 820 } });
    await context.addCookies([{ name, value, url: base }]);
    const page = await context.newPage();
    await page.goto(base + '/purchasing');
    await page.getByRole('heading', { name: '호출 목록' }).waitFor();
    const machiningLink = page.locator('nav.team-menu-cards a[href="/machining-admin"]');
    await machiningLink.waitFor();
    const alert = page.locator('#team-alert-button');
    await alert.waitFor();
    assert.match(await alert.innerText(), /가공 완료 알림 1/);
    if (await page.locator('#team-alert-dialog').isVisible()) {
      await page.getByRole('button', { name: '알림 닫기' }).click();
    }
    await page.screenshot({ path: 'audit/purchasing-machining-v1.4.206.png' });
    await machiningLink.click();
    await page.getByRole('heading', { name: '가공 작업 관리' }).waitFor();
    await page.getByRole('link', { name: '구매 호출 목록' }).waitFor();
    await page.getByRole('link', { name: '가공 PC 알림 연결' }).waitFor();
    console.log('PASS: purchase calls and machining management share the existing purchasing login');
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exitCode = 1; });
