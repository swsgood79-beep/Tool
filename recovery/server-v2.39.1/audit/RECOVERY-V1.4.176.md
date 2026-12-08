# PC 1.4.176 작업 복구

정식 배포 전 작업 브랜치. 기존 정식175 유지.

- 가공 완료 보고서 XLSX: 부분/전량 구분, 원문 품번/발주/수주/작업시각/수량/정정 이력, exact #B 흑색 그 외 일반 대표사진. 대표사진은 실제 길이/형상과 다를 수 있다는 문구. 대표관리자 참고사진 등록 및 보호저장, 백업/정리 참조 보존. 채팅의 실제 사진 파일은 환경에 없어 아직 등록하지 않았으며 공개 소스에 사진을 넣지 않음.
- 성능: 변경없는 원본 보조파일 암호화/재기록 생략(전체 저널/해시/복구 검증 유지), 읽기전용 투영의 이중 State deep clone 제거. 자동 검사 XLSX는 저장 후 별도 worker에서 생성, 최신 revision만 게시/재시작시 재생성. 명시 다운로드는 현재자료로 생성.
- 가공 시작/완료는 실제 저장된 해당 job 응답으로 화면 갱신, 추가 전체목록 요청 생략. 처리중 즉시 버튼표시/중복 클릭 차단. 검사 일반폼 저장중 표시/submitter 값 보존.
- 회사 PC 실제 지연은 미측정. 합성1200jobs+1200events Linux 평균: 파일 최적화 전 가공96.49ms/검사111.95ms, 후88.38ms/101.78ms(동기 기본 fixture; production worker 효과는 별도 차단검사). 이 수치를 회사 PC 보장치로 사용하지 않음.
- 관련 race/원본 복구 검사16.929초 통과. 전체Go/UI/Windows/source 재빌드/공개 다운로드 검증 진행.
- 다음: 보고서/지연 UI 실제 Chromium 검증, fullGo+race/vet/Windows/source 일치, immutable176 ZIP 후 배포. ERP읽기전용/운영자료/계정권한/APK 그대로.

검증: 전체Go 초기49.712초/관련race39.256초,가공목록·workflow Chrome50.392초/관리·팀Chrome15.385초/지연900ms·실패재시도·검사submitter·보호사진등록Chrome7.409초통과. 보고서 XLSX실제LibreOffice렌더 A4한장과 합성사진embedding/부분수량/원문/재시작/권한통과. Linux/Windows vet·Windows GUI cross-build통과. 최종전체 및 소스재빌드진행. 회사현장성능미측정/대표사진실물미등록.

최종전체Go53.697초/보고서race4.781초통과. 모든지연브라우저검사7.409초통과(검사버튼은navigation기다림없이진행상태검증). Windows빌드완료,전체소스재빌드와배포검증남음.

WindowsGUI EXE SHA670876c05f0e3a4d0c1f11e1b6a18351e5c8e5dcbbca788db9e49c7ddf9f9ab5: 전체source ZIP에서재빌드동일,embedded helper도동일/APK불변. 정식branch업로드후공개다운로드SHA확인필요.

정식배포완료: release675ab0f. 공개updater176/HEAD고정manifest/Windows·source ZIP SHA/재빌드EXE/합성화면PNG확인. PUBLIC-PC-v1.4.176.json. 다음현장: 기존PC업데이트확인→176적용→웹/휴대폰새로고침. 사진은owner ERP설정의가공보고서참고사진에서흑색/일반최초등록. 실제회사PC응답속도미측정,개선확인은현장필요.
