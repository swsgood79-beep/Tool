const assert = require('node:assert/strict');
const {chromium} = require('playwright');

(async () => {
  const [base, name, owner, member, board] = process.argv.slice(2);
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
    await admin.screenshot({path:'audit/team-all-menu-v1.4.198.png'});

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
    await admin.screenshot({path:'audit/team-home-menu-v1.4.198.png'});
    await badge.click();
    await alert.getByRole('button',{name:'확인',exact:true}).click();
    await admin.waitForURL(base+'/machining-admin?filter=receipt');
    await admin.goto(base+'/');
    await toolbar.getByRole('link',{name:'가공팀 메뉴'}).waitFor();
    assert.equal(await badge.isVisible(),false);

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
