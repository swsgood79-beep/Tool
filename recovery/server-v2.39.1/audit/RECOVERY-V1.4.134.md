# PC1.4.134 recovery

Branch work-pc-v1.4.134; public PC133 remains until release verification.
Implemented worker PO redaction (including owner viewing worker route), manager-only explicit PO opt-in with response-copy redaction; admin groups PO per robot without quantity aggregation. Five columns include actual h.ITM_CD part source, unknown explicit. Fixed header/search/count; horizontal+vertical body scrolling, sticky item name. Search includes PO only for manager and preserves query on refresh. No ERP writes/helper or operating state changes.

Files: order_outstanding_cards.go, order_outstanding.go, order_outstanding_customers.go, erp-db-probe.ps1, production.go, extras134 JS/CSS, role tests, outstanding_dialog134_test.go, audit/browser-outstanding-v1.4.134.cjs, release scripts/docs.

Tests: full Go68.703s and related race11.204s passed, Linux/Windows vet logs empty. Browser16-case suite in progress with synthetic data only; test mode changes must clear synthetic cache. Earlier fixture stale-zero-cache issue fixed. Search phrase matches each field as full substring to avoid accidental robot-character matches. No company files included.

Next: finish browser screenshots/mobile verification, final WindowsGUI build, source checkpoint push, package134 immutable new archives, exact source rebuild, publish updater and verify public full downloads before reporting release.

Visual QA found differing intrinsic table widths left shorter robot tables out of view at the shared horizontal end. Fixed uniform900px table layout (minimum100% container), long part wraps inside its column without truncation; new browser assertion verifies final robot due column remains reachable. Re-running16 cases before packaging.

Final validation passed: Chromium16 cases76.404s (worker/admin ×320/390/430/1100 ×light/dark), synthetic-only real screenshots,60-row XY scrolling/fixed header, search/error/zero/PO authorization and operating-state preservation. FullGo68.703s, race11.204s, Linux/Windows vet, PowerShell AST, final WindowsGUI build passed. Next immutable134 packaging and exact source rebuild, then public updater/download verification.

PC134 immutable packages created; WindowsZIP737d18c8cec21024524ceea2e7ee51e5a60d2550f9c81d7aa860d24afa7ed420; sourceZIPb033b2540b6e4fd42be64577884a1dc365a89c9a7f25f004a1db9616f32e918f. All archived-source checksums pass; exact WindowsGUI EXE and existing read-only ERP bridge rebuild identical. APK1.0.11 unchanged. Source checkpoint16a895d. Next publish134 artifacts/updater then verify full public downloads.

PUBLIC VERIFIED2026-11-30 09:02 KST: release7b8f66d on recovery-v2.39.1. Public pc-update.json equals checked134 manifest; both fullZIP downloads, SHA sidecars, ZIP integrity, update bytes/EXEhash and archived-source rebuild proof verified. PUBLIC-PC-v1.4.134.json saved. Implementation/tests/GitHub save/deployment complete. Actual screens are synthetic fixtures only. Next user step: existing PC 업데이트 확인 installs134; refresh worker/admin pages. Company-local real ERP result reconciliation not claimed; no ERP writes or auto-receipt runtime. Original operating data/accounts/settings/APK and prior releases preserved.
