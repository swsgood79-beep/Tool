const assert = require('node:assert/strict');
const {chromium} = require('playwright');
const {setTimeout: delay} = require('node:timers/promises');

(async () => {
  const [origin,name,value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    const context = await browser.newContext({viewport:{width:1100,height:800}});
    await context.addCookies([{name,value,url:origin}]);
    let page = await context.newPage();
    let fail = true;
    await page.route('**/team-alerts', async route => {
      if (route.request().method() === 'GET') {
        return route.continue();
      }
      await delay(900);
      if (fail) return route.fulfill({status:503,body:'Synthetic server busy'});
      return route.continue();
    });
    await page.goto(origin+'/');
    const dialog = page.locator('#team-alert-dialog');
    const confirm = dialog.getByRole('button',{name:'확인',exact:true});
    await dialog.locator('.team-alert-order').getByText('TEST-ORDER-199').waitFor();
    await dialog.locator('.team-alert-project').getByText('가공 알림 시험 프로젝트').waitFor();
    await dialog.locator('.team-alert-machining-metrics').getByText('이번 완료 8개').waitFor();
    assert.equal(await dialog.locator('.team-alert-meta').getByText('TEST-ORDER-199').count(),0);
    await confirm.click();
    await dialog.getByRole('button',{name:'확인 저장 중…',exact:true}).waitFor();
    await dialog.getByText('다른 작업을 저장 중입니다. 잠시 후 다시 확인해 주세요.').waitFor();
    assert(await confirm.isEnabled());
    fail = false;
    const [receiptPage]=await Promise.all([context.waitForEvent('page'),confirm.click()]);
    page=receiptPage;
    await page.waitForURL(origin+'/machining-admin?filter=receipt');
    await page.waitForFunction(() => document.querySelector('[data-filter=receipt]')?.getAttribute('aria-pressed') === 'true');
    await page.locator('#machining-orders .machining-receipt-needed').getByText('입고 확인 필요 · 8개').waitFor();
    await page.waitForFunction(()=>document.getElementById('team-alert-button')?.textContent==='가공 완료 알림 0');
    await page.getByRole('button',{name:'TEST-BASE-220L 작업 열기',exact:true}).click();
    const details=page.locator('#machining-detail');
    const receipt=details.locator('#detail-receipts');
    const quantity=details.locator('.work-item-quantity');
    const cancel=details.locator('#machining-cancel-all');
    const actions=details.locator('.work-detail-actions');
    const assertPositions=async()=>{
      const [r,q,c,a]=await Promise.all([receipt,quantity,cancel,actions].map(e=>e.boundingBox()));
      assert(r.x+r.width<=q.x && Math.abs(r.y-q.y)<=2);
      assert(a.x+a.width-(c.x+c.width)<5);
    };
    await assertPositions();
    assert.equal(await receipt.locator('h3,b,small').count(),0);
    assert.equal(await receipt.innerText(),'ERP 입고 처리 확인');
    await page.setViewportSize({width:390,height:850});
    await assertPositions();
    assert(await details.evaluate(e=>e.scrollWidth<=e.clientWidth+1));
    await receipt.getByRole('button', {name:'ERP 입고 처리 확인'}).click();
    await page.locator('#action-confirm').click();
    await page.waitForFunction(() => !document.getElementById('machining-action')?.open);
    await page.locator('#machining-detail .close').click();
    await page.getByRole('button',{name:'입고 확인 필요 1',exact:true}).waitFor();
    await page.setViewportSize({width:1100,height:800});
    await page.getByRole('button',{name:'TEST-BASE-450L 작업 열기',exact:true}).click();
    assert.deepEqual(await receipt.getByRole('button').allTextContents(), [
      'ERP 입고 처리 확인 · 1번째 2개','ERP 입고 처리 확인 · 2번째 3개'
    ]);
    await receipt.getByRole('button',{name:'ERP 입고 처리 확인 · 2번째 3개',exact:true}).click();
    await page.locator('#action-description').getByText('3개를 ERP에서 입고 처리하셨나요?',{exact:false}).waitFor();
    await page.locator('#action-confirm').click();
    await receipt.getByRole('button',{name:'ERP 입고 처리 확인',exact:true}).waitFor();
    await receipt.getByRole('button',{name:'ERP 입고 처리 확인',exact:true}).click();
    await page.locator('#action-description').getByText('2개를 ERP에서 입고 처리하셨나요?',{exact:false}).waitFor();
    await page.locator('#action-confirm').click();
    await page.waitForFunction(() => !document.getElementById('machining-action')?.open);
    await details.locator('.close').click();
    await page.getByRole('button',{name:'입고 확인 필요 0',exact:true}).waitFor();
    await page.getByRole('button',{name:'완료 2',exact:true}).click();
    assert.equal(await page.locator('#machining-orders .machining-status').getByText('입고 확인 완료').count(),2);
    await page.getByRole('button',{name:'TEST-BASE-450L 작업 열기',exact:true}).click();
    await details.locator('#detail-history summary').click();
    const history = details.locator('#history-rows');
    const entries = history.locator('.history-item');
    assert.deepEqual(await entries.locator('b').allTextContents(), ['절단 완료 · 5개','가공 1차 완료 · 5개','가공 2차 완료 · 2개','가공 2차 완료 · 3개']);
    assert.doesNotMatch(await history.innerText(), /이전 취소 이력 시험|정정|시작/);
    for (const entry of [entries.nth(2), entries.nth(3)]) {
      assert.match(await entry.innerText(), /시험 가공 작업자.*[0-9]{2}:[0-9]{2}/);
      assert.match(await entry.innerText(), /ERP 입고 완료 · 관리자 시험 입고 관리자 · [0-9]{2}\. [0-9]{2}\. [0-9]{2}:[0-9]{2}/);
    }
    await entries.last().scrollIntoViewIfNeeded();
    await page.screenshot({path:'audit/machining-final-history-v1.4.209.png'});
    await receipt.getByRole('button',{name:'ERP 입고 확인 취소 · 2번째 3개',exact:true}).click();
    await page.locator('#action-description').getByText('3개 ·', {exact:false}).waitFor();
    await page.locator('#action-confirm').click();
    await receipt.getByRole('button',{name:'ERP 입고 처리 확인',exact:true}).waitFor();
    await receipt.getByRole('button',{name:'ERP 입고 확인 취소',exact:true}).waitFor();
    assert.match(await entries.nth(2).innerText(), /ERP 입고 완료/);
    assert.doesNotMatch(await entries.nth(3).innerText(), /ERP 입고 완료/);
    await details.locator('.close').click();
    await page.getByRole('button',{name:'입고 확인 필요 1',exact:true}).click();
    const row = page.locator('#machining-orders tbody tr');
    assert.equal(await row.count(),1);
    assert.equal(await row.locator('.machining-quantity').innerText(),'5/5');
    assert.equal(await row.locator('.machining-receipt-needed').innerText(),'입고 확인 필요 · 3개');
    await page.getByRole('button',{name:'진행 1',exact:true}).click();
    await page.getByRole('button',{name:'TEST-BASE-520L 작업 열기',exact:true}).click();
    assert.equal(await entries.count(),0);
    assert.equal(await history.textContent(),'완료된 작업이 없습니다.');
    console.log('PASS: machining history displays current completions and receipt administrators only');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
