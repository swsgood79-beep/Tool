const assert = require('node:assert/strict');
const {createServer} = require('node:https');
const {generateKeyPairSync, sign} = require('node:crypto');
const {readFileSync} = require('node:fs');
const {once} = require('node:events');
const {chromium} = require('playwright');
const oldOrigin = 'https://old-alpha-reconnect.trycloudflare.com';
const newOrigin = 'https://new-alpha-reconnect.trycloudflare.com';
const installation = 'a'.repeat(43);
const proof = 'b'.repeat(43);
const {publicKey, privateKey} = generateKeyPairSync('ed25519');
const publicRaw = publicKey.export({format:'der',type:'spki'}).subarray(-32).toString('base64url');

(async () => {
  let online = true, challengeValid = true, accepted = 0, writes = 0;
  const [key, cert] = process.argv.slice(2).map(path=>readFileSync(path));
  const server = createServer({key, cert}, async (req, res) => {
    const current = 'https://' + req.headers.host;
    const url = new URL(req.url, current);
    res.setHeader('Cache-Control','no-store');
    if (current === newOrigin) {
      if (url.pathname === '/browser-reconnect/challenge') {
        const message = 'alpha-reconnect-v1\n' + oldOrigin + '\n' + newOrigin + '\n' + url.searchParams.get('nonce');
        res.setHeader('Access-Control-Allow-Origin', oldOrigin);
        res.setHeader('Content-Type','application/json');
        const signature = sign(null, Buffer.from(challengeValid ? message : message+'wrong'),privateKey);
        return res.end(JSON.stringify({signature:signature.toString('base64url')}));
      }
      if (url.pathname === '/browser-reconnect/restore') {
        let body = '';
        for await (const chunk of req) body += chunk;
        const data = new URLSearchParams(body);
        if (req.method !== 'POST' || data.get('proof') !== proof || req.headers.origin !== oldOrigin) {
          res.writeHead(403);
          return res.end('Invalid synthetic proof');
        }
        accepted++;
        res.writeHead(303, {'Location':data.get('next'),'Set-Cookie':'test_session=restored; Path=/; Secure; HttpOnly; SameSite=Lax'});
        return res.end();
      }
      if (!req.headers.cookie?.includes('test_session=restored')) {
        res.writeHead(401);
        return res.end('Synthetic login cookie not received');
      }
      res.setHeader('Content-Type','text/html');
      return res.end('<!doctype html><html lang="ko"><meta charset="utf-8"><title>알파</title><main><h1>알파 업무 화면</h1><p id="restored">기존 계정으로 연결됐습니다.</p></main></html>');
    }
    if (url.pathname === '/browser-reconnect-sw-v1.4.188.js' || url.pathname === '/browser-reconnect-v1.4.188.js') {
      res.setHeader('Content-Type','text/javascript');
      res.setHeader('Service-Worker-Allowed','/');
      res.setHeader('Content-Security-Policy',"default-src 'none'; script-src 'self'; connect-src 'self' https://api.github.com https://raw.githubusercontent.com https://*.trycloudflare.com");
      return res.end(readFileSync('extras'+url.pathname));
    }
    if (url.pathname === '/browser-reconnect/ping') {
      res.writeHead(online ? 204 : 530);
      return res.end();
    }
    if (req.method === 'POST') writes++;
    if (!online) {
      res.writeHead(530, {'Content-Type':'text/html'});
      return res.end('Cloudflare 1016 synthetic');
    }
    res.setHeader('Content-Type','text/html');
    res.setHeader('Content-Security-Policy',"default-src 'self'; script-src 'self'");
    return res.end('<!doctype html><meta charset="utf-8"><body><main><h1>가상 알파 화면</h1></main>' +
      '<div id="browser-reconnect" hidden data-origin="'+oldOrigin+'" data-installation="'+installation+'" data-proof="'+proof+'" data-key="'+publicRaw+'"></div>' +
      '<script defer src="/browser-reconnect-v1.4.188.js"></script></body>');
  });
  server.listen(0,'127.0.0.1');
  await once(server,'listening');
  const port = server.address().port;
  const browser = await chromium.launch({executablePath:'/usr/bin/chromium',args:['--no-sandbox','--no-proxy-server',
    '--ignore-certificate-errors','--host-resolver-rules=MAP old-alpha-reconnect.trycloudflare.com 127.0.0.1:'+port+
    ', MAP new-alpha-reconnect.trycloudflare.com 127.0.0.1:'+port+', MAP api.github.com ~NOTFOUND, MAP raw.githubusercontent.com ~NOTFOUND']});
  try {
    for (const path of ['/machining','/purchasing','/']) {
      online = true;
      challengeValid = true;
      const context = await browser.newContext({viewport:{width:1100,height:780}});
      await context.route('https://api.github.com/**',r=>r.fulfill({json:[{sha:'a'.repeat(40)}],headers:{'Access-Control-Allow-Origin':'*'}}));
      await context.route('https://raw.githubusercontent.com/**',r=>r.fulfill({
        json:{application:'wanryotalk',version:1,online:true,endpoint:newOrigin,installation},headers:{'Access-Control-Allow-Origin':'*'}
      }));
      const page = await context.newPage();
      await page.clock.install();
      await page.goto(oldOrigin+path);
      await page.waitForFunction(()=>navigator.serviceWorker.controller!==null);
      await page.waitForFunction(()=>new Promise(resolve=>{
        const request = indexedDB.open('alpha-browser-reconnect',1);
        request.onsuccess=()=>{
          const db=request.result;
          if (!db.objectStoreNames.contains('session')) {db.close();resolve(false);return;}
          const item=db.transaction('session').objectStore('session').get('current');
          item.onsuccess=()=>{db.close();resolve(Boolean(item.result));};
        };
        request.onerror=()=>resolve(false);
      }));
      online = false;
      const before = accepted;
      if (path === '/machining') {
        challengeValid = false;
        const result = await page.reload();
        assert.equal(result.status(),503);
        assert.equal(accepted,before);
        assert.equal(new URL(page.url()).origin,oldOrigin);
        await page.screenshot({path:'audit/browser-reconnect-wait-v1.4.188.png'});
        challengeValid = true;
        await page.reload({waitUntil:'commit'});
      } else {
        for (let i=0; i<3 && page.url().startsWith(oldOrigin); i++) {
          await page.clock.runFor(10500);
          await page.waitForTimeout(200);
        }
      }
      await page.waitForURL(newOrigin+path,{timeout:18000});
      await page.locator('#restored').waitFor();
      assert.equal(accepted,before+1);
      assert.equal(writes,0);
      await context.close();
    }
    console.log('PASS: 1016 reload, open tab recovery, verified destination, cross-origin POST and login cookie');
  } finally {
    await browser.close();
    await new Promise(resolve=>server.close(resolve));
  }
})().catch(error=>{console.error(error);process.exit(1);});
