const { chromium } = require('playwright');
const assert = require('node:assert/strict');

const [origin, name, value] = process.argv.slice(2);

(async () => {
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    const context = await browser.newContext({ viewport: { width: 1040, height: 740 } });
    await context.addCookies([{ name, value, url: origin }]);
    const page = await context.newPage();
    await page.goto(origin + '/projects/1/delete');
    await page.getByRole('checkbox').check();
    await page.getByRole('button', { name: '휴지통으로 이동' }).click();
    await page.waitForURL(origin + '/');
    await page.getByRole('link', { name: '수주 휴지통' }).click();
    await page.waitForURL(origin + '/projects/trash');
    const trash = page.getByRole('main');
    assert.match(await trash.innerText(), /가상 수주 복원 시험/);
    assert.match(await trash.innerText(), /수주 사진 1장/);
    await trash.screenshot({ path: 'audit/project-trash-v1.4.215.png' });

    await page.getByRole('button', { name: '수주 복원' }).click();
    await page.waitForURL(origin + '/projects/1/info');
    const info = page.getByRole('main');
    assert.match(await info.textContent(), /보관할 작업 지시/);
    const photo = await page.locator('img').evaluateAll(images => images.find(image => image.src.includes('/photos/'))?.src);
    assert(photo);
    assert.equal((await context.request.get(photo)).status(), 200);
    await page.goto(origin + '/projects/trash');
    assert.match(await page.getByRole('main').innerText(), /휴지통에 보관된 수주가 없습니다/);
    console.log('PASS: the order trash restores only the selected order with its photo and notes.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
