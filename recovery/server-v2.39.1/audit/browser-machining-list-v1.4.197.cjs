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
        const tabs = page.locator('.filters [data-filter]');
        assert.deepEqual(await tabs.allTextContents(), ['전체 45','대기 40','진행 3','입고 확인 필요 2','완료 1']);
        for (const [order, expected] of [
          ['TEST-ORDER-000','0/20'], ['TEST-ORDER-004','0/4'], ['TEST-ORDER-005','2/5'],
          ['TEST-ORDER-006','5/5'], ['TEST-ORDER-008','2/5'],
        ]) {
          await input.fill(order);
          const quantity = rows.first().locator('.machining-quantity');
          assert.equal(await quantity.innerText(), expected);
          assert.equal(await quantity.isVisible(), true);
        }
        await input.fill('');
        await page.locator('[data-filter=receipt]').click();
        assert.deepEqual(await rows.locator('.machining-quantity').allTextContents(), ['2/5','5/5']);
        assert(await page.locator('[data-filter=receipt]').getAttribute('aria-pressed') === 'true');
        await page.locator('[data-filter=done]').click();
        assert.equal(await rows.count(), 1);
        assert.equal(await rows.first().locator('.machining-status').innerText(), '입고 확인 완료');
        assert.equal(await rows.first().locator('.machining-quantity').innerText(), '5/5');
        assert.equal(await page.locator('#machining-missing-section').isVisible(), false);
        assert.match(await rows.first().innerText(), /435L/);
        const scroll = page.locator('.machining-list-scroll').first();
        assert(await scroll.evaluate(e => e.scrollWidth === e.clientWidth));
        if (role === 'admin') {
          await page.screenshot({path:`audit/machining-complete-${width}-v1.4.197.png`});
        }
        await context.close();
      }
    }
    console.log('PASS: tabs follow machining workflow and completed rows include archived ERP items');
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exit(1); });
