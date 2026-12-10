const { chromium } = require('playwright');
const assert = require('node:assert/strict');

const [origin, name, value, longProject] = process.argv.slice(2);

(async () => {
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    for (const [width, colorScheme] of [[320, 'light'], [390, 'dark']]) {
      const context = await browser.newContext({
        viewport: { width, height: 800 }, isMobile: true, hasTouch: true, colorScheme
      });
      await context.addCookies([{ name, value, url: origin }]);
      const page = await context.newPage();
      await page.goto(origin + '/machining');
      const list = page.locator('#machining-orders');
      const rows = list.locator('tbody tr');
      await rows.last().waitFor();

      const length = list.locator('[data-sort=length]');
      const quantity = list.locator('[data-sort=quantity]');
      assert.equal(await length.textContent(), '길이(mm)');
      assert.equal(await quantity.textContent(), '수량');
      assert.equal(await rows.first().locator('.machining-quantity').textContent(), '0/5');
      assert.match(await rows.first().locator('.machining-mobile-meta').innerText(), /납기 26\.12\.14\s*시험 프로젝트\s*1축/);

      const project = rows.nth(1).locator('.machining-mobile-project');
      const count = project.locator('.machining-mobile-project-count');
      const due = rows.nth(1).locator('.machining-mobile-due');
      assert.equal(await count.innerText(), '123축');
      assert.equal(await project.getAttribute('title'), longProject);
      assert.equal(await due.innerText(), '납기 26.12.14');
      assert.match(await due.getAttribute('title'), /26\.12\.14 \/ 26\.12\.17/);
      assert(await project.locator('.machining-mobile-project-name').evaluate(e => e.scrollWidth > e.clientWidth));
      const [dateBox, countBox, cellBox] = await Promise.all([
        due.boundingBox(), count.boundingBox(), rows.nth(1).locator('.machining-part').boundingBox()
      ]);
      assert(Math.abs(dateBox.y - countBox.y) < 2 && countBox.x >= dateBox.x + dateBox.width);
      assert(countBox.x + countBox.width <= cellBox.x + cellBox.width);
      assert.equal(await rows.nth(2).locator('.machining-mobile-project-count').count(), 0);
      assert.equal(await rows.nth(3).locator('.machining-mobile-project').count(), 0);
      assert(await list.locator('.machining-list-scroll').evaluate(e => e.scrollWidth === e.clientWidth));
      assert(await page.evaluate(() => document.documentElement.scrollWidth === innerWidth));

      if (width === 390) {
        await list.screenshot({ path: 'audit/machining-mobile-project-v1.4.213.png' });
      }
      await rows.nth(1).getByRole('button', { name: /상세 보기/ }).click();
      assert((await page.locator('#summary-info').innerText()).includes(longProject));
      await page.locator('#summary-close').click();
      await length.click();
      assert.equal(await length.textContent(), '길이(mm)');
      assert.equal(await list.locator('th[data-column=length]').getAttribute('aria-sort'), 'descending');
      assert.equal(await rows.first().locator('.machining-length').textContent(), '250');
      assert.equal(await page.locator('#machining-mobile-direction').textContent(), '내림차순 ↓');
      await page.locator('#machining-mobile-toggle').click();
      assert.equal(await quantity.textContent(), '수량');
      assert.equal(await rows.nth(2).locator('.machining-project').innerText(), longProject);
      await context.close();
    }
    console.log('PASS: mobile project, axis count, quantity heading and length sorting.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
