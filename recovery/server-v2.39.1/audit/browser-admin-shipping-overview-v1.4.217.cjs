const { chromium, devices } = require('playwright');
const assert = require('node:assert/strict');

const [origin, first, second, name, value] = process.argv.slice(2);
const base = '/shipping-archive-admin';

(async () => {
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    const context = await browser.newContext({
      ...devices['Pixel 7'], viewport: { width: 393, height: 760 }, deviceScaleFactor: 1,
      userAgent: devices['Pixel 7'].userAgent + ' AlphaAdminAndroid/1.0.11'
    });
    await context.addCookies([{ name, value, url: origin }]);
    const page = await context.newPage();
    await page.goto(origin + base + '?pending=1');

    // The pending list exposes both individual lots and the grouped view.
    const individual = page.locator('a.shipment-row').filter({ hasText: '2차' });
    assert.equal(await individual.getAttribute('href'), base + '/' + second + '?lot=1');
    await page.getByRole('link', { name: /전체 사진·출고 상태 보기/ }).click();
    await page.waitForURL('**?all=1');

    const actions = page.getByRole('navigation', { name: '차수별 출하사진 등록' });
    const links = actions.getByRole('link');
    assert.deepEqual(await links.allTextContents(), ['1차 출하사진 등록', '2차 출하사진 등록']);
    assert((await actions.boundingBox()).y < 530);
    await page.screenshot({ path: 'audit/admin-shipping-overview-v1.4.217.png' });
    await actions.getByRole('link', { name: '2차 출하사진 등록' }).click();
    await page.waitForURL('**/' + second + '?lot=1');

    const section = page.locator('#shipment-photo-registration');
    assert.equal(await section.count(), 1);
    assert((await section.boundingBox()).y < 530);
    assert.equal(await section.locator('#shipment-photo-form').getAttribute('action'), base + '/' + second + '/save');

    const png = await page.evaluate(() => {
      const canvas = Object.assign(document.createElement('canvas'), { width: 60, height: 40 });
      const ctx = canvas.getContext('2d');
      ctx.fillStyle = '#26836a';
      ctx.fillRect(0, 0, 60, 40);
      return canvas.toDataURL('image/png').split(',')[1];
    });
    await section.locator('#shipment-album').setInputFiles({
      name: '2차 시험 사진.png', mimeType: 'image/png', buffer: Buffer.from(png, 'base64')
    });
    await section.getByRole('button', { name: '2차 사진 저장' }).click();
    await page.waitForURL('**/' + second + '?saved=1');

    await page.goto(origin + base + '/' + first + '?all=1');
    assert.deepEqual(await page.getByRole('navigation', { name: '차수별 출하사진 등록' })
      .getByRole('link').allTextContents(), ['1차 출하사진 등록']);
    console.log('PASS: mobile administrators can open and save each pending lot from the grouped shipping view.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
