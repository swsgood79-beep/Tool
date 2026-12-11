const assert = require('node:assert/strict');
const { chromium } = require('playwright');

(async () => {
  const [base,worker,name,value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    for (const width of [390,1100]) {
      const height=880;
      const ctx=await browser.newContext({viewport:{width,height}});
      await ctx.addCookies([{name,value,url:base}]);
      const page=await ctx.newPage();
      await page.goto(base+worker);
      const alert=page.locator('#team-alert-dialog[open]');
      await alert.locator('.team-alert-project').getByText('브라우저 알림 시험').waitFor();
      assert.equal(await page.locator('#team-alert-dialog:modal').count(),0);
      assert.equal(await page.locator('.design-menu .team-notification-settings').count(),0);
      const box=await alert.boundingBox();
      assert(box.x>0 && box.y>0 && width-(box.x+box.width)<=19 && height-(box.y+box.height)<=100);
      if(width===1100) {
        await page.screenshot({path:'audit/machining-worker-alert-v1.4.203.png'});
        const [receipt]=await Promise.all([ctx.waitForEvent('page'),alert.getByRole('button',{name:'확인',exact:true}).click()]);
        await receipt.waitForURL(base+'/machining-admin?filter=receipt');
        await receipt.getByRole('button',{name:'가공 완료 알림 0',exact:true}).waitFor();
      }
      await ctx.close();
    }
    const management=await browser.newContext({viewport:{width:1100,height:880}});
    await management.addCookies([{name,value,url:base}]);
    const page=await management.newPage();
    await page.goto(base+'/machining-admin');
    await page.getByRole('button',{name:'가공 완료 알림 0',exact:true}).waitFor();
    assert.equal(await page.locator('#team-alert-dialog[open]').count(),0);
    console.log('PASS: named manager receives a docked alert on the worker page and acknowledges it independently');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
