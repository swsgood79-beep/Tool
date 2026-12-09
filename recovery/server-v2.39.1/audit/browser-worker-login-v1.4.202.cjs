const {chromium} = require('playwright');
const assert = require('node:assert/strict');

(async () => {
  const [base, board, password] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath: '/usr/bin/chromium', args: ['--no-sandbox']});
  try {
    const workPath = '/work/' + board;
    const roles = [
      {role: 'purchasing', width: 1100, dest: '/purchasing', forbidden: ['/machining', '/admin-accounts']},
      {role: 'machining', width: 390, dest: '/machining', forbidden: ['/purchasing', '/admin-accounts']},
      {role: 'admin', width: 390, dest: workPath, forbidden: ['/purchasing-admin', '/inspection-requests', '/admin-accounts']},
    ];
    for (const {role, width, dest, forbidden} of roles) {
      const ctx = await browser.newContext({viewport: {width, height: 850}});
      const page = await ctx.newPage();
      await page.goto(base + '/work/' + board);
      const header = page.locator('.design-header');
      const login = header.getByRole('link', {name: '로그인', exact: true});
      await login.waitFor({timeout:5000}).catch(async error => {
        console.log(await page.locator("header, .design-header").evaluateAll(nodes => nodes.map(node => node.outerHTML.slice(0,1200))));
        throw error;
      });
      await page.locator('.work-list .work-item').first().waitFor();
      const box = await login.boundingBox();
      assert(box.x > width / 2 && box.x + box.width <= width);
      // The classic header also exposes the same optional entry.
      await page.evaluate(() => localStorage.setItem('alpha-design-default-v2', 'classic'));
      await page.reload();
      const classic = page.locator('header').getByRole('link', {name:'로그인', exact:true});
      await classic.waitFor();
      await classic.click();
      await page.locator('[name=username]').fill('qa_' + role);
      await page.locator('[name=password]').fill(password);
      await page.getByRole('button', {name: '로그인', exact: true}).click();
      await page.waitForURL(base + dest);
      assert.equal((await page.request.get(base + dest)).status(), 200);
      for (const path of forbidden) {
        assert.equal((await page.request.get(base + path)).status(), 403, role + ' ' + path);
      }
      if (role === 'admin') {
        await page.evaluate(() => localStorage.removeItem('alpha-design-default-v2'));
        await page.reload();
        const shortcut = page.locator('.design-header').getByRole('link', {name:'가공팀 관리', exact:true});
        await shortcut.waitFor();
        await shortcut.click();
        await page.waitForURL(base + '/machining-admin');
        const titleBar = page.locator('.page-title');
        const returnToWorker=titleBar.getByRole('link',{name:'작업자 화면',exact:true});
        await returnToWorker.waitFor();
        assert.equal(await titleBar.getByRole('link',{name:'관리자 화면',exact:true}).count(),0);
        const buttonBox=await returnToWorker.boundingBox();
        assert(buttonBox.x>width/2 && buttonBox.x+buttonBox.width<=width);
        await page.screenshot({path:'audit/machining-return-worker-v1.4.202.png'});
        await returnToWorker.click();
        await page.waitForURL(base + workPath);
        await shortcut.waitFor();
        await shortcut.click();
        await page.waitForURL(base + '/machining-admin');
        await page.goto(base + '/team-menu');
        assert.equal(await page.getByRole('link', {name:'구매팀 메뉴'}).count(),0);
        await page.getByRole('link',{name:'작업자 화면',exact:true}).click();
        await page.waitForURL(base + workPath);
        await shortcut.waitFor();
      }
      await ctx.close();
    }
    console.log('PASS: machining-only administrator can switch between worker and machining management without signing in again');
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exit(1); });
