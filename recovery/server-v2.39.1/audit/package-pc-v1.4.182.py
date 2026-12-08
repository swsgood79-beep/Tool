"""Package checked PC 1.4.182 source and Windows updater artifacts."""
from pathlib import Path
import hashlib
import json
import struct
import subprocess
import zipfile

root = Path(__file__).resolve().parent.parent
out = root.parent / 'server-builds'
out.mkdir(parents=True, exist_ok=True)
version = '1.4.182'
stem = 'AlphaWorkComplete-Recovered'

def sha(data):
    return hashlib.sha256(data).hexdigest()

binary = Path('/workspace/work/AlphaWorkComplete-Recovered-v1.4.182.exe').read_bytes()
pe = struct.unpack_from('<I', binary, 0x3c)[0]
assert struct.unpack_from('<H', binary, pe + 24 + 68)[0] == 2
for name in ['go-full-v1.4.182.txt', 'go-race-v1.4.182.txt', 'machining-browser-v1.4.178.txt', 'alert-browser-v1.4.179.txt', 'alert-handoff-browser-v1.4.179.txt']:
    log = (root / 'audit' / name).read_text()
    assert 'ok  ' in log and 'FAIL' not in log, name
for name in ['go-vet-linux-v1.4.182.txt', 'go-vet-windows-v1.4.182.txt']:
    assert not (root / 'audit' / name).read_text().strip(), name
food = json.loads((root / 'audit/browser-food-v1.4.156.json').read_text())
assert len(food['results']) == 7 and all(r['result']=='pass' for r in food['results'])
assert food['live_services'].startswith('not_called')
assert 'ok  ' in (root / 'audit/chrome-place-v1.4.154.txt').read_text()
blog = json.loads((root / 'audit/browser-blog-v1.4.156.json').read_text())
assert len(blog['results']) == 7 and all(r['result']=='pass' for r in blog['results'])
assert blog['live_services'].startswith('not_called')
assert 'ok  ' in (root / 'audit/browser-blog-v1.4.156.txt').read_text()
materials = json.loads((root / 'audit/browser-shipping-materials-v1.4.157.json').read_text())
assert len(materials['results']) == 16 and all(r['result']=='pass' and r['minimum_contrast']>=4.5 for r in materials['results'])
themes = json.loads((root / 'audit/browser-theme-audit-v1.4.157.json').read_text())
assert len(themes['results'])==148 and all(r['status']==200 and not r['issues'] for r in themes['results'])
assert 'ok  ' in (root / 'audit/browser-theme-audit-v1.4.157.txt').read_text()
early = json.loads((root / 'audit/browser-early-shipping-v1.4.165.json').read_text())
assert len(early['results'])==5 and all(r['result']=='pass' for r in early['results'])
overview=json.loads((root/'audit/browser-split-overview-v1.4.167.json').read_text())
assert len(overview['results'])==8 and all(x['result']=='pass' for x in overview['results'])
closure=json.loads((root/'audit/browser-split-close-v1.4.167.json').read_text())
assert len(closure['results'])==4 and all(x['result']=='pass' for x in closure['results'])
restaurant = json.loads((root / 'audit/browser-restaurant-v1.4.163.json').read_text())
assert len(restaurant['results'])==7 and all(r['result']=='pass' for r in restaurant['results'])
assert restaurant['live_services'].startswith('not_called')
assert 'const releaseVersion = "1.4.182"' in (root / 'production.go').read_text()
apk = Path('/workspace/Tool/recovery/server-builds/AlphaAdmin-Android-v1.0.11.apk')
apk_hash = sha(apk.read_bytes())
assert apk_hash == 'afc14ea37edde0d3e9f78731f1ff60bc9eb75736a8f92aacc890b61ff73162ee'
assert json.loads((root / 'android-admin/update.json').read_text())['sha256'] == apk_hash
original = json.loads((root / 'audit/build-manifest-v0.2.json').read_text())['source_files']
assets = {name: checksum for name, checksum in original.items() if name.startswith('web/')}
assert len(assets) == 57
for name, checksum in assets.items():
    assert sha((root / name).read_bytes()) == checksum, name

erp = json.loads((root / 'audit/browser-erp-settings-v1.4.168.json').read_text())
assert len(erp['results'])==4 and all(x['result']=='pass' for x in erp['results'])
assert json.loads((root / 'audit/browser-db-sync-v1.4.168.json').read_text())['result']=='pass'

machining = json.loads((root / 'audit/browser-machining-list-v1.4.178.json').read_text())
assert len(machining['results'])==12 and all(x['result']=='pass' for x in machining['results'])
assert len(json.loads((root / 'audit/browser-machining-v1.4.178.json').read_text())['results'])==11
assert json.loads((root / 'audit/browser-manage-v1.4.182.json').read_text())['result']=='pass'
assert json.loads((root / 'audit/browser-team-v1.4.179.json').read_text())['result']=='pass'
assert json.loads((root/'audit/browser-performance-v1.4.176.json').read_text())['result']=='pass'
assert json.loads((root/'audit/browser-alert-confirm-v1.4.182.json').read_text())['result']=='pass'
assert 'ok  ' in (root/'audit/quick-browser-v1.4.182.txt').read_text()
assert json.loads((root/'audit/browser-manage-v1.4.182.json').read_text())['result']=='pass'
assert 'ok  ' in (root/'audit/receipt-v1.4.182.txt').read_text()
manifest = {
    'compact_receipt_182_validation':'Native and web confirmation write only a tiny DPAPI-protected atomic receipt file,then update memory ReadBy;no full State clone/projection/original-file rewrite. Protected namespace and notice identity guard restoration/reused IDs;namespace remains stable for ordinary bookkeeping and resets on restored/unread-reset state. Startup overlays before normal checkpoint;both portable formats include updated read state. Tests verify byte-identical business originals,small receipt,restart,old receipt isolation,portable and stream backup,corrupt/failure retention/retry,recipient/CSRF safety. Native lock wait bounded3seconds and timer also drains completion results. Linux1200job synthetic avg full34.23ms vs compact0.757ms;not a company Windows timing or native mouse runtime claim.',
    'native_ui_181_validation':'Fix omitted synchronous native refresh/read of App.mu while background confirm writes durable files. Bounded background sampler acquires source lock and builds snapshot;UI timer/paint use cached views and message-ready updates,enqueue speech metadata cached and browser handoff background. Project label lookup now linear map rather than events times projects scan. Synthetic durable-save barrier proves500 UI request/take cycles do not wait and only one sample in flight;failure retains unread;post-commit filter prevents stale sample restoring badge and preserves unrelated inspections. Current full/race/quick-test Chromium,Windows GUI cross-build and source rebuild verified;actual Windows mouse/runtime not executed and original company disk wait not measured.',
    'one_click_test_180_validation':'One visible main button immediately persists a Test machining second-stage full8of8 notice to saved machining-only recipients,no test work created/changed and no50item limit interference. Missing recipient clear409/settings,no owner fallback;repeat new notice;legacy test items preserved and staged UI removed. Independent assembly settings and CSRF/owner/recipient guards retained. Actual current Chrome selection/save/one-click popup/confirm0/repeat/assembly isolation,full and race tests with synthetic data passed;external company push and actual Windows native mouse not executed.',
    'native_confirm_179_validation':'Root cause verified: native button previously only opened target and safeNext dropped team-menu. Explicit local desktop confirm now asynchronously persists only owner recipient,updates native snapshot/badge,does not open browser. Body opens preserved team notice path;close/timeout no receipt. Failure retains unread/popup and retry;shared idempotent recipient authorization with web POST. Cross-platform actual persistence/restart/failure/guards and synthetic handoff Chromium2to1to0 passed;Windows GUI cross-build only,native mouse runtime remains untested.',
    'due_dates_178_validation':'Visible paired purchase/due table sorted chronologically with duplicates removed;due column after quantity,date order both directions earliest of multiple due dates and unknown dates last. Mobile keeps3columns with due beneath part and mobile due-sort picker. Saved8column widths migrate to9preserving widths and sort. Current Chromium12role/theme/layout cases including original text,resize/search/scroll/workflow/partial counts and full date permissions. Stored ERP/work data unchanged.',
    'work_dates_177_validation':'Worker starts and partial/full completion show dates only,including ERP import date;admin retains date/time and detailed audit. KST conversion verified with UTC16:02 previous-day fixture. Actual current Chromium real actions/partial quantities/import/receipt and phone themes verified;no stored timestamps,permissions or176durability changes.',
    'performance_176_validation': 'Durable state first; unchanged auxiliary plaintext keeps original ciphertext and full hash/journal recovery checks; remove redundant deep clone. Production derived inspection workbook worker builds outside action lock,coalesces and discards stale revision,rebuilds on startup. Machining POST returns committed matching job and avoids followup full-list GET. Actual 900ms delayed Chromium busy/no optimistic completion/503 retry,named inspection submitter and protected reference upload passed. Company hardware latency unmeasured.',
    'machining_report_176_validation': 'Single A4 landscape XLSX, exact #B black otherwise plain private registered reference JPEG,explicit representative not proof/final finish disclaimer,full part/order/project/purchase/length,partial/full actual quantities,three-stage original runs/timestamps and correction audit. Unit XLSX image/data/permission/restart/backup refs plus actual LibreOffice synthetic render;original company photos not registered or published.',
    'machining_management_175_validation':'Original run/audit preserved on cancellation or quantity correction;downstream or receipted/legacy unsafe changes rejected,latest-only and CSRF/menu/revision checks;old alerts withdrawn and corrected2nd-stage alert recreated. Test lab is owner-only,separate Test flag and normal list/ERP refresh isolation;test recipients independent for assembly/production and machining,only selected active authorized managers. No automatic grants or live company tests. Actual current unit/race/full/browser checks passed. Native Windows alert renderer cross-built;runtime not tested on company PC.',
    'machining_list_browser': machining,
    'erp_settings_browser': erp,
    'pc_version': version,
    'apk_version': '1.0.11',
    'apk_changed': False,
    'apk_sha256': apk_hash,
    'source_commit': subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip(),
    'unified_shipment_validation': 'Read-only common shipment projection: duplicate note lines and identical special-photo bytes displayed once; distinct notes/workers/inspection events preserved, common setting stage deduped. One unified page with optional collapsed per-lot management. Single split-order export exactly one worksheet with six test picture anchors; bulk one detail sheet per project/group. Real export job,pin/state safety,cross-cycle/order isolation and Chromium admin/worker320-1100 themes plus contrast checks passed with synthetic data.',
    'split_manual_close_validation': 'Production-admin-only explicit confirmation and stale-revision/CSRF validation. Store separate closure audit; preserve original completed inspections,photos,events and times. No missing-lot inspection generated. Pending photo archives closed with manual timestamp while old archived dates retained. Restart and Excel sync retain closure; explicit new cycle unaffected. Failure rollback/retry idempotency,missing-photo labels and single deduplicated cross-lot viewer tested with synthetic Chromium.',
    'photo_limit_validation': 'Server and desktop/mobile client cap50, existing plus new combined. Initial50 accepted and51 rejected. Existing30 plus20 accepted without changing original IDs. Early-admin50 transferred to approval and existing-only completion. Chromium15+35=50 saved,51st selection rejected preserving current selection, upload form unavailable at50; precompression and retry regression preserved.',
    'photo_upload_validation': 'Fix omitted early-admin upload route48MB cap to scoped404MB matching50x8MB existing photo paths; unrelated requests remain48MB. Real60MB15-photo multipart request accepted and encrypted reduced photos saved. Browser normalizes sequentially to max1600px JPEG82 before transmission,original files retained. Actual Chromium15 padded4MB3200x2400 files compressed before upload, retries preserve selections/cache,corrupt image blocks send. Role/CSRF/protected storage unchanged; current cap50.',
    'blog_map_validation': 'Existing restaurant snapshots derive Google embed/open URLs from name and road address with jibun fallback. Map section is eagerly rendered in drafts and saved posts without regenerating. Real Chromium mocked iframe response loads through existing CSP, mobile themes and rich HTML map-link fallback verified. Live Google map service not contacted. No API call or key changes.',
    'split_overview_validation': 'Completed delivery-group and project-ID read-only overview, all lot inspections/photos visible on one click sorted by lot, full photo count on list, individual detail query preserved, no stored snapshot merge. Cross-order/cycle isolation and live order removal covered. Actual Chromium admin/worker desktop/mobile light/dark;5 photos across2lots loaded, existing photo viewer and detail/back preserved.',
    'menu_board_validation': 'Menu/list and labelled menu board areas first, up to2 separate menu_photos; otherwise up to10 collected image candidates classified with one JSON multimodal/OCR request. Selected images plus readback go into writer. Actual numbers constrained to supplied evidence. Five general photos retained separately. Draft private endpoints,persist/publish,rich clipboard,mobile themes and image-only refresh preserving menus/zeroAI verified with synthetic services. Live Naver/Gemini OCR accuracy not verified.',
    'place_photo_validation': 'Native Chrome/Edge mobile collector, name/address identity checks, visitor-first owner photos, dedupe/profile/tiny rejection, protected downloads and blog fallback verified with synthetic Chromium. Live verification is recorded separately; no 100 percent semantic accuracy claim.',
    'change': 'Vivid full-color partial/full completion alerts with original purchase/order/project/worker metadata,structured native Windows view and web popup. Owner test-item creation and explicit3stage completion with separate saved assembly/machining test recipient selectors and dedicated assembly test. Exclude tests from operating lists/ERP missing/CSV/counts;no automatic owner delivery. Admin latest-stage quantity correction/cancel with preserved original record,reason/actor/time audit,downstream/receipt/legacy/revision/permission guards,withdraw old notice and issue corrected completed-second-stage notice. Preserve existing workflow,ERP readonly,accounts and source rebuild provenance.',
    'go_test_all': 'pass',
    'go_race_related': 'current180 quick notice/recipient/failure/native confirm plus unchanged179 durable evidence; native explicit confirm,save failure/retry,recipient isolation,read persistence,original journal/direct,team and native handoff tests passed',
    'go_vet_linux': 'pass',
    'go_vet_windows': 'pass',
    'food_browser': food,
    'blog_browser': blog,
    'shipment_materials_browser': materials,
    'theme_audit': themes,
    'unchanged_theme_proof_version':'1.4.157',
    'early_shipping_browser':early,
    'unchanged_early_photos_proof_version':'1.4.165',
    'restaurant_pipeline_browser':restaurant,
    'theme_audit_limit': '37 main pages at390/1100px and light/dark; storage and import use existing templates with synthetic data; gradient-backed text visually checked; no claim all user-customized colors or every transient state were exhaustively tested',
    'unchanged_food_browser_proof_version': '1.4.156',
    'original_assets_verified': 57,
    'windows_gui_exe_sha256': sha(binary),
    'windows_gui_exe_bytes': len(binary),
    'field_verification': 'Synthetic two-stage Gemini JSON, four markers/headings/image keywords, eight tags, unsupported price/time rejection,400px encrypted image fallback/dedupe, persisted drafts, image-only no AI/quota/text changes, reviewed post preservation, existing restaurant flows, actual Chromium rich clipboard HTML/dataURI and mobile320/390/430 themes passed. No live Naver/Gemini requests; live key/model permissions and external Naver editor paste remain unverified.',
    'source_files': {str(path.relative_to(root)): sha(path.read_bytes()) for path in sorted(root.glob('*.go'))},
}
manifest_path = root / 'audit/build-manifest-v1.4.182.json'
manifest_path.write_text(json.dumps(manifest, ensure_ascii=False, indent=2) + '\n')

# The source archive is restricted to version-controlled files, plus the new
# generated verification manifest. No workspace data or runtime backups enter it.
tracked = subprocess.check_output(['git', 'ls-files', '-z', '--', '.'], cwd=root).decode().split('\0')
files = []
for name in tracked:
    if not name:
        continue
    path = root / name
    if not path.is_file() or path.name == 'SHA256SUMS':
        continue
    if path.suffix.lower() in {'.exe', '.dat', '.bak', '.bin', '.xls', '.xlsx', '.jks', '.keystore', '.apk', '.dpapi'}:
        continue
    if path.name in {'local.properties', 'google-services.json', 'keystore.properties'} or 'service-account' in path.name:
        continue
    if path.parent == root / 'audit' and path.suffix == '.png' and 'v1.4.182' not in path.name:
        continue
    files.append(path)
files = sorted(set(files + [manifest_path]))
checksums = root / 'SHA256SUMS'
checksums.write_text(''.join(f'{sha(path.read_bytes())}  {path.relative_to(root)}\n' for path in files))
name = f'{stem}-source-PC-v{version}-App-v1.0.11'
source = out / (name + '.zip')
windows = out / f'{stem}-Windows-x64-v{version}.zip'
for path in [source, windows]:
    assert not path.exists(), f'Existing releases must not be replaced: {path}'
with zipfile.ZipFile(source, 'w', zipfile.ZIP_DEFLATED, 9) as archive:
    for path in files + [checksums]:
        archive.write(path, name + '/' + str(path.relative_to(root)))
with zipfile.ZipFile(windows, 'w', zipfile.ZIP_DEFLATED, 9) as archive:
    archive.writestr(stem + '.exe', binary)
    for path in [root / 'README.md', root / 'START-HERE.md', root / 'CHANGELOG.md', root / 'PC-AUTO-UPDATE.md', root / 'NEARBY-FOOD.md', root / 'audit/RECOVERY-V1.4.182.md', manifest_path]:
        archive.write(path, path.name)
    for path in sorted((root / 'docs/licenses').glob('*')):
        if path.is_file():
            archive.write(path, 'licenses/' + path.name)
    archive.writestr('SHA256SUMS', sha(binary) + '  ' + stem + '.exe\n')
for path in [source, windows]:
    with zipfile.ZipFile(path) as archive:
        assert archive.testzip() is None
    path.with_name(path.name + '.sha256').write_text(sha(path.read_bytes()) + '  ' + path.name + '\n')
    print(path.name, path.stat().st_size, sha(path.read_bytes()))

current = {
    'version': version,
    'url': 'https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/' + windows.name,
    'sha256': sha(windows.read_bytes()),
    'exe_sha256': sha(binary),
    'bytes': windows.stat().st_size,
    'notes': '가공 알림 확인 저장 경량화 · 전체 업무파일 재저장 제거 · 저장 대기 안내',
}
(out / 'pc-update.json').write_text(json.dumps(current, ensure_ascii=False, indent=2) + '\n')
