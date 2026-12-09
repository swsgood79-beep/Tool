const {chromium} = require('playwright');
const assert = require('node:assert/strict');

(async () => {
  const base = process.argv[2];
  const cookies = JSON.parse(process.argv[3]);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    for (const role of ['admin','worker']) {
      for (const width of [390,1382]) {
        const colorScheme = width === 390 ? 'dark' : 'light';
        const context = await browser.newContext({viewport:{width,height:930},colorScheme});
        await context.addCookies([{...cookies[role],url:base}]);
        const page = await context.newPage();
        await page.goto(base+(role==='admin'?'/machining-admin':'/machining'));
        const rows = page.locator('#machining-orders tbody tr');
        const input = page.locator('#machining-search');
        await rows.last().waitFor();
        assert.match(await page.locator('#machining-orders [data-sort=quantity]').innerText(), /2차\/전체/);
        for (const [order, expected] of [
          ['TEST-ORDER-000','0/20'], ['TEST-ORDER-004','0/4'], ['TEST-ORDER-005','2/5'],
          ['TEST-ORDER-006','5/5'], ['TEST-ORDER-007','5/5'],
        ]) {
          await input.fill(order);
          const quantity = rows.first().locator('.machining-quantity');
          assert.equal(await quantity.innerText(), expected);
          assert.equal(await quantity.isVisible(), true);
        }
        await input.fill('시험 프로젝트');
        const scroll = page.locator('.machining-list-scroll').first();
        assert(await scroll.evaluate(e => e.scrollWidth === e.clientWidth));
        if (role === 'admin') {
          await page.locator('[data-filter=receipt]').click();
          assert.deepEqual(await rows.locator('.machining-quantity').allTextContents(), ['2/5','5/5']);
          await page.screenshot({path:`audit/machining-quantity-${width}-v1.4.196.png`});
          assert(await page.locator('[data-filter=receipt]').getAttribute('aria-pressed') === 'true');
        }
        await context.close();
      }
    }
    console.log('PASS: machining quantity shows second-stage completion over total on PC and mobile');
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exit(1); });
