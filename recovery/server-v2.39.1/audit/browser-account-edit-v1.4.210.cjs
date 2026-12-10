const {chromium} = require('playwright');
const assert = require('node:assert/strict');
(async () => {
  const [base, name, value] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium', args:['--no-sandbox']});
  try {
    const context = await browser.newContext({viewport:{width:1160,height:900}});
    await context.addCookies([{name,value,url:base}]);
    const page = await context.newPage();
    await page.goto(base+'/admin-accounts');
    const row = page.getByRole('row').filter({hasText:'synthetic-operator'});
    const edit = row.locator('.account-edit-form');
    await row.getByText('계정 수정',{exact:true}).click();
    await edit.locator('select[name=role]').selectOption('worker');
    await edit.getByRole('button',{name:'계정 저장'}).click();
    await page.waitForURL('**/admin-accounts?saved=1');
    await row.getByRole('cell',{name:'일반 작업자',exact:true}).waitFor();
    await row.getByText('사용 중지',{exact:true}).waitFor();
    assert.equal(await row.getByText('메뉴 권한',{exact:true}).count(),0);
    await row.getByText('계정 수정',{exact:true}).click();
    await row.locator('.account-delete summary').click();
    await row.screenshot({path:'audit/admin-account-edit-v1.4.210.png'});
    const deletion = row.locator('.account-delete form');
    await deletion.getByRole('button',{name:'계정 삭제',exact:true}).click();
    assert.equal(await row.count(),1);
    await deletion.getByRole('checkbox').check();
    await deletion.getByRole('button',{name:'계정 삭제',exact:true}).click();
    await row.waitFor({state:'detached'});
    assert.equal(await page.getByRole('row').filter({hasText:'wssong'}).getByText('계정 삭제',{exact:true}).count(),0);
    console.log('PASS: representative can edit existing roles and delete accounts after confirmation');
  } finally { await browser.close(); }
})().catch(error => { console.error(error); process.exit(1); });
