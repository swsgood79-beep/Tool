'use strict';

const workerParams = new URL(self.location.href).searchParams;
const tokenPattern = /^[A-Za-z0-9_-]{43}$/;
const workerBoard = workerParams.get('board') || '';
if (tokenPattern.test(workerBoard)) importScripts('/worker-reconnect-sw-v1.4.49.js');
else {
  self.addEventListener('install', event => event.waitUntil(self.skipWaiting()));
  self.addEventListener('activate', event => event.waitUntil(self.clients.claim()));
}

function reconnectDB(write) {
  return new Promise((resolve, reject) => {
    const open = indexedDB.open('alpha-browser-reconnect', 1);
    open.onupgradeneeded = () => open.result.createObjectStore('session');
    open.onerror = () => reject(open.error);
    open.onsuccess = () => {
      const db = open.result;
      const transaction = db.transaction('session', write ? 'readwrite' : 'readonly');
      const store = transaction.objectStore('session');
      const request = write ? store.put(write, 'current') : store.get('current');
      transaction.oncomplete = () => { db.close(); resolve(request.result); };
      transaction.onabort = () => { db.close(); reject(transaction.error); };
    };
  });
}

self.addEventListener('message', event => {
  const {data, source, ports} = event;
  if (data?.type !== 'save-browser-reconnect' || !source?.url || new URL(source.url).origin !== self.location.origin ||
      data.origin !== self.location.origin || ![data.installation, data.proof, data.key].every(value => typeof value === 'string' && tokenPattern.test(value))) return;
  event.waitUntil(reconnectDB({installation: data.installation, proof: data.proof, key: data.key}).then(
    () => ports[0]?.postMessage(true), () => ports[0]?.postMessage(false)));
});

const repo = 'swsgood79-beep/Tool';
async function reconnectFetch(url, options = {}) {
  return fetch(url, {cache:'no-store', credentials:'omit', redirect:'error', signal:AbortSignal.timeout(4500), ...options});
}
function fromBase64url(value) {
  return Uint8Array.from(atob(value.replace(/-/g, '+').replace(/_/g, '/')), char => char.charCodeAt(0));
}
function toBase64url(bytes) {
  return btoa(String.fromCharCode(...bytes)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

async function findVerifiedOrigin(config) {
  const bust = Date.now().toString(36);
  let ref = 'main';
  try {
    const head = await reconnectFetch('https://api.github.com/repos/' + repo + '/commits?path=qr-endpoint.json&per_page=1&t=' + bust);
    if (head.ok) {
      const data = await head.json();
      const sha = data?.[0]?.sha;
      if (/^[a-f0-9]{40}$/.test(sha)) ref = sha;
    }
  } catch {}
  try {
    const response = await reconnectFetch('https://raw.githubusercontent.com/' + repo + '/' + ref + '/qr-endpoint.json?t=' + bust);
    if (!response.ok) return null;
    const data = await response.json();
    const endpoint = data.endpoint;
    if (data.application !== 'wanryotalk' || data.version !== 1 || data.online !== true ||
        data.installation !== config.installation || typeof endpoint !== 'string' || endpoint === self.location.origin ||
        !/^https:\/\/(?:[a-z0-9]+(?:-[a-z0-9]+)*\.trycloudflare\.com|server\.alphaworkapp\.com)$/.test(endpoint)) return null;
    const nonce = toBase64url(crypto.getRandomValues(new Uint8Array(32)));
    const challenge = await reconnectFetch(endpoint + '/browser-reconnect/challenge?nonce=' + nonce);
    if (!challenge.ok) return null;
    const {signature} = await challenge.json();
    const key = await crypto.subtle.importKey('raw', fromBase64url(config.key), 'Ed25519', false, ['verify']);
    const message = new TextEncoder().encode('alpha-reconnect-v1\n' + self.location.origin + '\n' + endpoint + '\n' + nonce);
    if (await crypto.subtle.verify('Ed25519', key, fromBase64url(signature), message)) return endpoint;
  } catch {}
  return null;
}

function statusPage(body, status, policy) {
  const html = '<!doctype html><html lang="ko"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>알파 다시 연결</title>' +
    '<style>body{font-family:system-ui,sans-serif;background:#f1f5fa;color:#172947;margin:25px}main{max-width:540px;margin:12vh auto;background:white;padding:26px;border:1px solid #dce5f3;border-radius:14px}button,a{color:#0758bf}</style><main>' +
    body + '</main></html>';
  return new Response(html, {status,headers:{'Content-Type':'text/html; charset=utf-8','Cache-Control':'no-store',
    'Referrer-Policy':'strict-origin','Content-Security-Policy':"default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; " + policy}});
}
function reconnectPage(origin, path, proof) {
  const nonce = toBase64url(crypto.getRandomValues(new Uint8Array(16)));
  const form = '<form id="reconnect" method="post" action="' + origin + '/browser-reconnect/restore">' +
    '<input type="hidden" name="proof" value="' + proof + '"><input type="hidden" name="next" value="' + path + '">' +
    '<button>계속 연결</button></form>';
  return statusPage('<h1>알파에 다시 연결합니다</h1>' + form +
    '<script nonce="' + nonce + '">document.getElementById("reconnect").submit();</script>', 200,
    'form-action ' + origin + "; script-src 'nonce-" + nonce + "'");
}

const protectedURLs = new Set(['/', '/mobile-admin', '/team-menu', '/machining', '/machining-admin',
  '/machining-admin/erp-settings', '/purchasing', '/purchasing-admin', '/inspection-requests', '/unread',
  '/admin-accounts', '/my-password', '/shipping-archive-admin']);
async function navigateBrowser(request, pathname) {
  let oldResponse;
  try {
    oldResponse = await fetch(request, {cache:'no-store', signal:AbortSignal.timeout(6000)});
    if (![500,502,503,504,520,521,522,523,524,525,526,527,530].includes(oldResponse.status)) return oldResponse;
  } catch {}
  const config = await reconnectDB().catch(() => null);
  if (!config) return oldResponse || Response.error();
  const endpoint = await findVerifiedOrigin(config);
  if (endpoint) return reconnectPage(endpoint, pathname, config.proof);
  return statusPage('<meta http-equiv="refresh" content="15"><h1>알파에 다시 연결 중입니다</h1>' +
    '<p>회사 PC의 업데이트가 끝나면 다시 연결합니다. 15초마다 확인합니다.</p><a href="' + pathname + '">지금 확인</a>',
    503, "form-action 'none'");
}
self.addEventListener('fetch', event => {
  const {request} = event;
  const url = new URL(request.url);
  if (request.method !== 'GET' || request.mode !== 'navigate' || url.origin !== self.location.origin ||
      !(protectedURLs.has(url.pathname) || /^\/projects\/\d+\/inspection$/.test(url.pathname))) return;
  event.respondWith(navigateBrowser(request, url.pathname));
});
