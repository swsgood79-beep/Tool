const assert = require('node:assert/strict');
const {chromium} = require('playwright');

(async () => {
  const [base,path,name,allowed,denied]=process.argv.slice(2);
  const browser=await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    for (const width of [390,1100]) {
      const ctx=await browser.newContext({viewport:{width,height:850}});
      const page=await ctx.newPage();
      const header=page.locator('.design-header');
      await page.goto(base+path);
      await header.getByRole('link',{name:'로그인',exact:true}).waitFor();
      assert.equal(await page.locator('.worker-machining-admin-button').count(),0);
      await ctx.addCookies([{name,value:denied,url:base}]);
      await page.reload();
      await header.getByRole('link',{name:'내 업무',exact:true}).waitFor();
      assert.equal(await page.locator('.worker-machining-admin-button').count(),0);

      await ctx.addCookies([{name,value:allowed,url:base}]);
      await page.reload();
      const shortcut=header.getByRole('link',{name:'가공팀 관리',exact:true});
      await shortcut.waitFor();
      const box=await shortcut.boundingBox();
      assert(box.x>width/2&&box.x+box.width<=width);
      if(width===390)await page.screenshot({path:'audit/worker-machining-shortcut-v1.4.199.png'});
      await shortcut.click();
      await page.waitForURL(base+'/machining-admin');
      await page.goto(base+path);
      await page.evaluate(()=>localStorage.setItem('alpha-design-default-v2','classic'));
      await page.reload();
      await page.locator('header .worker-machining-admin-button:visible').waitFor();
      await ctx.close();
    }
    console.log('PASS: authorized machining shortcut is visible in worker headers only for permitted managers');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
