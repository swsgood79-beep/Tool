const {chromium}=require('playwright');const assert=require('assert');const fs=require('fs');
(async()=>{
 const [origin,raw]=process.argv.slice(2),config=JSON.parse(raw);const browser=await chromium.launch({executablePath:'/usr/bin/chromium',headless:true,args:['--no-sandbox']});const results=[];
 for(const width of [320,390,430,1100])for(const theme of ['light','dark']){
  const context=await browser.newContext({viewport:{width,height:1100},colorScheme:theme});await context.addCookies([{...config.owner,url:origin}]);const page=await context.newPage(),errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.goto(origin+'/machining-admin');
  for(const text of ['입고 연동 구조 진단','입고 저장 로직 확인','실제 입고 과정 관찰','ERP 화면 인식 확인','관찰 시작','관찰 종료','이전 관찰 정리'])assert(!(await page.locator('main').innerText()).includes(text),text);
  assert.equal(await page.locator('#erp-observer-panel,#erp-ui-receipt-panel,#erp-receipt-title').count(),0);
  assert.equal(await page.getByRole('link',{name:'ERP 검사성적서 엑셀',exact:true}).count(),1);assert.equal(await page.locator('#erp-db-sync-form').count(),1);
  await page.locator('.erp-db-panel>summary').click();await page.getByRole('button',{name:'DB 연결 확인',exact:true}).click();
  await page.locator('#erp-db-check-status').filter({hasText:'DB 연결·구조 조회 완료'}).waitFor();
  const download=await context.request.get(origin+'/machining-admin/db-check/download');assert.equal(download.status(),200);const report=await download.json();assert.equal(report.status,'ok');assert(!('receipt_metadata' in report)&&!('ui_receipt' in report)&&!('observation' in report));
  await page.getByRole('button',{name:'DB 발주 미리보기',exact:true}).click();await page.locator('#erp-db-check-status').filter({hasText:'발주 미리보기 0행 조회 완료'}).waitFor();
  assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));await page.locator('.erp-db-panel').screenshot({path:`audit/erp-readonly-${width}-${theme}-v1.4.133.png`});
  await page.goto(origin+'/?design-tab=orders');const card=page.locator(`.admin-project[data-project="${config.id}"]`);await page.waitForFunction(id=>document.querySelector(`[data-project="${id}"] .order-outstanding-button`)?.dataset.state==='ready',config.id);await card.locator('.order-outstanding-button').click();
  const dialog=page.locator('.outstanding-dialog');await dialog.getByText('발주번호 TEST-PO-0001',{exact:true}).waitFor();assert.equal(await dialog.locator('input[type=number],.receipt-helper').count(),0);assert(await dialog.evaluate(e=>e.scrollWidth<=e.clientWidth+1));
  await dialog.screenshot({path:`audit/readonly-purchase-${width}-${theme}-v1.4.133.png`});assert.deepEqual(errors,[]);
  results.push({width,theme,result:'pass',scope:'Actual simplified admin DB panel: retired actions absent, connection/preview/download work; certificate export link and read-only per-item purchase preserved. Synthetic ERP data.'});await context.close();
 }
 await browser.close();fs.writeFileSync('audit/browser-release-v1.4.133.json',JSON.stringify({results},null,2)+'\n');
})().catch(e=>{console.error(e);process.exit(1)});
