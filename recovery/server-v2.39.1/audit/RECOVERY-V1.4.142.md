# PC 1.4.142 화면 꾸미기 복구

작업 브랜치: work-pc-v1.4.142. 공개 배포는 아직 PC1.4.141, APK1.0.11 유지.

완료한 구현:
- 미입고 날짜 열 제목을 승인 문구 `입고예정` 네 글자로 변경하고 헤더/날짜 실제 폭을 함께 측정.
- 대표관리자 전용 /ui-display-settings, 문구/글씨/밝은·다크 색상 편집과 가상 자료 미리보기.
- 공용 State 설정에 저장, 이전 저장 복원, 기본값은 저장 전 예시에만 적용.
- CSRF/권한/낙관적 revision/형식 검증 및 원자 저장 실패 시 기존 설정 유지.
- 미입고 문구와 표, 하단 메뉴 등 등록된 항목만 편집. 임의 HTML/CSS/JS 편집 없음.
- 업데이트 파일에는 운영 설정을 넣지 않음. ERP/계정/수주 변경 없음.

수정 파일: display_preferences.go/test, display142_browser_test.go, extras/display-*.142.js/css 및 ui-display-settings.html, order-outstanding142.js/css, model/main/mobile_design/admin_accounts/order_outstanding_cards/production.go.

검증 상태: 초기 전체 Go 테스트 통과(76.602초). 새 권한/저장 단위 테스트 및 Chromium 24 조합+편집기 검증 진행 중. 아직 최종 테스트/Windows 빌드/패키징/배포 전.

다음: 새 테스트 실패 수정 → 실제 합성 화면 촬영 → 기능 완료 소스/메모 중간 푸시 → Go/race/vet/Windows 빌드 → 142 소스 ZIP 재빌드 일치 → 새 파일과 업데이트 정보 배포 → 공개 다운로드 해시/ZIP 검증 후에만 배포 완료 보고.
