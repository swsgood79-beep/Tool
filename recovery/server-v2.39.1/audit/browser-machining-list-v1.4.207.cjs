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
        const admin = role === 'admin';
        const quantityHeader = page.locator('#machining-orders [data-sort=quantity]');
        assert.equal(await quantityHeader.textContent(), admin || width < 700 ? '수량' : '2차/전체');
        if (admin) {
          const list = page.locator('#machining-orders');
          const purchase = list.locator('[data-sort=purchase]');
          assert.equal(await purchase.textContent(), '발주번호');
          await input.fill('TEST-ORDER-000');
          assert.equal(await rows.first().locator('td').nth(5).textContent(), 'TEST-PO-001');
          await input.fill('TEST-PO-000');
          assert.equal(await rows.count(), 1);
          assert.match(await rows.first().textContent(), /1965L/);
          await input.fill('');
          if (width < 700) {
            await page.locator('#machining-mobile-sort').selectOption('purchase');
          } else {
            await purchase.click();
          }
          assert.deepEqual((await rows.locator('td:nth-child(6)').allTextContents()).slice(0, 2), ['TEST-PO-000','TEST-PO-001']);

        } else {
          assert.equal(await page.locator('#machining-orders [data-sort=order]').textContent(), '수주번호');
        }
        const tabs = page.locator('.filters [data-filter]');
        assert.deepEqual(await tabs.allTextContents(), ['전체 41','대기 39','진행 3','입고 확인 필요 2','완료 1']);
        for (const [order, expected] of [
          ['TEST-ORDER-000','0/20'], ['TEST-ORDER-005','2/5'], ['TEST-ORDER-008','2/5'],
        ]) {
          await input.fill(order);
          const quantity = rows.first().locator('.machining-quantity');
          assert.equal(await quantity.innerText(), expected);
          assert.equal(await quantity.isVisible(), true);
        }
        for (const order of ['004', '006', '007', '009']) {
          await input.fill('TEST-ORDER-' + order);
          assert.equal(await rows.count(), 0);
        }
        await page.locator('[data-filter=waiting]').click();
        assert.equal(await rows.count(), 0);
        await input.fill('');
        assert.equal(await rows.count(), 39);
        await page.locator('[data-filter=working]').click();
        assert.equal(await rows.count(), 3);
        assert.match(await rows.filter({has:page.locator('.machining-erp-excluded')}).first().textContent(), /405L/);
        if (admin && width > 700) {
          await rows.filter({has:page.locator('.machining-erp-excluded')}).getByRole('button', {name:/작업 열기/}).click();
          assert.match(await page.locator('#detail-part-info').textContent(), /TEST-PO-004/);
          await page.locator('#machining-detail .close').click();
        }
        await page.locator('[data-filter=receipt]').click();
        assert.deepEqual(await rows.locator('.machining-quantity').allTextContents(), ['2/5','5/5']);
        assert.match(await rows.filter({has:page.locator('.machining-erp-excluded')}).first().textContent(), /425L/);
        if (admin && width > 700) {
          await page.screenshot({path:'audit/machining-filtered-erp-v1.4.207.png'});
        }
        assert(await page.locator('[data-filter=receipt]').getAttribute('aria-pressed') === 'true');
        await page.locator('[data-filter=done]').click();
        assert.equal(await rows.count(), 1);
        assert.equal(await rows.first().locator('.machining-status').innerText(), '입고 확인 완료');
        assert.equal(await rows.first().locator('.machining-quantity').innerText(), '5/5');
        assert.equal(await page.locator('#machining-missing-section').count(), 0);
        assert.match(await rows.first().innerText(), /435L/);
        const scroll = page.locator('.machining-list-scroll').first();
        assert(await scroll.evaluate(e => e.scrollWidth === e.clientWidth));
        if (role === 'admin') {
          assert.equal(await rows.first().locator('td').nth(5).textContent(), 'TEST-PO-007');
        }
        await context.close();
      }
    }
    console.log('PASS: excluded ERP rows are hidden or retained only in the applicable workflow tabs');
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exit(1); });
