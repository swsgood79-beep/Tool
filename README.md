# 알파작업완료확인 · PC v1.4.293 / 앱 v1.0.14

직교로봇 제작 현장의 **수주 확인 → 작업자 검사 신청 → 관리자 검사 → 출하사진 등록 → 기록 보관**을 관리하는 프로그램입니다. 회사 PC에서 서버를 실행하고 작업자·관리자는 휴대폰과 다른 PC에서 같은 자료를 확인합니다.

| 다운로드·안내 | 링크 |
|---|---|
| **회사 PC 프로그램 v1.4.293** | [Windows ZIP 다운로드](https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/AlphaWorkComplete-Recovered-Windows-x64-v1.4.293.zip) |
| **관리자 Android 앱 v1.0.14** | [APK 다운로드](https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/AlphaAdmin-Android-v1.0.14.apk) |
| **전체 복구 소스 · PC 1.4.293 / 앱 1.0.14 / 작업자 웹 1.4.289** | [소스 ZIP 다운로드](https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/AlphaWorkComplete-Recovered-source-PC-v1.4.293-App-v1.0.14.zip) |
| 작업자 웹 | [작업자 페이지 소스](https://github.com/swsgood79-beep/Tool/tree/gh-pages) |
| 처음 설치·업데이트 | [빠른 시작](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/START-HERE.md) |
| 관리자 앱·Firebase 설정 | [관리자 앱 설정 안내](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/ANDROID-ADMIN-SETUP.md) |
| 버전별 변경 내용 | [변경 이력](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/CHANGELOG.md) |

현재 개발 자료는 **`recovery-v2.39.1` 브랜치의 `recovery/server-v2.39.1`**에 있습니다. [소스 보기](https://github.com/swsgood79-beep/Tool/tree/recovery-v2.39.1/recovery/server-v2.39.1) · [버전별 다운로드 목록](https://github.com/swsgood79-beep/Tool/tree/recovery-v2.39.1/recovery/server-builds). PC 프로그램과 APK는 버전 번호를 따로 사용합니다.

## 이번 업데이트 · PC 1.4.293

- 기존 보관 수주를 포함해 출하 상세 화면과 엑셀 상세 시트에 ERP 로봇 품번별 수주수량과 총수량을 표시합니다.
- 출하 목록은 그대로 유지합니다. 분할 출고는 수주 전체 기준이며 ERP 조회가 실패해도 기존 자료를 열고 저장할 수 있습니다.
- 기존 관리자 앱과 작업자 앱을 그대로 사용하시면 됩니다.

## 이전 업데이트 · PC 1.4.292

- 작업자 수주 카드의 제목이나 빈 곳을 누르면 ERP에서 해당 수주번호의 로봇 품번과 수주수량을 조회합니다.
- 같은 품번은 한 줄로 합산하고 전체 수량을 표시합니다. 사급품, 미입고, 검사, 사진 등록 버튼은 기존대로 사용할 수 있습니다.
- 기존 관리자 앱과 작업자 앱을 그대로 사용하시면 됩니다.

## 이전 업데이트 · PC 1.4.291

- 관리자와 작업자의 출하기록 목록에서 사진 수 옆에 첨부 파일과 영상 개수를 따로 표시합니다. 파일이나 영상이 없으면 해당 항목은 숨깁니다.
- 분할 출고 보관 기록은 차수별 첨부를 합산합니다. 같은 첨부와 영상 재생용 사본은 중복 집계하지 않습니다.
- 기존 관리자 앱 1.0.14와 작업자 앱을 그대로 사용하시면 됩니다.

## 이전 업데이트 · 관리자 앱 1.0.14

- 고정 주소로 접속할 수 있습니다. 1.0.12 이하에서는 앱 오른쪽 위 **⋮ → 앱 업데이트 확인**을 눌러 주세요.
- 1.0.14부터는 앱을 열 때 새 버전을 확인하고 자동으로 내려받습니다. 설치 파일의 서명과 무결성을 확인하고, 입력 중인 작업이 끝나면 Android 설치 화면을 엽니다. 휴대폰의 설치 확인은 직접 눌러 주세요.
- 수동 확인 시 설치된 버전과 서버가 알려 준 버전을 함께 표시합니다.

## 이전 업데이트 · PC 1.4.290 / 관리자 앱 1.0.13

- 관리자와 작업자 화면에서 누적 수주와 검사 이력을 조회하는 시간을 줄였습니다.
- 고정 주소로 접속하는 작업자 화면은 같은 버전의 스크립트와 스타일을 재사용합니다.
- 관리자 앱이 고정 주소를 지원합니다. 기존 앱에서 업데이트를 확인하고 설치해 주세요. 작업자는 기존 앱과 QR을 계속 사용하시면 됩니다.

<details>
<summary>PC 1.4.116부터 1.4.289까지 변경 이력 보기</summary>

- [PC 1.4.289](https://github.com/swsgood79-beep/Tool/commit/fec035b3b060d2e9f5f5ed28b43fafc0efe85285) · 작업자 화면 이동 시 같은 버전의 스크립트와 스타일을 재사용합니다. 업무 화면 및 데이터는 매번 새로 불러옵니다.
- [PC 1.4.288](https://github.com/swsgood79-beep/Tool/commit/54e797590b363f307ec73c915d391f185122b05b) · 고정 터널이 설치된 PC에서 server.alphaworkapp.com으로 자동 연결합니다. 기존 작업자 앱과 QR을 그대로 사용하세요.
- [PC 1.4.287](https://github.com/swsgood79-beep/Tool/commit/c06cc8638a38d280905accb2b75df9c4fb867558) · Cloudflare HTTP 429 발생 시 연결 요청을 15분, 반복 시 30분과 60분간 중지합니다. 재시작 후에도 대기시간을 표시하고 DNS 지연 중에는 발급된 터널을 유지합니다.
- [PC 1.4.286](https://github.com/swsgood79-beep/Tool/commit/a4a98bc3167b2cfb21d6e07c2d72a9187e4db5c4) · 연결 로그 및 로그 복사 버튼을 추가했습니다. 최근 연결 단계, 오류 분류, 종료 코드와 실행 시간을 확인합니다. 기존 작업자 링크와 QR을 그대로 사용하세요.
- [PC 1.4.285](https://github.com/swsgood79-beep/Tool/commit/b3fc0e08208b8008a12228f547e2de69687b883a) · 임시 주소 DNS 조회 실패 시 Cloudflare 보안 DNS로 재확인합니다. PC DNS 설정은 바꾸지 않습니다. 기존 작업자 링크와 QR을 그대로 사용하세요.
- [PC 1.4.284](https://github.com/swsgood79-beep/Tool/commit/6138ccce76a88c20c95c9c455be774864f923ef9) · 외부 주소 확인과 고정 QR 게시 단계를 구분하고 같은 주소에서 재시도합니다. Cloudflare 로그 처리와 시간 제한을 개선했습니다. 기존 작업자 링크와 QR을 그대로 사용하세요.
- [PC 1.4.283](https://github.com/swsgood79-beep/Tool/commit/213a839d76eb468f60dc28bb91ec160fca4fbab4) · 부품함 수량 계산기에 공유 즐겨찾기를 추가했습니다. 관리자가 부품과 A박스 규격을 각각 등록·수정하고 작업자는 불러와 쌓인 높이를 입력합니다. 형상별 실험 자료와 가상 적재 결과로 충전율을 추정합니다. 높이와 수량은 저장하지 않습니다.
- [PC 1.4.282](https://github.com/swsgood79-beep/Tool/commit/019d98fca3c6bafc9a389bfc764dfd01c6686316) · 미리 등록한 출하사진이 있으면 출하검사 승인 시 자동으로 보관됩니다. 사진이 있는데도 대기로 남은 기존 건도 시작할 때 정리합니다. 일반 첨부파일만 있는 경우와 사진이 없는 분할 출고 차수는 대기로 유지됩니다.
- [PC 1.4.281](https://github.com/swsgood79-beep/Tool/commit/1d25bffde140fc1ebc69cb739d21ba7e2ba4625a) · 부품함 수량 계산기에 모양별 치수 그림을 추가했습니다. 그림의 치수명을 누르면 해당 입력칸으로 이동하고 측정 위치가 강조됩니다.
- [PC 1.4.280](https://github.com/swsgood79-beep/Tool/commit/232a94d6653cd9a723bcec32a726515cbe291ac0) · 전체 → 작업 도구에 부품함 수량 계산기를 추가했습니다. 부품 치수와 담긴 높이로 수량을 추정하고 직접 센 표본으로 보정할 수 있습니다. 입력값은 저장하지 않습니다.
- [PC 1.4.279](https://github.com/swsgood79-beep/Tool/commit/9413396548bb5b09820dbe8fcb52e55a3404779e) · 로봇 포격전에서 시간 초과 시 대전이 계속되고 상대방에게 새로 45초가 주어집니다.
- [PC 1.4.278](https://github.com/swsgood79-beep/Tool/commit/2b70754ff821fa5e6f62dcd3045f2853c9c3bb03) · 로봇 포격전의 기체 선택 화면을 개편했습니다. 전투 중 전장 드래그, 확대·축소, 미니맵 이동과 내 위치 복귀를 지원합니다. 온라인 기체 위에 닉네임을 표시하고, 남은 시간을 키웠습니다. 내 차례 마지막 10초에 배경음악 음량을 유지하며 카운트 소리를 냅니다.
- [PC 1.4.277](https://github.com/swsgood79-beep/Tool/commit/615cc24566c959af461bd68648dbf16b7b9696d8) · 로봇 포격전에서 기체별 이동량을 2.5배로 늘리고 전장 5곳의 폭을 1.5배로 넓혔습니다. 미니맵과 전체 보기로 상대 위치를 확인하세요.
- [PC 1.4.276](https://github.com/swsgood79-beep/Tool/commit/dfcbfeb8ed89cb92815f6a83393f409fd97f1d0c) · 로봇 위에 남은 체력이 표시됩니다. 파워 막대를 눌러 기준선을 찍고 발사 버튼을 길게 눌렀다가 놓으세요. 배경음악 기본 음량을 높였습니다.
- [PC 1.4.275](https://github.com/swsgood79-beep/Tool/commit/1ce6b616f6ad0ec73a25be7099ebace55ab4a036) · 로봇 포격전 연속 이동과 발사 반응, 지형 표시 속도를 개선했습니다. 상대방이 나가거나 통신이 끊기면 대전 화면에서 알려 드립니다.
- [PC 1.4.274](https://github.com/swsgood79-beep/Tool/commit/5771abe94dd6208e8a63e42be175c8aaf31ff612) · 작업자 첫 화면의 잭팟 아래에 로봇 포격전을 추가했습니다. 동료와 방 코드 6자리로 온라인 1대1 대전을 시작하세요.
- [PC 1.4.273](https://github.com/swsgood79-beep/Tool/commit/d0213fd9ce5b95d5c48b2bec091403c40c9777a0) · 작업자 출하사진 미리 등록 화면의 초기 로딩을 줄이고 촬영과 앨범 선택을 기존 사진보다 먼저 표시합니다.
- [PC 1.4.272](https://github.com/swsgood79-beep/Tool/commit/5faa541fb5b73de23f99f0f7e8c4e583b28340e3) · 작업자 수주 카드의 출하사진 미리 등록에서 사진을 저장할 수 있습니다. 출하검사가 승인되면 같은 수주의 출하기록으로 자동 연결됩니다. 분할 출고는 다음 승인 차수에 연결됩니다.
- [PC 1.4.271](https://github.com/swsgood79-beep/Tool/commit/030b8d31e19815fb4394f87f4a8068248e34c7f1) · 관리자 수주 목록의 출하사진·파일 추가에서 사진 없이도 파일을 미리 저장할 수 있습니다. 검사 승인 후 출하기록의 파일·동영상에서 원래 이름으로 다운로드할 수 있습니다.
- [PC 1.4.270](https://github.com/swsgood79-beep/Tool/commit/0082fe1702033c80b1d8cc90337cb87709edeb02) · 알파 잭팟의 보유 코인과 최고 기록을 키우고 점수표 보기를 추가했습니다. 777 슈퍼 잭팟은 매회 0.01% 확률로 500코인을 지급합니다. 플레이 비용은 1코인입니다.
- [PC 1.4.269](https://github.com/swsgood79-beep/Tool/commit/58414049f0778bf3eabed4d67cadbb28e2262fc9) · 작업자 첫 화면에서 시장정보와 공지사항 사이에 있는 빠칭코 잭팟머신 하러가기 배너를 누르면 바로 게임이 열립니다. 빨간 손잡이를 당겨 돌리세요. 그림을 6종으로 늘리고 잭팟 연출과 릴 정지 시간을 변경했습니다.
- [PC 1.4.268](https://github.com/swsgood79-beep/Tool/commit/8b820074d87a4b8770e57e79116f802d9de75387) · 작업자 전체 메뉴에 알파 잭팟을 추가했습니다. 무료 코인 30개, 효과음, 이름 등록과 최고 보유 코인 랭킹을 지원합니다.
- [PC 1.4.267](https://github.com/swsgood79-beep/Tool/commit/66ac81738d995cf7e31183eaf9a698605d87021a) · 미입고 현황에서 ‘납품등록된 수주 제외’를 체크하면 전체 납품 이력을 확인해 납품 수량이 남아 있는 수주를 목록에서 숨깁니다. PC와 모바일에 함께 적용됩니다.
- [PC 1.4.266](https://github.com/swsgood79-beep/Tool/commit/0af216b43cfef7a6df0dfbf67af20deb84905ac3) · 출하사진을 선택하면 한 장씩 자동 압축하고 미리보기를 표시합니다. 실패한 사진만 다시 선택하거나 삭제할 수 있습니다.
- [PC 1.4.265](https://github.com/swsgood79-beep/Tool/commit/b9399c15397113950ce918bad86a67bd70290407) · 알파 관리자 앱에서 화면을 다시 열 때 필요한 파일 다운로드를 줄이고 수주 목록 중복 갱신을 방지합니다. 업데이트 후 앱을 닫았다가 다시 열어 주세요.
- [PC 1.4.264](https://github.com/swsgood79-beep/Tool/commit/af0be75922fede31a8f7fe1dd4602e820b47a668) · PC와 모바일 미입고 현황에서 펼친 업체의 이름부터 총 미입고 수량까지 굵은 파란 테두리로 표시합니다.
- [PC 1.4.263](https://github.com/swsgood79-beep/Tool/commit/7f837d51ca9bd7fa607ed14779f62812d9f2ea48) · PC와 모바일 미입고 현황을 1.4.261 디자인으로 복원했습니다. 발주번호별 묶음과 수량 합산, 계정별 권한은 유지합니다.
- [PC 1.4.262](https://github.com/swsgood79-beep/Tool/commit/36ac27a7b07655ebb31d31ba5dab9e0aef5c1d7d) · 미입고 현황의 라이트·다크 모드, 상단 건수 요약, PC 프로젝트 목록과 상세 나란히 보기, 모바일 업체 상세 디자인을 적용했습니다.
- [PC 1.4.261](https://github.com/swsgood79-beep/Tool/commit/5fd8db93bce2402e33e3f9d73be86aae32d320c4) · PC와 모바일에서 미입고 업체를 펼치면 발주번호별 첫 납기와 품명, 품번, 수량을 볼 수 있습니다. 업체별 미입고 수량 합계도 표시합니다.
- [PC 1.4.260](https://github.com/swsgood79-beep/Tool/commit/fac0138d273ef2d900a51342b5c72979bf6fe49b) · 대표 관리자가 검사 관리자별로 미입고 현황 조회 권한을 설정할 수 있습니다. 기존 계정은 유지하고 새 계정은 기본 해제합니다.
- [PC 1.4.259](https://github.com/swsgood79-beep/Tool/commit/8a7169219c1ed35f793e50ec0989fe4116b2fd54) · 미입고 현황 · 같은 수주와 업체에서 발주번호와 품번이 같은 품목은 한 줄로 묶어 미입고 수량을 합산합니다.
- [PC 1.4.258](https://github.com/swsgood79-beep/Tool/commit/cf562db6eadfd6c48744bd667f5ff4e819a19279) · 미입고 현황 · 처음 열면 지난달 1일부터 오늘까지 발주한 내역을 조회하고 업체별 품명 옆에 품번을 표시합니다.
- [PC 1.4.257](https://github.com/swsgood79-beep/Tool/commit/f2e0cbcf8a88854f169d4318455dfc7ff9913673) · 관리자 첫 화면 · PC와 모바일에서 로그인한 관리자에게 허용된 메뉴만 상단 버튼으로 표시합니다.
- [PC 1.4.256](https://github.com/swsgood79-beep/Tool/commit/baaf8d8e7875fa64f17b15a080c3fa521bb1f48d) · 미입고 현황 · 전체 거래처에서 프로젝트별로 표시하고, 목록과 업체 팝업의 미입고 건수를 빨간 배지로 강조합니다.
- [PC 1.4.255](https://github.com/swsgood79-beep/Tool/commit/70523d1545088f3369473291b201bca912cff151) · 미입고 현황 · 수주번호, 프로젝트명, 지연 건수를 구분하고 업체 아래에 제품 목록을 들여쓰기와 연결선으로 표시합니다.
- [PC 1.4.254](https://github.com/swsgood79-beep/Tool/commit/a71f5f7a581c60b8ad5cf074a26dbcc49bb61c4d) · 미입고 현황 · 팝업 안에서 업체를 누르면 바로 아래에 제품명, 발주번호, 미입고 수량이 펼쳐집니다.
- [PC 1.4.253](https://github.com/swsgood79-beep/Tool/commit/18cb87db6f4aa6e9b2f2468f1be960cb1dce2cc8) · 미입고 현황 · 프로젝트에서 업체를 선택하면 업체명 아래에 제품명, 발주번호, 미입고 수량만 표시합니다.
- [PC 1.4.252](https://github.com/swsgood79-beep/Tool/commit/9514fe92d175d010fb27aa0199544ebc65c0c24d) · 미입고 현황 · 거래처별 발주 프로젝트 및 수주번호 검색, 프로젝트 전체 미입고 품목 조회
- [PC 1.4.251](https://github.com/swsgood79-beep/Tool/commit/531bcaea4b698238b4d380e9a7f60c24e35ba66d) · 미입고 현황 · 발주 기간과 관계없이 전체 ERP 거래처 조회 및 두 글자 검색 추천
- [PC 1.4.250](https://github.com/swsgood79-beep/Tool/commit/0f3131a8a47f52d6ba00f95400f914da7e3502b0) · 미입고 현황 · 거래처명과 발주번호 표시, 발주 기간 직접 조회 및 자동 갱신
- [PC 1.4.249](https://github.com/swsgood79-beep/Tool/commit/96f7bda7c285254b9bc816b152822b80ca9c18ba) · 대표 관리자와 검사 관리자 전용 미입고 현황 · 거래처, 프로젝트, 품번, 품명 검색 및 납기 지연 조회
- [PC 1.4.248](https://github.com/swsgood79-beep/Tool/commit/ce6ef7a510df659068a1de3bccd3f252dac9c4f8) · 업체 원본 삭제 시 연결된 수주의 공통 글과 사진 제거, 이전에 남은 글은 관리자 특이사항 화면에서 정리
- [PC 1.4.247](https://github.com/swsgood79-beep/Tool/commit/58fbf16bfc73be1a6840cfc10906798e3a73de79) · 관리자 전용 앱 수주 목록 상단에 구매팀·생산팀·가공팀 메뉴 표시 (계정 권한별)
- [PC 1.4.246](https://github.com/swsgood79-beep/Tool/commit/1cfd350bceeb7c8418b7d9191e0e29412a9ffd02) · 조립 전 수주번호로 ERP 청구 부품을 조회하고 공정검사성적서 인쇄 · 일치 및 불일치 수기 체크
- [PC 1.4.245](https://github.com/swsgood79-beep/Tool/commit/6f168b8e6184efe38d737ac4d8b532b5f8bfde88) · 가공 관리와 가공팀 목록에서 긴급 작업을 맨 위에 고정하고 정렬·스크롤 시에도 우선 표시
- [PC 1.4.244](https://github.com/swsgood79-beep/Tool/commit/f85ebf572caf7744f8308660afa15cc9e23cb39e) · PC 가공 관리 목록에서 작업 열기 오른쪽에 긴급 표시·해제 전용 열 추가
- [PC 1.4.243](https://github.com/swsgood79-beep/Tool/commit/e58bda7109ba165dd7c1be82e2d8b3154de2e293) · 가공팀 알파 앱·브라우저에서 최초 로그인 후 PC 주소가 바뀌어도 로그인 유지, 대표 관리자 기기 해제 기능 추가
- [PC 1.4.242](https://github.com/swsgood79-beep/Tool/commit/29400bfa6c139a798863da3a5785617869ad9820) · 가공팀 공용 목록에 긴급 표시·해제 추가, 가공팀 브라우저 로그인 유지 및 안드로이드 앱 재접속 개선
- [PC 1.4.241](https://github.com/swsgood79-beep/Tool/commit/cea33aec25335493f9ce2623bada45ac6174b3d1) · 가공 관리 완료 목록에 ERP 입고 확인 시각과 최신순·오래된순 정렬 추가
- [PC 1.4.240](https://github.com/swsgood79-beep/Tool/commit/0116935210d818436c1324f8c58c4d27b87518cd) · 가공 완료보고서 기본 다운로드 파일명을 전체 품번으로 지정
- [PC 1.4.239](https://github.com/swsgood79-beep/Tool/commit/89f1868cbbc357088d2e76a59594c4fb04aa2b8c) · 가공 완료보고서에서 공정별 대표사진을 작업 기록 위로 이동
- [PC 1.4.238](https://github.com/swsgood79-beep/Tool/commit/9edca5ee823b5504d8b5e898a340786ddd4481fd) · 가공 완료 알림 확인 시 입고 확인 창 재사용
- [PC 1.4.237](https://github.com/swsgood79-beep/Tool/commit/c049d02047e26cb7bb0cb48aa34f9b1cef4ae23e) · 가공팀 메뉴 접근과 가공 완료 알림 설정 분리
- [PC 1.4.236](https://github.com/swsgood79-beep/Tool/commit/b57528213295e3152cab49c369bf75d00092dd5b) · 전체 백업 진행률 막대 및 현재 작업 단계 표시
- [PC 1.4.235](https://github.com/swsgood79-beep/Tool/commit/fa7e4e840ba33ca48af0550c291c3f89fe6bc7ba) · 출하 기록 동영상 우선 표시, 파라미터 행 축소, 대표 관리자 첨부 삭제
- [PC 1.4.234](https://github.com/swsgood79-beep/Tool/commit/ebdb384ba47b5c517636bc0c82b7be7d7bc4c023) · 출하 동영상 H.264 MP4 재생본 자동 생성
- [PC 1.4.233](https://github.com/swsgood79-beep/Tool/commit/2f3ee94c6da4644e3bb77d3c6ce7120c28d6fc82) · 출하 기록의 작업자 이름 수정 완료 안내 제거
- [PC 1.4.232](https://github.com/swsgood79-beep/Tool/commit/95216e50570e3e66058b34499f2f3dd8163ac8d0) · PC 출하 기록 첨부 동영상 재생 영역 크기 조정
- [PC 1.4.231](https://github.com/swsgood79-beep/Tool/commit/94095f608d1513f9869a420bc637d72cb342be43) · 가공 작업 기록에서 ERP 입고 완료와 완료 관리자 및 시각을 별도 항목으로 표시
- [PC 1.4.230](https://github.com/swsgood79-beep/Tool/commit/5ec7d685920ec1e8027aec6a4b601f1f1ebce3c2) · 검사 신청 접수 안내 즉시 표시 및 해당 수주만 갱신
- [PC 1.4.229](https://github.com/swsgood79-beep/Tool/commit/22870b7574bae63495a58f37a350cb4cbcfe30f0) · 가공 완료보고서 A4 인쇄 하단 여백 조정
- [PC 1.4.228](https://github.com/swsgood79-beep/Tool/commit/527ea67e1ca32e07d5ddc96da3f1defb84997615) · 가공 완료보고서 사진 배치 및 A4 한 장 인쇄 개선
- [PC 1.4.227](https://github.com/swsgood79-beep/Tool/commit/664a09be62a4f9b5dbc7479cecd48b8cfc994f96) · 가공 완료보고서 공정별 공통 대표사진 및 기본 참고 이미지
- [PC 1.4.226](https://github.com/swsgood79-beep/Tool/commit/8f5e05d561177a292b88390cc53d2a0146aa43f5) · 가공 완료보고서 공정별 설비 사진 및 ERP 입고 완료 행 추가
- [PC 1.4.225](https://github.com/swsgood79-beep/Tool/commit/cafb78aa11055f3a8c73fd94c42e5de53e28870f) · PC 가공 목록 열 제목 가운데 정렬 및 전체 품번 열 확대
- [PC 1.4.224](https://github.com/swsgood79-beep/Tool/commit/0014816b61748e498a8ae80e210ba90c86304424) · PC 가공 목록 너비와 흑색 배지 배치 조정
- [PC 1.4.223](https://github.com/swsgood79-beep/Tool/commit/97f763374759fe2821e692e05228e8c63007c40f) · ERP 입고 확인이 끝난 가공 알림을 모든 관리자 화면에서 정리
- [PC 1.4.222](https://github.com/swsgood79-beep/Tool/commit/4d5153c99afc5c819d1d5b411eb40f6b55150ee6) · PC 가공 목록 너비 조정 및 좌우 여백 확보
- [PC 1.4.221](https://github.com/swsgood79-beep/Tool/commit/d7cc36708e8375b0be836855ec6d6377646027f9) · PC 가공 목록 가로폭 확장 및 품번·프로젝트 열 확대
- [PC 1.4.220](https://github.com/swsgood79-beep/Tool/commit/72c235593707aedebd1af702e66c2a4fd53a2995) · 가공 목록 기존 표 스타일 복원 및 흑색 배지 표시
- [PC 1.4.219](https://github.com/swsgood79-beep/Tool/commit/cee854f5ddb35a7874f8d9b8b225e49cec68c99a) · 가공 목록 흑색 행 구분선 대비 개선
- [PC 1.4.218](https://github.com/swsgood79-beep/Tool/commit/8b48ddaeb6baa9bdd6526c26bf00def0c84ff266) · 가공 목록 흑색 품번 강조
- [PC 1.4.217](https://github.com/swsgood79-beep/Tool/commit/aa34344985b29268e4e80951303f9e0e0c495f8a) · 모바일 관리자 출하사진 등록 상단 표시
- [PC 1.4.216](https://github.com/swsgood79-beep/Tool/commit/cc8c81ef27c2d33a0f1c26d4821dc0344b10b23f) · 관리자 출하사진 등록 및 보관
- [PC 1.4.215](https://github.com/swsgood79-beep/Tool/commit/c9f76faa544270ce20b5da3598516b2118fc8cbb) · 수주 휴지통 및 사진·내용 복원
- [PC 1.4.214](https://github.com/swsgood79-beep/Tool/commit/634e7b5883125964918d12ed981223172b4c5dcb) · 가공 완료 알림 PC에서만 받기
- [PC 1.4.213](https://github.com/swsgood79-beep/Tool/commit/04800f12d0d5eae4a5e82e6d1bb9d1bc7ee3ecad) · 휴대폰 가공 목록 프로젝트명과 수량 제목
- [PC 1.4.212](https://github.com/swsgood79-beep/Tool/commit/0c9f97307207705e666ff6b9f301e53d6ca1570d) · 절단·가공 1차·2차 완료 수량 기본값
- [PC 1.4.211](https://github.com/swsgood79-beep/Tool/commit/fcbbaebb3a9cc62c812dbd4b2926f51ccab6b588) · PC 가공 완료 알림 모두 읽음
- [PC 1.4.210](https://github.com/swsgood79-beep/Tool/commit/e3d3ab8ee221c9b7a78012de23c4c8214cde52c2) · 대표 관리자 계정 수정 및 삭제
- [PC 1.4.209](https://github.com/swsgood79-beep/Tool/commit/19d21fc1f7fdeb1703a2e1cfb8842c35a5ee065b) · 가공 작업 기록에 완료와 입고 확인만 표시
- [PC 1.4.208](https://github.com/swsgood79-beep/Tool/commit/e1d1f3eb2db7d11eaf1e379b4863314bc0910084) · 가공 작업 상세에서 ERP 입고 확인만 취소
- [PC 1.4.207](https://github.com/swsgood79-beep/Tool/commit/5885702352e38c2f35283346dbd9b9db715fba1b) · 가공 목록에서 ERP 제외 별도 표 제거
- [PC 1.4.206](https://github.com/swsgood79-beep/Tool/commit/fd0972df462c9b5ab84856aeb24cb789610d5956) · 구매 알림을 유지하면서 계정에 가공 관리 추가
- [PC 1.4.205](https://github.com/swsgood79-beep/Tool/commit/027a11f4a19c444c661b62d25cb9b13edc53d2d5) · 가공 작업 관리 목록에 발주번호와 수량 표시
- [PC 1.4.204](https://github.com/swsgood79-beep/Tool/commit/cd5bc7422dc958a1f9da18923ef2d2b3646a9174) · 브라우저를 닫아도 받는 개인 관리자 가공 PC 알림
- [PC 1.4.203](https://github.com/swsgood79-beep/Tool/commit/fbcbe47a88e043ea0968343ccbead69b3059564d) · 가공 관리자 작업자 화면 완료 알림 및 오른쪽 아래 팝업
- [PC 1.4.202](https://github.com/swsgood79-beep/Tool/commit/6c8df8d08c06a24eb528f32fac6b613d273f28ef) · 가공 관리 화면에서 작업자 화면으로 바로 이동
- [PC 1.4.201](https://github.com/swsgood79-beep/Tool/commit/0e8c84eef3c56afb0c12ade6a3a0c06b5710a13a) · 가공 관리만 허용한 관리자 로그인 후 작업자 화면 열기
- [PC 1.4.200](https://github.com/swsgood79-beep/Tool/commit/e4a3b8867f5a6a80a9f563563c4fcfe4c8bffe48) · 가공 작업 상세에 ERP 입고 처리 확인 버튼만 표시
- [PC 1.4.199](https://github.com/swsgood79-beep/Tool/commit/188b44cc2ea12d0245b6cde59a29733263956604) · 권한별 가공 관리 바로가기 · 완료 알림 및 작업 상세 배치
- [PC 1.4.198](https://github.com/swsgood79-beep/Tool/commit/501b138cc31797bb7ac7544d58bb9348c245702d) · 관리자 홈으로 팀 메뉴 이동 · 미확인 가공 알림만 숫자 표시
- [PC 1.4.197](https://github.com/swsgood79-beep/Tool/commit/cf29aeebc0851883a218e927fc2fbd51bf6f0e50) · 가공 목록 탭 순서 변경 · 전량 가공 및 입고 확인 후 완료
- [PC 1.4.196](https://github.com/swsgood79-beep/Tool/commit/d6d519c487210ff959be14dc08c2e91c9974c340) · 가공 작업 목록에 2차 완료 수량과 전체 수량 표시
- [PC 1.4.195](https://github.com/swsgood79-beep/Tool/commit/e96031a95ddcc943faf2cdd14464ebb454dd3aea) · 입고 확인 필요 탭과 수량 표시 · 가공 완료 알림 확인 후 해당 탭 열기
- [PC 1.4.194](https://github.com/swsgood79-beep/Tool/commit/1b3fdff8eacb4336ca2413b734c4cd1afdb2486e) · 가공 목록 상단에 ERP 조회 기간 표시 및 기간 설정 바로가기
- [PC 1.4.193](https://github.com/swsgood79-beep/Tool/commit/a1848e62e60c1c01a4f70b02c924b0406c745e75) · 가공 작업 상태별 행 색상 · 가공 2차 완료 붉은색 강조
- [PC 1.4.192](https://github.com/swsgood79-beep/Tool/commit/a57e5986f98864cc8b1b99d1177d114ab49e0c54) · 가공 작업 완료 보고서 품번 이름 및 공정별 열 제목 가운데 정렬
- [PC 1.4.191](https://github.com/swsgood79-beep/Tool/commit/35e15b0e7303716076fb89d69fa3fdb94185ce1c) · 가공 알림 확인 후 작업 관리 열기 · PC 가공 목록 가로 맞춤 · 가공 보고서 엑셀 배치 개선
- [PC 1.4.190](https://github.com/swsgood79-beep/Tool/commit/9b716a69416445fb6b0baaaf66df5fc485b76dfb) · 입고 확인 후 가공 취소 · 선택 작업 전 공정 한 번에 취소
- [PC 1.4.189](https://github.com/swsgood79-beep/Tool/commit/50d2cc78fa303586425707e2353f42a849885b0b) · 가공 알림 확인 즉시 반응 · 저장 대기 및 미확인 개수 갱신
- [PC 1.4.188](https://github.com/swsgood79-beep/Tool/commit/1667b0e499cc2a9ea0b77834d55886184ea1dc2e) · 업데이트 후 PC 브라우저 자동 재접속 · 가공 입고 후 수량 정정 · 보고서 정리
- [PC 1.4.187](https://github.com/swsgood79-beep/Tool/commit/38593e47fe228f6fd511728887154f8e548933f3) · 가공 완료 보고서 A4 인쇄 개선 · 대표사진과 작업표 확대
- [PC 1.4.186](https://github.com/swsgood79-beep/Tool/commit/16bab8e2a504be071fd800dee817456adff5e627) · 정상 재시작 후 같은 주소에서 브라우저 로그인 이어가기
- [PC 1.4.185](https://github.com/swsgood79-beep/Tool/commit/35ab3753df3483c190305bdf68094b14f0be14e1) · 가공 작업 시작·완료 속도 개선 · 작업 상세창 우선 갱신
- [PC 1.4.184](https://github.com/swsgood79-beep/Tool/commit/3acfa8696b2a3455a9141d3b42590a20746390cb) · PC·모바일 작업자 화면 로그인 버튼 · 계정 권한에 따른 업무 화면 연결
- [PC 1.4.183](https://github.com/swsgood79-beep/Tool/commit/fe94af46f652014de6586324f61ce9823b67c2b2) · 관리자 검사 완료 속도 개선 · 무관한 사진 다시 읽기 및 중복 읽음 저장 제거
- [PC 1.4.182](https://github.com/swsgood79-beep/Tool/commit/c82ea73494cd2741f1135072487194a8e1e02b88) · 가공 알림 확인 저장 경량화 · 전체 업무파일 재저장 제거 · 저장 대기 안내
- [PC 1.4.181](https://github.com/swsgood79-beep/Tool/commit/d63e04bf57ccbcd61ada43f44faae993fce00faf) · PC 알림 확인 중 응답 없음 개선 · 화면 갱신 저장 잠금 대기 제거
- [PC 1.4.180](https://github.com/swsgood79-beep/Tool/commit/6583123aca3f95edb13c47f036c30b159f3fd4f2) · 가공 알림 바로 테스트하기 · 버튼 한 번으로 지정 관리자에게 2차 완료 알림
- [PC 1.4.179](https://github.com/swsgood79-beep/Tool/commit/6e7f79095658be36f92f12ffddb8a36a6a5baa41) · PC 가공 완료 알림 확인 즉시 읽음·숫자 갱신 · 알림 화면 이동 수정
- [PC 1.4.178](https://github.com/swsgood79-beep/Tool/commit/efe52ed0531a8fb2adc5c4081ea6fe8c26593323) · 가공팀 목록 납기·납기순 정렬 · 작업 창 발주번호·납기 바로 표시
- [PC 1.4.177](https://github.com/swsgood79-beep/Tool/commit/17442d5cffda9108ee4264c1fceacdec00fcbdb5) · 가공팀 작업 날짜만 표시 · 관리자 날짜·시간 유지
- [PC 1.4.176](https://github.com/swsgood79-beep/Tool/commit/675ab0fdd8e171b9205e8069c50267a51a6b67e0) · 검사·가공 버튼 응답 개선 · 자동 엑셀 별도 생성 · 대표 참고사진 가공 완료 보고서
- [PC 1.4.175](https://github.com/swsgood79-beep/Tool/commit/aebb3bb6b88d52783b65e401bc491db75f86b027) · 완료 알림·발주번호 · 테스트 수신자 개별지정 · 관리자 공정 수정·취소
- [PC 1.4.174](https://github.com/swsgood79-beep/Tool/commit/c6957e67dbe452513a0c2b4f474f11a56ebdd67f) · 가공 작업창 단계별 색상 · 큰 품번·수량 · 시작·완료 버튼 개선
- [PC 1.4.173](https://github.com/swsgood79-beep/Tool/commit/bae136330023106227d4c7299b39cc2df6586b5e) · 모바일 가공 목록 3열 보기 · 품목 상세창 · 전체 열 전환
- [PC 1.4.172](https://github.com/swsgood79-beep/Tool/commit/d0feeef5d027dc6cbce3d6a05810a1365997f7b7) · 가공 표 오른쪽 빈공간 제거 · 상태 버튼·검색창 너비 정리
- [PC 1.4.171](https://github.com/swsgood79-beep/Tool/commit/4dddc41b0f52cccf69b05f8f0bddf37e2453b412) · 가공 목록 엑셀형 열 너비 조절 · 품번·프로젝트별 정렬 · 글씨 확대
- [PC 1.4.170](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/CHANGELOG.md#pc-v14170) · 가공 목록의 글자 크기와 열 폭을 조정하고 로봇 품번별로 줄을 나누어 표시합니다.
- [PC 1.4.169](https://github.com/swsgood79-beep/Tool/commit/ff5ea4df2ac7b09447ba04940a7f0ab736a818ea) · 가공팀 BASE 전체 목록 · 길이·전체 품번 표시 및 검색
- [PC 1.4.168](https://github.com/swsgood79-beep/Tool/commit/c1fbabee6f2278163e1fda02ffe0587b26ec11ef) · 가공팀 ERP 설정 분리 · 관리자 전체 메뉴의 ERP 연동 설정으로 이동
- [PC 1.4.167](https://github.com/swsgood79-beep/Tool/commit/3f6d21294d8168f8c535c51ced444467893990d5) · 출하기록 본문·특이사항·사진 통합 · 분할 수주 엑셀 한 시트 저장
- [PC 1.4.166](https://github.com/swsgood79-beep/Tool/commit/6f38c8e2fb2c889661f81f95c92a39124a7fd1db) · 분할 출고 실제 완료 정리 · 차수별 출하사진 통합 보기
- [PC 1.4.165](https://github.com/swsgood79-beep/Tool/commit/d389a43e43be7804dcb4421d21864f6d9e8587f3) · 출하사진 한도 30장→50장 · 기존 사진과 추가 사진 합산 적용
- [PC 1.4.164](https://github.com/swsgood79-beep/Tool/commit/65318fb6d95cef6eed000469e9f7987851a2ea47) · PC 출하사진 전송 전 자동 축소 · 관리자 사진 15장 전체 용량 오류 수정
- [PC 1.4.163](https://github.com/swsgood79-beep/Tool/commit/6582c9edb5ed1762c5dad38bf64cf68011546070) · 맛집 블로그 지도 복구 · 기존 초안·게시글에 위치 지도 자동 표시
- [PC 1.4.162](https://github.com/swsgood79-beep/Tool/commit/c7adcee8528b75faca82730e3a018280f061bae0) · 분할 출하 전체 차수 검사기록·사진 한 번에 보기 · 목록 사진수 전체 합계
- [PC 1.4.161](https://github.com/swsgood79-beep/Tool/commit/85f1d56b46f48cb24cb17fb0a95f843a815a4872) · 메뉴판 최대2장 자동 수집·AI 분류와 가격 분석 · 메뉴 섹션 상단 배치
- [PC 1.4.160](https://github.com/swsgood79-beep/Tool/commit/9dda45f9b68bab37877e921c63a49500c45b842c) · 네이버 플레이스 방문자·업체 사진 우선 수집 · 부족하면 블로그 사진 자동 대체
- [PC 1.4.159](https://github.com/swsgood79-beep/Tool/commit/9e6ec8c74f4501efe1b7b1a0752687e589679f50) · 식당명 기반 네이버3종수집·사진5장·Gemini1회 글작성 · 진행표시·전체복사·사진재선택
- [PC 1.4.158](https://github.com/swsgood79-beep/Tool/commit/f2ae180344ad1e3ade53eed422e18bb0edbb8ff4) · 검사 전 관리자 출하사진 추가 · 작업자 사진과 같은 출하기록에 누적 · 기존자료/APK유지
- [PC 1.4.157](https://github.com/swsgood79-beep/Tool/commit/dc7b9999427f197ec9fa30a27b4ca12f2fa353d5) · 다크모드 가독성 종합 수정 · 사급품/완료기록수정/수주·설정·표 점검 · 기존자료/APK유지
- [PC 1.4.156](https://github.com/swsgood79-beep/Tool/commit/0df1a6c209e7a790d009ecd6151b6ff8635c87a8) · 블로그형 2단계 글·사진4곳 자동 배치 · 서식 포함 복사 · 사진만 다시 찾기 · 기존자료/APK유지
- [PC 1.4.155](https://github.com/swsgood79-beep/Tool/commit/1906db4cc5b8aefbfe9580ae9996a818958d1f56) · 맛집 사진을 메뉴표 위로 이동 · 반복 참조·출처 안내 정리 · 기존자료/APK유지
- [PC 1.4.154](https://github.com/swsgood79-beep/Tool/commit/f985ab1e442e7f33d49ab82a3daf0e0aeff5b0bb) · 플레이스 자동수집·실패시API유지 · 네이버 텍스트/캡처 AI자동채우기 · 기존자료/APK유지
- [PC 1.4.153](https://github.com/swsgood79-beep/Tool/commit/e9c25eba2e78a0a5e16d66b1c6dafdf7c9792fe8) · 확정식당 Google 보충검색 · 메뉴가격/영업시간 분리조회 · 사진자동선택·썸네일대체 · 기존자료/APK유지
- [PC 1.4.152](https://github.com/swsgood79-beep/Tool/commit/02fc61ab2a3c2d2fb7f90db526ff5d77ed5ab64c) · 검색반경별 지역확장 · 동네조건 우선 · 메뉴가격 블로그15건 · 기존키/자료/APK유지
- [PC 1.4.151](https://github.com/swsgood79-beep/Tool/commit/f6fa61c7a759e2c4575367b1627980f917021342) · NAVER API HUB 주소·인증헤더 교정 · 실제 HTTP 오류 상세 표시 · 기존키/자료/APK유지
- [PC 1.4.150](https://github.com/swsgood79-beep/Tool/commit/566aa184b47f1a3b5505961de1f3c6a1036c7d61) · 네이버 지역·블로그·이미지 + Gemini 단일 JSON · 검색조건/식당직접지정 · 사진자동첨부 · 지도기본표시 · 기존자료/APK유지
- [PC 1.4.149](https://github.com/swsgood79-beep/Tool/commit/e37b6fd406002e2e5804f07aad1591da1ad4ab80) · Hydrogen 양단계16384·LOW추론 · 중단사유·추론/출력토큰·후보0피드백·실패단계표시 · 자동재시도없음 · 기존자료/APK유지
- [PC 1.4.148](https://github.com/swsgood79-beep/Tool/commit/bb91821f15e9ef8f1cf72880a1480b6e3dd3c3df) · Gemini 요청120초·전체/서버180초 · 연결원인·Google400/404상세 표시·HTTP오류본문500바이트 로그 · 기존설정/APK유지
- [PC 1.4.147](https://github.com/swsgood79-beep/Tool/commit/b3d03278f1550d62b4e9e9f506f133488d2403b4) · Hydrogen Google 검색·JSON 2단계 분리 · 카카오키 요구 제거 · 메타데이터 camel/snake 파싱·원본 진단 · APK1.0.11 유지
- [PC 1.4.146](https://github.com/swsgood79-beep/Tool/commit/34bc912d03250e618f69164539f2baf2aefdb688) · 카카오 실제 식당 조회 → Gemini3.5 소개글 → 좌표 지도 → 관리자 미리보기 후 게시 · 카카오 REST API 키 로컬 설정 추가 · APK1.0.11 유지
- [PC 1.4.145](https://github.com/swsgood79-beep/Tool/commit/827d67c2629202848c17b38fb407dc6fe15354f9) · 주변 식당 검색 출처 주소 호환성·누락 원인 구분 · 실패한 분석 횟수 표시 수정 · 자동 추가 호출 없음 · APK1.0.11 유지
- [PC 1.4.144](https://github.com/swsgood79-beep/Tool/commit/7a1704abd3624e8783889b945e84e28f1dcb3664) · 주변 맛집 글 만들기 · 주소·반경 직접 설정 · 메뉴·가격·사진·지도 검토 후 일상생활 게시 · APK1.0.11 유지
- [PC 1.4.143](https://github.com/swsgood79-beep/Tool/commit/ab66a451f8025005d064f8994d058700fa25c240) · 화면 꾸미기 선택 분류에 맞는 미리보기 · 관리자 검사 신청/완료 초단위 표시·읽기 전용 시각 확인 · APK1.0.11 유지
- [PC 1.4.142](https://github.com/swsgood79-beep/Tool/commit/a99ebbd6acab2ac23ed994bd11af3abe6be31dfc) · PC 대표관리자 화면 꾸미기: 전체 메뉴 고정 문구 검색·개별 글씨/색상 편집 · 미입고 입고예정 네 글자 · APK1.0.11 유지
- [PC 1.4.141](https://github.com/swsgood79-beep/Tool/commit/458ce8e9a0fb68eae09cdf8b5f1d2b3ac0a20676) · 미입고 날짜26.11.24 형식 한 줄 표시 · 원본 날짜/기존 화면 유지 · APK1.0.11
- [PC 1.4.140](https://github.com/swsgood79-beep/Tool/commit/87144f0dda3ba0afcfe8886927dd663537f96c77) · 좋아요 현재 글 유지 · 모바일 미입고 한눈에/큰 글씨 보기 · 뒤로가기로 팝업 먼저 닫기 · APK1.0.11
- [PC 1.4.139](https://github.com/swsgood79-beep/Tool/commit/c07b4b5c55ba624cf839a6953a98dc1848b16992) · 관리자 하단 토크 · 최종관리자 글 바로 수정/삭제 · 작업자/관리자 출고일정 미입고 조회 · APK1.0.11
- [PC 1.4.138](https://github.com/swsgood79-beep/Tool/commit/724643de84e19be08adc411efd5bdfc0025414b9) · 관리자 미입고 표 제목 고정/겹침 수정 · 발주번호를 표 제목 위에 표시 · 작업자 화면 유지 · APK1.0.11
- [PC 1.4.137](https://github.com/swsgood79-beep/Tool/commit/32d0f0885151534c41ebc0e098522a314b6332f5) · 미입고 로봇품번 강조 · 다크/밝은 화면 색상·배경·테두리 개선 · 안내 글자 없이 실제 품번만 표시 · APK1.0.11
- [PC 1.4.136](https://github.com/swsgood79-beep/Tool/commit/4b256ac0bfce05efa70a6500d8b8cf204df4050e) · 미입고 품명 고정 해제 · 품번 열 여백 축소 및 내용에 맞춘 표 너비 · 상단 검색 고정 유지 · APK1.0.11
- [PC 1.4.135](https://github.com/swsgood79-beep/Tool/commit/278a5a77138d81e69cfae30f50c62ae3734cbc75) · PC 업데이트 최신 커밋 조회로 캐시 지연 우회 · 즉시 확인 표시 및 결과 안내 · 자동 확인30초 · 기존 자료와 APK1.0.11 유지
- [PC 1.4.134](https://github.com/swsgood79-beep/Tool/commit/7b8f66daf32b52a475dc52b2bb6a2520be6c81f3) · 미입고 검색·품번 열 추가 · 관리자 발주번호 묶음 · 작업자 발주번호 숨김 · 상단 고정 및 목록 양방향 스크롤 · APK1.0.11
- [PC 1.4.133](https://github.com/swsgood79-beep/Tool/commit/00dfdb3f2075160717308a1487d83a8c10438c4e) · 자동입고 관련 메뉴·진단 코드 전체 정리 · ERP 조회 기능 유지 · APK1.0.11
- [PC 1.4.132](https://github.com/swsgood79-beep/Tool/commit/c3f39685d64fd7ba38deb08aba0f694d6c5c2ac6) · ERP 입력 도우미 제거 · 미입고 품목별 발주번호 바로 표시 · APK1.0.11
- [PC 1.4.131](https://github.com/swsgood79-beep/Tool/commit/8601f1731000517dba0f797acc276240a1f7ce6e) · PC 도우미 창 표시 보완 · 관리자 수정·작업자 겹침 수정 · APK1.0.11
- [PC 1.4.130](https://github.com/swsgood79-beep/Tool/commit/80671395b373f36d95c711274b347038bfdb042e) · 미입고 입력 도우미 다크모드 색상·가독성 수정 · APK1.0.11
- [PC 1.4.129](https://github.com/swsgood79-beep/Tool/commit/6e84b6ff1b09f33a7772d94135004e1f9b445b5a) · 미입고 선택 차단 조건 수정 · 발주 정보 누락 항목 안내 · APK1.0.11
- [PC 1.4.128](https://github.com/swsgood79-beep/Tool/commit/b7c41d5c3fed36f6c9325549822b927fbd4673ee) · 관리자 미입고 품목 선택 · ERP 입력 도우미·발주 검색 지원 · APK1.0.11
- [PC 1.4.127](https://github.com/swsgood79-beep/Tool/commit/612f2b63ebe9ede28678750646dd353ed8bbfd9f) · ERP 표의 품목 셀·체크 상태 우선 진단 · 부분 조회 명시 · APK1.0.11
- [PC 1.4.126](https://github.com/swsgood79-beep/Tool/commit/0f1ce828806fc36c54db90c0fa0b867911a9582d) · ERP 구형 표 접근성 인식 보완 · MSAA 읽기 추가 · APK1.0.11
- [PC 1.4.125](https://github.com/swsgood79-beep/Tool/commit/278b9c1b43df32f872bb9504a7b85a6070f202df) · ERP 불러오기 창 내부/하위창 인식 보완 · APK1.0.11
- [PC 1.4.124](https://github.com/swsgood79-beep/Tool/commit/84db52a58322f7c2dfe815da4b2424d4ca176e12) · ERP 입고 화면 인식 확인 · 반자동 연동 준비 · APK1.0.11
- [PC 1.4.123](https://github.com/swsgood79-beep/Tool/commit/6446968a0006514b917436b12e1a7a72ea52e2a1) · 입고 저장 로직 읽기 전용 확인 · 실제 입고등록 없음 · APK1.0.11
- [PC 1.4.122](https://github.com/swsgood79-beep/Tool/commit/cc681f0883b5044c7bdab648615aa9e4057389dd) · 수주별 ERP 검사성적서 목록 조회·엑셀 저장 · 대표 관리자 · APK1.0.11
- [PC 1.4.121](https://github.com/swsgood79-beep/Tool/commit/6e4afa8a277103f9334ee7d83b3e01188082ab2c) · 대표 관리자용 입고 과정 관찰 · 시작/종료/보호 저장 · ERP 자동 입고 없음 · APK1.0.11
- [PC 1.4.120](https://github.com/swsgood79-beep/Tool/commit/a05fa4389ca84fca6c391554f581d3d1e226252d) · 대표 관리자용 입고 연동 구조 진단 · 읽기 전용 · 실제 입고 처리 없음 · APK 1.0.11
- [PC 1.4.119](https://github.com/swsgood79-beep/Tool/commit/3473ee3b3df2417205e0033eb6edf890843a6f3f) · 기본 수주카드 미입고 현황 · 검사 버튼 옆 배치 · 정상 0건 숨김 · 출하기록·엑셀 제외 · APK 1.0.11
- [PC 1.4.118](https://github.com/swsgood79-beep/Tool/commit/1e64eff84aa007164149e985da1e2deb026ee7f5) · ERP 조회 실행 길이 초과 수정 · 자동 연결·미입고 조회 복구 · 실패 원인 표시 · APK 1.0.11
- [PC 1.4.117](https://github.com/swsgood79-beep/Tool/commit/96a776066fe06827db7601b5265bb8c7850ca4d4) · 미입고 거래처명 연결 보완 · 행별 거래처 우선·공통 마스터 확인 · 기존 기록·설정 유지 · APK 1.0.11
- [PC 1.4.116](https://github.com/swsgood79-beep/Tool/commit/966d790d4b04b78b86ef6d9ed741e055e2afb242) · 대표 관리자 가공 테스트 기록 초기화 · 보호 백업·미리보기 · 수주 전체 거래처 미입고 조회 · APK 1.0.11

</details>

## 이전 업데이트 · PC 1.4.115 · 관리자 팀 메뉴 권한과 가공 완료 알림

대표 관리자가 일반 관리자별 구매·생산·가공 메뉴 접근을 따로 저장할 수 있습니다. 기존 계정/인증 리비전/비밀번호/로그인은 자동 변경하지 않고 종전 접근을 유지합니다. 가공 2차 부분 완료 시 권한 있는 관리자 각각에게 이번 완료 수량과 잔여량을 알리고 확인 상태를 별도 보관합니다. 대표 PC는 Windows 팝업, 다른 관리자 PC는 로그인한 관리자 화면의 팝업과 선택한 브라우저 OS 알림, 등록된 휴대폰은 기존 관리자 앱 푸시를 사용합니다. 절단·1차는 알림 없이 진행 기록을 유지합니다. [설정과 동작 범위](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/TEAM-PERMISSIONS.md)

## 이전 업데이트 · PC 1.4.111 · DB 설정 해석 수정

DB 진단이 접속 전에 config_read/config_invalid로 중단되는 경우를 확인해 SQL 연결 문자열 빌더의 PowerShell 속성 접근을 .NET 접근자 호출로 변경했습니다. 설정 형식과 연결 옵션 단계를 구분하고 비밀정보 없이 고정 오류 사유만 결과에 추가합니다. 회사 ERP 설정 파일은 변경하지 않습니다. 실제 회사 DB 접속 성공은 업데이트 후 다시 진단해 확인해야 합니다. [DB 진단 사용법](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/ERP-DB-PROBE.md)

## 이전 업데이트 · PC 1.4.110 · DB 진단과 제외 목록 분리

대표 관리자 → 가공 작업 · 입고 확인 → ERP 자동 연결에 **DB 연결 확인**을 추가했습니다. 회사 PC의 기존 ERP 설정으로 연결과 테이블·열 구조만 확인하며 비밀번호와 업무 행을 결과에 넣지 않습니다. 아직 DB 자동 가져오기 단계는 아니며 실제 회사 DB 접속은 버튼 실행 결과로 확인해야 합니다. 결과는 ERP-db-check.json으로 직접 내려받습니다. 최근 ERP 엑셀에서 빠진 품목은 페이지 아래 별도 목록으로 분리하고 기존 작업 기록을 유지합니다. [진단 범위와 사용법](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/ERP-DB-PROBE.md)

## 이전 업데이트 · PC 1.4.109 · 가공 1차/2차

절단 → 가공 1차 → 가공 2차로 나눠 기록합니다. 앞 공정의 완료 수량만큼 다음 공정을 시작하고 2차 완료분만 ERP 입고 확인에 집계합니다. 팝업 너비·최대 높이를 유지하고 작은 휴대폰 화면에 다섯 열을 배치했습니다. 기존 완료·입고 기록과 진행 중 단일 가공을 보존하며 가공 1차의 과거 시각을 만들어 넣지 않습니다. 작업자 시간 숨김과 관리자 시간 기록은 유지합니다. [공정 구분과 기존 자료 처리](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/MACHINING-STAGES.md)

## 이전 업데이트 · PC 1.4.108 · 가공 화면 시간 표시

작업자 화면에서는 공정 시작·완료 시각과 상세 시간 기록을 숨깁니다. 관리자 화면에서는 시작·완료 시각과 작업 기록을 확인합니다. 저장 기록과 CSV는 유지합니다.

## 이전 업데이트 · PC 1.4.105 · 차수별 분할 출고

같은 수주의 출고 예정일이 여러 개이면 엑셀 갱신 시 **수주 카드 하나 안에 날짜순 1차·2차 출하검사**를 자동 구성합니다. 세팅검사는 공통 한 번, 출하검사·검사자·실제 완료시각·사진은 차수별로 남깁니다. 1차 사진 저장 후에도 수주는 진행 중으로 남고 모든 차수의 검사·사진을 마치면 전체 완료·보관됩니다. 최종 기록 목록은 수주 한 건이며 안에서 각 차수를 확인합니다. 일반 출고로 이미 신청/완료한 수주에 날짜가 추가돼도 기존 검사·사진을 유지하고 새 차수만 붙입니다. 달력은 각 날짜에 표시하고 수주 엑셀은 한 파일 안에 차수별 상세를 저장합니다. APK 1.0.11은 유지합니다. [분할 출고 사용법](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/SPLIT-SHIPMENT.md)

## 이전 업데이트 · PC 1.4.104 · 대표 관리자 가공팀 화면 보기

대표 관리자도 **전체 → 가공 작업 · 입고 확인 → 가공팀 화면 보기**에서 작업자 전용 화면을 볼 수 있습니다. 수주별 표·로봇품번·수량·절단/가공 진행 및 작업 기록을 같은 화면으로 확인합니다. 미리보기에서는 시작/완료를 변경하지 않으며 **가공 관리로 돌아가기**로 ERP 엑셀 가져오기·입고 확인 화면에 복귀합니다. 관리자 APK 1.0.11은 유지합니다.

## 이전 업데이트 · PC 1.4.103 · 가공팀 작업 기록

가공팀 계정으로 로그인하면 전용 화면이 열립니다. ERP 발주대비미입고현황 XLSX에서 **가공사업부 · BASE**만 읽고 발주번호·수주번호·가공품번별 수량을 합산합니다. 수주를 누르면 로봇품번/가공품번·수량·절단·가공 표가 열리고, 공정별 시작/완료 작업자와 실제 시간을 기록합니다. 일부 수량만 진행할 수 있으며 절단 완료 수량부터 가공을 시작합니다. 관리자에게 가공 완료/ERP 입고 확인 목록과 작업 기록 CSV를 제공합니다. 같은 파일 재등록·ERP 목록 누락으로 기존 작업 기록이 중복되거나 삭제되지 않습니다. **첫 단계는 XLSX 가져오기 방식이며 ERP 정기 자동 수집은 아직 연결하지 않았습니다.** 기존 APK 1.0.11은 유지합니다. [가공팀 사용법](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/MACHINING.md)

## ERP 자동 연결 · PC 1.4.108 본 프로그램 통합

[설정 순서와 범위](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/BRIDGE.md)

별도 연결 도구 없이 본 프로그램이 수집 기능을 자동 실행·종료합니다. 대표 관리자 → 가공 작업 · 입고 확인 → ERP 자동 연결 → **ERP 최초 설정**에서 처음 한 번 지정하면 저장 설정으로 재연결합니다. 성공 시 약 5분 간격으로 수집하고, ERP 미실행·최소화는 기다렸다가 재확인합니다. 자동 반영 끄기와 프로그램 종료 시 소유한 수집 프로세스도 종료합니다. 가공사업부 BASE만 반영하며 기존 작업 기록을 보존합니다. ERP는 해당 보고서를 열어 두어야 하고 메뉴·로그인·조회 조건은 자동 설정하지 않습니다. 새 통합 흐름은 실제 ERP에서 최초 결과 확인이 필요합니다. APK 1.0.11은 유지합니다.

## ERP 가려진 창 내보내기 시험 · 별도 도구

[가려진 ERP 창 시험 v0.3 다운로드](https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/Alpha-ERP-Background-Test-v0.3.zip) · [전체 소스·사용법](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/erp-bridge-check/BACKGROUND-TEST.md)

ERP 보고서를 조회해 두고 Excel 버튼 위에서 F8로 위치를 지정한 뒤, Chrome 등으로 가리고 F9를 누릅니다. v0.2 현장 시험에서 새 XLSX 저장은 성공했지만 ERP가 Excel을 자동 실행해 앞으로 표시했습니다. **v0.3은 이번에 저장한 전체 경로와 정확히 일치하는 Excel 통합문서만 닫고 원래 업무 창 복귀를 요청합니다.** 다른 문서와 Excel 프로그램 자체는 닫지 않으며 수정된 문서는 열어 둡니다. 자동으로 열린 시험 문서는 수정하지 마세요. 결과 폴더의 **ERP-background-test.json**을 대화에 첨부합니다. 엑셀이 잠깐 나타나는 것까지 막지는 못하며 닫기·복귀는 실제 PC에서 확인해야 합니다. 최소화·화면 잠금·정기 자동 수집은 아직 연결하지 않았습니다. PC 1.4.105와 APK 1.0.11은 그대로 사용하며 ZIP에 도구 전체 소스를 포함합니다.

## ERP 엑셀 자동 저장 현장 시험

[ERP 엑셀 저장 테스트 v0.4 다운로드](https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/Alpha-ERP-Export-Test-v0.4.zip) · [전체 소스·사용법](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/erp-bridge-check/EXPORT-TEST.md)

ERP 발주대비미입고현황을 조회해 두고, 저장창은 취소한 뒤 ZIP을 풀어 EXE를 실행합니다. 안내 확인 후 Excel 버튼에 마우스를 올리고 F8을 누르면 그 위치를 클릭하고 표준 저장창에 새 파일 경로를 입력해 저장을 시험합니다. 결과 폴더의 ERP-export-test.json을 대화에 첨부합니다. v0.4는 실제 키보드 입력으로 저장 경로를 전달하며 실제 회사 PC에서 XLSX 저장 성공을 확인했습니다. 저장한 파일은 PC 1.4.103의 가공 작업 관리에서 가져올 수 있습니다. 시험 도구 자체에 정기 수집/조회 조건 자동 설정/가공팀 업무 화면은 포함하지 않습니다. ZIP에 실행 파일과 전체 소스를 포함하며 실제 회사 PC에서의 클릭·저장 검증이 필요합니다. PC v1.4.102와 APK v1.0.11은 그대로 사용합니다.

## 가공팀 ERP 연동 준비 · 별도 진단 도구

[ERP 연결 진단 도구 v0.1 다운로드](https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/Alpha-ERP-Connection-Check-v0.1.zip) · [전체 도구 소스와 사용법](https://github.com/swsgood79-beep/Tool/tree/recovery-v2.39.1/recovery/erp-bridge-check)

ERP와 알파가 실행되는 회사 PC에서 PrimeERP 발주현황 화면의 버튼·목록을 자동 식별할 수 있는지 확인하는 별도 도구입니다. ZIP을 풀고 ERP 발주현황을 연 뒤 EXE를 실행하면 결과 폴더가 열립니다. 그 안 ERP-connection-check.json을 대화에 첨부합니다. 화면 구조만 로컬 저장하며 ERP 버튼 조작/자료 변경/자동 전송은 하지 않습니다. **실제 자동 수집 기능은 아직 포함하지 않습니다.** PC 프로그램 v1.4.102와 APK v1.0.11은 그대로 사용하며 ZIP에 진단 도구 전체 소스를 포함합니다. 실제 Windows/PrimeERP 실행은 현장 확인이 필요합니다.

## 이전 업데이트 · PC 1.4.102

휴대폰 수주 검색에서 키보드의 **검색/Enter를 누르면 키보드를 닫고 검색 결과 위치로 이동**하도록 수정했습니다. 관리자 브라우저·관리자 앱·작업자 화면에 함께 적용합니다. 입력 중 실시간 검색과 한글 조합, 검색어·단계 필터를 유지하고, 결과가 없으면 결과 없음 안내로 이동합니다. 검색어 지우기는 키보드를 유지하며 PC에서는 입력 포커스를 그대로 둡니다. **회사 PC를 v1.4.102로 업데이트한 뒤 휴대폰 화면을 다시 열거나 새로고침하세요. APK v1.0.11은 그대로 사용합니다.**

## 작업자 앱 설치 화면 개선 · Web 1.4.101

작업자 **앱 설치 버튼이 반응하지 않던 문제**를 수정했습니다. 네이버에서 Chrome으로 브라우저를 바꾸어 작업장 연결 정보가 없어진 경우에도 설치 안내는 항상 열립니다. 연결된 설치 주소를 복사하거나 Android에서 Chrome으로 여는 기능을 추가하고 일반 브라우저 주소의 작업장 키를 유지합니다. 브라우저가 설치 창을 제공하면 사용하고, 제공하지 않거나 취소·실패하면 메뉴로 설치하는 방법을 표시합니다. 작업자 설치 페이지를 다시 열거나 새로고침하면 적용되며 **회사 PC v1.4.100과 관리자 APK v1.0.11은 그대로 사용합니다.** [설치 안내](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/WORKER-APP-INSTALL.md)

## 이전 업데이트 · PC 1.4.100

매뉴얼 게시판도 다른 분류와 같은 **토크 제목·설명 → 다섯 게시판 메뉴 → 검색·글쓰기 → 글 목록** 구조로 통일했습니다. 매뉴얼 목록·글쓰기·상세에서도 전체/작업안내/건의사항/일상생활/매뉴얼 게시판 메뉴가 유지되고 **매뉴얼 게시판**에 선택 밑줄이 표시됩니다. 각 메뉴를 눌러 다른 게시판으로 바로 이동할 수 있으며 관리자·작업자별 경로를 유지합니다. 본문 폭과 목록 여백을 맞추고 휴대폰 작업자·앱의 하단 토크 선택 표시도 유지합니다. 기존 매뉴얼 글·첨부파일과 **파일당 300MB/글당 5개** 한도는 그대로입니다. **회사 PC를 v1.4.100으로 업데이트한 뒤 토크 화면을 새로고침하세요. APK는 v1.0.11 그대로 사용합니다.**

## 이전 업데이트 · PC 1.4.99

토크 상단의 **전체 · 작업안내 · 건의사항 · 일상생활 · 매뉴얼 게시판**을 한 줄로 정리했습니다. 넓게 나뉘던 4칸 고정 배치를 없애고 글자 길이에 맞춰 좌우 여백과 간격을 줄였습니다. 작은 휴대폰에서는 간격을 더 줄이고, 화면이 아주 좁으면 메뉴 안에서만 좌우로 이동합니다. 관리자·작업자, 밝은 화면·다크모드에 함께 적용하며 선택한 게시판의 파란 밑줄은 유지합니다. **회사 PC를 v1.4.99로 업데이트한 뒤 토크 화면을 새로고침하세요. 휴대폰 APK는 v1.0.11 그대로 사용합니다.**

## 이전 업데이트 · PC 1.4.98

매뉴얼을 **목록 → 글 상세 → 글쓰기** 형태의 일반 게시판으로 바꿨습니다. 목록에서 제목·작성자·등록일·첨부 개수를 확인하고 글을 눌러 내용을 보거나 파일을 받습니다. 글쓰기 내용 칸은 전체 폭으로 표시합니다. 첨부 한도는 **파일당 300MB, 글당 5개**입니다. 작은 조각으로 업로드하고 진행률을 표시하며 같은 조각 재전송은 중복 저장하지 않습니다. 다운로드는 큰 파일 전체를 메모리에 모으지 않고 구간 다운로드를 지원합니다. 기존 매뉴얼/첨부/권한·암호화 백업은 유지하고 APK 1.0.11은 그대로 사용합니다. PC v1.4.98을 업데이트한 뒤 매뉴얼 화면을 새로고침하세요.

## 이전 업데이트 · PC 1.4.97

**전체 → 작업 도구 → 벨트텐션값 확인 프로그램**을 관리자·작업자 공용으로 추가했습니다. 첨부 HTML의 기준표·수식을 유지하고 CSP에 맞춰 CSS/JS를 분리했습니다. 단일 Hz·Polychain MIN/MAX와 AT5 계산 불가 표시를 원본대로 제공합니다. **토크 → 매뉴얼 게시판**에는 PDF·엑셀·한글·ZIP 같은 일반 파일을 제목·설명과 함께 등록/검색/다운로드할 수 있습니다. 파일은 한 개당 20MB, 글당 최대 5개이며 관리자와 작업자 모두 등록합니다. 작업자는 작성한 브라우저의 글을 삭제하고 관리자는 전체 글을 관리합니다. 파일은 회사 PC에서 암호화 저장하고 기존 암호화 백업을 사용할 때 함께 포함합니다. 전송 중에는 업무 잠금을 잡지 않습니다. PC v1.4.97로 업데이트하고 APK 1.0.11은 그대로 사용합니다.

## 이전 업데이트 · PC 1.4.96

관리자 출하 기록 상세에 **출고일자 입력·수정**을 추가했습니다. 사진 대기와 보관 완료 모두 **출하 기록 → 해당 수주 → 출고일자 입력·수정 → 날짜 선택 → 출고일자 저장**을 사용합니다. 미정인 기존 건도 직접 날짜를 입력할 수 있고, 작업자 조회와 새로 내려받는 출하 엑셀에 반영됩니다. 사진 등록 후에도 입력 날짜를 유지합니다. 검사자·검사 완료일·보관일·사진·첨부는 바꾸지 않으며 연결된 엑셀 원본과 수주 목록의 예정일을 수정하지 않습니다. PC v1.4.96을 업데이트하고 APK 1.0.11은 그대로 사용합니다.

## 이전 업데이트 · PC 1.4.95

업체 사진 삭제 저장 시 기존 업체 복사본을 수주별 추가 사진으로 중복 계산하던 문제를 수정했습니다. 업체 사진과 구분된 실제 수주 사진으로 합계 5장 한도를 확인하고 원본 파일은 삭제하지 않습니다. 오류가 있으면 흰 오류 화면 대신 수정 화면에 안내합니다. 엑셀에서 미완료 수주 행이 빠지면 마지막 납기·검사 신청·수주 정보·사급품 수령 내역을 유지하고 **엑셀에서 제외됨 · 미완료 수주 유지**를 표시합니다. 같은 수주가 시트에 돌아오면 표시를 해제하고 새 납기를 반영합니다. 관리자 완료/숨김/삭제 기능은 유지합니다. PC 업데이트 확인으로 v1.4.95를 설치하며 APK 1.0.11은 그대로 사용합니다.

## 이전 업데이트 · PC 1.4.94

보관 완료된 출하 기록의 **세팅 작업자·출하 작업자 이름 수정**을 추가했습니다. 관리자 PC/앱에서 **출하 기록 → 해당 수주 → 작업자 이름 수정 → 작업자 이름 저장**을 사용합니다. 여러 명은 공백/쉼표로 함께 적고 각각 40자 이내로 입력합니다. 이름을 비우면 미기록 표시(—)로 돌아갑니다. 해당 출하 기록과 이후 저장하는 출하 엑셀에 반영하며 검사자·검사 완료 시각·보관일·출하사진·첨부·사급품은 유지합니다. 원래 작업자의 검사 신청 내역과 기존 월별 검사 엑셀 원본은 바꾸지 않습니다. 작업자는 수정할 수 없으며 수정된 이름만 확인합니다. PC v1.4.86 이상은 PC 업데이트 확인으로 v1.4.94를 설치하고 APK 1.0.11은 그대로 사용합니다.

## 이전 업데이트 · PC 1.4.93

출하 기록의 고객사 표시를 화면·목록·고객사 검색·출하 엑셀에서 통일했습니다. 수주명에서 띄어쓰기 뒤 숫자+축 앞부분을 고객사로 사용합니다. **은일 12축 → 은일**, **쿼드메디슨 3축, 긴급건 → 쿼드메디슨**입니다. 업체 특이사항 연결 여부와 관계없이 적용하며 고객사가 비어 있는 기존 보관 건도 다시 열면 표시합니다. 숫자+축 형식이 없으면 저장된 고객사, 명시적으로 연결된 업체 이름을 사용하고 확인할 수 없으면 항목을 숨기지 않고 미등록으로 표시합니다. 신규 검사/사진 보관 때도 같은 기준으로 고객사를 저장합니다. 기존 특이사항 연결·사진·검사일·보관일은 유지합니다. PC v1.4.86 이상은 PC 업데이트 확인으로 v1.4.93을 설치하고 APK 1.0.11은 그대로 사용합니다.

## 이전 업데이트 · PC 1.4.92

출하 기록의 특이사항에서 업체 원본 사진과 기존 복사본이 중복으로 보이던 문제를 수정했습니다. 원본과 복사본의 ID가 달라도 같은 내용이면 화면과 새 출하 엑셀에는 한 번만 표시하고 현재 업체 원본을 우선합니다. 이름이 같아도 내용이 다른 사진은 유지하며 사진 파일·검사 기록·날짜는 삭제하거나 변경하지 않습니다. 출하 기록 상세와 출하 상세 엑셀의 날짜 제목만 **출고일자**로 바꿉니다. 수주 목록·출고 일정의 **출고 예정** 표시는 유지합니다. PC v1.4.86 이상은 PC 업데이트 확인으로 v1.4.92를 설치하며 APK 1.0.11은 그대로 사용합니다.

## 이전 업데이트 · PC 1.4.91

업체 특이사항의 내용·사진 수정은 이미 보관 완료된 출하 기록과 새로 저장하는 출하 엑셀에도 반영합니다. 수주별 추가 메모·사진은 별도로 유지하고 명시적으로 수주 특이사항을 수정하면 동일 검사 건의 출하 상세도 갱신합니다. 출하사진·첨부·사급품·담당자·검사 완료일·보관일은 변경하지 않습니다. 업체 원본을 삭제하면 마지막 내용을 보관합니다.

검사 완료 화면과 출하 상세에는 검사자 이름·실제 완료 일시만 표시합니다. 하단의 자동/과거 보완 방식·보완 처리 시각/계정 표시는 빼고 출하 상세 엑셀도 같은 방식으로 정리했습니다. 내부 보완 이력은 유지합니다. 신규 검사는 관리자 완료 버튼을 서버가 처리한 시각을 저장하며 신청 시각과 구분합니다. 기존 완료 시각은 바꾸지 않습니다. PC에서 관리자 화면을 다시 열 때 유효한 로컬 대표 관리자 세션을 재사용해 기존 탭의 CSRF가 바뀌지 않도록 했습니다. 일회용 접속 티켓·계정 권한·CSRF 검증은 유지합니다. APK 1.0.11은 그대로 사용합니다.

대표 관리자 이름은 **전체 → 관리자 계정 관리 → wssong 행의 이름 수정**에서 변경합니다. 과거 검사자는 같은 화면의 **기존 검사자 기록 보완**에서 선택 또는 미기록 전체에 실제 이름을 저장합니다. 이미 기록된 이름·원래 완료일·보관일은 유지합니다. [검사자 기록 안내](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/INSPECTION-INSPECTORS.md).

PC v1.4.86 이상은 **PC 업데이트 확인 → v1.4.91 업데이트**로 설치하세요. 모의 자료의 완료 시각·PC 재접속/CSRF·원래 기록 보존·출하 XLSX 및 Chromium PC/휴대폰 밝게·어둡게 화면을 검증했습니다. 실제 회사 자료와 Windows/Android 기기 실행은 하지 않았습니다.

## 1. 프로그램 구성과 실행 조건

| 구분 | 사용하는 곳 | 주요 기능 |
|---|---|---|
| 회사 PC 프로그램 | 자료를 보관하는 주 서버 PC | 수주·검사·엑셀 저장, 외부 연결, 음성·알림, 연동·백업 실행 |
| 작업자 화면 | 공용 PC·작업자 휴대폰 | 수주 확인, 검사 신청, 비고 전달, 업체 특이사항, 출하사진, 토크 |
| 관리자 웹 화면 | 회사 PC·다른 검사자 PC | 검사 완료·반려, 수주/업체 원본 수정, 공지·기록 관리 |
| 관리자 Android 앱 | 검사자 휴대폰 | 현장 수주·검사·기록 관리, 앱 알림, 작업자 화면 보기 |

회사 PC와 프로그램은 실행 중이어야 합니다. 외부 휴대폰·다른 장소에서 접속할 때는 회사 PC의 인터넷 자동 연결이 완료되고 **휴대폰 관리자 접속 설정**도 켜져 있어야 합니다. 회사 PC가 꺼지면 이 프로그램의 웹 화면과 새 요청 처리는 사용할 수 없습니다.

작업자용 설치 화면은 웹을 홈 화면 앱으로 사용하는 방식입니다. 관리자 APK는 Android 8 이상에서 사용하며 Firebase를 연결해 자체 앱 알림을 받습니다.

## 2. 처음 실행과 업데이트

### 이미 사용 중인 회사 PC 업데이트

PC v1.4.86 이상에서는 프로그램 아래 **PC 업데이트 확인 → 새 버전 업데이트**를 사용합니다. v1.4.85 이하에서는 아래 절차를 처음 한 번 사용합니다.

1. 위의 최신 Windows ZIP을 내려받아 쓰기 가능한 폴더에 압축을 풉니다.
2. 기존 프로그램의 **종료 버튼 또는 트레이 종료**로 완전히 끝냅니다.
3. 새 `AlphaWorkComplete-Recovered.exe`를 실행합니다. 기존 운영 자료와 저장 위치를 이어서 사용합니다.
4. 이후 업데이트는 PC 창 아래 **v버전 업데이트** 버튼을 누르세요. 최신 버전일 때는 **PC 업데이트 확인**으로 표시합니다.

자료 폴더를 지우거나 빈 자료로 다시 시작하지 마세요. D드라이브 등 지정한 자료 경로도 유지합니다. 설치 폴더에 쓸 수 없거나 업데이트에 실패하면 기존 버전으로 계속 사용하며 상태 문구를 표시합니다.

### 기존 원본 프로그램에서 처음 운영판으로 전환

기존 자료를 사용하는 **같은 Windows 계정**에서 실행합니다. 첫 실행 선택창에서 기존 운영 자료 또는 테스트 자료를 선택하고, 기존 자료는 보존한 채 운영 복사본으로 시작합니다. 이후 실행은 이 운영 자료를 이어서 사용합니다. 상세 전환 안내는 [빠른 시작](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/START-HERE.md)을 참고하세요.

### 관리자 앱 업데이트

앱 상단 **⋮ → 앱 업데이트 확인 → 다운로드·설치**를 사용합니다. 기존 앱 위에 업데이트하면 로그인 연결과 설정을 이어서 사용합니다. Android의 설치 확인·앱 검사는 기기의 설치 절차입니다.

일반 화면·기능은 회사 PC 프로그램 업데이트로 반영됩니다. 앱 상단·기기 기능처럼 APK 자체를 변경한 경우에는 APK 업데이트도 필요합니다. **앱 v1.0.11은 업데이트 다운로드를 개선합니다. 이 수정은 PC 교체 없이 앱 업데이트만으로 적용됩니다. 구매팀 기능은 PC v1.4.82 이상에서 사용할 수 있습니다.**

## 3. 수주 확인과 작업자 사용

작업자 하단 메뉴는 **작업 · 출고 일정 · 업체 특이사항 · 토크 · 전체**입니다.

작업 메뉴에서 수주번호나 프로젝트명으로 검색하고 전체·세팅·출하·금일 완료 등의 목록을 확인합니다. 오늘 납기·다음 출고와 출고 일정은 연결된 납기 및 수주 상태를 기준으로 표시합니다. 날짜만 보고 판단하기 어려우면 수주 카드의 단계와 검사 완료 여부도 함께 확인하세요.

카드의 설계담당자를 누르면 휴대폰 전화 기능을 사용할 수 있습니다. 사급품 버튼은 사급품 상태·수령내역을, 특이사항 버튼은 작업 전 확인할 글·사진을 보여줍니다. 검사 신청은 카드의 **검사 화면 열기**에서 진행합니다.

수주에 전달할 내용은 해당 수주의 비고 기능으로 남깁니다. 토크 게시글과 별개로 해당 수주에 연결되는 메시지입니다.

## 4. 검사 신청부터 완료까지

**작업자의 신청과 관리자의 검사 완료를 구분합니다.** 신청 버튼을 눌렀다는 이유만으로 다음 단계가 완료되지 않습니다.

1. 작업자가 해당 수주의 검사 화면에서 이름을 확인하고 **세팅검사 신청**을 누릅니다.
2. 관리자 PC·관리자 휴대폰에 신청이 전달되고, 해당 수주는 관리자 확인 대기 상태가 됩니다.
3. 관리자가 수주 검사 화면을 열어 실제 검사를 진행합니다. 문제가 없으면 **세팅검사 완료**로 처리하고 작업자는 출하검사를 신청할 수 있습니다.
4. **출하검사 신청 → 관리자 검사 → 출하검사 완료**도 같은 방식으로 진행합니다.
5. 보완이 필요하면 관리자가 반려하고 작업자가 보완 후 다시 신청합니다. 작업 방식에 따라 세팅·출하를 함께 신청하는 기능도 사용할 수 있습니다.

관리자는 PC의 검사 신청 목록, 수주의 검사 화면, 알림의 확인 동선에서 검사 화면을 열 수 있습니다. 알림을 읽거나 검사 화면을 열기만 해서는 검사 완료가 되지 않습니다.

완료 처리는 인증된 관리자만 할 수 있습니다. 잘못 완료한 경우에는 관리자 검사 화면이나 검사 기록에서 취소/다시 열기를 사용합니다. 단순히 알림 읽음 여부를 바꾸는 것과 검사 완료 취소는 별도 기능입니다.

## 5. 관리자 계정·앱 로그인·화면 전환

대표 관리자 아이디는 **wssong**이며 기존 비밀번호를 사용합니다. 동료 검사자는 대표 관리자의 **전체 → 관리자 계정 관리**에서 개인 계정을 만들어 사용합니다. 비밀번호는 8자 이상으로 설정하고 개인 계정은 내 비밀번호 변경을 사용할 수 있습니다. 계정 관리 등 일부 설정은 대표 관리자만 사용할 수 있습니다.

관리자 앱 하단 메뉴는 **작업 · 출고 일정 · 검사 · 토크 · 전체**입니다. 상단에는 현재 로그인 담당자와 로그아웃 버튼이 표시됩니다.

한 번 로그인하면 **직접 로그아웃할 때까지 유지**합니다. 다른 앱을 쓰다 돌아오면 기존 업무 화면을 사용하고, 앱을 완전히 종료했다 켜면 저장된 로그인 연결을 서버에서 확인해 접속합니다. 매번 비밀번호나 지문을 요구하지 않습니다. 연결이 잠시 안 되면 연결 화면에서 재시도합니다.

처음 로그인하거나 직접 로그아웃한 경우에는 아이디·비밀번호 화면이 나옵니다. 지문 버튼은 저장된 계정 연결이 있을 때 사용할 수 있으며 사용자가 직접 눌렀을 때만 인증창을 엽니다. 지문 데이터나 비밀번호를 저장하지 않습니다. 계정/기기 연결 해제, 비밀번호 변경, 앱 데이터 삭제 등으로 저장 연결이 무효화되면 재로그인이 필요합니다.

**작업자 화면 보기:** 상단 ⋮ 또는 전체 메뉴에서 작업자 화면으로 전환하고 같은 위치에서 관리자 화면으로 돌아옵니다. 화면을 바꿔도 관리자 로그인과 앱 알림 연결은 유지합니다.

**로그아웃:** 해당 휴대폰의 저장 로그인·지문 연결·앱 알림 연결을 해제합니다. 다른 관리자 휴대폰과 독립된 PC 로그인은 유지합니다.

## 6. 관리자 PC·휴대폰·공용 PC 알림

작업자가 검사 신청이나 비고를 남기면 설정된 PC·휴대폰 연결로 전달됩니다. PC 프로그램은 Windows 알림/음성 설정을, 관리자 APK는 Android 앱 알림을 사용합니다.

관리자 앱에서 최초 한 번 [Firebase 설정](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/ANDROID-ADMIN-SETUP.md)을 완료하고 알림 권한을 허용합니다. 다른 검사자는 같은 회사 연결에 개인 관리자 계정으로 로그인하면 되며 각자 Firebase 프로젝트를 만들 필요가 없습니다. 앱 상단 **⋮ → 알림 소리·진동 설정**에서 Android 설정을 열어 소리를 바꿀 수 있습니다.

공용 PC에서는 작업자 화면의 **공용 PC 음성 알림**을 켜고 미리듣기로 스피커를 확인합니다. 긴급공지 음성 방송을 들을 PC는 긴급공지 음성 수신도 켭니다. 브라우저의 소리 허용·절전·백그라운드 실행 상태에 따라 수신·재생이 영향을 받을 수 있습니다. 미리듣기가 된다는 것만으로 실제 신청 수신까지 확인된 것은 아니므로 시험 신청도 확인하세요.

검사 알림이 왔을 때는 알림의 수주번호·신청자를 확인하고 해당 검사 화면에서 처리합니다. 앱 알림과 삼성 인터넷/Chrome 웹 알림은 서로 다른 알림 설정입니다.

## 7. 업체 원본 특이사항과 수주별 메모

관리자 앱에서는 **전체 → 업체 특이사항 관리 → 해당 업체의 업체 특이사항 수정**으로 들어갑니다. 전체 메뉴의 기존 업체 특이사항 위치에서 원본 관리 화면이 열립니다.

- **업체 원본:** 업체에 공통으로 사용하는 글·사진입니다. 원본 수정 후 업체 수정 저장을 누릅니다.
- **수주 연결:** 수주 등록/수정에서 업체 원본을 불러오고 자동 반영을 연결하면 원본 변경을 해당 수주에 반영합니다.
- **수주별 추가 메모:** 해당 수주에만 필요한 내용을 따로 남깁니다. 업체 원본이 바뀌어도 유지합니다.
- **작업자 조회:** 업체 특이사항 메뉴에서 등록된 업체의 글·사진을 검색해 확인합니다. 작업자는 업체 원본을 수정하지 않습니다.

업체 원본은 글 5,000자, 사진 합계 5장까지 사용합니다. 업체 원본 삭제 시 연결된 수주에는 마지막 내용이 남도록 처리합니다. 보관 완료된 출하 기록의 과거 정보는 현재 업체 원본과 구분해서 확인하세요.

## 8. 출하사진 등록과 출하 기록

관리자가 출하검사를 완료한 수주는 **출하 기록 → 출하사진 필요** 목록에서 확인합니다. 작업자는 해당 수주를 열어 완성 상태·포장 등 필요한 사진과 선택 메모를 등록합니다. 사진을 등록하면 **보관 완료**로 넘어갑니다.

**수주 한 건당 사진은 총 30장, 한 장당 업로드 제한은 8MB입니다.** 사진은 긴 변 1,600px 이내의 JPEG로 줄여 저장합니다. 보관 완료 후 빠뜨린 사진도 기존 사진을 포함한 30장 범위에서 추가할 수 있습니다. 사진을 확대하면 좌우 넘김으로 다음 사진을 볼 수 있습니다.

출하 기록에서는 수주번호·프로젝트명·고객사 검색, 전체/이번 달/지난달/기간 지정, 월별 정렬과 페이지 이동을 사용합니다. 보관 완료의 기간 분류는 **최초 보관 날짜 기준**입니다.

보관에는 사진뿐 아니라 수주 정보, 설계담당자, 세팅·출하 작업자와 검사 날짜, 해당 시점의 특이사항·사급품 상태/수령내역도 포함됩니다. 연결 납기표에서 수주가 사라지거나 출고 예정일이 바뀌어도 보관한 기록은 남습니다.

보관 자료 삭제와 검사 완료 취소는 서로 다른 작업입니다. 보관 사진을 삭제했는데 현재 수주의 검사가 완료 상태이면 출하사진 필요로 돌아갈 수 있습니다. 그 수주의 검사 완료도 취소하면 해당 검사 주기의 사진 대기 항목을 정리합니다. 과거 보관 완료 기록은 관리자 보관 관리에서 별도로 확인합니다.

## 9. 공지사항·긴급 음성 방송·토크

관리자는 공지사항 관리에서 제목·내용·사진과 게시 여부를 등록합니다. 긴급공지는 강조 테두리로, 일반공지는 일반 공지 색상으로 구분하고 작업자 화면에서 확인합니다.

긴급공지의 **음성 방송**을 누르면 수신 중인 공용 PC에 방송 요청을 보냅니다. 공용 PC의 브라우저·스피커·음성 수신 설정을 확인하세요. 공지 내용을 변경한 것과 방송 버튼을 누른 것은 별도 동작입니다.

토크는 **전체 · 작업안내 · 건의사항 · 일상생활**로 구분합니다. 글·사진·댓글·좋아요를 사용하며, 제목을 누르면 게시글 상세가 열립니다. 작성자는 해당 브라우저에서 작성한 글을 수정·삭제하고 관리자는 게시글·댓글을 정리할 수 있습니다.

토크 메뉴의 숫자는 읽지 않은 글 수입니다. 같은 기기·브라우저의 읽음 기록을 사용하며 브라우저 데이터 삭제·다른 브라우저에서는 읽음 상태가 달라질 수 있습니다.

## 10. 납기표·사급품·엑셀·시장 정보

연결된 납기표는 수주번호로 수주와 납기·사급품 정보를 연결합니다. 납기 연동 상태와 최근 조회 결과는 관리자 설정에서 확인합니다. 사급품 수령 상태의 버튼을 누르면 연결된 사급품 수령내역에서 **종류·제조사·품번·수량**을 확인하고, 내용이 많으면 표 안에서 스크롤합니다.

검사 기록 엑셀 연결은 업무 자료를 출력용 운영 사본에 저장하는 기능입니다. 엑셀 한 파일이 프로그램의 모든 수주·사진·계정 정보를 대신하는 것은 아닙니다. 납기표 연동, 수주 엑셀 일괄등록, 완료 기록 엑셀 저장은 각각 다른 기능입니다.

시장 정보는 코스피·코스닥, 비트코인·이더리움, 원·달러 환율을 표시합니다. 지수 등락률은 표시 지수와 그 기준일의 **직전 거래일 종가**로 계산하고 코인은 UTC 전일 종가 기준을 사용합니다. 기준 자료가 확인되지 않으면 등락률은 —로 표시합니다. 마지막 자료/지연 표시와 기준시각을 함께 확인하세요.

## 11. 자료 저장 위치와 백업

수주·사진·공지·토크·설정은 **회사 PC에 설정된 운영 자료 폴더**에 저장합니다. 휴대폰이나 다른 PC에서 올린 자료도 연결된 회사 PC에 보관됩니다. 실제 저장 위치는 회사 PC의 관리자 화면에서 **전체 → 자료 저장 위치**로 확인합니다.

D드라이브 등으로 옮기려면 비어 있는 전용 폴더를 지정하고 다음 실행부터 사용할 위치로 예약합니다. 프로그램을 완전히 종료한 뒤 다시 실행하면 복사·검증 후 전환합니다. 기존 자료 폴더는 보존됩니다. 기본 운영 위치는 `%AppData%\AlphaWorkCompleteRecovered`이며, 이미 별도 경로를 지정했다면 그 설정을 사용합니다.

일부 업무 파일·사진은 보호된 형식으로 저장되어 탐색기에서 일반 JPG처럼 보이지 않을 수 있습니다. 사진 확인은 프로그램을 사용하고, 전체 자료 이전은 지원하는 백업/복원 절차를 사용하세요.

GitHub 백업을 설정한 경우 사진·동영상·첨부파일과 업무 자료를 200MiB 단위로 분할·암호화해 Releases에 보관합니다. 전체 256MB 제한을 없앴으며 최근 정상 3세트를 유지합니다. [분할 백업 안내](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/BACKUP-SETS.md)를 참고하세요. **공개 개발 소스 저장소와 회사 자료 백업은 구분됩니다.** 복구키는 PC 밖에도 보관합니다. 새 PC/다른 Windows 계정으로 주 서버를 옮길 때는 Windows 계정에 묶인 보호 자료를 고려해 암호화 백업 복원을 사용합니다.

다른 검사자가 별도 PC에서 접속하려는 경우에는 주 서버를 옮길 필요 없이 현재 회사 서버의 관리자 주소에 자기 계정으로 로그인하면 됩니다.

## 12. 자주 확인할 문제

| 증상 | 먼저 확인할 내용 |
|---|---|
| 외부에서 접속되지 않음 | 회사 PC·프로그램 실행, 인터넷 연결, 현재 접속 주소와 연결 상태 |
| PC 업데이트 후 화면이 예전 상태 | 새 EXE로 실행했는지 확인. 앱이 저장/입력 중이면 자동 화면 갱신이 보류될 수 있음 |
| 앱을 열 때마다 비밀번호를 요구함 | APK 버전과 로그인 유지 상태, 직접 로그아웃/계정 연결 해제 여부 확인 |
| 앱 알림이 오지 않음 | Firebase 최초 설정, 앱 알림 권한/앱 알림 켜짐, 개인 계정 상태, 시험 알림 |
| 공용 PC 미리듣기는 되는데 신청 음성이 안 남 | 실제 신청 수신/음성 연결 상태, 브라우저 절전·백그라운드 상태 확인 |
| 다크모드 일부가 밝게 보임 | 전체 → 화면 밝기 선택, PC v1.4.82과 APK v1.0.11 적용 여부 확인 |
| 출하 기록이 검색되지 않음 | 출하사진 필요/보관 완료 탭, 검색어, 최초 보관 날짜 기간 조건 확인 |
| 사진 파일이 탐색기에서 안 보임 | 운영 자료 경로와 프로그램 내 보관 자료 확인. 보호 파일 형식일 수 있음 |

## 13. 소스·빌드·검증 범위

현재 운영판의 Go 소스는 이 폴더와 소스 ZIP에 있습니다. Android 소스는 `android-admin/`, 기능별 검증 자료는 `audit/`에 있습니다. 서명키·Firebase 서비스 계정 비밀키·회사 운영자료는 공개 소스에 포함하지 않습니다.

이 프로그램은 **복구 운영판 계열**입니다. 원본 v2.x 실행파일에서 원래 소스를 100% 동일하게 복원한 것이라는 뜻은 아닙니다. 현재 구현·제한과 검증 결과는 버전별 `audit/RECOVERY-*.md` 및 빌드 manifest로 확인합니다.

Go 1.27.3 이상에서 Windows GUI 빌드 예시:

```powershell
$env:GOOS='windows'; $env:GOARCH='amd64'; $env:CGO_ENABLED='0'
go build -trimpath -buildvcs=false -ldflags='-s -w -H=windowsgui' -o AlphaWorkComplete-Recovered.exe .
```

Android는 Java 17·Android SDK 35와 별도 서명 설정을 사용합니다. 자세한 내용은 [Android 소스 안내](android-admin/README.md)를 참고하세요. 소스 ZIP의 파일 체크섬과 배포 EXE 동일 재빌드 기록은 다운로드 목록에 함께 보관합니다.

자동 테스트·브라우저 검증·서명 확인과 실제 Windows/Android 기기 실행은 구분합니다. 물리 기기의 알림·지문·카메라·설치·절전 동작은 해당 환경에서 확인해야 합니다. 변경 이력은 [CHANGELOG.md](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/CHANGELOG.md)에 보관합니다.

### 휴대폰에서 사진 추가

관리자 APK 1.0.11의 ‘앨범에서 선택’을 누르면 **갤러리에서 선택 · 파일에서 선택 · 카메라로 촬영**이 나옵니다. 삼성 갤러리가 설치되어 있고 사진 선택을 지원하면 직접 열며, 다른 기기는 갤러리 선택 창을 사용합니다. 촬영 버튼은 카메라를 바로 엽니다. 파일 선택은 Android 문서 선택기를 사용합니다. 갤러리·구글 포토에서 선택한 JPG/PNG/GIF/WebP를 추가할 수 있고, HEIC는 JPG로 변환해야 합니다.

사진을 선택하면 추가 장수와 미리보기를 확인한 후 ‘추가 사진 저장’을 누릅니다. 모바일에서 가상 파일 목록 생성에 의존하던 처리를 제거했습니다. 오류가 나면 선택한 사진을 유지하므로 다시 저장할 수 있습니다. 성공이 확인된 뒤에만 화면을 이동합니다. 수주당 기존 사진과 합쳐 최대 30장, 각 8MB이며 원래 보관일과 기존 사진은 유지합니다. 실제 삼성 기기의 갤러리 실행은 기기에서 확인해야 합니다.

### 출하사진 일부만 삭제

관리자 앱·PC에서 **전체 → 출하 기록 → 보관 완료 → 해당 수주 → 사진 아래 ‘삭제’**를 누릅니다. 선택한 사진을 확인하고 ‘이 사진 삭제’를 누르면 한 장만 삭제합니다. 취소하면 변경하지 않습니다. 일반 작업자에게는 삭제 버튼이 없습니다. 나머지 사진·담당자·검사 완료 상태·최초 보관일은 유지됩니다. 추가하려고 선택해 둔 사진이 있으면 먼저 저장하거나 추가를 취소해야 합니다.

마지막 사진 삭제는 기존 전체 삭제와 같은 기준입니다. 현재 검사 완료 수주에 연결되어 있으면 ‘출하사진 필요’로 되돌아갑니다. 현재 수주와 같은 검사 주기로 연결되지 않은 과거 보관 기록이면 마지막 사진과 보관 자료를 함께 삭제합니다. 확인창에 해당 동작을 표시합니다. 저장 성공 후 다른 곳에서 참조하지 않는 사진 파일도 정리합니다.

## 14. 구매팀 호출

별도 앱을 설치하지 않습니다. 현재 앱에 구매팀 계정으로 로그인하면 **호출 목록 · 완료 내역 · 전체**만 표시됩니다. 검사 관리자는 기존 화면을 그대로 사용합니다. 권한은 서버에서도 분리하며 구매팀 계정은 검사/수주 관리 주소에 직접 접속해도 사용할 수 없습니다.

대표 관리자에서 **전체 → 관리자 계정 관리 → 계정 권한 ‘구매팀 · 호출 전용’**으로 실제 담당자의 계정을 만들고 **구매팀 호출·알림 설정**에서 수신 담당자를 지정합니다. 구매 담당자는 같은 앱 v1.0.11에 로그인하고 알림을 허용합니다. 기존 Firebase를 재사용하며 새 프로젝트·별도 Android 앱 등록은 필요 없습니다. 자세한 절차는 [구매팀 호출 시작하기](https://github.com/swsgood79-beep/Tool/blob/recovery-v2.39.1/recovery/server-v2.39.1/PURCHASING-SETUP.md)를 참고하세요.

작업자는 수주카드에서 **구매팀 호출 → 이름 확인 → 구매팀에 호출 보내기**로 끝납니다. 요청 종류/메모/작업자 호출 내역은 없습니다. 구매 담당자에게 수주번호·제품명·호출자·접수시간을 전달하고, **완료하고 다음 호출 보기**로 오래된 미완료 건부터 처리합니다. 완료 내역은 회사 PC 자료에 보관됩니다. 같은 사람의 처리 전 중복 호출과 응답 유실 재전송은 중복 등록하지 않습니다.

구매팀 호출 알림과 기존 검사 알림은 계정·알림 채널로 분리됩니다. 구매팀도 관리자와 동일하게 기기별 로그인 연결을 사용하여 직접 로그아웃하기 전까지 앱 종료·재시작·업데이트 후 로그인을 복구합니다. 같은 APK인 만큼 앱 자체 업데이트는 공통으로 안내됩니다. 회사 PC·프로그램·인터넷은 계속 실행되어야 합니다. 실제 휴대폰 잠금화면/FCM 동작은 기기 확인이 필요합니다.

## 15. 앱 업데이트가 바로 시작되지 않을 때

앱 v1.0.11은 ‘업데이트’를 누르면 로그인·작업 입력 상태와 무관하게 다운로드를 바로 시작하고 진행률을 표시합니다. 다운로드는 입력 내용을 지우지 않으며, 설치 단계만 로그인 연결이나 저장 작업이 끝날 때까지 기다립니다. 인터넷의 일시적인 오류는 최대 3회 자동 재시도하고, 실패 시 ‘다시 시도’ 버튼을 제공합니다.

완료된 APK와 동의한 업데이트 요청을 앱 캐시에 보관합니다. 화면 재생성·재실행 시 상태를 읽고 파일을 다시 검증해 이어갑니다. 설치 창을 취소하거나 ‘나중에’를 누른 경우에는 **⋮ → 앱 업데이트 확인**에서 다시 설치할 수 있습니다. Android가 앱 프로세스를 종료한 미완료 다운로드는 재실행 후 다시 받으며, 파일 캐시를 Android가 삭제한 경우에도 다시 다운로드해야 합니다. 캐시 재사용 시에도 SHA-256·패키지·새 버전·기존 서명을 확인하고, Android 설치 확인은 사용자가 누릅니다.

이 수정은 앱에 포함되므로 기존 앱에서 업데이트가 계속 실패한다면 표의 **APK 다운로드**로 v1.0.11을 받아 기존 앱 위에 설치하세요. 앱을 삭제할 필요가 없으며 기존 로그인·계정·알림 설정은 유지합니다. PC 프로그램이 v1.4.82이라면 이번 다운로드 수정만을 위해 PC를 교체할 필요는 없습니다. 실제 휴대폰의 설치·복귀 흐름은 기기 확인이 필요합니다.
