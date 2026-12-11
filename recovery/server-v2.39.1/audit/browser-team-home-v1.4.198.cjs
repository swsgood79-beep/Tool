const assert = require('node:assert/strict');
const {chromium} = require('playwright');

(async () => {
  const [base, name, owner, member, board, quiet] = process.argv.slice(2);
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
  try {
    const desktop = await browser.newContext({viewport:{width:1100,height:940}});
    await desktop.addCookies([{name,value:owner,url:base}]);
    const admin = await desktop.newPage();
    const all = admin.locator('main .design-menu');
    const toolbar = admin.locator('main .team-home-toolbar');
    const alert = admin.locator('#team-alert-dialog');
    const badge = toolbar.locator('#team-alert-button');
    await admin.goto(base+'/?design-tab=menu');
    await all.waitFor({state:'visible'});
    await alert.getByRole('button',{name:'알림 닫기'}).click();
    assert.equal(await all.locator('.team-menu-cards,#team-alert-button').count(),0);
    assert.equal(await all.getByRole('button',{name:'PC 팝업 알림 켜기'}).isVisible(),true);
    await admin.screenshot({path:'/tmp/alpha-team-all-menu-v1.4.237.png'});

    await admin.locator('.design-bottom-nav [data-tab=home]').click();
    await toolbar.getByRole('link',{name:'가공팀 메뉴'}).waitFor();
    assert.deepEqual(await toolbar.locator('#team-home-menu nav > a:visible').allTextContents(),['구매팀 메뉴','생산팀 메뉴','가공팀 메뉴']);
    assert.equal(await badge.innerText(),'1');
    assert.equal(await badge.getAttribute('aria-label'),'가공 완료 알림 1');
    const wrapper = await toolbar.boundingBox();
    const teamLink = await toolbar.getByRole('link',{name:'가공팀 메뉴'}).boundingBox();
    const badgeBox = await badge.boundingBox();
    assert(badgeBox.x>=teamLink.x+teamLink.width);
    assert(wrapper.x+wrapper.width-(badgeBox.x+badgeBox.width)<24);
    await admin.screenshot({path:'/tmp/alpha-team-home-menu-v1.4.237.png'});
    await badge.click();
    const [receipt] = await Promise.all([desktop.waitForEvent('page'),alert.getByRole('button',{name:'확인',exact:true}).click()]);
    await receipt.waitForURL(base+'/machining-admin?filter=receipt');
    await admin.goto(base+'/');
    await toolbar.getByRole('link',{name:'가공팀 메뉴'}).waitFor();
    assert.equal(await badge.isVisible(),false);

    await admin.goto(base+'/admin-accounts');
    const row=admin.getByRole('row').filter({hasText:'other179'});
    await row.getByText('메뉴 권한',{exact:true}).click();
    assert.ok(await row.getByRole('checkbox',{name:'가공팀 메뉴',exact:true}).isChecked());
    const alerts=row.getByRole('checkbox',{name:'가공 완료 알림 받기',exact:true});
    assert.ok(await alerts.isChecked());
    await alerts.uncheck();
    await Promise.all([admin.waitForNavigation(),row.getByRole('button',{name:'권한 저장',exact:true}).click()]);
    await row.getByText('메뉴 권한',{exact:true}).click();
    assert.equal(await alerts.isChecked(),false);
    const quietContext=await browser.newContext({viewport:{width:1100,height:940}});
    await quietContext.addCookies([{name,value:quiet,url:base}]);
    const quietPage=await quietContext.newPage();
    await quietPage.goto(base+'/');
    const quietLink=quietPage.locator('#team-home-menu').getByRole('link',{name:'가공팀 메뉴'});
    await quietLink.waitFor();
    await quietLink.click();
    await quietPage.waitForURL(base+'/machining-admin');
    assert.equal(await quietPage.locator('#team-alert-button').isVisible(),false);
    assert.equal(await quietPage.getByRole('button',{name:'PC 팝업 알림 켜기'}).isVisible(),false);
    assert.equal(await quietPage.locator('#team-alert-dialog').isVisible(),false);
    console.log('PASS: an administrator can keep the machining menu while opting out of all machining completion alerts');

    const mobile = await browser.newContext({viewport:{width:390,height:840},colorScheme:'dark'});
    await mobile.addCookies([{name,value:member,url:base}]);
    const limited = await mobile.newPage();
    await limited.goto(base+'/');
    const limitedMenu=limited.locator('#team-home-menu');
    await limitedMenu.getByRole('link',{name:'생산팀 메뉴'}).waitFor();
    assert.deepEqual(await limitedMenu.locator('a:visible').allTextContents(),['생산팀 메뉴']);
    assert(await limited.evaluate(()=>document.documentElement.scrollWidth<=innerWidth+1));

    const worker = await browser.newPage({viewport:{width:390,height:840}});
    await worker.goto(base+'/work/'+encodeURIComponent(board)+'?design-tab=menu');
    await worker.locator('main .design-menu').waitFor({state:'visible'});
    assert.equal(await worker.locator('#team-home-menu,a[href="/machining-admin"]').count(),0);
    console.log('PASS: team shortcuts moved to home, unread badge works, public worker menu stays private');
  } finally {
    await browser.close();
  }
})().catch(error=>{console.error(error);process.exit(1);});
