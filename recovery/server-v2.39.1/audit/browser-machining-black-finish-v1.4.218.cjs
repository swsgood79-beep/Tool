const { chromium } = require('playwright');
const assert = require('node:assert/strict');

const [origin, rawCookies] = process.argv.slice(2);
const cookies = JSON.parse(rawCookies);

(async () => {
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    for (const [role, width, colorScheme] of [
      ['admin', 1440, 'light'], ['admin', 1440, 'dark'],
      ['worker', 390, 'light'], ['worker', 320, 'dark']
    ]) {
      const context = await browser.newContext({ viewport: { width, height: 900 }, colorScheme });
      await context.addCookies([{ ...cookies[role], url: origin }]);
      const page = await context.newPage();
      await page.goto(origin + (role === 'admin' ? '/machining-admin' : '/machining'));
      const list = page.locator('#machining-orders');
      const rows = list.locator('tbody tr');
      await rows.last().waitFor();
      assert.equal(await rows.count(), 6);
      assert.deepEqual(await rows.locator('[class=machining-black-finish-badge]').allTextContents(),
        ['흑색', '흑색', '흑색', '흑색']);

      const appearances = await rows.evaluateAll(rows => rows.map(row => {
        const readStyles = () => [...row.cells].map(cell => {
          const style = getComputedStyle(cell);
          return [style.backgroundColor, style.color, style.borderRightColor,
            style.borderBottomColor, style.boxShadow];
        });
        const badge = row.querySelector('.machining-black-finish-badge');
        const styles = readStyles();
        if (!badge) return { hasBadge: false, stylesMatch: true };
        const label = badge.parentElement;
        const part = label.firstChild;
        label.replaceWith(part);
        const stylesMatch = JSON.stringify(styles) === JSON.stringify(readStyles());
        part.replaceWith(label);
        label.prepend(part);
        return { hasBadge: true, stylesMatch };
      }));
      assert.deepEqual(appearances.map(row => row.hasBadge), [false, true, true, true, false, true]);
      assert(appearances.every(row => row.stylesMatch));
      assert.equal(await list.locator('tbody tr[data-black-finish]').count(), 0);

      if (width < 700) {
        assert(await list.locator('.machining-list-scroll').evaluate(e => e.scrollWidth === e.clientWidth));
        const link = rows.nth(1).getByRole('button', { name: /#B 상세 보기/ });
        await link.click();
        assert.match(await page.locator('#summary-part').innerText(), /#B$/);
        await page.locator('#summary-close').click();
      }
      await page.mouse.move(0, 0);
      await list.screenshot({ path: `audit/machining-black-finish-${colorScheme}-${width}-v1.4.220.png` });
      await context.close();
    }
    console.log('PASS: black-finish badges preserve original row styling in desktop and mobile light and dark modes.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
