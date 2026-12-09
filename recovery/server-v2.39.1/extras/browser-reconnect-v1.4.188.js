(() => {
  'use strict';
  const config = document.getElementById('browser-reconnect');
  if (!config || parent !== window || location.origin !== config.dataset.origin || !navigator.serviceWorker) return;
  const serviceWorker = '/browser-reconnect-sw-v1.4.188.js';
  const bar = document.createElement('aside');
  bar.className = 'worker-reconnect-bar';
  bar.hidden = true;
  bar.setAttribute('role', 'status');
  const text = document.createElement('span');
  const link = document.createElement('a');
  link.href = config.dataset.return || location.pathname;
  link.rel = 'noopener';
  bar.append(text, link);
  document.body.append(bar);

  let failures = 0, checking = false, ready = false, moving = false, changed = false;
  for (const eventName of ['input', 'change']) {
    document.addEventListener(eventName, event => {
      if (event.isTrusted && event.target.closest('form')) changed = true;
    });
  }
  function reconnect() {
    if (!ready || failures < 2 || moving) return;
    const keep = changed || document.querySelector('dialog[open], [aria-busy="true"]');
    bar.hidden = false;
    text.textContent = keep ? '업데이트 후 연결을 확인 중입니다. 작성 중인 화면은 열어 두었습니다.' : '업데이트 후 최신 화면에 다시 연결합니다.';
    link.target = keep ? '_blank' : '_self';
    link.textContent = keep ? '새 탭에서 이어가기' : '지금 다시 연결';
    if (!keep) {
      moving = true;
      if (new URL(link.href).pathname === location.pathname) location.reload();
      else location.replace(link.href);
    }
  }
  async function check() {
    if (checking || moving || document.hidden) return;
    checking = true;
    try {
      const response = await fetch('/browser-reconnect/ping', {cache: 'no-store', signal: AbortSignal.timeout(4500)});
      if (response.status !== 204) throw Error();
      failures = 0;
      bar.hidden = true;
    } catch {
      failures++;
      reconnect();
    } finally {
      checking = false;
    }
  }
  async function register() {
    const previous = await navigator.serviceWorker.getRegistration('/');
    const board = previous?.active && new URL(previous.active.scriptURL).searchParams.get('board');
    const url = /^[A-Za-z0-9_-]{43}$/.test(board || '') ? serviceWorker + '?board=' + board : serviceWorker;
    await navigator.serviceWorker.register(url, {scope: '/', updateViaCache: 'none'});
    function enroll() {
      const controller = navigator.serviceWorker.controller;
      if (!controller || new URL(controller.scriptURL).pathname !== serviceWorker) return;
      const channel = new MessageChannel();
      channel.port1.onmessage = event => {
        ready = event.data === true;
        channel.port1.close();
        reconnect();
      };
      controller.postMessage({type: 'save-browser-reconnect', ...config.dataset}, [channel.port2]);
    }
    navigator.serviceWorker.addEventListener('controllerchange', enroll);
    enroll();
  }
  register().catch(() => {});
  setInterval(check, 10000);
  document.addEventListener('visibilitychange', check);
  window.addEventListener('online', check);
})();
