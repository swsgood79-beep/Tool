/* The PC hostname can change between launches. Only this stable app stores
   the private CryptoKey. No account secret is stored in the link or frame. */
(() => {
  'use strict';
  const app = 'https://swsgood79-beep.github.io';
  if (top !== self || location.origin !== app) return;
  const algorithm = {name: 'ECDSA', namedCurve: 'P-256'};
  const signing = {name: 'ECDSA', hash: 'SHA-256'};
  const encode = b => btoa(String.fromCharCode(...new Uint8Array(b))).replaceAll('+','-').replaceAll('/','_').replace(/=+$/,'');
  const decode = s => Uint8Array.from(atob(s.replaceAll('-','+').replaceAll('_','/')), c => c.charCodeAt(0));
  const bytes = s => new TextEncoder().encode(s);
  function database() {
    return new Promise((resolve, reject) => {
      const request = indexedDB.open('alpha-machining-keys-v1', 1);
      request.onupgradeneeded = () => request.result.createObjectStore('devices');
      request.onsuccess = () => resolve(request.result);
      request.onerror = request.onblocked = () => reject(Error('storage'));
    });
  }
  async function storage(board, value) {
    const db = await database();
    try {
      return await new Promise((resolve, reject) => {
        const tx = db.transaction('devices', value ? 'readwrite' : 'readonly');
        const store = tx.objectStore('devices');
        const req = value ? store.add(value, board) : store.get(board);
        tx.oncomplete = () => resolve(req.result);
        tx.onabort = tx.onerror = () => reject(Error('storage'));
      });
    } finally { db.close(); }
  }
  async function prepare(board) {
    const saved = await storage(board);
    if (saved) return saved;
    const keys = await crypto.subtle.generateKey(algorithm, false, ['sign','verify']);
    return {key: keys.privateKey, public: encode(await crypto.subtle.exportKey('raw', keys.publicKey))};
  }
  function submit(endpoint, fields) {
    const form = document.createElement('form');
    form.method = 'post';
    form.action = endpoint + '/machining-device/open';
    for (const [name,value] of Object.entries(fields)) {
      const input = document.createElement('input');
      input.type = 'hidden';
      input.name = name;
      input.value = value;
      form.append(input);
    }
    document.body.append(form);
    form.submit();
    form.remove();
  }
  window.alphaDeviceLogin = async (board, endpoint, current) => {
    if (!/^https:\/\/(?:[a-z0-9]+(?:-[a-z0-9]+)*\.trycloudflare\.com|server\.alphaworkapp\.com)$/.test(endpoint) ||
        !/^[A-Za-z0-9_-]{43}$/.test(board)) throw Error('origin');
    let device;
    try { device = await prepare(board); }
    catch (_) {
      if (current()) location.assign(endpoint + '/login');
      return;
    }
    const client = encode(crypto.getRandomValues(new Uint8Array(32)));
    const ctrl = new AbortController();
    const timeout = setTimeout(() => ctrl.abort(), 9000);
    let proof;
    try {
      const response = await fetch(endpoint + '/machining-device/challenge', {
        method:'POST', credentials:'omit', redirect:'error', cache:'no-store', signal:ctrl.signal,
        body:new URLSearchParams({board, client, public:device.public})
      });
      if (!response.ok) throw Error('connection');
      proof = await response.json();
    } finally { clearTimeout(timeout); }
    const {nonce, pc, signature} = proof;
    if (!/^[A-Za-z0-9_-]{43}$/.test(nonce) || (device.pc && device.pc !== pc)) throw Error('identity');
    const message = [app,endpoint,board,device.public,client,nonce].join('\n');
    const key = await crypto.subtle.importKey('raw', decode(pc), algorithm, false, ['verify']);
    if (!await crypto.subtle.verify(signing,key,decode(signature),bytes('alpha-machining-pc-v1\n'+message))) throw Error('identity');
    if (!current()) return;
    if (!device.pc) {
      device.pc = pc;
      try { await storage(board,device); }
      catch (_) {
        const existing = await storage(board);
        if (existing) throw Error('retry');
        if (current()) location.assign(endpoint+'/login');
        return;
      }
    }
    const signed = await crypto.subtle.sign(signing,device.key,bytes('alpha-machining-phone-v1\n'+message));
    if (current()) submit(endpoint, {board,nonce,signature:encode(signed)});
  };
})();
