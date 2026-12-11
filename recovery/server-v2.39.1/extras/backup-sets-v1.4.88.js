(() => {
  let timer;
  const byId = id => document.getElementById(id);
  const progressPanel = byId('backup-progress-panel');
  const progressBar = byId('backup-progress-bar');
  const progressPercent = byId('backup-progress-percent');

  function size(n) {
    n = Number(n) || 0;
    if (n >= 1073741824) return (n / 1073741824).toFixed(2) + ' GB';
    if (n >= 1048576) return (n / 1048576).toFixed(1) + ' MB';
    if (n >= 1024) return (n / 1024).toFixed(1) + ' KB';
    return n + ' B';
  }

  function date(value, fallback) {
    return value ? new Date(value).toLocaleString('ko-KR') : fallback;
  }

  async function refresh() {
    try {
      const response = await fetch('/backup/status', {cache: 'no-store', credentials: 'same-origin'});
      if (!response.ok) return;
      const state = await response.json();
      byId('backup-mode').textContent = state.Enabled ? '자동 백업 켜짐' : '자동 백업 꺼짐';
      const result = byId('backup-result');
      if (result.textContent !== (state.Status || '')) result.textContent = state.Status || '';
      const progress = state.Progress;
      progressPanel.hidden = !progress?.State;
      if (progress?.State) {
        progressPanel.dataset.state = progress.State;
        progressBar.value = progress.Percent;
        progressPercent.textContent = progress.Percent + '%';
      }
      byId('backup-last').textContent = date(state.LastSuccess, '아직 성공한 백업 없음');
      byId('backup-snapshot').textContent = date(state.SnapshotAt, '아직 없음');
      byId('backup-pending').hidden = !state.PendingChanges;
      byId('backup-size').textContent = `전체 암호화 자료 ${size(state.LastSize)} · 조각 ${state.LastParts || 0}개`;
      byId('backup-attempt').textContent = date(state.LastAttempt, '아직 없음');
      const failure = byId('backup-error');
      failure.hidden = !state.LastError;
      failure.textContent = state.LastError ? '최근 실패: ' + state.LastError : '';
      document.querySelectorAll('form[action="/backup/now"] button,form[action="/backup/restore"] button')
        .forEach(button => { button.disabled = !!state.Busy; });
      byId('restore-restart').hidden = !state.PendingRestart;
    } catch (_) {
      // Keep the displayed values during a temporary connection interruption.
    } finally {
      timer = setTimeout(refresh, progressPanel.dataset.state === 'running' ? 1000 : 3000);
    }
  }

  refresh();
  window.addEventListener('pagehide', () => clearTimeout(timer));
  window.addEventListener('pageshow', event => { if (event.persisted) refresh(); });
})();
