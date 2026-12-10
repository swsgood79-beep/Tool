const { chromium } = require('playwright');
const assert = require('node:assert/strict');

const [origin, name, value] = process.argv.slice(2);

async function checkDefault(cell, quantity) {
  const input = cell.locator('input.completion-quantity');
  await input.waitFor();
  assert.equal(await input.inputValue(), String(quantity));
  assert.equal(await input.getAttribute('max'), String(quantity));
  return input;
}

async function start(cell, quantity) {
  await cell.getByRole('button', { name: '시작', exact: true }).click();
  return checkDefault(cell, quantity);
}

async function complete(cell) {
  await cell.getByRole('button', { name: '완료', exact: true }).click();
  await cell.locator('input.completion-quantity').waitFor({ state: 'detached' });
}

(async () => {
  const browser = await chromium.launch({ executablePath: '/usr/bin/chromium', args: ['--no-sandbox'] });
  try {
    const context = await browser.newContext({ viewport: { width: 1100, height: 850 } });
    await context.addCookies([{ name, value, url: origin }]);
    const page = await context.newPage();
    await page.goto(origin + '/machining');

    const dialog = page.locator('#machining-detail');
    const open = part => page.getByRole('button', { name: part + ' 작업 열기' }).click();
    const close = () => dialog.locator('.close').click();
    const cell = index => dialog.locator('#detail-rows tr').first().locator('td').nth(index);
    const cutting = cell(2);
    const first = cell(3);
    const second = cell(4);

    await open('TEST-BASE-220L');
    await start(cutting, 1);
    await complete(cutting);
    await close();

    await open('TEST-BASE-420L');
    await start(cutting, 5);
    await complete(cutting);

    let input = await start(first, 5);
    await input.fill('');
    await close();
    await open('TEST-BASE-420L');
    input = first.locator('input.completion-quantity');
    assert.equal(await input.inputValue(), '');
    await input.fill('3');
    await complete(first);

    await start(first, 2);
    await start(second, 3);
    await dialog.screenshot({ path: 'audit/machining-completion-default-v1.4.212.png' });
    await complete(second);

    await complete(first);
    await start(second, 2);
    await complete(second);

    const response = await context.request.get(origin + '/machining/status');
    const { jobs } = await response.json();
    const job = jobs.find(job => job.Part === 'TEST-BASE-420L');
    assert.deepEqual(job.Cutting.map(run => run.Quantity), [5]);
    assert.deepEqual(job.MillingFirst.map(run => run.Quantity), [3, 2]);
    assert.deepEqual(job.Milling.map(run => run.Quantity), [3, 2]);
    assert(job.Milling.every(run => run.Completed));
    console.log('PASS: completion defaults use available quantities and preserve manual partial entry.');
  } finally {
    await browser.close();
  }
})().catch(error => {
  console.error(error);
  process.exitCode = 1;
});
