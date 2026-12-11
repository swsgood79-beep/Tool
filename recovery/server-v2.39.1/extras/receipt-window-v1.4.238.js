(() => {
  'use strict';
  const path = '/machining-admin';
  const receipt = url => url.pathname === path && url.searchParams.get('filter') === 'receipt';
  const current = () => receipt(new URL(location.href));
  const account = document.getElementById('team-admin-config')?.dataset.account || '';
  const name = 'alpha-machining-receipt:' + account;
  const channel = typeof BroadcastChannel === 'function' ? new BroadcastChannel(name) : null;
  const originalTitle = document.title;
  const waiters = new Map();
  let sequence = 0;

  function updateTitle() {
    if (location.pathname !== path) return;
    document.title = current() ? '알파 · 입고 확인 | ' + location.host : originalTitle;
    if (current()) window.name = name;
    else if (window.name === name) window.name = '';
  }

  if (channel) channel.onmessage = ({data}) => {
    if (data?.type === 'focus' && current()) {
      window.focus();
      channel.postMessage({type: 'found', id: data.id});
    }
    if (data?.type === 'found') waiters.get(data.id)?.();
  };

  function findExisting() {
    if (!channel) return Promise.resolve(false);
    return new Promise(resolve => {
      const id = Date.now() + ':' + (++sequence) + ':' + Math.random();
      const timer = setTimeout(() => {
        waiters.delete(id);
        resolve(false);
      }, 240);
      waiters.set(id, () => {
        clearTimeout(timer);
        waiters.delete(id);
        resolve(true);
      });
      channel.postMessage({type: 'focus', id});
    });
  }

  async function open(target) {
    if (current()) {
      window.focus();
      return;
    }
    const navigate = async () => {
      if (await findExisting()) return;
      const tab = window.open(target, name);
      if (tab) tab.focus();
      else location.assign(target);
    };
    if (navigator.locks) await navigator.locks.request(name, navigate);
    else await navigate();
  }

  window.AlphaReceiptWindow = {open, updateTitle};
  updateTitle();
  window.addEventListener('popstate', updateTitle);
})();
