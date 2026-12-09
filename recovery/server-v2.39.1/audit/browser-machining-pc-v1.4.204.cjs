const assert = require('node:assert/strict');
const { chromium } = require('playwright');

(async () => {
  const [base,name,value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    const context=await browser.newContext({viewport:{width:1050,height:680}});
    await context.addCookies([{name,value,url:base}]);
    const page=await context.newPage();
    await page.goto(base+'/machining-admin');
    await page.getByRole('link',{name:'가공 PC 알림 연결',exact:true}).click();
    await page.waitForURL(base+'/machining-admin/pc-alert');
    const download=page.getByRole('link',{name:'PC 알림 파일',exact:true});
    assert.match(await download.getAttribute('href'), /Windows-x64-v1\.4\.204\.zip$/);
    await page.screenshot({path:'audit/pc-machining-alert-connection-v1.4.204.png'});
    await page.getByRole('button',{name:'연결 코드 만들기',exact:true}).click();
    const code=page.locator('#code');
    assert.match(await code.inputValue(), /#[A-Za-z0-9_-]{43}$/);
    console.log('PASS: named administrator can open the PC alert setup and generate a one-use connection code');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
