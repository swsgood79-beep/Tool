const {chromium}=require('playwright');const assert=require('assert');const fs=require('fs');
(async()=>{
 async function robotContrast(dialog,theme,width){
  const info=await dialog.locator('.outstanding-body>section>h3').first().evaluate(e=>{
   const s=getComputedStyle(e),b=e.getBoundingClientRect(),parent=e.parentElement.parentElement.getBoundingClientRect();
   const rgb=v=>v.match(/[\d.]+/g).slice(0,3).map(Number);
   const luma=v=>rgb(v).map(x=>x/255).map(x=>x<=0.04045?x/12.92:((x+0.055)/1.055)**2.4).reduce((sum,x,i)=>sum+x*[0.2126,0.7152,0.0722][i],0);
   const a=luma(s.color),c=luma(s.backgroundColor);
   return {text:e.textContent,children:e.childElementCount,color:s.color,bg:s.backgroundColor,contrast:(Math.max(a,c)+0.05)/(Math.min(a,c)+0.05),weight:Number(s.fontWeight),accent:s.borderLeftWidth,border:s.borderTopWidth,wrap:e.scrollWidth<=e.clientWidth+1,inside:b.x>=parent.x&&b.x+b.width<=parent.x+parent.width+1,lines:b.height>parseFloat(s.lineHeight)+22};
  });
  assert.equal(info.text,'TEST-ROBOT-A-LONG-1234567890123456789012345678901234567890');assert.equal(info.children,0,'no extra robot label or button');assert(info.contrast>=4.5,'robot code contrast');assert(info.weight>=700);assert.equal(info.accent,'4px');assert.equal(info.border,'1px');assert(info.wrap&&info.inside,'whole robot code wraps within body');if(width<=430)assert(info.lines,'long code wraps on mobile');
  assert.equal(info.bg,theme==='dark'?'rgb(21, 54, 75)':'rgb(237, 246, 255)');assert.equal(info.color,theme==='dark'?'rgb(169, 237, 255)':'rgb(21, 77, 139)');
  return info.contrast;
 }
 const [origin,raw]=process.argv.slice(2),config=JSON.parse(raw);const browser=await chromium.launch({executablePath:'/usr/bin/chromium',headless:true,args:['--no-sandbox']});const results=[];
 for(const role of ['worker','admin'])for(const width of [320,390,430,1100])for(const theme of ['light','dark']){
  const height=width===320&&theme==='dark'?480:1000,context=await browser.newContext({viewport:{width,height},colorScheme:theme});if(role==='admin')await context.addCookies([{...config.owner,url:origin}]);
  await context.request.get(origin+'/synthetic-outstanding138-mode?value=normal');const page=await context.newPage(),errors=[];page.on('pageerror',e=>errors.push(e.message));await page.goto(origin+(role==='admin'?'/?design-tab=orders':'/work/'+config.board));
  const card=page.locator(`${role==='admin'?'.admin-project':'.work-item'}[data-project="${config.id}"]`);await page.waitForFunction(id=>document.querySelector(`[data-project="${id}"] .order-outstanding-button`)?.dataset.state==='ready',config.id);await card.locator('.order-outstanding-button').click();
  const dialog=page.locator('.outstanding-dialog'),header=dialog.locator('.outstanding-header'),body=dialog.locator('.outstanding-body'),search=header.locator('input[type=search]'),submit=header.getByRole('button',{name:'검색',exact:true}),status=header.locator('[role=status]');
  await status.filter({hasText:/^6품목$/}).waitFor();assert.equal(await dialog.locator('thead').count(),role==='admin'?4:2);assert.equal(await dialog.locator('th').count(),role==='admin'?20:10);assert.equal(await dialog.locator('.outstanding-item').count(),6);assert.equal(await dialog.locator('.outstanding-purchase').count(),role==='admin'?4:0);
  if(role==='admin'){
   const sections=dialog.locator('.outstanding-body>section'),tables=sections.nth(0).locator('table');
   assert.equal(await tables.count(),2);assert((await tables.nth(0).locator('caption').innerText()).includes('TEST-PO-00317'));assert.deepEqual((await tables.nth(0).locator('tbody tr').allTextContents()).map(x=>x.includes('ENCODER')?'ENCODER':x.includes('SCALE')?'SCALE':x),['ENCODER','SCALE']);assert((await tables.nth(1).locator('caption').innerText()).includes('TEST-PO-00327'));assert.equal(await sections.nth(1).locator('caption.outstanding-purchase').count(),2);
   for(const table of await dialog.locator('table').all()){
    const caption=await table.locator('caption').boundingBox(),labels=await table.locator('thead').boundingBox(),item=await table.locator('tbody tr').first().boundingBox();
    assert(caption.y+caption.height<=labels.y+1&&labels.y+labels.height<=item.y+1,'purchase number must precede column labels and items');
   }
  }
  assert.equal(await dialog.locator('input[type=number],input[type=checkbox],.receipt-helper').count(),0);
  assert((await dialog.locator('.outstanding-item').first().innerText()).includes('TEST-PART-ENCODER-12345678901234567890123456789012345678901234567890'));
  assert(await page.evaluate(()=>document.documentElement.scrollWidth<=innerWidth));assert(await dialog.evaluate(e=>e.scrollWidth<=e.clientWidth+1));assert(await body.evaluate(e=>e.scrollWidth>e.clientWidth));
  const contrast=await robotContrast(dialog,theme,width);
  await dialog.screenshot({path:`audit/outstanding-${role}-${width}-${theme}-v1.4.138.png`});
  if(width===390&&theme==='dark'){
   await page.evaluate(()=>document.documentElement.dataset.alphaTheme='light');await robotContrast(dialog,'light',width);
   await dialog.screenshot({path:`audit/outstanding-forced-light-${role}-v1.4.138.png`});
   await page.emulateMedia({colorScheme:'light'});await page.evaluate(()=>document.documentElement.dataset.alphaTheme='dark');await robotContrast(dialog,'dark',width);
   await dialog.screenshot({path:`audit/outstanding-forced-dark-${role}-v1.4.138.png`});
   await page.emulateMedia({colorScheme:'dark'});await page.evaluate(()=>document.documentElement.dataset.alphaTheme='system');
  }

  for(const [query,count] of [['TEST-PART-ENCODER',1],['BASE',1],['가상 공급사 B',1],['TEST-PO-00317',role==='admin'?3:0],['DOES-NOT-EXIST',0]]){
   await search.fill(query);await submit.click();await status.filter({hasText:new RegExp(`^6품목 중 ${count}품목$`)}).waitFor();assert.equal(await dialog.locator('.outstanding-item').count(),count);if(!count){assert((await body.innerText()).includes('검색 결과가 없습니다'));assert(!(await status.innerText()).includes('미입고 없음'));}
  }
  await search.fill('');await submit.click();await status.filter({hasText:/^6품목$/}).waitFor();
  await context.request.get(origin+'/synthetic-outstanding138-mode?value=long');await header.getByRole('button',{name:'새로고침',exact:true}).click();await status.filter({hasText:/^60품목$/}).waitFor();assert.equal(await dialog.locator('.outstanding-item').count(),60);
  assert(await body.evaluate(e=>e.scrollHeight>e.clientHeight&&e.clientHeight>30));
  for(const th of await dialog.locator('thead th').all())assert.equal(await th.evaluate(e=>getComputedStyle(e).position),'static','admin generic sticky header must be overridden');
  const movingHead=dialog.locator('thead').first(),movingCell=dialog.locator('th').first(),movingRow=dialog.locator('.outstanding-item').first();
  const headStart=await movingHead.boundingBox(),cellStart=await movingCell.boundingBox(),rowStart=await movingRow.boundingBox();
  const dy=await body.evaluate(e=>{e.scrollTop=120;return e.scrollTop});
  const headEnd=await movingHead.boundingBox(),cellEnd=await movingCell.boundingBox(),rowEnd=await movingRow.boundingBox();
  assert(Math.abs(headEnd.y-headStart.y+dy)<1&&Math.abs(cellEnd.y-cellStart.y+dy)<1&&Math.abs(rowEnd.y-rowStart.y+dy)<1,'table labels and data must move equally in vertical scroll');
  await dialog.screenshot({path:`audit/outstanding-midscroll-${role}-${width}-${theme}-v1.4.138.png`});await body.evaluate(e=>e.scrollTop=0);
  const box1=await header.boundingBox();await body.evaluate(e=>{e.scrollTop=e.scrollHeight;e.scrollLeft=e.scrollWidth});const box2=await header.boundingBox();assert(Math.abs(box1.y-box2.y)<1&&Math.abs(box1.x-box2.x)<1);assert.equal(await dialog.evaluate(e=>e.scrollTop),0);assert(await body.evaluate(e=>e.scrollTop>0&&e.scrollLeft>0));
  const lastDue=await dialog.locator('.outstanding-item').last().locator('td').last().boundingBox(),bodyBox=await body.boundingBox();assert(lastDue.x>=bodyBox.x&&lastDue.x+lastDue.width<=bodyBox.x+bodyBox.width+1,'last robot due column remains reachable at horizontal end');
  const bounds=await dialog.boundingBox();assert(bounds.y>=0&&bounds.y+bounds.height<=height+1);assert(await dialog.locator('.outstanding-scroll-hint').isVisible());await dialog.screenshot({path:`audit/outstanding-scrolled-${role}-${width}-${theme}-v1.4.138.png`});
  if(role==='worker'&&width===390&&theme==='light'){
   await context.request.get(origin+'/synthetic-outstanding138-mode?value=error');await header.getByRole('button',{name:'새로고침',exact:true}).click();await status.locator('xpath=self::*[contains(@class,"outstanding-error")]').waitFor();assert(!(await status.innerText()).includes('미입고 없음'));assert.equal(await body.locator('tr').count(),0);
   await context.request.get(origin+'/synthetic-outstanding138-mode?value=zero');await header.getByRole('button',{name:'새로고침',exact:true}).click();await status.filter({hasText:'미입고 없음'}).waitFor();
  }
  await context.request.get(origin+'/synthetic-outstanding138-mode?value=compact');await header.getByRole('button',{name:'새로고침',exact:true}).click();await status.filter({hasText:/^6품목$/}).waitFor();
  const compact=await body.evaluate(e=>{
   const cells=[...e.querySelectorAll('.outstanding-item td:nth-child(2)')];
   let text=0;for(const cell of cells){const range=document.createRange();range.selectNodeContents(cell);text=Math.max(text,range.getBoundingClientRect().width);}
   return {column:cells[0].getBoundingClientRect().width,text,position:getComputedStyle(e.querySelector('.outstanding-item td')).position,table:e.querySelector('table').getBoundingClientRect().width};
  });
  assert(compact.column-compact.text<28&&compact.column<230,'part column must fit real content with only cell padding');assert.equal(compact.position,'static');assert.equal(await dialog.locator('th').nth(2).evaluate(e=>getComputedStyle(e).whiteSpace),'nowrap');assert(compact.table<850,'short codes must not force old 900px table');
  await dialog.screenshot({path:`audit/outstanding-compact-${role}-${width}-${theme}-v1.4.138.png`});
  const nameCell=dialog.locator('.outstanding-item').first().locator('td').nth(0),partCell=dialog.locator('.outstanding-item').first().locator('td').nth(1);
  const nameBefore=await nameCell.boundingBox(),partBefore=await partCell.boundingBox(),headBefore=await header.boundingBox();
  const shift=await body.evaluate(e=>{e.scrollLeft=90;return e.scrollLeft});
  if(shift>0){
   const nameAfter=await nameCell.boundingBox(),partAfter=await partCell.boundingBox(),headAfter=await header.boundingBox();
   assert(Math.abs(nameAfter.x-nameBefore.x+shift)<1&&Math.abs(partAfter.x-partBefore.x+shift)<1,'item and part must move together');
   assert(nameAfter.x+nameAfter.width<=partAfter.x+1,'name must never cover part');assert(Math.abs(headBefore.x-headAfter.x)<1);
   await dialog.screenshot({path:`audit/outstanding-horizontal-${role}-${width}-${theme}-v1.4.138.png`});
  }
  await header.getByRole('button',{name:'닫기',exact:true}).click();assert.deepEqual(errors,[]);results.push({role,width,height,theme,robot_code_contrast:contrast,result:'pass',scope:'Actual readonly popup: admin PO caption precedes each table header, generic sticky table headers overridden and equal vertical displacement with data verified; robot code only/no label, themed background/border/contrast and full wrap, explicit light/dark overrides OS tested at390; worker PO omitted, admin PO grouped per robot with intact rows, actual-code fixture, five columns, local search, fixed header with body XY scrolling, short viewport, refresh/error/zero handling'});await context.close();
 }
 const context=await browser.newContext({viewport:{width:390,height:800}});await context.addCookies([{...config.owner,url:origin}]);await context.request.get(origin+'/synthetic-outstanding138-mode?value=normal');const page=await context.newPage();await page.goto(origin+'/work/'+config.board);assert.equal(await page.locator('#order-outstanding-config').getAttribute('data-show-purchase'),'false');await context.close();
 await browser.close();fs.writeFileSync('audit/browser-release-v1.4.138.json',JSON.stringify({results},null,2)+'\n');
})().catch(e=>{console.error(e);process.exit(1)});
