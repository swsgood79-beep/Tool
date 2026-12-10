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

      const fills = await rows.evaluateAll(rows => rows.map(row => ({
        marked: row.hasAttribute('data-black-finish'),
        cells: [...row.cells].map(cell => getComputedStyle(cell).backgroundColor),
        borders: [...row.cells].map(cell => {
          const style = getComputedStyle(cell);
          return { right: style.borderRightColor, bottom: style.borderBottomColor, topEdge: style.boxShadow };
        }),
        status: getComputedStyle(row.querySelector('.machining-status')).backgroundColor
      })));
      const [plain, black, blueSuffix, toneSuffix, donePlain, lowerCase] = fills;
      assert.deepEqual(fills.map(row => row.marked), [false, true, true, true, false, true]);
      const highlight = colorScheme === 'dark' ? 'rgb(53, 65, 83)' : 'rgb(216, 221, 230)';
      const grid = colorScheme === 'dark' ? 'rgb(150, 165, 185)' : 'rgb(111, 123, 142)';
      for (const row of [black, blueSuffix, toneSuffix, lowerCase]) {
        assert(row.cells.slice(1).every(color => color === highlight));
        assert(row.borders.slice(1).every(border => border.right === grid && border.bottom === grid));
        assert.equal(row.borders[0].right, grid);
        assert.equal(row.borders[0].bottom, plain.borders[0].bottom);
      }
      assert.notEqual(plain.borders[1].right, grid);
      assert.notEqual(donePlain.borders[1].bottom, grid);
      assert(black.borders[1].topEdge.includes(grid));
      assert(lowerCase.borders[1].topEdge.includes(grid));
      assert.equal(blueSuffix.borders[1].topEdge, 'none');
      assert.notEqual(plain.cells[1], highlight);
      assert.notEqual(donePlain.cells[1], highlight);
      assert.equal(plain.cells[0], black.cells[0]);
      assert.equal(donePlain.cells[0], blueSuffix.cells[0]);
      assert.equal(toneSuffix.cells[0], lowerCase.cells[0]);
      assert.equal(plain.status, black.status);
      assert.equal(donePlain.status, blueSuffix.status);
      assert.notEqual(toneSuffix.status, blueSuffix.status);

      if (width < 700) {
        assert(await list.locator('.machining-list-scroll').evaluate(e => e.scrollWidth === e.clientWidth));
        const link = rows.nth(1).getByRole('button', { name: /#B 상세 보기/ });
        await link.click();
        assert.match(await page.locator('#summary-part').innerText(), /#B$/);
        await page.locator('#summary-close').click();
      }
      await page.mouse.move(0, 0);
      await list.screenshot({ path: `audit/machining-black-finish-${colorScheme}-${width}-v1.4.219.png` });
      await context.close();
    }
    console.log('PASS: black-finish grid lines are visible in desktop and mobile light and dark modes.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
