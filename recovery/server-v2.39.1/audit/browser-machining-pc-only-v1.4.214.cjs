const { chromium, devices } = require('playwright');
const assert = require('node:assert/strict');

const [origin, name, value] = process.argv.slice(2);

(async () => {
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    for (const [label, options] of [
      ['desktop', { viewport: { width: 1060, height: 740 } }],
      ['iphone', { ...devices['iPhone 13'], defaultBrowserType: 'chromium' }],
      ['android', { ...devices['Pixel 7'], userAgent: devices['Pixel 7'].userAgent + ' AlphaAdminAndroid/1.0.11' }],
      ['tablet', { viewport: { width: 820, height: 900 }, hasTouch: true, isMobile: true,
        userAgent: 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15) AppleWebKit/605.1.15 Version/17.0 Safari/605.1.15' }]
    ]) {
      const context = await browser.newContext(options);
      await context.addCookies([{ name, value, url: origin }]);
      const page = await context.newPage();
      await page.addInitScript(() => {
        window.sentNotifications = [];
        window.Notification = class {
          static permission = 'granted';
          constructor(message) { window.sentNotifications.push(message); }
        };
        if (navigator.userAgent.includes('Macintosh')) {
          Object.defineProperty(navigator, 'platform', { value: 'MacIntel' });
          Object.defineProperty(navigator, 'maxTouchPoints', { value: 5 });
        }
      });
      const poll = page.waitForResponse(response => new URL(response.url()).pathname === '/team-alerts');
      await page.goto(origin + '/machining-admin');
      const response = await poll;
      assert.equal(response.status(), 200);
      const data = await response.json();
      const popup = page.locator('#team-alert-dialog');
      if (label === 'desktop') {
        assert.equal(data.notices.length, 1);
        await popup.waitFor({ state: 'visible' });
        assert.match(await popup.textContent(), /가공 알림 수신 시험/);
        assert.equal(await page.evaluate(() => window.sentNotifications.length), 1);
        await popup.screenshot({ path: 'audit/machining-pc-only-desktop-v1.4.214.png' });
      } else {
        assert.equal(data.mobile, true);
        assert.equal(data.notices.length, 0);
        assert.equal(await popup.isVisible(), false);
        assert.equal(await page.locator('.team-pc-notifications').isVisible(), false);
        assert.equal(await page.evaluate(() => window.sentNotifications.length), 0);
        const raw = await context.request.get(origin + '/team-alerts');
        if (label !== 'tablet') {
          assert.equal((await raw.json()).notices.length, 0);
        }
        if (label === 'iphone') {
          await page.locator('#machining-summary').waitFor();
          await page.screenshot({ path: 'audit/machining-pc-only-phone-v1.4.214.png' });
        }
      }
      await context.close();
    }
    console.log('PASS: phone browsers and the Android app do not show machining alerts; PC does.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
