const {chromium} = require('playwright');
const assert = require('node:assert/strict');
(async () => {
  const [base, raw] = process.argv.slice(2);
  const cfg = JSON.parse(raw);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium', args:['--no-sandbox']});
  try {
    const worker = await browser.newContext();
    const request = await worker.request.post(base + '/complete/' + cfg.board, {
      form:{project:cfg.project, submission:cfg.submission, inspection:'setting', worker:'가상 작업자'}, maxRedirects:0
    });
    assert.equal(request.status(), 303);
    const admin = await browser.newContext({viewport:{width:390,height:844},userAgent:'AlphaAdminAndroid/1.0.11'});
    await admin.addCookies([{name:cfg.cookie,value:cfg.value,url:base}]);
    const page = await admin.newPage();
    const path = '/projects/' + cfg.project + '/inspection';
    const read = page.waitForResponse(r => /\/records\/\d+\/read$/.test(new URL(r.url()).pathname));
    await page.goto(base + path);
    assert.equal((await read).status(),200);
    const complete = page.getByRole('button',{name:'세팅검사 완료',exact:true});
    await complete.waitFor();
    await Promise.all([
      page.waitForResponse(r => new URL(r.url()).pathname === path && r.request().method() === 'POST' && r.status() === 303),
      complete.click()
    ]);
    const badge = page.locator('.review-stage .badge.success').first();
    await badge.waitFor();
    assert.equal((await badge.innerText()).trim(),'검사 완료');
    await page.reload();
    await badge.waitFor();
    assert.equal(await complete.count(),0);
    await page.screenshot({path:'audit/inspection-completed-phone-v1.4.183.png',fullPage:true});
  } finally { await browser.close(); }
})().catch(e => { console.error(e);process.exit(1); });
