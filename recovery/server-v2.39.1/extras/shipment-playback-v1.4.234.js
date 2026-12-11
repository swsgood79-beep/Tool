(() => {
  'use strict';
  const list = document.getElementById('shipment-attachment-list');
  if (!list) return;

  const initialized = new WeakSet();
  const messages = {
    preparing: 'PC에서 재생할 동영상을 준비하고 있습니다.',
    unavailable: 'PC 재생본을 만들려면 서버에 FFmpeg가 필요합니다.',
    failed: 'PC 재생본을 만들지 못했습니다. 다운로드로 첨부 파일을 열 수 있습니다.',
  };

  async function prepare(video, note) {
    const url = video.dataset.shipmentPlayback;
    try {
      const response = await fetch(url + '?status=1', {cache: 'no-store'});
      if (!response.ok) throw Error('status');
      const {status} = await response.json();
      if (!video.isConnected) return;
      if (status === 'ready') {
        note.remove();
        if (video.videoWidth && (!video.paused || video.currentTime > 0)) return;
        const resume = !video.paused;
        video.src = url;
        if (resume) video.play().catch(() => {});
        return;
      }
      note.textContent = messages[status] || messages.failed;
      if (status === 'preparing') {
        setTimeout(() => { if (video.isConnected) prepare(video, note); }, 3000);
      }
    } catch (_) {
      if (video.isConnected) note.textContent = '재생본 상태를 확인하지 못했습니다. 화면을 새로고침해 주세요.';
    }
  }

  function initialize() {
    for (const video of list.querySelectorAll('video[data-shipment-playback]')) {
      if (initialized.has(video)) continue;
      initialized.add(video);
      const note = document.createElement('small');
      note.setAttribute('role', 'status');
      video.after(note);
      prepare(video, note);
    }
  }

  new MutationObserver(initialize).observe(list, {childList: true, subtree: true});
  initialize();
})();
