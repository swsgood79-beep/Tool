const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rm} = require('node:fs/promises');
const {createServer} = require('node:net');
const {tmpdir} = require('node:os');
const {join} = require('node:path');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require('playwright');

(async () => {
  const folder = await mkdtemp(join(tmpdir(), 'alpha-browser-restart-'));
  const probe = createServer();
  probe.listen(0, '127.0.0.1');
  await once(probe, 'listening');
  const address = '127.0.0.1:' + probe.address().port;
  await new Promise((resolve, reject) => probe.close(error => error ? reject(error) : resolve()));
  const base = 'http://' + address;
  const binary = process.argv[2];
  let processHandle, exited, browser;
  async function stop() {
    if (!processHandle) return;
    processHandle.kill('SIGINT');
    const [code] = await exited;
    processHandle = null;
    assert.equal(code, 0);
  }
  async function start() {
    processHandle = spawn(binary, ['-no-browser','-data',folder,'-listen',address], {stdio:'inherit'});
    exited = once(processHandle, 'exit');
    for (let i = 0; i < 100; i++) {
      try {
        const response = await fetch(base + '/login');
        if (response.ok) return;
      } catch {}
      await delay(100);
    }
    throw Error('Synthetic server did not start');
  }
  try {
    await start();
    browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox']});
    const page = await browser.newPage({viewport:{width:1100,height:830}});
    await page.goto(base+'/login');
    await page.locator('[name=password]').fill('SyntheticPassword186!');
    await page.locator('[name=confirm]').fill('SyntheticPassword186!');
    await page.getByRole('button',{name:'비밀번호 설정',exact:true}).click();
    await page.waitForURL(base+'/');
    await page.locator('#admin-account-config').waitFor({state:'attached'});
    await stop();
    await start();
    await page.reload();
    assert.equal(page.url(),base+'/');
    await page.locator('#admin-account-config[data-owner=true]').waitFor({state:'attached'});
    await page.screenshot({path:'audit/browser-session-restored-v1.4.186.png'});
    console.log('PASS: representative administrator stays signed in after real graceful process restart');
  } finally {
    if (browser) await browser.close();
    await stop();
    await rm(folder,{recursive:true,force:true});
  }
})().catch(error=>{console.error(error);process.exit(1);});
