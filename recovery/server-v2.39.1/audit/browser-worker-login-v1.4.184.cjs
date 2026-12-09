const {chromium} = require('playwright');
const assert = require('node:assert/strict');

(async () => {
  const [base, board, password] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath: '/usr/bin/chromium', args: ['--no-sandbox']});
  try {
    const roles = [
      {role: 'purchasing', width: 1100, dest: '/purchasing', forbidden: ['/machining', '/admin-accounts']},
      {role: 'machining', width: 390, dest: '/machining', forbidden: ['/purchasing', '/admin-accounts']},
      {role: 'admin', width: 390, dest: '/team-menu', forbidden: ['/purchasing-admin', '/inspection-requests', '/admin-accounts']},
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
      if (role !== 'admin') {
        const size = width > 600 ? 'pc' : 'phone';
        await page.screenshot({path: 'audit/worker-login-' + size + '-v1.4.184.png'});
      }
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
        await page.getByRole('link', {name:'가공팀 메뉴'}).first().waitFor();
        assert.equal(await page.getByRole('link', {name:'구매팀 메뉴'}).count(), 0);
      }
      await ctx.close();
    }
  } finally {
    await browser.close();
  }
})().catch(error => { console.error(error); process.exit(1); });
