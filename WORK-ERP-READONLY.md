# Alpha ERP 읽기 전용 정리 — PC1.4.133

사용자의2026-11-29 최신 요청: 자동입고를 사용하지 않으므로 관련된 것을 모두 제거. 이전 입고 자동화/도우미/진단 작업은 재개하지 않는다.

현재 공개132: ERP 입력 도우미 제거, 기본 작업자/관리자 수주카드 미입고 현황에 품목별 실제 발주번호 표시. 기존 계정/권한/운영 자료/설정/APK1.0.11 보존.

133 구현: 입고 연동 구조 진단, 입고 저장 로직 확인, 실제 입고 SQL 관찰, ERP 창/UIA/MSAA 인식 영역과 실행 코드/보고서 타입/컨텍스트/임베드/스크립트/전용 테스트 제거. 오래된 관찰URL과 입고 전용 DB 진단 모드 종료410, 실행/DB 접근 금지. 관련 사용 설명/전용 프런트 및 테스트 러너 제거. 개인 PC의 이전 진단 파일/백업/보류 기록과 이미 배포된 버전 파일은 삭제하지 않는다.

유지: 기존 ERP INI 연결, 읽기 전용 DB 연결 확인/발주 미리보기/5분 조회 갱신, 미입고/품목별 발주번호, 검사성적서 엑셀 조회, 가공 작업·공정 이력·부분 수량·2차 완료 알림·ERP 입고 상태 확인. 실제 ERP 등록/수량 변경은 없음.

수정 파일: erp_db_probe.go, erp_db_powershell.go, erp-db-probe.ps1, machining.html, 새 erp-db-check133JS, main/model/machining 라우팅, 관련 삭제. 초기 연결/조회/미입고 테스트1.069s 통과. 후속: 종료모드/백업보존/남은 조회 기능·화면 회귀, 실제 가상자료 스크린샷, 전체Go/race/vet/Windows/source rebuild/공개다운로드/업데이트 검증.

작업 브랜치 work-pc-v1.4.133. 원래 /workspace/Tool 구버전/로컬 변경은 건드리지 않음. 이전 작업 이력 WORK-ERP-UI-RECEIPT.md는 기록이며 최신 지시가 우선.

중간 검증: 종료된 모든 모드/URL410·조회프로브0회·운영 State/기존 합성 백업 보존·삭제된 보고서 필드 미노출·남은 연결/조회/성적서 테스트1.408s 통과. 남은 전체 PowerShell(성적서 포함) AST 파싱 및 자동입고/관찰/창인식 분기 부재 확인 통과. 전체Go/race/vet/Windows와 가상자료 실제 브라우저 검증 진행 중.

최종 검증: 전체Go79.054s·관련race15.458s·Linux/Windows vet·WindowsGUI 교차빌드 통과. 실제 Chromium8조건(320/390/430/1100×밝음/다크)34.385s 통과: 제거된 메뉴 부재, 연결 확인/발주 미리보기/JSON다운로드, 성적서 엑셀 링크, 미입고 품목별 발주번호/조회전용/가로넘침 없음/운영 State 보존. PowerShell 전체 파싱 및 자동입고 분기 부재 통과. 화면은 가상 자료. 다음 단계: 변경 소스/메모 저장, 새133 패키지·배포 소스 정확한 재빌드·공개 다운로드/업데이트 정보 검증.

133 새 패키지 검증 완료: WindowsZIP9140d2a948a1497831019332a833e18bf2831d461856cd96bb5163fcf474e2b9; sourceZIP8e1113d6d2c87a41d05b32f8e82bb454457d638c286e7e662b23af95b462c5f9. 전체 소스 체크섬·정확한 Windows EXE/기존 읽기 전용 ERP 브리지 재빌드 일치, APK1.0.11 유지. 배포/업데이트 공개 후 전체 다운로드 검증 예정. 기존 배포 파일·개인 업무 파일/백업 삭제 없음.

PUBLIC VERIFIED2026-11-29 09:22 KST. Release00dfdb3 on recovery-v2.39.1. 공개 Windows/source 전체 다운로드·ZIP/SHA sidecar 무결성·자동 업데이트 정보/bytes/hash/EXE digest·소스 재빌드 증거 일치. PUBLIC-PC-v1.4.133.json 보관. 최종 메모 커밋만 추가. 자동입고 관련 네 진단 영역/런타임/전용프런트/실행모드 정리 구현·테스트·GitHub 저장·배포 완료. 개인 기록/백업/설정/권한/계정/APK/기존 배포 파일 유지. 남은 ERP 기능은 기존 읽기 전용 연결/미입고 품목별 발주번호/발주미리보기/성적서엑셀. 다음 사용 단계 PC 업데이트 확인133 적용 후 화면 새로고침. 자동입고 관찰/창인식 현장 검증을 재개하지 않는다.

PC134 latest user request2026-11-30 approved previews: worker hides purchase numbers; admin groups same PO within each robot without combining quantities or losing items. Header title/actions/timestamp/count fixed; only robots/items scroll below (not six fixed item rows). New134JS/CSS and authorized manager API purchase opt-in, worker PO redaction on response copy. Existing read-only/retired auto-receipt scope preserved. Tests pending; branch134 source checkpoint. Uploaded business screenshots must not enter public repository.

134 approved final design now applied in source: adjacent item/part/qty/vendor/due columns, part reads actual h.ITM_CD (same existing machining Part source), no inferred example values. Fixed-header search by item/part/vendor/robot, plus PO only in admin. Local debounced/submit filtering with original vs filtered count and no-results distinction, preserves query across refresh; horizontally/vertically scrollable body with clear horizontal hint and sticky item-name column. Data remains read-only and no helper reintroduced. Source checkpoint before tests; no public deployment until verification.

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

# PC135 update button recovery

Latest user: PC update-check has no reaction while other buttons work. Work branch work-pc-v1.4.135, base public73d3c78 (PC134). Original workspace untouched.

Confirmed source: checking during Busy returns silently; one click only starts query, requires second click after available; same label 0% for check and download; 5minute automatic polling. Not proven as exact company-PC failure cause. Changed manual click to immediate UI label/status and completion via native UI message: install confirmation if update found, explicit latest/error dialog otherwise; join in-flight automatic check rather than silently return. Duplicate manual requests prevented, download/restart not duplicated. Automatic interval30s, metadata deadline8s, existing fresh-query/no-cache/checksums/backup protection preserved.

Files: pc_update.go, pc_update_windows.go, desktop_windows.go, production.go, pc_update_responsiveness135_test.go. Targeted old tests passed0.309s before interactive addition; final tests pending. Native Windows runtime screenshot unavailable in Linux environment; do not label a preview or browser screen as real native UI. No worker/admin web layout changes in135; verified134 mobile images remain valid previous UI proof.

Next: focused/race/full/vet, final WindowsGUI build, checkpoint push; new immutable135 packages and exact-source rebuild, publish and full public download/updater verification. User can install through existing PC update check; if old version's button remains unresponsive, tray menu update or full restart provides existing alternative without reinstall. No external company DB access/data change.

PC135 final tests passed: focused updater0.464s, race4.314s, full Go (audit log), Linux/Windows vet and final WindowsGUI build. Covered immediate request, cache bypass/deadline, canceled/offline state release, automatic retry/recovery/shutdown, joining in-flight manual click, download non-overlap, status text distinction. Worker/admin browser UI unchanged; use134 16-case regression proof, not claim new native runtime screenshots. Next source/test/docs checkpoint then immutable package and exact source rebuild.

User clarification:134 eventually appeared and installed; delay is publication-to-discovery even after manual click, not a broken button. Added manual GitHub ref resolution (public API,3s budget) and immutable commit manifest fetch under overall bounded check; raw-branch stale CDN response no longer authoritative for manual discovery. API unavailable/rate-limited falls back to valid existing manifest; if no newer release found, explicit freshness-delay message instead of claiming latest. No token/credentials. Automatic polling remains30s on raw; API lookup only on manual requests. Stale branch/current-version fixture followed by fresh commit/next-version fixture, malformed SHA, API403 fallback and in-flight joins tested. Public API direct access is blocked by this cloud proxy (403 tunnel); actual company-PC API path is not claimed verified. Raw immutable download will be publicly checked. First135 package candidate was LOCAL ONLY and moved to /workspace/work/unpublished-pc135-first-candidate, never committed/published. Rebuild final135 before publication.

Final cache-bypass validation: focused updater0.395s, fullGo59.389s, race4.677s, Linux/Windows vet and WindowsGUI build pass. Tests reproduce stale branch manifest then discover newer version through immutable SHA; API403/offline fallback and no false latest claim, invalid SHA rejection, concurrent check/manual join and download exclusion pass. User screenshot confirms134 installed; native runtime/corporate publication timing not measured. Next final135 immutable package/rebuild/public verification.

Final135 packages built from37eb42b; WindowsZIPaf5e41614c5fd028cd20e4c99c3360a6224d936b46b6232859f734d04f392c80; sourceZIP231011bf56ee9aae6c00b33183d70cd2bf3f8fd5eb110025501c9587604a80f4. Full archived checksum validation, WindowsGUI exact-source EXE and read-only bridge rebuild identical; APK1.0.11 unchanged. No135 artifacts had previously been published. Next public135 commit/updater and full download/immutable manifest proof.

PUBLIC VERIFIED2026-11-30 09:14 KST: release278a5a7 on recovery-v2.39.1. Public updater and immutable commit manifest equal135 expected; full Windows/sourceZIP downloads, SHA sidecars, ZIP integrity, EXEhash and exact-source rebuild proof verified. PUBLIC-PC-v1.4.135.json records evidence. Source/tests/GitHub save/deployment complete, clean checkout after memo. Corporate PC GitHub API reachability and actual publication-to-discovery latency remain unmeasured; no claim of instant update or real Windows runtime screenshot.135 discovery itself still runs134 old client until135 installed. No operating data/accounts/settings/APK or prior releases changed.

# PC136 recovery

User: fixed item-name column overlaps when horizontally scrolling; part column has excessive unused width. Branch work-pc-v1.4.136; public base PC135 cb713cd. Preserve original workspace/old release artifacts/data/rights/settings/APK and PC135 update discovery improvements.

Implemented new136 JS/CSS: remove all sticky table columns/PO labels, keep only popup top header fixed. Measure intrinsic item/part/qty/vendor/due widths from actual rendered content, then align all robot tables to same compact measured widths to keep shared horizontal scroll consistent. No900px/min100% table or auto-fill blank part space. Long full values remain visible via horizontal scroll; no truncation. Search recalculates widths for visible rows. Existing worker PO suppression/admin grouping unchanged.

Files: extras/order-outstanding-cards-v1.4.136.js, extras/order-outstanding-v1.4.136.css, order_outstanding_cards.go, production.go, outstanding_dialog136_test.go and audit/browser-outstanding-v1.4.136.cjs. Browser16-case regression running on synthetic rows: compact part width vs measured text, name+part equal scroll displacement/no overlap, header fixed, long data/PO authorization/search/error/zero preservation. Native/ERP operations unchanged. No uploaded company screenshot/data saved.

Next: inspect actual synthetic screenshots, full/race/vet/WindowsGUI, source/test checkpoint push, immutable136 packages and exact source rebuild, public updater/download verification. Do not claim deployment until checked.

Visual QA additionally found legacy four-column percentage TH widths wrapping the short quantity header after compact sizing. Added explicit width:auto/nowrap override for headers; new browser check covers intact quantity heading. Initial content-fit/scroll tests passed through earlier cases; final16-case run pending this header fix.

Final validation passed: Chromium16 cases105.252s on136 assets (worker/admin×320/390/430/1100×light/dark), actual synthetic screenshots reviewed. Compact part cell width minus measured longest text <28px; no forced900px, intact one-line quantity header, item+part both move by identical horizontal scroll amount with no overlap; fixed popup header and per-robot aligned columns, long60 rows/search/error/zero/PO authorization/state preservation pass. FullGo92.638s; related race7.657s; Linux/Windows vet logs empty; final WindowsGUI build pass. Next commit proof then immutable136 package/source rebuild/public verification.

PC136 immutable packages built from774ad13: WindowsZIP162926541b7ee489b996cd3909360691ba574fa88e1c2b7bb415294f4d7e0eff; sourceZIP2f053c221731a49b000a19f09b6042a60e581a4d06567a827b0b2da18cd1ab82. Full archive checksums, exact archived-source WindowsGUI EXE and existing read-only ERP bridge rebuild identical; original57web assets/APK1.0.11 unchanged. Next publish updater136 and verify full public downloads/immutable manifest. No previous release files overwritten.

PUBLIC VERIFIED2026-11-30 09:30 KST: release4b256ac on recovery-v2.39.1. Public136 updater and immutable commit manifest equal checked manifest; both fullZIP downloads/SHA sidecars/ZIP integrity/EXEhash and exact-source rebuild proof verified. PUBLIC-PC-v1.4.136.json saved. Implementation/tests/GitHub save/deployment complete; native136 updater maintains135 freshness improvements. Actual compact/scroll/screens are synthetic only, no uploaded private screenshot. Existing records/accounts/permissions/settings/APK/prior releases preserved. Next: PC 업데이트 확인136, then refresh phone/PC web page. Corporate update-discovery timing and live ERP result reconciliation not claimed measured.

# PC137 recovery

Approved by user: enhance robot code heading in outstanding popup for dark and light themes, matching preview but OMIT the small Korean robot-code label; actual code only. Work branch work-pc-v1.4.137, base public136 afe16e1. Preserve compact content-fit/nonsticky table, fixed header/search, role-specific PO visibility, read-only ERP and135 updater improvements; all saved data/accounts/settings/APK/prior releases preserved.

Implemented CSS137 heading block with theme-aware pale blue/deep teal backgrounds, strong blue/light cyan code, thin outline and4px left accent, bold17-20px type and full mobile wrapping. DOM unchanged (existing h3 contains code only); no extra label or button. Explicit app light/dark takes precedence over OS system setting. New asset URL in order_outstanding_cards.go, release137.

Files: extras/order-outstanding-v1.4.137.css, order_outstanding_cards.go, production.go, outstanding_dialog137_test.go, audit/browser-outstanding-v1.4.137.cjs; release scripts/docs. Browser tests running with synthetic data:16 role/width/theme cases, computed contrast>=4.5, no label children, full wrap/no overflow, explicit OS-vs-app theme override at390 and existing compact-table/search/PO/state-preservation regression. Uploaded screenshot/generated design preview are private and excluded from repo.

Next: inspect actual synthetic light/dark screenshots; fullGo/race/vet/WindowsGUI; checkpoint source/test evidence; immutable137 package and exact archived source rebuild; public updater/download validation before deployment completion claim. No live ERP access or corporate update latency claim.

Final validation passed:16 browser cases106.726s (worker/admin×320/390/430/1100×light/dark), plus explicit app-vs-OS light/dark overrides at390. Actual code-only DOM, no extra label, full wrapping, border/accent, contrast light7.8:1/dark9.78:1, compact nonsticky table/search/PO permission/state preservation verified; actual synthetic screenshots reviewed. FullGo70.662s, related race7.577s, Linux/Windows vet empty, WindowsGUI build pass. Next source/test proof checkpoint, immutable137 packaging and exact-source rebuild, public updater/download verification.

PC137 immutable packages built fromdd7d6a4: WindowsZIP2a5fd25dc7c346404f9e605dcab17f76c8e43302fdc048fce98cda4347fdf5fe; sourceZIPc09e529b255da24b8e9b5f5cf0dead823390c62faea793119319773cd15cdd4a. All archived checksums valid, exact archived-source WindowsGUI EXE and read-only bridge rebuild identical, original57web assets/APK1.0.11 unchanged. Next public137 updater commit/download and immutable-manifest verification. Prior releases not overwritten; no user screenshot/company data uploaded.

PUBLIC VERIFIED2026-11-30 09:41 KST: release32d0f08 on recovery-v2.39.1. Public137 updater/immutable commit manifest, full Windows/sourceZIP downloads, SHA sidecars, ZIP integrity, EXEhash and exact source rebuild proof verified. PUBLIC-PC-v1.4.137.json saved. Implementation/tests/GitHub save/deployment complete; actual screenshots use synthetic data only. Robot heading contains actual code only, no added label; light/dark contrast7.8/9.78, long wrap and explicit theme selection validated. Records/accounts/rights/settings/APK/prior releases unchanged,135 update discovery retained. Next PC 업데이트 확인137 then web/phone refresh. Corporate API availability/update-discovery timing and live ERP reconciliation not claimed tested.

# PC138 recovery

User screenshot: admin popup table labels stick at top and overlap during vertical scroll; move purchase number ABOVE labels. Worker screen accepted. Work branch work-pc-v1.4.138, base public1371669099. Root cause confirmed original web/style.css .admin-page th{position:sticky;top:0;z-index:1}; previous horizontal-only tests missed vertical pinning. Original57web files remain unchanged; scoped popup override only.

Implemented138 JS/CSS: each admin PO within a robot gets its own table with semantic caption ABOVE thead, then exact item rows. Explicit static/inset/z-index override for popup table head/caption only. Fixed popup search/status header stays, compact shared measured columns and full robot highlight/wrapping retained. Worker render still one table per robot without PO caption. No DB/operating-state mutation, no input/helper, accounts/settings/APK preserved;135 updater improvements retained.

Files: extras/order-outstanding-cards-v1.4.138.js, extras/order-outstanding-v1.4.138.css, order_outstanding_cards.go, production.go, outstanding_dialog138_test.go, audit/browser-outstanding-v1.4.138.cjs and release docs/scripts. Browser tests running:16 role/width/theme cases plus explicit theme overrides, per-PO caption/header/data order, computed static TH, equal actual vertical displacement of thead/TH/data after120px scroll, overlap-free midscroll screenshots, compact horizontal movement/search/permissions/data-state preservation.

Next inspect actual admin light/dark compact/midscroll screenshots and show user; fullGo/race/vet/WindowsGUI; source/test checkpoint; immutable138 artifacts/exact source rebuild/public updater and complete-download verification. Only synthetic fixtures in public repo; uploaded screenshot is private. Do not claim company ERP query results or update latency measured.

Final validation passed:16 browser cases110.979s plus explicit OS/app theme overrides. Admin caption→column labels→items order and per-PO tables validated; every popup TH computed position static; thead/TH/data move equally after120px body scroll, header remains fixed, no state changes; actual admin dark/light compact and midscroll screenshots reviewed. Worker two-table/no-PO structure preserved, compact widths/contrast/search/permissions and horizontal movement pass. FullGo72.659s, related race7.519s, Linux/Windows vet logs empty, WindowsGUI build pass. Next checkpoint evidence then immutable138 package/exact source rebuild/public update/download verification.

PC138 immutable packages built from844cc52: WindowsZIPf022a14a48e52d7a95bbeaceec030bae8c367566ce52a1dc24159a5053c76159; sourceZIP19fa4033283e0d644eec50d538356e4990c8f4787562c8afad56c8bfd11e302b. Full archived-source checksum validation, exact WindowsGUI EXE and readonly ERP bridge rebuild match; original57web assets and APK1.0.11 unchanged. Next public updater138 and complete public-download/immutable-manifest checks; no older release files overwritten.

PUBLIC VERIFIED2026-11-30 09:51 KST: release724643d on recovery-v2.39.1. Public138 updater and immutable manifest match, full Windows/sourceZIP downloads/SHA sidecars/ZIP integrity/EXEhash/exact source rebuild proof verified. PUBLIC-PC-v1.4.138.json saved. Implementation/tests/GitHub save/deployment complete. Admin robot→PO caption→column labels→items, no popup sticky TH, equal vertical scroll proven; worker/heading themes/header fixed/read-only source/data/accounts/settings/APK/old releases preserved. Actual screenshots synthetic only. Next PC 업데이트 확인138 and browser/phone refresh. Corporate update timing/live ERP data and native Windows runtime not claimed directly tested.

# PC139 recovery

User requests: (1) admin bottom navigation Talk matching worker board; final owner directly edit/delete posts without menu detour; (2) outstanding button on BOTH admin/worker shipping-calendar cards, not only main cards.
Branch work-pc-v1.4.139, base public13802f8513. Original workspace untouched; operating records/accounts/rights/settings/APK/prior releases preserved. Source checkpoint before further UI verification.

Implemented: admin-only additive nav enhancement (5 items, native existing Talk link reused), authenticated community board same categories/new posts/comments/likes; owner-only editing of others and quick edit/delete on list/detail with admin CSRF, existing ordinary-admin delete permissions preserved. Original author/created/owner/photos/likes/comments retained, revision checked, admin-author input readonly. New139 talk templates loaded in main init; normal existing styles/scripts retained for compatibility.
Calendar: outstanding JS139 includes calendar card selector and existing rendered event, installs button beside inspection in same card footer; query calendar=1 only for calendar requests permits visible completed orders read-only, main-card completed restriction and hidden rejection stay. Same worker PO redaction/admin PO captions/theme/compact nonsticky UI reused. No DB writes or ERP input.
Files community.go/main.go/mobile_design.go/production.go/order_outstanding_cards.go, extras139 nav/style/talk/edit/outstanding, talk_admin139_test.go. Initial community/talk regression1.309s passed. Owner/CSRF/revision/metadata preservation/calendar visibility tests running. Remaining: manual-board owner title/text editing if included, real Chromium owner/member/worker + mobile/theme + calendar flow tests/screenshots, fullGo/race/vet/WindowsGUI, source checkpoint, immutable139 packaging/exact source rebuild/public updater+download verification. Real screenshots/DB data/passwords must never enter repo.

Manual-board extension implemented: owner-only title/text edit with revision conflict checks and preserved author/created/files, quick controls on list/detail and delete confirmation. New edit route checks auth/CSRF; ordinary admin and worker cannot edit others. Core targeted talk/community/manual/calendar tests1.982s passed. Real browser found duplicate old talk edit-template override (author readonly missing); final edit template explicitly parsed after board definitions. Manual label/input association fixed after browser accessibility selector caught it.24-case owner/member/worker×320/390/430/1100×light/dark suite running, including direct moderation/cancel+actual synthetic delete, real multipart edits and calendar button/date re-render. No operating data involved.

Final validation:24 Chromium cases93.388s (owner/member/worker×320/390/430/1100×light/dark). Admin five-tab Talk and active state, same five board categories, owner real multipart edits with readonly original author, direct cancel/actual synthetic delete, manual title/text update retaining files; calendar buttons beside inspection with pointer-hit visibility, date re-render no duplicate, zero rows hide, worker PO redaction/admin captions all pass. Original author/owner/created/photos/likes/comments, manual files and operating orders/accounts preserved in final state. Initial screenshot positioning corrected to center calendar card so fixed bottom nav does not cover capture; actual pointer test confirms button clickable. FullGo88.855s, related race39.076s, Linux/Windows vet empty and WindowsGUI build pass. Next source/docs/test checkpoint, immutable139 packages/exact archived-source rebuild, public updater and complete-download verification.

PC139 immutable packages built from594e5ce: WindowsZIP9144d89f5d8019cffe6d82519c474f861b2ccdb42eeb2ff21b63f2644b934cdc; sourceZIP2d679be2786d462dd590fde8754623ceae46236bcec842e3426eb9316cfe784d. Full archived checksum verification, exact-source WindowsGUI EXE and readonly ERP bridge rebuild identical; original57web assets and APK1.0.11 unchanged. Next publish139 updater/artifacts and verify full public downloads/immutable commit manifest. Previous releases preserved; no real company data/screenshots/files uploaded.

PUBLIC VERIFIED2026-11-30 10:11 KST: releasec07b4b5 on recovery-v2.39.1. Public139 updater and immutable commit manifest match; full Windows/sourceZIP downloads, SHA sidecars/ZIP integrity/EXEhash and exact archived-source rebuild proof verified. PUBLIC-PC-v1.4.139.json saved. Implementation/tests/GitHub save/deployment complete. Admin bottom Talk and final-owner direct moderation (including manual metadata edits), both worker/admin calendar outstanding buttons/date re-render/zero/PO roles verified in synthetic real browser; no live company ERP/corporate update-timing/native Windows runtime claims. Original records/accounts/settings/rights/APK/prior releases unchanged; post edits preserve authors/created/photos/comments/likes, manual edits preserve files. Next PC 업데이트 확인139 and refresh web/phone views.

# PC140 recovery

Active requests: likes must stay on current talk detail, not return to list; mobile outstanding should show all columns with smaller readable fit option; device/browser Back must close outstanding popup before navigating background. User explicitly said continue after environment restart. Branch work-pc-v1.4.140, base public139aca339d. Original workspace untouched.

Implemented source pending browser verification:
- Fixed admin reaction redirect (old admin branch skipped post ID). JSON Accept for like returns committed own liked/count/revision. New detail-only JS toggles in-place with disabled/busy guard, no navigation/scroll, status/error, no automatic retry, refreshes hidden deletion revision. No-JS fallback returns same post+safe filter context and likes/comments anchor. Worker/admin CSRF/auth existing protections preserved.
- New140 outstanding JS/CSS defaults mobile<=600 to fit table:12.5px text, wrapping all actual values, percentage columns/no clipping, compact fixed header, large-font/wide toggle. Desktop old content-measured widths retained. No label on robot title; theme highlighting preserved.
- Opening popup pushes one same-URL history entry. Capture-phase popstate closes only popup and prevents background handlers, restores original scroll. Close/Escape consumes overlay entry; existing APK1.0.11 native Back calls WebView goBack, so no APK source/binary changes. Native pinch minimum zoom is not claimed changed; fit view avoids requiring pinch-out.

Files community.go/main.go/order_outstanding_cards.go/production.go; extras140 talk board/like JS/CSS/outstanding JS/CSS; talk_like140_test.go. Initial like auth/JSON/fallback tests1.434s passed. Remaining browser tests for owner/member/worker likes incl failed fetch/duplicates/no-JS; fit/wide all columns and history Back/close from main/calendar; actual synthetic screenshots; fullGo/race/vet/WindowsGUI; checkpoints, immutable140 packaging/exact source rebuild/public updater/download proof. No real company data or uploaded screenshot in repo. No operating records/accounts/settings/roles/APK/old releases changed.

First24-case real-browser run112.384s plus3 JS-disabled fallbacks passed: unchanged URL/scroll/no document navigation on like, single request under duplicate submits, error leaves post; fit/wide and full cells; browser Back closes overlay from main/calendar, Close consumes history entry. Final minor hardening restores history.scrollRestoration synchronously before async scroll so navigation during next frame cannot leave it manual; add explicit restoration assertion. Synthetic fixture uses normal short first-group code and an extreme long second-group part to test both readable display and full-wrap stress. Final run/tests/build pending.

Final validation passed:24 Chromium screen/role cases135.086s plus3 JS-disabled form fallbacks. Mobile<=430 fit displays every fully wrapped cell inside viewport (>=12px), long-code stress, wide-font toggle; main/calendar browser Back closes only overlay, calendar/date preserved, Close consumes entry, history scroll-restoration restored. Like/cancel preserves exact URL/scroll and sends no document navigation; duplicate submit sends once;503 leaves old button/post; fallback retains filter/query/page/post anchor. Original post content/author/created/owner/photos/comments/likes (after toggle-back), operating orders/accounts preserved. FullGo93.630s, related race56.289s, Linux/Windows vet empty, WindowsGUI build pass. Actual Android hardware Back/pinch not directly measured, APK1.0.11 unchanged. Next source/test/screens checkpoint, immutable140 packages/exact source rebuild/public updater/full-download proof.

PC140 immutable packages built from7131574: WindowsZIP506d4bfc90860345191d55ca9c70b105bf4bb525e3a2a63f7f977322da7a5c26; sourceZIP67f273c861191d7db1eba4e0d8282dfefd0862e5813b54bf271e02efbca59864. All archived-source checksums valid; exact WindowsGUI EXE and readonly ERP bridge rebuild identical; original57web assets/APK1.0.11 unchanged. Next publish140 updater/artifacts and validate complete public downloads and immutable manifest. No previous release overwritten or company data uploaded.

PUBLIC VERIFIED2026-11-30 14:07 KST: release87144f0 on recovery-v2.39.1. Public140 updater/immutable manifest match, full Windows/sourceZIP downloads/SHA sidecars/ZIP integrity/EXEhash/exact archived-source rebuild proof verified. PUBLIC-PC-v1.4.140.json saved. Implementation/tests/GitHub save/deployment complete.24 browser cases+3 JS-disabled fallback, fullGo/race/vet/build pass; same-post same-scroll likes, mobile fit/wide and popup-first Back from main/calendar verified in Chromium. Actual Android hardware Back/pinch and corporate update-discovery timing not measured; existing APK1.0.11/native goBack API unchanged. No company data uploaded or records/accounts/settings/rights/prior releases changed. Next PC 업데이트 확인140 and phone/web refresh; fit view avoids relying on pinch-out, large-font option retained.

# PC141 recovery

User approved preview: outstanding due dates 2026-11-24 ->26.11.24 on one line; preserve existing styling (no preview highlight rectangles). Branch work-pc-v1.4.141, base public140710b280. Original workspace/prior releases/data/accounts/rights/settings/APK preserved.

Implemented:141 outstanding JS/CSS, short display for YYYYMMDD and YYYY-MM-DD, semantic time datetime/title retains full ISO year/date; missing/unknown text unchanged. Mobile fit reserves actual rendered short-date width plus cell padding, other columns share remainder; nowrap/tabular numerals prevent date wrapping without shrinking font. Desktop/large-font mode formats same dates; query timestamp unchanged. No ERP query/storage changes. Shared internal overlay history marker140 intentionally retained because Back behavior is unchanged.

Files: extras/order-outstanding-cards-v1.4.141.js, extras/order-outstanding-v1.4.141.css, order_outstanding_cards.go, production.go, talk_mobile141_browser_test.go, audit/browser-talk-mobile-v1.4.141.cjs.24 role/width/theme browser cases running with both raw date formats, year rollover/unknown values, exact one-line/cell-boundary/ISO attributes, plus existing fit/wide/Back/like and3 no-JS fallback regression. Only synthetic data/screens in repo; user screenshot/generated preview private.

Next inspect actual date screenshots; fullGo/race/vet/WindowsGUI; source/test checkpoint; immutable141 packaging/exact source rebuild; public updater and complete-download verification before deployment claim. Use existing PC update, APK1.0.11 unchanged. Actual Android gestures/corporate discovery speed not claimed measured.

Initial date browser suite141.144s passed all24 roles/sizes/themes plus3 fallback checks, and fullGo84.506s passed. Added width-only ResizeObserver reflow: date uses measured pixels, so viewport changes within the mobile breakpoint must recompute remaining columns rather than retain old widths. New390→320→390 assertion checks dates still fit without overflow; no data/server calls. Final browser rerun and WindowsGUI rebuild pending this responsive-only fix; backend Go unchanged.

Final validation passed:24 Chromium cases119.582s plus3 no-JS fallbacks. YY.MM.DD matches full ISO attributes, each known date has exactly one text line inside its own cell, both raw input formats/year rollover/unknown values tested.320/390/430/1100, light/dark, owner/member/worker and390→320→390 responsive sizing pass. Existing fit/wide, popup-first Back/close, calendar and likes URL/scroll/duplicate/error regression pass; no operating state changes. FullGo84.506s, related race16.514s, Linux/Windows vet empty; final WindowsGUI rebuild passed after resize fix. Actual synthetic dark/light screenshots reviewed. Next source/test checkpoint, immutable141 packages/exact archived-source rebuild/public updater+complete downloads.

PC141 immutable packages built from783944f: WindowsZIPf5e3d9e2cc238c3c14c473557ad35d8ec3cdb371f088295283c006bd158f5175; sourceZIP9fca4794522a193b1bfc97594788f91a9cc5f55271fc28a4cf50b9390ce7ee2c. Full archived checksum verification, exact-source WindowsGUI EXE and readonly ERP bridge rebuild identical. Original57web assets/APK1.0.11 unchanged. Next public141 updater/artifacts and complete-download/immutable-manifest validation. Prior releases and real company data untouched.

PUBLIC VERIFIED2026-11-30 14:30 KST: release458ce8e on recovery-v2.39.1. Public141 updater/immutable manifest and full Windows/sourceZIP downloads, SHA sidecars/ZIP integrity/EXEhash/exact source rebuild proof verified. PUBLIC-PC-v1.4.141.json saved. Implementation/tests/GitHub save/deployment complete. Known outstanding due dates display YY.MM.DD one line; full ISO year retained, unknown date text and query timestamp unchanged; mobile resizing/fit/wide/back/likes regression pass. No data/account/permission/settings/APK/prior release changes or real company data uploaded. Next PC 업데이트 확인141 then web/phone refresh. Corporate discovery/native gestures remain unmeasured, no new claims.

## 진행 중 PC1.4.142
대표관리자 화면 꾸미기(문구·글씨·색상 직접 변경) 및 미입고 날짜 제목 `입고예정`. 별도 work-pc-v1.4.142에서 구현/검증 중이며 정식 업데이트는 아직141. 복구: recovery/server-v2.39.1/audit/RECOVERY-V1.4.142.md. 기존 자동입고 제거/ERP 조회 전용 유지.

## PC1.4.142 구현/검증 완료, 배포 직전
PC 전용 최종관리자 화면 꾸미기를 전체 메뉴 고정 문구782개/화면 분류·검색/개별 글씨·밝은/다크 글자색으로 확장했습니다. 업무 값/계정/권한/ERP 수정 없음. 모바일은 편집 메뉴 숨김, PC 저장 설정만 반영. 전체Go/race/vet/24조합 브라우저/최종 편집기와 Windows 빌드 검증 완료. 공개배포/소스ZIP 일치 및 공개다운로드 검증은 아직 다음 단계이며 audit/RECOVERY-V1.4.142.md를 확인하세요.

## PC1.4.142 공개 배포 검증 완료
2026-11-30 15:17:36 KST 확인. 공개 PC1.4.142 / APK1.0.11 유지. 배포 커밋 a99ebbd6acab2ac23ed994bd11af3abe6be31dfc; 구현/검증 소스 기준1f3a08a. pc-update.json 및 고정 커밋 매니페스트 일치, Windows ZIP38,769,671바이트와 소스 ZIP39,877,571바이트 전체 공개 다운로드/해시/ZIP 검증, 소스 재빌드 EXE 동일, 실제 합성 화면 PNG 공개 확인. 증빙 PUBLIC-PC-v1.4.142.json. 다음 채팅은 이 최신 문단을 이전 배포 직전 문단보다 우선합니다. 남은 업무: 회사 PC의 업데이트 발견 소요 시간·실제 Windows 실행·실제 휴대폰 기기 동작은 현장 확인이며 확인 완료로 보고하지 않습니다. 새 UI설정은 PC 최종관리자 전체 → 화면 꾸미기;782고정문구/분류/검색/개별글씨·색상. 원본 /workspace/Tool 변경은 보존했고 운영 자료/계정/권한/ERP 쓰기 변경 없음.

## 검사 완료 시각 조사 중
work-inspection-time-investigation 브랜치에서 조사. 승인 시각 처리 코드는 실제 완료 시각을 저장하고 합성2시간 지연/재시작/보관/엑셀 통합 테스트 통과했으나 사용자 운영 사례는 아직 미재현. 완료 버튼 화면을 사용자에게 질문해 답변 대기 중. 기능/운영 기록/배포 변경 없음. audit/RECOVERY-INSPECTION-TIME.md 확인. 공개 PC142 유지.

## PC1.4.143 작업 중
사용자가 완료 버튼은 ‘관리자 검사 화면의 검사 완료’라고 확인. 실제 운영 시각은 아직 미재현이므로 기존 기록을 고치지 않고 관리자 읽기 전용 시각 비교/복사와 초단위 표시를 추가. 동시에 분류/검색과 선택 항목·미리보기가 어긋나는 문제 수정(하단메뉴는 하단메뉴 예시만). work-pc-v1.4.143 및 audit/RECOVERY-V1.4.143.md. 공개는 아직142. 운영 사례 근본 원인이 해결됐다고 보고하지 않기.

## PC1.4.143 구현·검증 완료 / 배포 전
미리보기 선택 분류와 불일치 수정 및 실제 관리자PC/작업자웹/APK 메뉴 구성 반영. 관리자 신청/완료 초단위 표시, 정확한 검사 주기의 읽기 전용 시각 증거·복사. 전체Go/race/vet/24조합+최종편집·APK 브라우저/Windows 빌드 통과. 기존 시각 미수정, 운영 사례 근본 원인 미확정. 소스와 합성 실제 이미지 저장 후 패키징/소스 일치/공개검증 예정. audit/RECOVERY-V1.4.143.md 우선.

## PC1.4.143 공개 배포 검증 완료
2026-11-30 19:39:33 KST 확인. 공개PC1.4.143/APK1.0.11 유지. 배포 커밋 ab66a451f8025005d064f8994d058700fa25c240; 검증 소스 기준4eefb58. pc-update.json 및 고정 커밋 정보 일치, Windows ZIP38,792,215바이트/소스 ZIP40,097,610바이트 전체 공개 다운로드·해시·ZIP 정상, 소스 재빌드 EXE 동일. 실제 합성 화면PNG3개 공개 확인. 증빙 PUBLIC-PC-v1.4.143.json. 미리보기 분류/검색/선택 동기화와 PC·웹작업자·APK 실제 메뉴 예시 수정 배포 완료.

미해결은 운영 검사 시각 현상의 근본 원인. 사용자는 관리자 검사 화면의 검사 완료 버튼이라고 이미 확인했음. 합성2시간 지연·재시작·보관·엑셀 검증은 정상.143은 관리자 초단위 신청/완료 및 읽기 전용 원본/정확한 주기의 자동이력 비교·복사를 추가한 버전이며 잘못된 운영 시각을 고친 버전이라고 말하면 안 됨. 다음: 사용자가 문제의 관리자 출하 기록에서 ‘신청·검사 완료 시각 확인 → 시각 확인 결과 복사’ 텍스트를 보내면 원본 근거로 원인 분석. 그 실제 텍스트/운영 자료는 공개 저장소에 저장하지 않음. 과거 시각 임의 수정/초기화 금지. 회사PC 실제 업데이트 발견시간/Windows 실행/실제 휴대폰 동작은 현장 확인 미완료.

## PC1.4.144 주변 식당 글 만들기 진행 중
work-pc-v1.4.144. 주소와 조절 가능한 반경, 최종관리자 Gemini 연결/명시적 검색/검토 후 일상생활 게시 구현. 실제 회사 주소/API 키는 로컬 설정에만 저장, 공개 자료는 가상 응답/사진/지도. 검증·배포 남음. 상세 audit/RECOVERY-V1.4.144.md.143 검사 시각 운영 원인 미확정 유지.

## PC1.4.144 공개 배포 검증 완료
2026-12-01 12:10:54 KST 확인. 정식 recovery-v2.39.1 배포 커밋 7a1704abd3624e8783889b945e84e28f1dcb3664; 소스·테스트 기준81dc97f, 작업 브랜치work-pc-v1.4.144. 공개 updater/고정커밋 정보, Windows ZIP38,837,866바이트 및 소스 ZIP40,942,762바이트 전체 다운로드·SHA·ZIP 검증, 아카이브 소스 EXE/읽기전용 ERP브리지 재빌드 일치, 실제 가상 화면PNG 공개 확인. PUBLIC-PC-v1.4.144.json. 전체 코드·복구 메모·테스트·빌드와 소스ZIP GitHub 저장 완료. APK1.0.11/기존 운영 자료/계정/권한/ERP/원본web57개 유지.

대표관리자 토크 → 주변 맛집 글 만들기. 기준 주소와 희망 반경0.5~20km를 회사PC 설정에 직접 저장; 실제 회사 주소와 API 키는 공개 소스에 없음. API 키는 로컬 DPAPI로 보호하며 프로그램 입력칸에만 입력. 명시적 조사 버튼에서만 Gemini 검색/정리 최대2회, 월 실행 횟수는 달러상한 아님. 검토 후 일상생활 게시; 원본 사진/메뉴판/지도 링크·출처 포함. 같은 조사로 다른 식당 글 만들기는 AI 재호출 없음. 가상 provider/사진/지도 검증이며 실제 Gemini API 연결·Google 결제/크레딧·회사 네트워크·실제 식당 정확성은 키 입력 후 현장 첫 조사에서 확인해야 함. 지도 반경은 희망 검색조건, 정확한 지점/거리는 지도 확인. 회사PC 실제 업데이트 발견시간/Windows 실행/Android기기 확인은 미측정.143 관리자 검사 시각 운영 현상의 근본원인도 미확정, 기존 시각 변경 없음. 다음 채팅은 이 최신 공개 완료 문단 우선.

## PC1.4.145 검색 출처 오류 보완 진행
사용자 실제 출처 없음 오류. 스크린샷만으로 근본 원인 미확정. 출처 링크 HTTP/긴 Google redirect와 사진 검증 분리, 검색 누락/출처 누락/주소 제외 구분 진단(민감내용 없음), 실패횟수 UI 갱신. 자동 추가 호출 없음. work-pc-v1.4.145, audit/RECOVERY-V1.4.145.md. 검증/배포 대기.

## PC1.4.145 공개 배포 검증 완료 / 실제 검색 오류 원인 확인 대기
2026-12-01 13:55:23 KST. 공개 PC145/APK1.0.11 유지. 배포 커밋 827d67c2629202848c17b38fb407dc6fe15354f9, 검증소스382f584, work-pc-v1.4.145. 공개 updater/고정커밋 정보·Windows ZIP38,838,573바이트/소스 ZIP37,327,035바이트 전체다운로드·SHA·ZIP 검증, 아카이브 소스 Windows EXE/읽기전용 ERP브리지 재빌드 일치, 가상 실패화면PNG 공개 확인. PUBLIC-PC-v1.4.145.json. 전체Go66.927s/race5.955s/브라우저16.566s/양쪽vet/Windows빌드 통과. 원본web57개·계정·권한·주소/API키·운영자료·APK 보존. 소스/복구메모 중간푸시 후 배포 완료.

145는 공개 HTTP/긴Google리다이렉트 출처 링크 호환과 민감정보 없는 누락 진단, 실패한 분석횟수 표시 보완. 사진 다운로드 HTTPS·내부주소 차단은 유지. 최대2회 호출 유지/자동재시도 없음/출처없는 초안 저장·게시 없음. 사용자144 실제 오류가 Google 출처 누락인지 앱 주소 거절인지 아직 미확정. 회사PC145 업데이트 후 조사 한 번만 실행, 계속 실패하면 화면의 [진단 SEARCH_... · 검색어 n · 출처 n · 채택 n] 문구만 확인. 키/원문/회사자료 업로드 요청하지 않기. 실제 원인 해결·Gemini 성공 검증으로 보고하지 않기. 이전 검사 완료 시각 운영 원인 미확정도 유지.

## PC1.4.146 실제 장소 API 기반으로 변경 중
사용자가 Google 검색 미실행 진단을 제공하고, 실제 장소 API→Gemini 가공→좌표 지도→관리자 미리보기 후 게시를 요청. 카카오 주소/음식점 FD6 조회와 gemini-3.5-flash-lite 소개글 분리 구현. 추가 카카오 REST API 키는 로컬 DPAPI 입력, 채팅/공개소스에 받지 않음. 메뉴/가격/사진은 장소 API 미제공이므로 추정 금지. work-pc-v1.4.146/audit/RECOVERY-V1.4.146.md. 새 통합검증/배포 남음, 실제 API 현장 검증 미완료.

## PC1.4.146 공개 배포 검증 완료 — 실제 장소 API 기반
2026-12-01 14:36:48 KST. 공개 PC146/APK1.0.11 유지. 배포 커밋 34bc912d03250e618f69164539f2baf2aefdb688, 검증소스ba09c2b, work-pc-v1.4.146. 공개 updater/고정커밋 정보·Windows ZIP38,852,546바이트/소스 ZIP37,390,866바이트 전체공개 다운로드·SHA·ZIP 검증, 아카이브 소스 Windows EXE/읽기전용 ERP 브리지 재빌드 일치, 가상 설정/모바일 게시화면PNG 공개 확인. PUBLIC-PC-v1.4.146.json. 전체Go86.999s/race5.874s/최종브라우저11.303s/양쪽vet/Windows빌드 통과. 전체 소스/복구메모 중간푸시 후 공개검증까지 완료. 운영 자료·계정·권한·ERP·원본web57개·APK/기존 Gemini 키/주소 설정 보존.

사용자 최신 구조 요청 적용: Kakao Local 주소→좌표→반경 FD6 실제 식당 목록(거리순 첫페이지·후보 한도/직선거리 표시) → Gemini3.5 Flash-Lite가 소개 문장만 작성 → 원본 장소ID/이름/주소/좌표/링크 고정 → 관리자 후보별 미리보기/내용 확인/등록 버튼 → 새 글 하단 좌표 지도 자동 표시. 메뉴·가격·사진·영업시간은 이 API에 없으므로 미제공으로 두고 직접 확인해 추가. AI 임의 추가ID/좌표변조/범위밖/중복/불명확주소 차단, 장소 수집 실패시 Gemini 호출 안함. Kakao최대2회/Gemini1회/자동재시도없음. 월 횟수는 시도 제한이며 요금상한 아님.

현장 다음 단계: 기존 PC 업데이트 확인146 후 대표관리자 토크→주변 맛집 글 만들기→위치·반경·API 연결 설정에서 **카카오 REST API 키만 추가 저장**. 기존 Gemini 키·주소는 유지하며 빈칸으로 저장해도 유지. 실제 키는 채팅/공개저장소로 받지 않음. 카카오 앱의 맵 사용/로컬API 권한 및 Gemini3.5 모델 권한을 확인해야 함. 실 Kakao/Gemini/API요금·회사 네트워크 외부지도 로딩은 아직 미검증, 공개 화면은 모두 가상 응답. 이전 Google Search 생산 경로 제거,145 진단 반복을 재개하지 않음. 기존 검색 파서 helper는 과거 테스트 전용. 이전 Gemini 검색 메타데이터 누락의 서비스측 근본원인을 고쳤다고 말하지 않기.143 검사 완료 시각 운영 현상 원인 미확정/기존 시각 변경 없음도 유지.

## PC1.4.147 Hydrogen/Google만 사용하도록 변경 중
사용자 최신 5항목 명시:gemini-4-hydrogen, REST google_search, 1차텍스트검색/2차JSON분리, camel·snake메타파싱, 검색어OR출처성공, 누락시원본metadata/model/tools출력.146 Kakao 생산경로·키요구를 제거하고 기존Gemini키로 호출하도록 교체. 운영 원본 진단은 로컬 관리자/콘솔 전용이며 공개저장금지. work-pc-v1.4.147, audit/RECOVERY-V1.4.147.md. 검증/배포 대기, 실제Hydrogen키권한/검색성공 미검증.

## PC1.4.147 공개 배포 검증 완료 — Hydrogen REST Google검색/JSON 분리
2026-12-01 15:44:12 KST. 공개PC147/APK1.0.11. 배포커밋 b3d03278f1550d62b4e9e9f506f133488d2403b4, 검증소스3010db0, work-pc-v1.4.147. 공개 updater/고정커밋 정보·WindowsZIP38,847,729바이트/소스ZIP37,432,806바이트 전체다운로드·SHA·ZIP 확인, 아카이브 소스 Windows EXE/읽기전용 ERP브리지 재빌드 일치. 가상 raw진단/설정PNG 공개확인. PUBLIC-PC-v1.4.147.json. 전체Go77.886s/race6.238s/브라우저15.273s/양쪽vet/Windows빌드 통과. 전체소스/복구메모 중간푸시 후 공개검증완료. 원본web57개·운영자료·계정·권한·기존Gemini키·주소·기존Kakao저장키/좌표글·APK 유지.

최신 사용자5항목: gemini-4-hydrogen; 1차REST tools=[{"google_search":{}}] 일반텍스트(responseMimeType/schema 없음); 2차 1차텍스트+원본groundingChunks+실제URL 입력, tools없이JSON MIME/schema. candidate metadata와queries/chunks의camel/snake 모두파싱. 검색어ORchunks면검색성공으로2차 진행, 최종검증URL없으면 검색실패 아닌 출처부족으로 저장보류. 검색어0 또는출처0일때modelID/tools/원본metadata JSON을로컬콘솔, 실패시관리자화면에도출력. API키/인증헤더/전체요청·모델답변은출력안함. 운영원본metadata에는실제검색어·링크가포함될수있으므로 공개저장소업로드금지. 공개검증파일은합성자료만.

카카오키요구/UI/생산경로제거,기존Gemini키로만호출. Next:회사PC의PC업데이트확인147→웹화면새로고침→실제Hydrogen 모델/검색권한·성공확인. 실제API는이환경에서미호출,실제계정성공/검색미실행서비스원인해결로보고하지않음. 키추가입력요구하지않음. 수정핵심:nearby_food_gemini.go(16모델/47파서/89candidate alias/119OR/120진단/192검색payload/221원본chunks입력/225JSONpayload),nearby_food.go(336실행경로),extras/nearby-food.html+147JS(UI),nearby_food147_test.go와147브라우저테스트.143 검사시각운영원인미확정/기존시각변경없음도유지.146 Kakao요구/생산파이프라인으로되돌리지말기.

## PC1.4.148 타임아웃·연결/HTTP 원인 진단 보완 중
사용자 지정값으로 Gemini client120초/context180초/serverWrite180초, client.Do 원인로그+사용자원인표시, 비200본문최대500바이트로그/400404Google상세표시. 키포함시가림, 화면안내3분. work-pc-v1.4.148, audit/RECOVERY-V1.4.148.md. 검증/배포 진행 전, 실제연결원인은미확정. 별도 review-food-code-v1.4.147 MD브랜치 보존.

## PC1.4.148 공개 배포 검증 완료 —120/180초 및 연결/HTTP 원인
2026-12-01 16:40:42 KST. 공개PC148/APK1.0.11. 배포커밋 bb91821f15e9ef8f1cf72880a1480b6e3dd3c3df, 검증소스8e98368/패키징보완a0822d9, work-pc-v1.4.148. 공개updater/고정커밋정보·WindowsZIP38,851,654바이트/소스ZIP37,465,370바이트 전체다운로드·SHA·ZIP 확인. 아카이브 전체소스/Windows EXE·읽기전용ERP브리지 재빌드동일, 가상연결오류/설정PNG 공개확인. PUBLIC-PC-v1.4.148.json. 단위1.109s/전체Go79.458s/race10.927s/브라우저22.190s/양쪽vet/Windows빌드통과. 전체소스/복구메모중간푸시후공개확인완료. 원본web57개/기존키·주소/계정·권한·운영자료/기존검사시각/ERP조회전용/APK유지. 이전복구이력전체보존도확인.

사용자요청:nearby_food_gemini.go HTTPclient120초/context180초,client.Do에러원본(log.Printf request error)과사용자(원인:...)표시. 비200모든HTTP상태본문최대500바이트read/log,400/404는Google error.message 또는본문앞부분표시. API키포함시가림. main.go541 WriteTimeout180초. 화면대기안내3분. gemini-4-hydrogen/Google Search1차텍스트·2차JSON/기존Gemini키만호출/자동재시도없음유지. 실제계정연결성공·실제오류원인(타임아웃/TLS/프록시등)은아직미확정. 이환경실API호출없음/공개검증전부합성. 회사PC PC업데이트확인148 후웹화면새로고침,실패시새상세원인으로분류. 운영오류본문/로그/키/회사주소공개저장소업로드금지.143검사완료시각운영원인미확정도유지.

이전사용자요청의코드전용MD는 review-food-code-v1.4.147의audit/ALPHA-GEMINI-FOOD-CODE-v1.4.147.md에보존돼있으며147시점코드입니다.148수정은별도브랜치/현재코드에서확인. 정식업데이트파일만변경,이미공개된기존버전파일덮어쓰기없음.

## PC1.4.149 LOW/16384 및중단진단보완중
사용자명시16384/LOW 양단계설정,실제FinishReason/추론·출력토큰/후보0promptFeedback유무표시. 자동재시도없음/미완료저장금지유지. work-pc-v1.4.149/audit/RECOVERY-V1.4.149.md. 검증·배포진행전,실제중단원인/실API성공미확정.

## PC1.4.149 공개 배포 검증 완료 —16384/LOW 및중단사유
2026-12-01 17:05:02 KST. 공개PC149/APK1.0.11 유지. 배포커밋 e37b6fd406002e2e5804f07aad1591da1ad4ab80, 검증소스fb29fce/복구문구855fe34, work-pc-v1.4.149. 공개updater/고정커밋정보·WindowsZIP38,854,365바이트/소스ZIP37,485,527바이트 전체다운로드·SHA·ZIP확인. 전체소스해시/아카이브WindowsEXE·읽기전용ERP브리지재빌드동일. 가상중단사유/설정PNG공개확인. PUBLIC-PC-v1.4.149.json. 단위1.127s/전체Go101.429s/race14.107s/브라우저14.897s/양쪽vet/Windows빌드통과. 전체소스/복구메모중간푸시후공개검증완료. 기존원본57web/키·주소/계정·권한·운영자료/ERP조회전용/과거검사시각/APK유지.

사용자명시요청대로nearby_food_gemini.go의1차검색·2차JSON generationConfig모두maxOutputTokens16384/thinkingConfig.thinkingLevel LOW, thinkingBudget사용안함. 중단시실제FinishReason/추론·출력토큰표시,후보0개는promptFeedback유무(null없음)/토큰표시,후보여러개는수표시. 모델·진단콘솔로그,1차/2차실패구분. 자동재시도/불완전자료저장·게시없음. 기존120/180초timeout·서버Write180/HTTP500바이트로그·400404상세·키가림유지. 다음회사PC PC업데이트확인149/웹새로고침후실제API성공확인. 이전실제중단원인은finishReason원본이아직없어미확정이며실제계정성공도미검증,이환경실API호출없음. 공개화면/로그모두합성. 운영자료/원본응답/실키/회사주소공개금지.143검사시각운영원인미확정유지.

## PC1.4.150 네이버검색+Gemini단일JSON 전면교체중
사용자최신지역/블로그/이미지Naver OpenAPI→Hydrogen JSON1회(LOW/8192)。카카오파일/필드및Google검색도구/SearchEntry제거。네이버키DPAPI·기본키워드/이번조건/직접식당명·후보5·지도항상펼침·사진자동/fallback/경쟁응답방지구현。첫go build통과,새통합검증/배포남음。work-pc-v1.4.150/audit/RECOVERY-V1.4.150.md。실키/회사주소/운영원문업로드금지。기존수주/계정/권한/검사기록보존。

## PC1.4.150 Naver 전환 검증 체크포인트
작업 브랜치 work-pc-v1.4.150. 구현/합성 API·브라우저·전체 Go/race/Linux build 통과. 상세 수정/다음 단계는 recovery/server-v2.39.1/audit/RECOVERY-V1.4.150.md. 정식 공개는 아직149. Windows/vet/소스일치/패키징/공개검증 남음. 실제 네이버/Hydrogen 권한과 현장 API 성공 미검증. 운영 자료/키 공개 금지.

PC150 패키징: 소스/문서 체크포인트 ad94fb8, 전체Go/race/Linux·Windows vet/build/소스ZIP재빌드/ERP helper재빌드/APK유지 확인. 미공개150 ZIP과 updater 생성. 다음: 작업브랜치 및 recovery-v2.39.1 푸시, 공개 updater/ZIP/SHA/소스검증기록 확인. 실제네이버키권한/Hydrogen호출 미검증.

## PC1.4.150 공개 검증 완료
정식 배포 커밋566aa18, recovery-v2.39.1 및 work-pc-v1.4.150에 소스/복구 메모/Windows·소스 ZIP/updater 저장. 공개 브랜치 및 커밋고정pc-update.json 일치, 공개두ZIP 전체다운로드/SHA/압축무결성/EXE해시/소스재빌드확인, 가상스크린샷공개확인. 검증시각 2026-12-02T08:28:45.706692+00:00(UTC). 상세 PUBLIC-PC-v1.4.150.json. 기존PC업데이트확인으로150설치.
남음: 회사PC설정에서네이버ClientID/Secret저장(지역·블로그·이미지권한),기존Gemini키유지, 실제계정Hydrogen모델지원/API한도/외부지도·사진확인. 실제키/회사주소/운영자료미업로드. 운영검사시각원인143미확정 및 현장업데이트발견시간미측정은계속보존. APK1.0.11유지.

## PC151 API HUB 교정 진행
작업브랜치 work-pc-v1.4.151, 기준1b94111. 사용자 API HUB 키와 기존 Developers OpenAPI 주소/헤더 불일치 확인. nearby_food_naver.go를 naverapihub.apigw.ntruss.com/search/v1/{local,blog,image}?format=json 및 NCP APIGW 헤더로 변경. 비200 본문 최대300바이트/HTTP상태 표시, 키반사 가림. 설정키는 재저장 없이 재사용. 합성요청/오류테스트·빌드·배포검증 남음. 실제HUB성공은미확인.

PC151 배포전검증: 소스7e7be9e. 전체Go/race/Chromium320~430밝은·다크/양OSvet·빌드통과. 소스ZIP재빌드EXE 및 embedded ERP조회helper일치,APK1.0.11해시동일. 네이버HUB경로/헤더/format/6상태본문최대300byte/키가림합성검증. 다음:151updater공개/ZIP·SHA·커밋고정manifest확인. 실제HUB권한/성공은현장미확인,키재입력불필요.

## PC151 공개 검증
배포커밋 f6fa61c. 공개 Windows/소스ZIP 전체다운로드·SHA sidecar·압축무결성·EXE해시·소스재빌드확인. 실제 updater가쓰는 GitHub head ref API가f6fa61c반환하고커밋고정pc-update.json151일치. 일반브랜치raw정보는검증시150캐시잔존(우회쿼리도동일); 즉시모든CDN반영완료라고주장하지않음. 자세한사실은PUBLIC-PC-v1.4.151.json. 기존135이상업데이트는최신커밋조회로151확인가능한경로검증,현장PC발견시간미측정. 기존저장HUB키재사용,실제인증성공은현장미확인. APK유지. 전체소스·복구메모를두브랜치저장.

## PC152 검색범위·메뉴가격 개선 진행
work-pc-v1.4.152 기준bae3d1d. RadiusKM<=3읍면동/<=10시군구/>10상위행정구역 검색. 설정UIradius복원/0.5~20저장/빈폼기존유지. criteria지역접미사·정관/일광/해운대·기준주소지역명인식시주소대신criteria원문조회,다른동네는접미사붙이도록안내. 블로그식당명+메뉴가격/display15,출처상한80으로75블로그5식당저장지원. 기존NCP HUB/단일AI/가격근거/사진/지도/APK유지. 테스트·빌드진행중,정식151.

PC152 배포전검증: 소스97fe823,전체Go99.945/race13.532/browser17.463/양OSvet·build통과. sourceZIP재빌드EXE byte-identical/embedded ERP조회helper일치/APK1.0.11유지. 다음:공개152업데이터head API/커밋고정manifest·ZIP·SHA확인. 실제거리필터/실계정가격추출률확인과구분.

## PC152 공개검증완료
배포커밋02fc61a. 공개Windows/전체소스ZIP다운로드·SHA·압축무결성·EXE·source재빌드확인. updater최신head API/커밋고정manifest152검증. 일반branch manifest 관측버전1.4.152;CDN즉시반영보장금지. 상세PUBLIC-PC-v1.4.152.json. 기존PC업데이트확인으로152적용. 소스/복구메모 work-pc-v1.4.152 및 recovery-v2.39.1 저장. 키재입력없음. 실제API결과/메뉴가격추출률미검증,운영검사시각원인143미확정유지,APK1.0.11유지.

## PC153 Google 보충 검색/사진공백 개선 진행
work-pc-v1.4.153 기준7cc81dd. 네이버확정목록보존. 식당명인용부호 메뉴가격15건+영업시간5건. Google일반텍스트검색1차/JSON2차,동일이름·주소구획+인용support실제URL인경우만보충근거추가. 근거없음/검색오류면네이버자료로JSON정리하며안내. photo_url비면실제수집첫후보사용,원본실패시저장thumbnail로독립timeout대체/헤더·SSRF유지. 단일JSON151~152지시보다이번2단계최신요청우선. 관련테스트1.304초통과. 추가보충근거/timeout테스트및전체build·배포남음.

PC153 배포전검증: 소스b708141,Go93.705/race9.467/browser13.018/양OSvet·build통과. source ZIP의SHA검증/EXE재빌드byte-identical/ERP읽기전용helper재빌드/APK1.0.11유지. 다음:153공개 updater/head API/pinnedmanifest/전체ZIP·SHA검증. 실제식당목록/가격/시간·사진성공/Google권한현장미검증. 업데이트후새조사에새수집/보충로직적용,기존글·초안보존.

## PC153 공개검증완료
배포e9c25eb. 공개Windows/소스ZIP전체다운로드·SHA·압축·EXE·소스재빌드일치. updater head API 및커밋고정manifest153확인,브랜치캐시관측1.4.153. 상세PUBLIC-PC-v1.4.153.json. 전체소스/복구메모두브랜치저장,기존PC업데이트확인으로153적용. 실제네이버/Google지원·사진서버·가격시간추출률은현장미검증. 새조사실행필요,기존글자료·키·권한/APK유지. Google확정식당인용근거검증/사진자동선택·썸네일fallback합성검증완료,사진성공보장금지. 기존143검사시각운영원인미확정유지.

## PC154 자동 플레이스 수집 + 붙여넣기 자동채우기 진행
기준4a833b9, work-pc-v1.4.154. 사용자추가요청둘다진행. chromedp v0.24.2 go get/tidy. 신규nearby_food_scrape.go Chrome/Edge자동탐지/격리임시프로필/headless/ko-KR/430x900/20초/검색→ID→home+menu각2초/식당간2.2초/이름전체주소검증/CAPTCHA·실패시API보존. 플레이스원문·사진·출처우선+기존Google보충,context/WriteTimeout240.
parse-paste POST:대표관리자/CSRF/월횟수예약·실패도1회/동시분석차단/설정·초안·로그인재검증. 텍스트2만자/이미지8MB PNG·JPEG·WebP32MP,JSON/LOW멀티모달1회. 결과는편집칸만반환,자동게시금지. JS147요청파일수정+154캐시버전실제로딩,CtrlV캡처미리보기/선택적사진첨부/후보별붙여넣기캐시/늦은결과수정덮어쓰기차단.
남음:Linuxbuild결과/새기능합성단위·실제Chromium로컬fixture·모바일/권한·CSRF·동시변경·저장실패/전체Go·race/vet·Windowsbuild/소스재빌드/공개배포. 실제Naver크롤링·Gemini OCR정확도미검증. 실제주소·키·클립보드·캡처·업무자료공개금지.

PC154 중간: 코드c012b9d체크포인트뒤 actual chromedp로컬fixture및클립보드UI/권한단위통과. 실제크롤링/키/OCR검증아님. 상세audit/RECOVERY-V1.4.154.md. 전체Go/Windows/rebuild/공개updater남음.

PC154 최종구현/검증: 전체Go111.430/race8.779/Chrome로컬19.445/UI모바일20.227/마지막관련2.913초/양OSbuild·vet통과. main/하단nav패딩으로인한모바일넘침을편집페이지에만고침. 출처ID없으면검색화면으로정확히표기. 실제수집/OCR성공은현장미확정. 소스·복구메모/가상스크린샷저장후 immutable패키징/소스재빌드/공개updater검증남음.

PC154 배포전: 소스2c3f5ea,전체Go/race/실Chrome로컬/편집·게시·모바일/양OSvet·build통과. 새소스ZIP전체SHA확인/WindowsEXE재빌드byte-identical/embedded ERP조회helper재빌드/APK1.0.11보존확인. 새154ZIP생성,이전버전덮어쓰기없음. 다음정식브랜치업로더/updater및공개ZIP·SHA/head API·immutablemanifest확인. 실제회사PC Chrome/Edge/Naver/OCR정확도미확정.

## PC154 공개검증완료
배포커밋f985ab1. 공개Windows/전체소스ZIP전체다운로드·SHA sidecar·압축무결성·EXE해시·소스재빌드확인. 실제updater의GitHub head API/커밋고정pc-update154검증. 일반branch cache 관측버전1.4.154;모든CDN즉시반영보장금지. 상세PUBLIC-PC-v1.4.154.json. 소스·복구메모 work-pc-v1.4.154/recovery-v2.39.1 저장,기존PC업데이트확인으로154적용.
최신완료상태는이항목우선(audit의패키징진행중문구는공개전기록). Chrome/Edge격리headless20초/2.2초/한국어430x900,플레이스우선·CAPTCHA/APIfallback,붙여넣기POST parse-paste/멀티모달/명시1회/후보변경·편집보존/선택적사진첨부,240초전체기한구현·합성검증완료. 실제회사PC Naver자동수집·Chrome/Edge실행·Gemini OCR정확도는현장미검증. 키재입력없음/자동설치없음/기존사진·글·운영자료·계정·권한·ERP읽기전용/APK1.0.11유지. 143검사시각운영원인미확정유지.

## PC155 게시글 사진/참조표시 변경 진행
기준6aa7f99 work-pc-v1.4.155. 맛집게시글사진을영업시간아래·메뉴표위에서한번만렌더. 일반토크사진원래배치보존. 본문AI정리시각/확인안내/거리검색출처/사진출처/조사참고출처/지도부연안내제거,메뉴·사진·지도유지. 운영원본·출처데이터삭제없음. 새AI요약은식당소개만생성지시. HTML/main155CSS/production/Gemini수정. 테스트·배포남음.

PC155 구현/테스트: 전체Go/race/브라우저·모바일/사진확대·출처원본보존/양OSbuild·vet통과. 작성미리보기도사진위·반복참조숨김(155JS). PhotoSource/Sources/본문원문은삭제안함. 최종로그/가상PNG저장뒤패키징/소스일치/공개확인남음.

PC155 배포전검증: 소스fce36dd,전체Go84.539/race20.158/최종관련4.344/UI19.894/양OSvet·build통과. sourceZIP전체SHA·Windows재빌드byte-identical/ERP조회helper/APK1.0.11동일. 사진메뉴위/본문·미리보기참조안내숨김/원본보존확인. 다음공개155updater·ZIP/SHA·head API/immutablemanifest검증.

## PC155 공개검증완료
배포1906db4. 공개Windows/전체소스ZIP full다운로드·SHA·압축·EXE·소스재빌드일치. updater head API/커밋고정155manifest확인. 일반branch cache 관측1.4.155. 상세PUBLIC-PC-v1.4.155.json. 두브랜치 work-pc-v1.4.155/recovery-v2.39.1에전체소스·복구메모저장. 기존PC업데이트확인으로155적용,기존게시글도새로고침시사진위/참조숨김자동반영(재조사·다시게시불필요).
저장원본본문·Source/PhotoSource·사진·댓글·좋아요/일반토크·운영자료·계정·권한·ERP조회전용/APK1.0.11유지. 가상사진으로검증. 기존154실Naver크롤링/OCR현장성공·143검사완료시각운영원인미확정유지.

## PC156 블로그형 글·사진 업그레이드 진행
기준a3d7eba work-pc-v1.4.156. 새블로그studio주제/선택식당자료입력→Gemini JSON기획(title/intro/4headings/각4검색어/closing/tips/8tags)→JSON본문(각3문장이상/IMG_1~4각1)→실이미지수집. 실제방문주장·미확인가격시간금지. 이미지는기존Hub보호키재사용,명시NAVER_CLIENT_ID/SECRET환경변수쌍은새Blog검색에한해DevelopersOpenAPI주소/헤더사용(기존ERP/음식검색Hub미변경). 실제다운로드400px검증·실패/중복다음후보·4개병렬45초/없으면안내·기존사진유지. 이미지기존보호photos저장/새State.FoodBlogDrafts참조/rollback정리. 원본문장불변사진만갱신/멀티MIMEHTML복사(사진data URI/inline style)/게시전확인.
모듈nearby_food_blog*.go, extras/food-blog.html+156CSS/JS,nearby156JSbridge/main/model/community갱신. 전체소스중간저장,정식155유지. 다음:단위/권한·CSRF·키보호/반경·모든기존기능/사진기준/원본문장불변/clipboardHTML/모바일320~430/실화면캡처/Go·race·vet·Windows·source재빌드/공개검증. 실제API/외부Naver편집기붙여넣기는현장미확인.

PC156 중간검증: 새두단계/마커·8태그·4검색어/400px실측·원본실패대체·키provider/초안재시작복구·대표권한·CSRF·게시전확인·사진만변경무AI·무횟수차감단위통과. 실제Chromium HTML/이미지dataURI복사·320/390/430양테마통과중선택식당연결에서브라우저multipart CRLF발견,notes를LF정규화수정. 사진SHA도초안보존하여다른URL의같은이미지중복제거. 현재실API미호출,가상서비스/합성사진만사용. 남음:최종브라우저/전체·race·vet/Windows·패키지·공개검증.

PC156 최종소스검증: 전체Go72.330초, 관련race21.285초, 기존식당UI23.451초, 새블로그UI11.327초 통과. 양OSvet무오류/WindowsGUI빌드완료. 실제Chromium HTML클립보드사진4장·캡션·인용·inline서식검증,모바일320/390/430밝음·다크와기존식당조사/사진메뉴순서유지. 공개캡처가상자료·합성그림이며실API비호출. 실제Naver/Gemini키·모델지원/외부블로그편집기붙여넣기는현장미확인. source체크포인트후immutableZIP·Windows소스재빌드·공개updater/download검증대기.

PC156 배포전검증완료: 소스8847fb8 기준immutable Windows/source ZIP 생성, 전체소스SHA검증 및 WindowsGUI 재빌드실행파일byte-identical(64bf4299f81b...). ERP조회helper재빌드동일/APK1.0.11동일. 테스트전체Go/race/양OSvet/기존UI·새블로그UI·실Chromium클립보드통과. 다음공개branch/커밋고정updater·ZIPfull다운로드·SHA/EXE/이미지확인. 실제외부API/네이버편집기붙여넣기미검증유지.

## PC156 공개검증완료
배포0df1a6c. 공개Windows/전체소스ZIPfull다운로드·SHA/압축·실행파일검증,source재빌드byte-identical. 일반branch/query/커밋고정updater전부1.4.156확인,headAPI확인. 공개실화면PNG4개일치. PUBLIC-PC-v1.4.156.json참고. 기존PC업데이트확인으로156적용,블로그화면상단새studio에서주제입력후생성/사진만갱신/서식복사/확인게시. 전체소스·리커버리두브랜치저장. 실제API비호출/외부네이버편집기붙여넣기·실키모델성공현장미확인. 기존계정권한/운영자료/ERP조회전용/APK1.0.11동일. 기존143검사완료시각운영증거미확정유지.

## PC157 출하기록 사급품 다크 표 수정 진행
기준b08768e,work-pc-v1.4.157. 공통web/style.css의tr:nth-child(even) td=#fafcff가사급품표에남아다크글자와대비소실. 원본web57개불변,새shipment-materials-v1.4.157.css를출하관련화면에연결하고표thead/odd/even셀의배경·글자·테두리를테마변수로함께지정. 수동light/dark시스템우선순위유지. 자료/계정/ERP/사진/엑셀/APK변경없음. 남음:실서버Chromium작업자·관리자/PC·모바일/시스템·수동테마대비/스크린샷,관련테스트/Windowsbuild/sourceZIP재빌드/공개다운로드검증.

PC157 범위확대중간: 사급품16조합통과. 37주요GET페이지양테마스캔으로legacy편집패널·h1·legend·설계담당자추가폼·관리자설정링크·알림표짝수행·검사자보완표·매뉴얼표제목·시장설정JS고정글자색·꾸미기보조안내확인/수정. 그래디언트배경은자동색계산제외하고화면수동확인대상으로분리. 가공전용화면본문링크도별도theme CSS. 주요37화면모바일·PC양테마확대검증중. 운영GET403/POST전용import404는검증누락으로명시/대체템플릿검증검토. 정식156유지. 새전체테스트/Windows최종재빌드·릴리스대기.

PC157 상태: 주요37화면×390/1100×밝음/다크148경우점검. 실제가동수주카드·보관수주·비고/완료수정포함. 운영전용저장위치/가공import는기존템플릿+가상자료로만검증. 일부템플릿fixture필수Groups누락을고쳐재확인했고진행수주삭제버튼/가공import링크색도보완. 실제운영자료/버튼저장·삭제조작없음. 전체Go136.056/race45.329통과,양OSvet무오류. 마지막CSS후최종Windows빌드/브라우저대비재검증중.
새사용자질문분할출하프로세스는별도제안: 엑셀원본유지·관리자가프로그램에서차수/수량/날짜등록·작업자사진임시첨부/차수별검사·해당차수만보관·잔량유지.6단계AI목업제공,아직미구현/미배포. audit/PARTIAL-SHIPPING-PROPOSAL.md참고.

## 분할출하 제안 최신 수정 · 이전6단계목업폐기
사용자가6단계가복잡하다고수정요청. 최신방향: 작업자기존출하검사신청 → 관리자기존검사확인에서이번출하수량(예2대)입력후검사완료 → 작업자기존사진업로드. 별도분할출하등록버튼/폼/차수수동등록없음. 차수자동생성,검사한출하분만사진/보관,잔여3대진행유지. 엑셀원본수정불필요. 이설계도아직미구현/미배포. 기존6화면AI목업은최신승인설계가아니므로재사용하지않을것.

PC157 최종검증: 전체Go136.056초/관련shipping+market race45.329초/양OSvet무오류. 최종실서버Chromium37화면×390/1100×light/dark=148케이스HTTP200및심각한불일치대비검출0(33.178초). 그래디언트는수동실화면확인. 저장위치·가공import는기존템플릿가상route(실운영접근제한유지). 사급품16role/system/manual조합4.5대비이상통과. 진짜운영기록/키사용없고가상상태변경없음검증. 수정된완료기록/비고수정·관리자·작업자실화면캡처보관. 수주/검사/출하/사진/Excel/계정/ERP조회/APK보존. 최종WindowsGUI빌드완료,immutable ZIP/source재빌드·공개다운로드검증대기.

PC157 배포전최종: 최종source626d59b로Windows/전체소스ZIP생성,전체SHA검증및Windows실행파일재빌드일치. APK1.0.11/ERP조회helper동일. 공개updater/다운로드확인대기. 분할출하는아직미구현.

## PC157 공개검증완료
배포dc7b999. 공개Windows/전체소스ZIPfull다운로드·SHA·압축/EXE확인,소스Windows재빌드byte-identical. APK1.0.11동일. 일반/query/커밋고정updater1.4.157/headAPI확인. 실화면PNG4개공개일치. PUBLIC-PC-v1.4.157.json상세. 기존PC업데이트확인으로157적용. 출하사급품표·기록수정·주요설정/폼/표다크대비종합수정. 37주요화면×2뷰포트×2테마148검증/사급품16조합,운영자료변경없음. 사용자임의꾸미기/모든숨은상태완전검증아님. 전체소스/복구work-pc-v1.4.157+recovery-v2.39.1저장.

## 사진등록 제안 최신 방향 · 아직 미구현
사용자가수량입력이꼭필요한지질문해최소변경대안설명: 검사완료전에도같은수주에관리자가사진먼저추가가능하게하고,나중에출하완료후작업자가추가한사진과동일수주의출하기록한곳에누적. 관리자2장+작업자3장=5장,기존사진유지/추가. 사진등록만으로검사완료/수주종료하지않음. 수량·잔량집계가필요할때만별도수량정보가필요함. 최신질문은이동일수주사진합침동작확인. 아직이기능은개발/배포하지않았고157은다크수정뿐임. 기존3단계수량입력안도아직승인된구현아님. 사진사전등록으로범위축소방향이며사용자추가요청을반영할것. 기존누가/언제업로드추적구조검토필요. 이전6단계이미지는폐기된방향.

## PC158 사전 출하사진 구현 진행
사용자승인: 관리자수주카드검사버튼옆출하사진추가. 완료전관리자사진과완료후작업자사진을동일수주출하기록에누적,수량/차수추가기능없음,업로드사람기록없음. State.ShippingPhotoDrafts(사진/중복방지키/ProjectID만)로암호화보관,검사승인capture에서원자적으로스냅샷Photos에이동. 관리자추가가검사/수주상태를바꾸지않고기존pending/archived기록에는append. 작업자초기사진저장은기존사진append,기존사진만있으면확인보관도가능. 승인취소pending사진은draft로되돌려유실방지. draft도prune참조에포함. 관리자production권한/CSRF/사진revision/업로드중복키/최대30장유지. 기존Excel분할차수는기존pending기록우선,없으면다음승인으로보관. 아직테스트/배포전,정식157유지.
수정 shipping_early_photos.go/model/main/community/mobile_design/shipping_records/cancel,새earlyHTML158CSS/JS,기존사진JS158. 다음durable상태복구/중복/취소/저장실패/권한/병합/30장/사진만보관/실서버모바일테마/관리자카드·캘린더검증→Windows/sourceZIP재빌드→공개배포. ERP조회전용/운영기록권한/APK불변.

PC158 검증: 단위0.898초(관리자2+작업자3=동일기록5장/재시작복구/검사불변/중복·CSRF·production권한/최대30장/기존사진만보관/취소복구/저장실패cleanup),전체Go93.475초/race44.981초/기존모바일업로드23.117초통과. 최종PC·390모바일양테마브라우저13.047초통과,관리자루트카드/캘린더진입및검사버튼과사진버튼같은행확인/worker최종5장(기존사진만확인2장포함)/사진blob미리보기/누가올렸는지표시없음. 새사진URL은관리자전용,승인후기존worker사진URL로연결. 원본57webassets불변. 테스트자료/가상사진만촬영. 남음최종Windows빌드/소스ZIP재빌드/공개updater/download검증.

PC158 배포전검증완료: source8c9f9d0의immutable Windows/source ZIP생성,전체소스SHA확인/WindowsGUI소스재빌드실행파일byte-identical. ERP조회helper재빌드동일/APK1.0.11동일. 기존web57hash유지. 공개branch최신157/d645de2확인,정식158승격후공개full다운로드/updater검증예정.

## PC158 공개 배포·검증 완료
배포f2ae180. 공개Windows/전체소스ZIPfull다운로드·SHA/압축/실행파일검증,source재빌드byte-identical. 일반/query/커밋고정updater1.4.158/headAPI일치. 공개실화면PNG4개일치. APK1.0.11/ERP조회helper/원본web57파일동일. work-pc-v1.4.158+recovery-v2.39.1에전체소스·복구메모저장,기존PC업데이트확인으로158설치.
최신사용자승인기능은관리자카드·달력검사옆출하사진추가→검사전저장→승인후같은출하기록으로연결→작업자사진누적(관리자2+작업자3=한기록5장). 검사상태는사진등록으로변경안함. 사진Uploader/Actor/업로드사람기록없음. 수량입력·새분할차수절차없음. 승인취소시사진보존,사진만이미있으면기존사진확인/완료가능. 실제회사PC/실기기파일제공자현장확인은미실시,Chromium모바일+WebView시뮬레이션/Windowscrossbuild/source일치검증. 이전3/6단계부분출하이미지는적용된기능아님.

## PC159 식당명 기반 네이버 자료→Gemini 블로그 개편 진행
기준3ae3595/work-pc-v1.4.159. 사용자요청: 기존env NAVER_CLIENT_ID/SECRET OpenAPI 지역5·후기10·이미지15병렬→500px실다운로드5선별→Gemini JSON1회(매장정보·후기·사진제목전달). ENV우선OpenAPI주소/X-Naver헤더,없는경우기존저장HUB키/주소NCP헤더유지(재입력없음). 후기없음/식당불일치면생성중단;사진실패는기존사진/안내보존. 수집자료없는가격시간/체험날조금지. 신schemaVersion2 Restaurant/Media5추가,legacy4사진/8태그초안·게시글호환유지. App메모리run/CSRF hash progress서버3단계실상태(키/원문무로그),부정한late응답권한·settings·draft검증유지. 기존실행/키보호/월횟수·검토후게시/취소정리·사진암호화보존. posted/preview5사진·정보카드/리치복사·no-referrer/JSonerror숨김(CSPinline금지유지).
변경 nearby_food_restaurant_{naver,blog,images}.go,blogHTTP/schema/main/model,food-blog159JS/CSS/이미지에러JS/template/nearbyhtml. 남음:compile/상세단위(API병렬·헤더·일치·사진폭/실패중복·JSON/근거·진행상태권한·저장rollback)/실브라우저/전체Go·race·vet/Windows·소스재빌드·공개배포. 실제API키미사용/실API현장성공미검증. 정식158유지.

PC159 중간검증: 실제3API병렬장벽·OpenAPI주소/header/query/display검증,동명후보중제목/지역일치선택,HTML제거,후기10개/이미지15개파싱. 실제500px/로고·광고·중복sha/실패원본thumbnail/없는사진기존보존테스트통과. Gemini1JSON/LOW/16384·자료10후기/5제목전달·없는가격/불완본문/마커/태그거부. 실제Chromium progress1→2→3,기본정보카드·5사진·10태그·500px·리치clipboard·게시·사진만교체(본문/횟수/AI불변),320/390/430양테마·이미지onerror/no-referrer·legacy8태그글호환통과(12.321초). UI구식주변조사/메뉴도구는보존하되접어서새식당명생성기만주요동선. 최신HTTP저장실패/설정변경/재시작/사진갱신추가검증중. 실제키/네이버/Gemini호출없음. 남음최종브라우저·전체/race/vet/Windows/source일치·공개검증.

PC159 최종검증: 전체Go72.211초/관련Food+Restaurant race23.116초/상세단위1.256초/최종브라우저12.504초/양OSvet무오류. PC·320/390/430밝음·다크·보호사진500px5장/정보카드/본문3~4section·10tags/실진행단계/리치복사5dataURI/검토게시/본문불변사진만교체/레거시4사진8태그호환/운영상태불변검증. 기존도구접힘으로월횟수표시가숨는문제를새주요화면횟수표시로해결(양쪽카운터동기화). 최종WindowsGUI빌드완료. 다음:현재소스커밋기준immutable ZIP/source재빌드·공개업데이트full다운로드검증. 실제키/Naver/Gemini/외부블로그편집기성공은현장미확인. 공개사진은합성색상PNG/가상식당데이터.

PC159 배포전검증완료: source8d88abf기준Windows/전체소스ZIP생성,전체SHA·sourceWindows재빌드실행파일byte-identical. ERP조회helper동일/APK1.0.11동일/기존web57동일. 공개branch158/3ae3595확인. 다음159승격후공개updater·소스/Windows전체다운로드·SHA/EXE검증. 실키API성공현장미확인유지.

## PC159 공개 배포·검증 완료
배포9e6ec8c. 공개Windows/전체소스ZIPfull다운로드·SHA/압축/EXE·소스재빌드일치. 일반/query/커밋고정updater1.4.159/headAPI일치. 공개가상화면PNG3개일치. 상세PUBLIC-PC-v1.4.159.json. work-pc-v1.4.159+recovery-v2.39.1에전체소스/복구메모저장. 기존PC업데이트확인으로159설치.
최신기능: 식당이름→Naver local5/blog10/image15병렬·실선별500px5사진→Gemini JSON1회(실제매장·후기/사진제목전달)→매장정보/3~4소제목각4문장/5IMG·캡션/10tags/총평추천. 실서버진행1~3/전체복사/사진재선택(본문·AI횟수유지)/검토게시. 기존env/protectedkey/실행방식/기존글·초안/계정·수주·사진/ERP조회전용/APK1.0.11불변. 원문은후기검색요약최대10이며후기전문·모든메뉴/시간보장아님. 자료없으면지어내지않음,후기0/local불일치실패/사진부족안내. 기존주변도구는접어서유지. 실키Naver/Gemini/회사PC실행/네이버블로그편집기붙여넣기는현장미검증(테스트는가상API·합성사진·실Go/Chromium/Windowscrossbuild).
PC158 출하사전사진누적기능은유지하고새수량입력/분할차수등록은추가안함. 기존143검사시각운영이슈는별도증거미확정유지.

## PC160 플레이스 방문자·업체 사진 우선 수집 진행
기준f559ef6/work-pc-v1.4.160. 실제프로젝트는Go서버이며기존chromedp/설치된Chrome·Edge사용,Python별도서버·pip설치를요구하지않도록동일headless모바일수집확장. 검색IDrestaurant/place추출→home이름·주소대조→visitor/photo최대10후보(방문자pup우선)·프로필/아이콘/지도/200px작은사진제외·knownNaverresize1200→기존500px실다운로드5선별. 3장미만/브라우저·CAPTCHA·다운로드실패시일치하는Naver블로그본문이미지후보→기존API사진대체. 사진단계60초/Place25초/blog15초내,본문·quota/기존정확한사진보존·미사용새파일정리. 이미지프록시새개방대신기존백엔드다운로드/보호로컬URL+no-referrer/onerror유지,PlaceReferer=m.place/블로그=m.blog.
새파일nearby_food_place_photos.go/테스트,restaurant선택/모델Origin옵션/사진새로찾기/Referer/식당JS160연결. 로컬단위1.161초/실Chrome가상DOM3.624초통과(정상8후보/캡차/틀린주소/2장부족),실서비스아님. 실제네이버접속은Cloud네트워크허용목록부재로CONNECT403확인(네이버자체차단이라고판정하지않음). 남음최종UI/전체/race/Windows·source·공개,실식당테스트는필요도메인허용최종승인후진행. 운영자료/계정/키/ERP조회/APK/기존글보존. 100%사진내용·지점일치보장불가.

PC160 구현·로컬검증·Windows빌드완료: 전체Go73.098초/race33.947초/실Chrome가상DOM및단위9.983초/포스팅UI·progress·500px5사진·클립보드·6모바일테마11.540초/양OSvet무오류. 내장collector모바일UA/PlaceID두경로/업체이름·주소대조/visitor우선·중복·소형·프로필제외/블로그fallback/사진새로뽑기에서도이전정확한Place사진보존검증. 임의외부URL프록시는추가하지않고기존저장형proxy를유지,허용된정확Naver이미지호스트만기존환경proxy사용(그외URL의DNS/내부IP차단그대로). 실제사진/캡처는공개GitHub에넣지않는opt-in TestPlacePhoto160Live추가(공개식당1곳,유료API호출없음). 남은필수실제테스트: Cloud정책에*.naver.com/*.pstatic.net허용(package_managers유지)승인후새연결로재검증→해운대밀양순대돼지국밥실DOM·사진실다운로드·실UI표시검증. 승인대기전실서비스성공주장금지/정식159유지.

PC160 사용자 업데이트 요청으로 정식 배포: 기존 전체/race/Chrome UI/Windows 검증 및 source ZIP 재빌드 EXE 동일 통과. 실제 식당 재시도는 Cloud 프록시 net::ERR_TUNNEL_CONNECTION_FAILED로 실패, live_place/render=false 명시. 업체·방문자 우선 수집과 블로그/API fallback 기능을 배포하며 회사 PC 실접근은 미검증. 전체 소스/immutable ZIP/rebuild proof 함께 보존. 공개 다운로드 검증은 후속 PUBLIC-PC-v1.4.160.json 참조.

PC160 공개 검증 완료: release9dda45f, updater HEAD API+커밋고정 manifest, Windows/전체source ZIP 공개 다운로드·SHA/내부EXE·source 재빌드 proof·합성UI캡처 동일 확인. PUBLIC-PC-v1.4.160.json 기록. 실제 Naver 수집/현장 Windows 성공은 미검증(Cloud 프록시 연결 실패).

PC161 작업브랜치 work-pc-v1.4.161: 메뉴판 직접수집/후보최대10분류OCR/본문멀티모달/menu_photos최대2 별도저장및메뉴섹션상단배치. 단위통과,브라우저·전체·Windows검증후배포예정. 실제외부서비스미검증. audit/RECOVERY-V1.4.161.md 참조.

PC161 전체Go/race/Chrome메뉴수집·메뉴2사진상단게시·복사·refresh보존/WindowsGUI 통과. 실제API미호출. 패키징·source재빌드동일·공개검증 진행. audit/RECOVERY-V1.4.161.md 참조.

PC161 정식공개검증완료 release85f1d56: pc-update HEADAPI/커밋고정·Windows/전체소스 ZIP 공개다운로드SHA·내부EXE·재빌드동일증거·합성UI스크린샷 동일 확인. PUBLIC-PC-v1.4.161.json. 기존 PC업데이트확인으로 적용. 실제Naver/Gemini OCR정확도 현장미검증, 자동게시없음.

PC162 work-pc-v1.4.162: 분할출하 전체완료후 상세한번열면 1/2차 검사기록·출하사진 모두표시. 원본자료/개별수정동선보존,읽기전용view투영. 상세복구audit/RECOVERY-V1.4.162.md. 검증진행중/정식161유지.

PC162 검증완료: 전체Go88.462초/race67.019초/Chrome8테마·역할38.383초/양OSvet·WindowsGUI. 완료group전체차수검사·사진기본표시, 목록합산5장, ?lot=1 기존개별수정보존. 사진·검사시각·원본스냅샷은변경없음. immutable source재빌드/공개검증후업데이트노출.

PC162 정식공개검증완료 releasec7adcee: updater HEADAPI+커밋고정manifest/Windows·전체source ZIP전체다운로드SHA·압축/EXE/source재빌드proof/가상화면PNG3종동일확인. PUBLIC-PC-v1.4.162.json. 기존PC업데이트확인으로적용,완료분할수주한번열면모든차수검사와사진자동표시·재등록불필요·?lot=1개별수정유지. 원본기록·계정·ERP조회·APK그대로,회사현장자료미접속.

PC163 work-pc-v1.4.163: 맛집블로그v2에서빠진지도복구. 기존저장Restaurant주소로초안/게시글하단항상펼친Google iframe+외부링크. 재생성/추가키/AI호출없음. 메뉴판·분할출하162유지. 복구audit/RECOVERY-V1.4.163.md,검증진행중.

PC163 전체Go94.772초/race41.698초/Chromium지도/CSP/7사진·메뉴·복사/모바일26.250초·양OSvet·Windows빌드통과. 저장초안/게시글Restaurant로항상펼친지도복구,추가기생성없음·데이터불변. Google지도실서비스는가상응답으로대체검증임을구분. source재빌드/공개검증진행.

PC163 정식공개검증완료 release6582c9e: updaterHEAD API+커밋고정manifest,Windows/전체source ZIP공개다운로드SHA·내부EXE·압축·source재빌드동일proof·지도합성UI PNG3종확인. PUBLIC-PC-v1.4.163.json. 기존PC업데이트확인으로적용. 맛집블로그미리보기/게시글지도복구(기존식당정보있는글재생성없음),API추가키/AI호출없음·메뉴판/분할출하162유지. 실제Google지도서비스미접속·가상응답으로iframe/CSP/주소표시검증구분.

PC164 work-pc-v1.4.164: 관리자사전출하사진경로48MB기본제한누락수정(다른사진경로와244MB일치),PC전송전JPEG1600px자동축소추가. 원본사진/실패시선택보존·재시도압축캐시. 단위/브라우저검증진행. 복구audit/RECOVERY-V1.4.164.md. 정식163유지.

PC164 검증완료 전체Go70.812초/race14.606초/실Chromium업로드24.158초(사진15장4MB씩60MB·1600px사전축소·실패선택보존재시도캐시·깨진사진차단·관리자2+작업자3누적),양OSvet/WindowsGUI통과. 이미작은휴대폰사진은재인코딩하지않음. 소스재빌드/공개검증후배포.

PC164 정식공개검증완료 release65318fb: updaterHEAD API+커밋고정manifest/Windows·전체source ZIP공개다운로드SHA·압축·EXE·source재빌드일치proof·가상사진UI PNG3종검증. PUBLIC-PC-v1.4.164.json. 기존PC업데이트확인적용후사진창재열기. 원인관리자사전사진만전체48MB요청제한/서버수신후축소라그전에차단. PC전송전1600px JPEG자동축소,이미소형폰사진은재압축하지않음·실패원본선택보존.15장60MB가상원본으로저장/재시도통과. 회사실사진미사용,계정·권한·검사·키·ERP조회·APK불변.

PC165 work-pc-v1.4.165: 사용자요청출하사진한도50장. 사전/작업자/보관추가서버·UI·캐시JS165통일. 원본사진·자동축소·권한불변,50허용/51거부경계검증중. audit/RECOVERY-V1.4.165.md. 정식164유지.

PC165 검증완료 전체Go57.843초/race5.247초/Chrome한도50·합산15+35·51거부·PC/모바일34.334초/양OSvet·Windows빌드. 기존30사진에도20추가가능·사진ID/검사상태보존·자동축소유지. source재빌드/공개검증후정식배포.

PC165 정식공개검증완료 released389a43: updaterHEAD API+커밋고정manifest/Windows·전체source ZIP공개다운로드SHA·내부EXE·압축·source재빌드일치proof·가상사진50장UI PNG3종검증. PUBLIC-PC-v1.4.165.json. 기존PC업데이트확인후사진창재열기,관리자사전/작업자/보관추가50장합산·기존30+20가능·51거부·자동축소유지. 사진/검사이력/키/계정/권한/ERP조회/APK보존.

PC166 work-pc-v1.4.166: 진행중분할실물출고완료관리자정리버튼+모든차수사진한gallery통합. 허위차수검사생성/기록삭제없이별도종료audit로그룹완료,원본검사·사진·상태보존. 권한/CSRF/검토revision/확인필수·저장rollback. 실제회사DB미접속,앱수동버튼구현. audit/RECOVERY-V1.4.166.md.

PC166 전체Go71.665초/race18.053초/Chrome12역할테마17.203초/최종경계단위2.353초/양OSvet·Windows빌드통과. 실제출고수동정리별도audit·미신청검사생성없음·원본검사시각/사진보존·중복/실패/재시작/새주기/Excel재조회검증. 통합gallery차수넘어사진넘김·개별상세유지. 실제회사자료미수정,업데이트후관리자버튼에서확인처리. source재빌드·공개검증진행.

PC166 정식공개검증완료 release6f38c8e: updaterHEADAPI+커밋고정manifest/Windows·전체source ZIP공개다운로드SHA·내부EXE·압축·source재빌드일치proof·가상UI PNG3종검증. PUBLIC-PC-v1.4.166.json. 기존PC업데이트확인후출하기록진행중수주→실제출고완료확인checkbox→정리버튼으로관리자가수동완료. 사진전체통합gallery/원본차수검사·사진보존/미신청검사자동생성없음. 실제회사수주를대신변경하지않음. 권한/키/ERP조회/APK불변.

PC167 work-pc-v1.4.167: 분할출하상세본문/엑셀완전수주통합. 반복특이사항·참고사진·공통세팅검사중복제거,실제출하검사는1표에모두보존. 원본수정없고개별관리details유지. 단일수주통합1시트·bulk수주1상세시트. audit/RECOVERY-V1.4.167.md. 검증진행중.

PC167 최종검증 전체Go67.935초/race28.218초/Chrome12역할테마+실export job17.011초/양OSvet·WindowsGUI통과. 수주하나본문/특이사항·참고사진중복제거·진짜검사이력표/개별수정details. split 단일xlsx1시트·6그림/전체수주당1상세시트·다른주기격리·원본불변. 다크표짝수행대비4.5이상. source재빌드일치/공개검증진행.

PC167 정식공개검증완료 release3f6d212: updaterHEAD API+커밋고정manifest/Windows·전체source ZIP공개다운로드SHA·압축·EXE·source재빌드일치proof·가상통합UI PNG3종검증. PUBLIC-PC-v1.4.167.json. 기존PC업데이트확인후출하기록재열기/엑셀다시저장. 통합본문·공통메모/참고사진중복제거·모든실제검사1표·단일분할수주XLSX1시트·bulk수주당상세1시트. 원본검사/사진물리파일/계정/키/ERP조회/APK유지. 실제회사자료미접속.

PC168 work-pc-v1.4.168: 사용자요청가공메뉴ERP설정분리. 별도 /machining-admin/erp-settings + 관리자전체메뉴/권한별팀메뉴 진입. 기존DB설정·작업자료·권한·자동갱신그대로,목록·입고확인유지. audit/RECOVERY-V1.4.168.md. 전체검증·배포진행중/정식167.

PC168 정식공개검증완료 releasec1fbabe: updaterHEAD API+커밋고정manifest/Windows·전체source ZIP공개다운로드SHA·EXE·source재빌드일치·합성UI PNG3종확인. PUBLIC-PC-v1.4.168.json. 기존PC업데이트확인으로적용,관리자전체→ERP 연동 설정. 가공메뉴업무전용,기존연결·조회기간·자동갱신·권한·기록·APK보존,실제ERP미접속. 전체Go75.920초/race25.963초/설정·가공Chrome통과.

PC169 work-pc-v1.4.169 미승인표UI초안저장. 사용자확인: 길이=품번L앞숫자,전체품번유지. 최신요청그림먼저에따라디자인가상미리보기제공/승인대기,정식168유지. audit/RECOVERY-V1.4.169.md에남은구현/검증기재. 아직길이열미구현·미테스트·배포없음.

PC169 사용자이미지승인및구현요청: 길이L앞숫자강조/전체품번유지·개별BASE표/검색/길이정렬/품목별작업열기구현. 원본업무자료그대로. audit/RECOVERY-V1.4.169.md. 검증중정식168.

PC169 최종Go79.694초/race24.457초/Chrome목록8역할테마+기존가공프로세스26.244초/양OSvet·WindowsGUI통과. 길이/원문품번/품목별표/검색/정렬/읽던스크롤유지·부분작업·누락이력확인. source재빌드·공개검증진행.

PC169 정식공개검증완료 releaseff5ea4d: updaterHEAD API+커밋고정manifest/Windows·전체source ZIP공개다운로드SHA·EXE·source재빌드일치·합성UI PNG3종확인. PUBLIC-PC-v1.4.169.json. 기존PC업데이트확인으로적용/웹다시열기. BASE전체표·L앞길이강조/원문품번유지·길이정렬·다중검색·품목별작업열기·기존부분실수량작업/누락이력/ERP설정168유지. 기록·권한·ERP/APK불변. 회사운영데이터미접속.

PC170 work-pc-v1.4.170: PC가공표글씨확대/과도한로봇열여백축소. CSS170과로봇span렌더,다중로봇줄바꿈·모든원문유지. 모바일유지. audit/RECOVERY-V1.4.170.md. 검증진행중정식169.

PC171 work-pc-v1.4.171: 170출시전사용자엑셀형너비조절·각열정렬추가요청을171로통합. pointer/키보드너비·브라우저너비/정렬기억·초기화,품목합치기없음. audit/RECOVERY-V1.4.171.md. Chromium8case통과,전체검증진행정식169.

PC171 정식공개검증완료 release4dddc41: updaterHEADAPI·고정manifest/Windows·전체source ZIP공개다운로드SHA·EXE·source재빌드일치·합성PNG3종확인. PUBLIC-PC-v1.4.171.json. PC업데이트확인후엑셀형열너비드래그/키보드·7열제목정렬·같은값인접/개별JobID보존·브라우저width/sort유지·너비초기화. PC16/24글씨포함,170별도미배포. Go75.904초/최종gridChrome14.582초/기존workflow15.136초/양OSvetWindows통과. backendrace169증거재사용(이번미실행). 원본업무자료·권한·ERP/APK그대로.

PC172 work-pc-v1.4.172: 표오른쪽흰빈공간원인scrollwrapper100%,실제열너비합+2px로축소및드래그동기화. 상태버튼내용폭/검색900px·페이지1480px로정리. audit/RECOVERY-V1.4.172.md. 검증진행중정식171.

PC172 정식공개검증완료 released0feeef: updaterHEADAPI·고정manifest/Windows·전체sourceZIP공개다운로드SHA·내부EXE·source재빌드동일·가상PNG3종확인. PUBLIC-PC-v1.4.172.json. 실제표열너비합+2px로scroll영역오른쪽흰빈공간제거,드래그동기화·상태버튼내용폭·검색900px·main1480px. 회사저장width/sort·기록·권한·ERP/APK유지. Go70.962초/Chrome12case30.710초/양OSvetWindows통과. 기존workflow171/backendrace169증거재사용. PC업데이트후화면재열기.

PC173 work-pc-v1.4.173: 승인모바일3열목록/행누르면바텀요약/작업열기/×scroll유지구현. 전체열보기및모바일정렬,PC표·저장폭그대로. audit/RECOVERY-V1.4.173.md. Chrome12case통과,전체검증진행중정식172.

PC173 정식공개검증완료 releasebae1363: updaterHEADAPI·고정manifest/Windows·전체source ZIP공개다운로드SHA·내부EXE·source재빌드동일·가상모바일목록/상세PNG3종확인. PUBLIC-PC-v1.4.173.json. PC업데이트후휴대폰새로고침: 모바일길이·전체품번·수량3열/행·품번탭바텀요약/×목록위치유지/작업열기기존프로세스/전체열보기·7키정렬. PC표와저장열너비그대로. Go71.199초/Chrome12case22.878초/기존workflow17.342초/양OSvetWindows통과. backendrace169증거재사용,운영자료·권한·ERP/APK유지.

PC174 work-pc-v1.4.174: 승인작업창3색단계카드·명확한시작완료버튼·상단길이품번수량/긴help·빈ERP안내제거. 실입고확인/수량수정/권한·실수량부분작업유지. audit/RECOVERY-V1.4.174.md. 검증진행중정식173.

PC174 정식공개검증완료 releasec6957e6: updaterHEADAPI·고정manifest/Windows·전체sourceZIP공개다운로드SHA·내부EXE/source재빌드동일·가상작업창PNG3종확인. PUBLIC-PC-v1.4.174.json. 승인3색단계패널/큰길이품번수량·단계색시작/초록완료·회색대기/긴help및빈ERP제거·실입고확인시표시. Go68.436초/Chrome12view+실수량부분작업36.663초/양OSvetWindows통과. 수량수정리스너상단이동·기존이력/권한/ERP읽기전용/APK유지. PC업데이트후PC휴대폰화면새로고침. 회사운영자료미접속.

PC175 work-pc-v1.4.175 진행: 승인완료알림전체색·실발주메타/테스트품번/사용자선택조립·가공테스트수신자별도/관리자공정수정취소(원본audit·후속/입고차단·notice철회). 상세 audit/RECOVERY-V1.4.175.md. 전체Go/race·단위·주요Chrome통과,최종기존UI회귀·Windows/source/공개검증남음정식174.

PC175 최종전체Go82.947초/race29.889초/관리Chrome5.150초/가공12뷰41.929초/팀알림·추가단위6.331초/양OSvetWindowsGUI통과. 테스트수신자조립·가공분리/미선택대표미수신·normal원본불변,공정정정취소audit/후속입고보호·notice철회/재생성. NativeWindows필드레이아웃cross-build확인(현장미실행),source재빌드·공개검증진행.

PC175 정식공개검증완료 releaseaebb3bb: updaterHEADAPI·고정manifest/Windows·전체sourceZIP공개다운로드SHA·내부EXE/source재빌드동일·가상설정/알림/정정PNG4종확인. PUBLIC-PC-v1.4.175.json. 승인알림전체색·실발주메타+owner테스트품번lab/조립·가공테스트수신자독립선택저장·미선택대표미수신(실제업무수신설정불변)+공정최근run관리자수정취소원본audit/후속·입고·revision보호/철회및정정알림. 전체Go82.947초/race29.889초/관리Chrome5.150초/가공회귀41.929초/팀알림·추가단위6.331초/양OSvetWindows/source재빌드통과. 실제Windows창runtime미검증(교차빌드),회사운영자료미접속. 기존PC업데이트→브라우저새로고침→가공팀테스트품번만들기에서수신자선택후테스트.

PC176 work-pc-v1.4.176: 대표사진가공보고서(exact#B/그외,보호사진별도등록) 및 최신긴급성능요청 통합. 변경없는원본쓰기생략/복구유지·자동검사XLSX비동기최신revision·가공저장응답으로해당job즉시갱신/전체재요청생략·버튼처리중표시. 관련race16.929초통과,전체검증중/정식175유지. 실제회사성능/첨부사진등록미확인. audit/RECOVERY-V1.4.176.md.

PC176 최종전체Go53.697초/관련race39.256초+보고서race4.781초/가공Chrome50.392초/관리·팀15.385초/지연900ms및검사submitter·사진등록7.409초/양OSvet·WindowsGUI·전체source재빌드EXE동일통과. immutable176 ZIP·SHA준비,공개업로더검증진행. 실제회사성능및실물사진등록은미확인.

PC176 정식공개검증완료 release675ab0f: updaterHEADAPI·고정manifest·공개Windows/source ZIP SHA·내부EXE/source재빌드동일·합성저장중/검사/보고서PNG확인. PUBLIC-PC-v1.4.176.json. PC업데이트확인176후PC·휴대폰새로고침. 자동검사엑셀저장후worker분리/최신revision·가공저장job즉시갱신/추가전체조회생략·변경없는보조파일쓰기생략(검증/복구유지)·처리중표시. 대표사진보고서 exact#B흑색/그외일반,ERP설정→가공보고서참고사진에서owner가최초등록(실제첨부파일환경없음/공개사진없음). 회사현장지연미측정,운영자료권한ERP읽기전용APK유지.

PC177 work-pc-v1.4.177: 사용자요청작업자작업날짜만표시/관리자날짜시간유지. 실제177JS,시작·전량/부분완료날짜/ERP반영날짜역할별표시. 원본시각/업무/권한176성능불변. 검증중정식176. audit/RECOVERY-V1.4.177.md.

PC177 최종전체Go63.948초/Chrome20.764초/양OSvet·WindowsGUI·source재빌드일치통과. UI표시만수정/backendrace176증거유지. 원본시각·176성능·권한·ERP읽기전용·APK불변. immutable177/source준비,공개검증진행.

PC177 정식공개검증완료 release17442d5: updaterHEAD고정manifest/공개Windows·source ZIP SHA/EXE재빌드동일·합성날짜/관리시간PNG확인. PUBLIC-PC-v1.4.177.json. 작업자시작·부분/전량완료날짜만/관리자날짜시간그대로,서울기준날짜변환통과. Go63.948초/Chrome20.764초/양OSvetWindows/source동일. 기존PC업데이트177후PC·휴대폰새로고침. 원본시각·기록·176성능·ERP읽기전용·계정·APK그대로.

PC178 work-pc-v1.4.178: 발주/납기대응열린표·날짜순/목록납기열·납기순(earliest/unknownlast)/모바일품번아래납기·기존8열너비마이그레이션. 자료/업무/권한보존. 검증중정식177. audit/RECOVERY-V1.4.178.md.

PC178 최종Go74.352초/Chrome67.850초12role-theme-view+workflow/양OSvetWindowsGUI·전체source재빌드EXE동일통과. 납기earliest순/unknownlast·복수납기PO대응·모바일3열납기·8열너비migration검증,원본업무자료변경없음. backendrace176재사용(UI만변경). 정식ZIP/source/업데이터준비,공개검증남음.

PC178 정식공개검증완료 releaseefe52ed: updaterHEAD고정manifest·공개Windows/sourceZIP SHA·EXE재빌드동일·합성목록납기/발주대응PNG확인. PUBLIC-PC-v1.4.178.json. 열린발주번호/납기표·복수납기날짜순/중복제거·수량다음납기열/earliest기준납기오름내림·미등록마지막·모바일품번아래납기+sort·8→9열저장폭이전. Go74.352초/Chrome67.850초/양OSvetWindows/source통과. 원본업무시각177표시권한176성능ERP/APK그대로. 기존PC업데이트178후PC휴대폰새로고침.

PC179 work-pc-v1.4.179: Windows팝업확인이저장없이open/safeNext team-menu누락인원인확인. 명시버튼비동기읽음저장→badge갱신/이동없음·실패재시도·수신자별/기록보존,body기존안내경로복구/닫기미읽음유지. 검증중정식178. audit/RECOVERY-V1.4.179.md.

PC179 최종Go69.401초/관련race57.822초/팀관리·handoff실제Chrome12.079초/독립handoff4.525초/양OSvet·WindowsGUI·전체source재빌드동일통과. native확인별도비동기저장/owner읽음및badge갱신/실패재시도·중복방지·기록수신자격리, safeNext team-menu/machining-admin복구. Windows실창마우스runtime미실행(교차빌드+공통처리·브라우저검증). immutable179/source준비공개검증남음.

PC179 정식공개검증완료 release6e7f790: updaterHEAD고정manifest·공개Windows/source ZIP SHA·EXE소스재빌드동일·합성handoff/확인후0/팀알림PNG확인. PUBLIC-PC-v1.4.179.json. 원인native버튼미저장+safeNext경로누락수정. 명시확인비동기owner읽음·badge갱신/브라우저이동없음,×/시간닫기읽음아님,실패재시도·수신자격리·기록원문보존. Go69.401초/race57.822초/Chrome12.079초/WindowsGUI·source동일. 실제Windows팝업마우스runtime미실행(현장업데이트후확인). 기존PC업데이트179·웹/휴대폰새로고침. ERP/계정/APK불변.

PC180 work-pc-v1.4.180: 바로테스트하기→지정가공테스트수신자2차전량완료알림직접전송,품번생성/단계UI제거(기존자료보존),설정/조립분리·수신자없음안내/실제작업수량불변. 검증중정식179. audit/RECOVERY-V1.4.180.md.

PC180 최종Go55.683초/race8.539초/실제Chrome6.603초/양OSvetWindowsGUI·전체source재빌드동일통과. 원클릭직접Test가공2차8/8알림·수신자없음명확409/선택수신자만(대표fallback없음)·확인0/반복새알림·조립분리·기존50테스트품목/운영원문보존·재시작/실패재시도/CSRF검증. 실제현장외부Push/Windows마우스미실행. immutable180/source준비공개검증남음.

PC180 정식공개검증완료 release6583123: updaterHEAD고정manifest·공개Windows/source ZIP SHA·EXE소스재빌드동일·합성원클릭/전량2차알림/확인0 PNG확인. PUBLIC-PC-v1.4.180.json. 기존PC업데이트180→가공알림테스트→바로테스트하기. 기존가공테스트수신자유지/미선택명확안내·설정접힘/조립분리·품번및공정입력UI제거·운영수량/작업/ERP변경없음·옛테스트자료보존. Go55.683초/race8.539초/Chrome6.603초/양OSvetWindows/source일치. 실제회사푸시·Windows마우스runtime미접속.

PC181 work-pc-v1.4.181: 사진Windows응답없음;UI refresh가확인저장과동일App.mu대기한179누락수정. bounded배경스냅샷→UI캐시적용·Speech메타캐시·handoff배경화/O(E*P)프로젝트검색map화. 저장완료전숫자변경없음. 검증중정식180. audit/RECOVERY-V1.4.181.md.

PC181 최종잠금재현0.327초/Go56.458초/race8.376초/Chrome4.578초/양OSvet·WindowsGUI·전체source재빌드동일통과. 주기UI와enqueue가App.mu를기다리던경로를bounded배경sampler/cache로분리,확인성공직후cachedbadge갱신/오래된샘플로숫자복귀차단. 저장barrier중500요청비차단/단일worker·실패미확인/다른검사보존. 실제Windows실창·회사디스크대기미측정. immutable181/source준비공개검증남음.

PC181 정식공개검증완료 released63e04b: updaterHEAD고정manifest/공개Windows/source ZIP SHA·EXE소스재빌드동일·합성quickUI PNG확인. PUBLIC-PC-v1.4.181.json. 원인가능UI App.mu대기경로확인→bounded배경sampler/cache/음성메타캐시·handoff배경화·확인후stale샘플숫자복귀차단/O(E*P)map화. 잠금중500UI요청비차단/단일worker·실패unread·검사보존검증. Go56.458초/race8.376초/Chrome4.578초/WindowsGUI/source동일. 실제회사Windows응답없음해소·디스크속도미측정(실창마우스미실행),업데이트181후현장확인필요. 현재응답없음은응답대기선택→복귀후PC업데이트확인. 자료권한ERP/APK보존.

PC182 work-pc-v1.4.182: 저장중계속사진;ack전체State저장제거→작은보호receipt atomic저장/ReadBy메모리반영·재시작overlay·checkpoint generation연결/복원분리·native3초대기한도/타이머결과fallback/시간로그. UI181유지·업무원문파일불변. 검증중정식181. audit/RECOVERY-V1.4.182.md.

PC182 최종Go67.965초/race14.203초/Chrome17.607초/단위속도3.961초/양OSvet·WindowsGUI·전체source재빌드동일통과. ACK는작은보호receipt atomic파일만→ReadBy메모리;원본업무6파일byte불변·재시작overlay·portable/stream백업복원·Namespace/noticeID재사용분리·실패unread/재시도·3초App잠금대기한도·timer결과fallback검증. Namespace는일반checkpoint안바꾸고복원/명시unreadreset만갱신. Linux합성1200job full34.231ms→compact0.757ms(현장Windows측정아님). 실제WindowsGUI마우스/회사디스크대기미측정. immutable182/source/updater준비공개검증남음.

PC182 정식공개검증완료 releasec82ea73: updaterHEAD고정manifest·공개Windows/source ZIP SHA·EXE재빌드동일·합성확인0/테스트알림PNG확인. PUBLIC-PC-v1.4.182.json. 확인전체State원본파일저장제거→DPAPI작은receipt atomic저장후ReadBy갱신. Namespace/notice fingerprint로복원분리·일반checkpoint stable,두형식백업/재시작·실패보존·3초잠금대기·timer결과수신fallback통과. Go67.965초/race14.203초/Chrome17.607초/양OSvetWindows/source일치. Linux1200job34.231ms→0.757ms(회사Windows아님),실제회사디스크/마우스응답시간미측정. 기존PC업데이트확인182후가공알림바로테스트하기로현장확인. 수주/작업원문·계정권한·ERP읽기전용·APK불변.
PC183 작업 브랜치: 관리자 휴대폰 검사완료/자동읽음 저장의 무관한 참고사진 접근 및 중복 읽음 저장 제거. 검증·배포 추적은 audit/RECOVERY-V1.4.183.md.
PC183 정식 배포 fe94af4. 원본/배포 소스 재빌드 일치, Windows/source ZIP 공개 다운로드 검증. 검사자·완료시각·관련 출하사진 보관 및 재시작 검증. 실기기 속도 미측정. 회사 PC 업데이트 확인에서 1.4.183 적용. audit/PUBLIC-PC-v1.4.183.json.
PC184 작업 브랜치: PC/모바일 작업 화면 상단 로그인, 기존 구매·가공·관리자 권한 사용. 검증은 audit/RECOVERY-V1.4.184.md.
PC184 정식 배포 3acfa86. PC·모바일 우측 상단 로그인과 조립 공용 수주, 기존 계정별 접근 검증. Go 전체·race·모바일 Chromium·양 OS vet·Windows/source 재빌드 일치 및 공개 업데이트/다운로드 확인. 가상 자료 검증, 회사 기기는 미실행. audit/PUBLIC-PC-v1.4.184.json.
PC185 작업 브랜치: 가공 3공정 작업 저장에서 무관한 참고사진 접근 생략, 상세 우선 갱신. audit/RECOVERY-V1.4.185.md.
PC185 정식 배포 35ab375. 무관한 참고사진 읽기 생략·저장된 상세 즉시 갱신·목록 닫을 때 갱신. 전체·race·Chromium 3공정·재시작·양 OS vet·Windows/source 재빌드 일치와 공개 다운로드 검증. 회사 기기 응답 시간 미측정. audit/PUBLIC-PC-v1.4.185.json.
PC186 작업 브랜치: 정상 재시작 동일 주소 브라우저 로그인 이어가기. 외부 임시 주소 변경·최초 전환 한계. audit/RECOVERY-V1.4.186.md.
PC186 정식 배포 16bab8e. 정상 재시작 시 동일 주소 로그인 이어가기. 첫 버전 전환과 임시 주소 변경 시 재로그인 필요. 전체·race·실서버 Chromium 재시작·양 OS vet·Windows/source 재빌드·공개 다운로드 검증. 회사 기기 미시험. audit/PUBLIC-PC-v1.4.186.json.
PC187 작업 브랜치: 가공 A4 보고서 사진 칸 채우기, 큰 글자와 표, 상단 2차 누적 및 엑셀 정정내역 제외. audit/RECOVERY-V1.4.187.md.
PC187 정식 배포 38593e4. 상단 2차누적·엑셀 정정취소 이력 제외/분할 완료 행 보존/사진 칸 채움·A4 가로. 실제 XLSX A4 1쪽 렌더, 전체 Go·race·vet·소스 재빌드와 공개 업데이트 검증. audit/PUBLIC-PC-v1.4.187.json.
PC188 작업 브랜치: PC 브라우저 터널 이동 후 원래 계정·권한·만료를 일회용 복원. audit/RECOVERY-V1.4.188.md.
PC188 정식 배포 1667b0e. 가상 HTTPS 1016 이후 고정 QR PC 세션 연결 및 잘못된 서명·재사용 방어, A4 보고서 생성·확인란 삭제와 연붉은 2차 완료 행, 입고 후 완료 수량 정정·확인 이력 보존. 회사 기기 미검증. audit/PUBLIC-PC-v1.4.188.json.
PC189 작업 브랜치: 가공 알림 웹 확인 진행/재시도/개수 즉시 반영, 서버 대기 한도, Windows 클릭과 표시 위치 통일. audit/RECOVERY-V1.4.189.md.
PC189 정식 배포 50d2cc7. 웹 확인 진행/재시도·저장 응답 개수 갱신, 3초 잠금 대기, Windows 클릭 좌표 일치. 전체·race·Chromium·Windows/source 일치·공개 다운로드 검증, 실기기 미실행. audit/PUBLIC-PC-v1.4.189.json.
PC190 작업 브랜치: 입고 후 최근 작업 취소·별도 취소 이력 생략. 전체 취소 범위 사용자 선택 대기. audit/RECOVERY-V1.4.190.md.
PC190 전체 취소 범위 승인: 선택한 작업 한 건의 절단·가공1차·가공2차와 알파 입고 확인. 다른 수주/ERP에는 반영하지 않음.
PC190 정식 배포 9b716a6. 선택한 작업 절단·1차·2차와 알파 입고 전부 또는 개별 취소, 취소 이력 신규 생성 생략. Chromium·재시작·같은 품번 다른 수주 격리·Go/race/vet·Windows/source 일치·공개 검증. audit/PUBLIC-PC-v1.4.190.json.

PC191 작업 브랜치: 가공 PC 목록 가로 맞춤, Windows 2차 알림 독립 읽음 저장 및 확인 후 가공 관리 이동, XLSX 상단 중복 상태 제거·로봇품번 및 사진 안내 재배치. 합성 검증 및 현장 미검증 구분은 audit/RECOVERY-V1.4.191.md.
PC191 정식 배포 35e15b0. PC 가공 목록 가로 맞춤, 2차 알림 확인 후 자동 이동 및 독립 읽음 저장, 작업 완료 XLSX 레이아웃 수정. 전체 Go·race·Chromium·양 OS vet·Windows 교차 빌드·소스 재빌드 일치와 공개 다운로드 검증. 회사 Windows 팝업과 Excel 출력은 미실행. audit/PUBLIC-PC-v1.4.191.json.

PC192 작업 브랜치: 가공 완료 보고서의 ‘로봇 품번’·‘베이스 품번’ 표기 및 공정별 작업 기록 열 제목 8개 가운데 정렬. audit/RECOVERY-V1.4.192.md.
PC192 정식 배포 a57e598. 품번 표기와 공정표 열 제목 가운데 정렬을 생성 XLSX에서 확인. 전체 Go, 관련 race, 양 OS vet, Windows 교차 빌드, 소스 재빌드 일치 및 공개 다운로드 검증. audit/PUBLIC-PC-v1.4.192.json.

PC193 작업 브랜치: 가공 목록 상태별 행 색상, 2차 완료 붉은색 및 입고 확인 배지, 모바일 상태 글자. audit/RECOVERY-V1.4.193.md.
PC193 정식 배포 a1848e6. 가공 작업 상태별 행 배경과 모바일 상태 글자. Chromium 16개 조합·Go 전체/race·양 OS vet·Windows 교차 빌드·소스 재빌드 일치·공개 다운로드 및 업데이트 확인. audit/PUBLIC-PC-v1.4.193.json.

PC194 작업 브랜치: 가공 화면 상단 ERP 조회 설정 기간 및 대표관리자 설정 바로가기. audit/RECOVERY-V1.4.194.md.
PC194 정식 배포 1b3fdff. 가공 PC·모바일 상단의 조회 설정 기간과 대표관리자 설정 링크, 날짜 변경 후 작업자 갱신 확인. Go 전체·관련 race·양 OS vet·Chromium·Windows/source 빌드 일치·공개 다운로드 검증. 회사 ERP 미접속. audit/PUBLIC-PC-v1.4.194.json.

PC195 작업 브랜치: 가공 목록 입고 확인 필요 문구와 미확인 수량, 가공 완료 알림 확인 시 해당 탭 열기. audit/RECOVERY-V1.4.195.md.
PC195 정식 배포 e96031a. 입고 확인 필요 탭, 미확인 수량, 가공 완료 알림 확인 후 해당 탭 이동. Chromium, Go 전체 및 race, Windows/source 빌드와 공개 다운로드 검증. 회사 Windows 실창 미검증. audit/PUBLIC-PC-v1.4.195.json.

PC196 작업 브랜치: 가공 목록의 수량을 2차 완료/전체로 표시. audit/RECOVERY-V1.4.196.md.
PC196 정식 배포 d6d519c. 가공 목록 2차 완료/전체 수량 표시와 PC195 입고 확인 필요 흐름 포함. Chromium PC·모바일, Go 전체/race, 양 OS vet, Windows/source 빌드 일치 및 공개 다운로드 검증. audit/PUBLIC-PC-v1.4.196.json.

PC197 작업 브랜치: 가공 목록 전체·대기·진행·입고 확인 필요·완료 순서, 전량 가공 및 ERP 입고 확인 후 완료 분류, 제외된 완료 품목 통합. audit/RECOVERY-V1.4.197.md.
PC197 정식 배포 cf29aee. 가공 목록 순서 및 입고 확인 후 완료 분류. ERP 미조회 완료 기록은 완료 탭에 포함. 실제 Chromium 확인 동작, Go 전체/race, 양 OS vet, Windows/source 빌드 및 공개 다운로드 검증. audit/PUBLIC-PC-v1.4.197.json.

PC198 작업 브랜치: 전체 메뉴의 팀 버튼을 관리자 홈으로 이동, 가공 미확인 숫자 배지, 공용 작업자 메뉴 유지. audit/RECOVERY-V1.4.198.md.
PC198 정식 배포 501b138. 관리자 홈 상단 팀 바로가기 및 미확인 가공 숫자 배지. 공용 작업자 메뉴와 계정 권한 유지. Chromium, Go 전체/race, Windows/source 빌드, 공개 업데이트 및 다운로드 검증. audit/PUBLIC-PC-v1.4.198.json.

PC199 작업 브랜치: 권한이 있는 작업자 화면에 가공 관리 링크, 완료 알림 수주·프로젝트 강조, 작업 상세 전체 취소 우측 및 입고 확인 재배치. audit/RECOVERY-V1.4.199.md.
PC199 정식 배포 188b44c. 권한별 작업자 헤더 가공 관리 바로가기, 완료 알림 수주·프로젝트 강조와 작업 상세 조정. Chromium, Go 전체/race, 양 OS vet, Windows/source 빌드 일치 및 공개 다운로드 확인. 회사 Windows 실창 미실행. audit/PUBLIC-PC-v1.4.199.json.

PC200 작업 브랜치: 가공 상세의 입고 확인 표시를 버튼만 남기도록 단순화. 분할 완료 건별 확인 유지. audit/RECOVERY-V1.4.200.md.
PC200 정식 배포 e4a3b88. 상세 입고 확인 버튼만 남기고 분할 완료 확인 유지. Chromium, Go 전체/race, Windows/source 빌드 및 공개 다운로드 확인. audit/PUBLIC-PC-v1.4.200.json.

PC201 작업 브랜치: 가공 관리만 있는 관리자 기본 홈을 작업자 화면으로 연결. 내 업무와 작업자 화면 상호 이동 및 기존 권한 보존. audit/RECOVERY-V1.4.201.md.
PC201 정식 배포 0e8c84e. 가공 관리만 있는 관리자 기본 홈 작업자 화면 연결. 실제 테스트 로그인 및 양방향 이동, Go 전체/race, Windows/source 빌드 일치와 공개 업데이트 확인. audit/PUBLIC-PC-v1.4.201.json.

PC202 작업 브랜치: 가공 관리만 있는 계정의 가공 관리 우측 ‘관리자 화면’을 ‘작업자 화면’ 버튼으로 교체. audit/RECOVERY-V1.4.202.md.
PC202 정식 배포 6c8df8d. 가공 관리만 있는 계정의 작업자 화면 버튼 및 같은 세션 왕복을 검증. 전체 Go/race, Windows/source 빌드 일치, 공개 업데이트 및 다운로드 확인. audit/PUBLIC-PC-v1.4.202.json.

PC203 작업 브랜치: 권한이 있는 관리자 작업자 화면에 가공 브라우저 알림 연결, 오른쪽 하단 표시, 계정별 읽음 유지. audit/RECOVERY-V1.4.203.md.
PC203 정식 배포 fbcbe47. 가공 관리자 작업자 화면 브라우저 알림과 우측 하단 팝업. 합성 계정의 알림·읽음 독립성·입고 확인 화면, Go 전체/race, Windows/source 빌드 및 공개 검증. audit/PUBLIC-PC-v1.4.203.json.

PC204 작업 브랜치: 가공 PC 알림 전용 Windows 트레이 모드, 개인 관리자 일회용 연결, DPAPI 저장, 계정별 미확인 건수 및 입고 화면. audit/RECOVERY-V1.4.204.md.
PC204 정식 배포 cd5bc74. 공개 업데이트와 Windows·복구 소스 다운로드 및 소스 재빌드 일치 검증. 합성 계정 두 건 중 한 건 확인 후 미확인 1건 유지와 계정별 읽음 저장 확인. 회사 Windows 및 실제 터널 전환 미검증. audit/PUBLIC-PC-v1.4.204.json.

PC204 별도 가공 알림 설치 파일. 기존 PC204의 동일 실행 파일을 사용자별 가공 알림 전용으로 설치하고 Windows 로그인 자동 실행을 등록. 설치 파일 두 번 빌드 후 SHA-256 일치, Wine 10.0 설치·첫 실행·재설치 단일 창·제거·연결 데이터 보존 확인. 회사 PC 재부팅 및 실제 계정 연결 미확인. 기존 서버 PC 자동 업데이트와 Windows ZIP은 PC204 그대로 제공. recovery/server-v2.39.1/docs/machining-pc-installer/README.md.

PC205 작업 브랜치: 가공 작업 관리의 수주번호 열을 ERP 발주번호 열로 변경하고 검색·정렬에 반영. 2차/전체 열 제목을 수량으로 변경. audit/RECOVERY-V1.4.205.md.
PC205 정식 배포 027a11f. 합성 자료로 발주번호 표시·정렬·검색, 완료/전체 수량과 입고 확인 화면을 확인. Go 전체·관련 race·양 OS vet·Chromium·Windows/source 빌드 일치 및 공개 업데이트·다운로드 검증. 회사 PC 미검증. audit/PUBLIC-PC-v1.4.205.json.

PC206 작업 브랜치: 대표가 기존 구매 호출 계정에 가공 관리 권한만 추가할 수 있도록 지원. 구매 수신자·계정 역할·로그인 유지. audit/RECOVERY-V1.4.206.md.
PC206 정식 배포 fd0972d. 가상 구매 계정의 기존 호출·로그인 유지, 가공 권한 부여/회수, 가공 알림 읽음 및 입고 확인, 다른 관리자 경로 차단을 검증. Go 전체/race, Chromium, 양 OS vet, Windows/source 일치, 공개 다운로드 확인. 실제 계정의 권한은 대표가 직접 저장. audit/PUBLIC-PC-v1.4.206.json.

PC206 별도 Windows 7 64비트 가공 알림 설치 파일. 기존 알림 설치와 자동 실행 값을 교체하고 같은 Windows 계정의 DPAPI 연결을 사용. 서버 PC 업데이트 및 구매 푸시 구성 변경 없음. 복구·빌드·테스트 범위는 recovery/server-v2.39.1/docs/machining-pc-win7/README.md.

PC207 작업 브랜치: 가공 목록 ERP 제외 별도 표 제거. 전체·대기는 현재 ERP 목록 기준이며 제외된 진행·입고 확인 필요·완료 건은 해당 탭에서 확인. audit/RECOVERY-V1.4.207.md.
PC207 정식 배포 5885702. ERP 제외 대기 항목을 숨기고 진행·입고 확인 필요·완료는 해당 탭으로 통합. 예시 자료 PC·모바일, ERP 진단·미리보기, Go 전체/race, 양 OS vet, Windows/source 빌드와 공개 업데이트 확인. 회사 PC 미검증. audit/PUBLIC-PC-v1.4.207.json.

PC207 별도 Windows 7 64비트 알림 설치 파일 갱신. 연결 직후 창을 닫지 않고 첫 서버 조회 결과, 만료 코드 및 접속·인증서 오류를 표시. Wine Windows 7 모드에서 기존 실행 중인 설치 교체, 버튼 클릭으로 오류와 연결 성공 표시, 미확인 2→1, 설치 파일 재빌드 일치 확인. 회사 PC 원인 확인 필요. 서버 PC 업데이트 매니페스트는 별도 배포를 유지.

PC208 작업 브랜치: 가공 상세에서 완료된 공정과 알림을 보관하면서 선택한 건의 알파 ERP 입고 확인만 취소. 해당 수량은 입고 확인 필요로 표시. audit/RECOVERY-V1.4.208.md.
PC208 정식 배포 e1d1f3e. 분할 입고 5개 중 선택한 3개 확인만 취소, 가공 5/5와 다른 확인 보존, 입고 확인 필요에 3개 표시됨을 합성 브라우저에서 검증. 권한·저장·재확인 Go 테스트, Windows/source 빌드, 공개 업데이트 검증. audit/PUBLIC-PC-v1.4.208.json.

PC209 작업 브랜치: 가공 작업 기록 보기를 유효한 공정 완료(분할 건별)와 ERP 입고 확인자·시각으로 간소화. 기존 저장 이력 보관. audit/RECOVERY-V1.4.209.md.
PC209 정식 배포 19d21fc. 한국시간 공정 완료·ERP 입고 관리자/시각 표시와 분할·취소·진행 상태 브라우저 검증. Go 전체/race, 양 OS vet, Windows/source 일치와 공개 다운로드 확인. 회사 PC 미검증. audit/PUBLIC-PC-v1.4.209.json.

PC210 작업 브랜치: 대표 관리자가 기존 계정 이름·아이디·권한을 수정하고 확인 후 삭제. 일반 작업자 역할, 관련 인증 연결 종료, 기존 업무 기록 보관. audit/RECOVERY-V1.4.210.md.
PC210 정식 배포 e3d3ab8. 합성 계정으로 수정·삭제·권한 해제·업무 이력 보관 검증. Go 전체/race, 양 OS vet, Windows/source 빌드 일치와 공개 다운로드 확인. 실제 계정 변경은 대표 관리자 화면에서 직접 저장. audit/PUBLIC-PC-v1.4.210.json.

## PC 1.4.211 가공 알림 모두 읽음

안 읽음 건수 옆에 모두 읽음 버튼을 추가했습니다. 해당 계정의 가공 완료 알림만 한 번에 읽음으로 저장합니다. 개별 확인, 다른 계정과 다른 종류의 알림, ERP 입고 상태, 작업 기록은 기존대로 유지됩니다. 가상 Windows 7 호환 환경에서 두 건을 한 번에 확인했고 합성 자료 화면을 저장했습니다. 기존 PC 자동 업데이트와 독립 알림 설치 파일 두 종류로 제공할 예정이며 복구 메모는 audit/RECOVERY-V1.4.211.md에 있습니다.

PC 1.4.211 공개 배포 및 검증 완료. 배포 커밋 fcbbaeb. 공개 업데이트 정보와 Windows ZIP·복구 소스 ZIP·일반 Windows 및 Windows 7 알림 설치 파일의 전체 다운로드와 SHA256을 확인했습니다. 전체 Go 테스트 65.375초, 관련 race 테스트 및 양쪽 vet, Windows GUI 교차 빌드·소스 재빌드 일치, Windows 7 호환 환경 합성 알림 2건 일괄 확인 통과. 실제 회사 PC 및 ERP 미접속. 기존 PC의 PC 업데이트 확인을 사용하고, 독립 알림 PC는 해당 OS의 신규 설치 파일 사용. 공개 검증 증거는 audit/PUBLIC-PC-v1.4.211.json에 보관합니다.

## PC 1.4.212 가공 완료 수량 기본값

가공팀 작업 열기에서 시작한 공정의 완료 수량 칸에 해당 공정에서 지금 완료할 수 있는 최대 수량을 채웁니다. 절단 잔량, 절단 완료량 중 1차 잔량, 1차 완료량 중 2차 잔량을 기존 허용 범위 그대로 사용합니다. 작업자는 완료 전에 숫자를 수정할 수 있습니다. 합성 작업에서 0/1의 1, 0/5의 5, 1차 분할 완료 후 1차 2와 2차 3, 2차 다음 분할 2 및 등록된 실제 수량을 확인했습니다. PC·모바일 Chromium 회귀 검증 완료. 시안이 아닌 합성 테스트 실행 화면과 복구 절차는 audit/RECOVERY-V1.4.212.md에 있습니다.

PC 1.4.212 공개 배포 및 검증 완료. 배포 커밋 0c9f973. Go 전체 73.594초, 관련 race 33.334초, Linux/Windows vet, Windows GUI 교차 빌드와 복구 소스에서 정확한 재빌드, PC·모바일 합성 Chromium 및 공개 업데이트·Windows ZIP·소스 ZIP 전체 해시 검증을 마쳤습니다. 운영 환경은 직접 시험하지 않았습니다. 공개 검증은 audit/PUBLIC-PC-v1.4.212.json에 보관했습니다. 기존 PC 업데이트 확인으로 설치 후 가공팀 작업 화면을 새로고침합니다.

## PC 1.4.213 휴대폰 가공작업자 목록

휴대폰 간단 목록에서 납기 옆에 프로젝트명과 축 수를 표시합니다. 긴 이름은 줄이고 축 수를 남기며 상세와 전체 열 보기에서 원문을 확인합니다. 여러 납기는 목록에 가장 빠른 날짜를 표시합니다. 수량 제목은 수량으로, 길이 제목에는 화살표 없이 표시하되 정렬은 사용할 수 있습니다. 합성 자료 확인 화면과 상세 변경은 audit/RECOVERY-V1.4.213.md에 있습니다.

PC 1.4.213 공개 배포 및 검증 완료. 배포 커밋 04800f1. Go 전체 77.506초, 관련 race 26.084초, Linux/Windows vet 및 정확한 Windows 소스 재빌드 통과. Chromium 320px 밝은 화면 및 390px 어두운 화면에서 프로젝트명과 축 수, 복수 납기, 수량 제목과 길이 정렬, 상세 원문 및 가로 넘침을 검증했습니다. 공개 업데이트와 Windows/복구 소스 ZIP 전체 해시 확인. 실제 회사 PC 및 ERP 미접속. 검증은 audit/PUBLIC-PC-v1.4.213.json에 보관합니다.

## PC 1.4.214 가공 완료 알림 PC 전용

사용자 요청으로 휴대폰 앱 푸시와 휴대폰 웹의 가공 2차 완료·가공 테스트 알림을 끕니다. PC 알림과 기존 읽음 상태는 계속 사용하고 구매·조립·검사 알림은 기존 경로로 받습니다. 휴대폰에서 가공 진행 및 입고 확인 필요 목록을 조회할 수 있습니다. 합성 검증과 복구 메모는 audit/RECOVERY-V1.4.214.md에 있습니다.

PC 1.4.214 공개 배포 및 검증 완료. 배포 커밋 634e7b5. 모의 FCM으로 가공 완료·가공 테스트 푸시 차단, 조립 테스트의 재시도와 중복 방지, 구매 푸시 격리 및 PC 알림 연결을 검증했습니다. Chromium PC·iPhone·Android 앱·iPad 환경 비교 확인. 전체 Go 110.556초, 관련 race 115.947초, 양 OS vet, Windows/source 재빌드 일치, 공개 업데이트 정보 및 전체 다운로드 검증을 완료했습니다. 실제 회사 기기·ERP·FCM 미접속. 증거는 audit/PUBLIC-PC-v1.4.214.json에 보관합니다.

## PC 1.4.215 수주 휴지통

삭제 시 수주 원본 정보, 사진, 진행 중 검사 신청을 휴지통에 보관합니다. 대표 관리자가 수주 한 건을 복원할 수 있습니다. 기존 완료 기록과 다른 수주는 보관하며 같은 수주번호가 사용 중이면 복원을 보류합니다. 백업에 휴지통과 사진을 포함합니다. 업데이트 전에 삭제한 수주는 삭제 전 백업에서 확인해야 합니다. 합성 검증과 복구 메모는 audit/RECOVERY-V1.4.215.md에 있습니다.

PC 1.4.215 공개 배포 및 검증 완료. 배포 커밋 c9f76fa. 전체 Go 66.242초, 관련 race 8.697초, 양 OS vet, Windows GUI 교차 빌드·복구 소스 재빌드 일치, 공개 업데이트·Windows/소스 ZIP 무결성 확인. 합성 수주의 사진·작업 지시·검사 신청 및 이전 형식 완료 일시, 별도 복구 서버로 백업 복원, 수주번호 충돌 및 권한 검증 완료. 회사 PC와 실제 백업에는 접근하지 않았습니다. 검증은 audit/PUBLIC-PC-v1.4.215.json에 보관합니다.

## PC 1.4.216 관리자 출하사진 등록

생산 관리 권한으로 로그인한 관리자가 출하 기록 → 출하사진 필요의 해당 수주나 차수에서 출하사진을 직접 등록하고 저장할 수 있습니다. 기존 검사·작업자와 보관된 사진은 기존 경로로 유지되고, 분할 출고는 선택 차수만 저장합니다. 복구 메모는 audit/RECOVERY-V1.4.216.md에 있습니다.

PC 1.4.216 공개 배포 및 검증 완료. 배포 커밋 cc8c81e. 전체 Go 72.090초, 관련 race 9.098초, 양 OS vet, Windows GUI 교차빌드·복구 소스 재빌드 일치, 공개 업데이트·다운로드 해시 검증 완료. 가상 Android 관리자 화면에서 기존 출하사진이 있는 검사 완료 수주에 사진을 추가하여 보관된 것을 확인했고 생산 권한, CSRF, 분할 출고의 차수 단위 저장과 재시도를 확인했습니다. 실제 회사 PC 및 휴대폰 미접속. 증거는 audit/PUBLIC-PC-v1.4.216.json에 보관합니다.

## PC 1.4.217 모바일 관리자 출하사진 등록 위치

모바일 관리자 출하사진 필요 상세에서 등록 폼을 수주명 아래로 올렸습니다. 분할 출고 전체 보기 상단에는 사진이 필요한 차수별 등록 버튼이 표시됩니다. 테스트에서 2차 사진을 저장하면 1차 버튼만 남는 것을 확인했습니다. 관련 파일과 복구 메모는 audit/RECOVERY-V1.4.217.md에 있습니다.

PC 1.4.217 공개 배포 완료. 배포 커밋 aa34344. 전체 Go 73.249초, 관련 race 15.011초, 양 OS vet, Windows GUI 교차 빌드 및 복구 소스 일치 확인. 합성 모바일 일반·분할 출고 사진 등록과 보관을 확인했습니다. 공개 ZIP 및 SHA, GitHub 최신 브랜치 커밋과 고정 업데이트 매니페스트 및 refs/heads 주소는 1.4.217로 검증했습니다. 일반 raw 브랜치 매니페스트 캐시에서 1.4.216이 관찰됐습니다. 검증 자료는 audit/PUBLIC-PC-v1.4.217.json에 보관합니다.

## PC 1.4.218 가공 목록 흑색 표시

전체 품번에 #B가 포함된 행을 PC와 모바일 가공 목록에서 회색으로 강조하고 품번 옆에 흑색 배지를 표시합니다. 라이트·다크 대비를 적용하며 길이 셀과 작업 상태 배지의 색상은 유지합니다. 변경과 합성 테스트 검증은 audit/RECOVERY-V1.4.218.md 참조.

PC 1.4.218 공개 배포 및 검증 완료. 배포 커밋 8b48dda. 전체 Go 70.392초, 관련 race 28.114초, 양 OS vet, Windows GUI 교차 빌드 및 복구 소스 재빌드 일치 확인. PC와 모바일 라이트·다크 합성 브라우저, 길이·작업 상태 배지 보존, 모바일 상세 열기 및 가로 넘침을 검증했습니다. 공개 업데이트 정보와 양 ZIP 다운로드 해시 검증은 audit/PUBLIC-PC-v1.4.218.json에 보관합니다.

## PC 1.4.219 가공 목록 흑색 행 구분선

PC와 모바일 가공 목록의 흑색 행에서 가로·세로 선의 대비를 높이고 길이 셀과 흑색 행 묶음의 경계를 표시합니다. 길이 배경과 기존 상태 배지는 그대로 표시합니다. 복구 메모와 브라우저 검증은 audit/RECOVERY-V1.4.219.md에 있습니다.

PC 1.4.219 공개 배포 및 검증 완료. 배포 커밋 cee854f. 전체 Go 64.780초, 관련 race 18.015초, 양 OS vet 및 Windows GUI 교차 빌드·복구 소스 재빌드 일치 확인. PC와 모바일 라이트·다크의 흑색 행 구분선과 길이 셀·작업 상태 배지 표시를 합성 자료로 확인했습니다. 공개 업데이트 정보와 양 ZIP 다운로드 및 해시는 audit/PUBLIC-PC-v1.4.219.json에 보관합니다.
