const { chromium, devices } = require('playwright');
const assert = require('node:assert/strict');

const [origin, id, name, value] = process.argv.slice(2);

(async () => {
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    const context = await browser.newContext({
      ...devices['Pixel 7'],
      userAgent: devices['Pixel 7'].userAgent + ' AlphaAdminAndroid/1.0.11',
      viewport: { width: 393, height: 930 }, deviceScaleFactor: 1
    });
    await context.addCookies([{ name, value, url: origin }]);
    const page = await context.newPage();
    await page.goto(origin + '/shipping-archive-admin?pending=1');
    await page.locator('a.shipment-row').filter({ hasText: '관리자 출하사진 시험' }).click();
    const form = page.locator('#shipment-photo-form');
    assert.equal(await form.getAttribute('action'), '/shipping-archive-admin/' + id + '/save');
    assert.equal(await form.getAttribute('data-existing'), '1');
    await page.getByRole('heading', { name: '출하사진 등록', exact: true }).locator('..')
      .screenshot({ path: 'audit/admin-shipping-upload-v1.4.216.png' });

    const bytes = await page.evaluate(() => {
      const canvas = Object.assign(document.createElement('canvas'), { width: 40, height: 30 });
      const ctx = canvas.getContext('2d');
      ctx.fillStyle = '#0c82a3';
      ctx.fillRect(0, 0, 40, 30);
      return canvas.toDataURL('image/png').split(',')[1];
    });
    await page.locator('#shipment-album').setInputFiles({
      name: '시험 사진.png', mimeType: 'image/png', buffer: Buffer.from(bytes, 'base64')
    });
    await form.locator('textarea[name=memo]').fill('시험 사진 등록');
    const save = page.waitForResponse(r => r.url().endsWith('/' + id + '/save') && r.request().method() === 'POST');
    await page.getByRole('button', { name: '사진 등록 후 완료·보관' }).click();
    assert.equal((await save).status(), 200);
    await page.waitForURL('**/' + id + '?saved=1');
    assert.match(await page.locator('.shipment-state').innerText(), /완료 · 보관/);
    assert.equal(await page.locator('.shipment-gallery[data-shipment-photo-group=shipping] img').count(), 2);
    console.log('PASS: an administrator added shipment photos after inspection and archived the record.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
