# PC135 update button recovery

Latest user: PC update-check has no reaction while other buttons work. Work branch work-pc-v1.4.135, base public73d3c78 (PC134). Original workspace untouched.

Confirmed source: checking during Busy returns silently; one click only starts query, requires second click after available; same label 0% for check and download; 5minute automatic polling. Not proven as exact company-PC failure cause. Changed manual click to immediate UI label/status and completion via native UI message: install confirmation if update found, explicit latest/error dialog otherwise; join in-flight automatic check rather than silently return. Duplicate manual requests prevented, download/restart not duplicated. Automatic interval30s, metadata deadline8s, existing fresh-query/no-cache/checksums/backup protection preserved.

Files: pc_update.go, pc_update_windows.go, desktop_windows.go, production.go, pc_update_responsiveness135_test.go. Targeted old tests passed0.309s before interactive addition; final tests pending. Native Windows runtime screenshot unavailable in Linux environment; do not label a preview or browser screen as real native UI. No worker/admin web layout changes in135; verified134 mobile images remain valid previous UI proof.

Next: focused/race/full/vet, final WindowsGUI build, checkpoint push; new immutable135 packages and exact-source rebuild, publish and full public download/updater verification. User can install through existing PC update check; if old version's button remains unresponsive, tray menu update or full restart provides existing alternative without reinstall. No external company DB access/data change.
