# 업무 프로그램 소스 복구

현재 공개 배포된 버전을 기준으로 모은 개발용 소스입니다. 알파 PC와 관리자 앱은 [기존 복구 브랜치](https://github.com/swsgood79-beep/Tool/tree/recovery-v2.39.1/recovery/server-builds)에 보관합니다. 이 브랜치의 커밋은 각 프로그램의 자동 업데이트에 영향을 주지 않습니다.

| 프로그램 | 버전 | 소스 폴더 | 복구 대상 |
|---|---|---|---|
| 구매재고 | 0.36 | [purchase-inventory](purchase-inventory) | PC와 휴대폰 실사·수기 차감, 백업과 복원 |
| POP 공정 도우미 | 0.13 | [pop-assistant](pop-assistant) | 공정 조회와 등록 |
| 공정검사 성적서 | 1.8.4 | [order-inspection](order-inspection) | 성적서 작성, 편집과 인쇄 |
| ERP 검사성적서 자동화 | 0.51 | [erp-autoinput](erp-autoinput) | Python 프로그램, 업데이트용 모듈과 Go 실행기 |
| 미입고 현황 단독판 | 0.3 | [pending-mobile](pending-mobile) | 마지막 공개 단독판의 PC 프로그램과 웹 화면 |

현재 미입고 화면의 변경은 알파 PC 복구 브랜치에서 진행합니다. 구형 단독판은 이력 보관용입니다. 자동 연결을 시작하거나 실제 자료로 실행할 필요 없이 아래 순서로 빌드할 수 있습니다.

## 소스 복구와 검증

1. 브랜치 전체를 내려받아 빈 작업 폴더에 풉니다. Git으로 받을 때는 아래 명령을 사용합니다.
2. Python 3.10 이상, PowerShell 7.4.6 및 Go 1.27.4를 준비합니다. 빌드 명령에서 쓰는 프로그램 이름은 각각 python, pwsh, go입니다. 기준 빌드는 Linux x64에서 Windows용으로 만들었습니다.
3. 루트에서 아래와 같이 파일을 검증한 뒤 원하는 프로그램을 빌드합니다.

```sh
git clone --single-branch --branch program-sources https://github.com/swsgood79-beep/Tool.git program-sources
cd program-sources
python verify.py
python restore.py
```

구매재고만 만들려면 마지막 명령으로 `python restore.py purchase-inventory`를 사용합니다. 다른 프로그램도 폴더명으로 지정합니다. 검증은 Python 표준 라이브러리만 사용합니다. C# 빌드는 처음에 NuGet의 .NET Framework 4.8 참조 파일과 Windows SDK 등 지정한 세 패키지를 받아 SHA-256을 확인합니다. 이 과정에서 생성한 .refs 폴더는 다음 빌드에서 재사용합니다.

[releases.json](releases.json)에 각 공개 ZIP의 고정 주소, 커밋, 파일 해시와 빌드 경로가 있습니다. 빌드한 실행 파일의 SHA-256이 기존 공개 ZIP 안의 실행 파일과 일치할 때 PASS를 표시합니다. 원본 그대로 복구했는지 확인하기 위한 검사이므로 소스를 수정한 뒤에는 해시가 달라질 수 있습니다. 기존 버전은 보존하고 새 버전으로 검증하세요.

## 성적서 자동화 0.51

Go 실행기는 erp-autoinput/ERP_AutoInput.exe로 생성됩니다. 원본 Windows 배포 ZIP에서 ERP_AutoInput/runtime 폴더를 실행기 옆으로 복사해야 Windows에서 실행할 수 있습니다. Python 모듈과 Go 소스는 해당 ZIP에 들어 있는 버전으로 보관했습니다. 업데이트 파일의 진입점은 기존 공개 PYZ에서 가져왔습니다. 재생성한 PYZ의 압축 시각은 달라질 수 있으므로 모듈별 내용으로 비교합니다. 새 파일에는 기존 배포 서명을 재사용하지 마세요.

## 복구 범위

다섯 프로그램의 공개 실행 파일을 다시 빌드해 모두 같은 SHA-256을 확인했습니다. 실제 ERP 접속, 저장, 공정 등록 및 인쇄는 수행하지 않았습니다. 이 브랜치는 공개 버전의 프로그램 복구용입니다. 실재고, 수주, 사진, 설정, 계정 등 운영 자료와 비공개 서명키는 별도 관리해야 합니다. 업데이트의 진위를 검사하는 공개키는 소스에 포함됩니다. 기존 설치본이 새 업데이트를 신뢰하려면 원래 서명키가 필요합니다.

## 구매재고 휴대폰 연결

구매재고 0.36의 고정 페이지 소스는 `purchase-inventory/mobile`에 있습니다. 이 폴더에서 `node build.mjs`를 실행하면 Worker 파일이 생성됩니다. D1 연결 이름은 `DB`이며 초기 표는 `drizzle/0000_links.sql`에 정의되어 있습니다. 복구 시 기존 사이트 주소를 유지하세요. 다른 주소를 쓰려면 PC 소스의 `WarehouseLink.Site`도 변경해야 합니다. 전용 링크와 실제 재고, 비밀번호는 포함하지 않습니다.

## 구매재고 0.36 관리자 비밀번호 재설정

구매 PC의 **비밀번호 설정 → 비밀번호 재설정**에서 경고를 읽고 **재설정 계속**을 선택한 뒤 새 비밀번호를 두 번 입력합니다. 기존 비밀번호와 별도 인증은 요구하지 않습니다. PC 프로그램을 사용할 수 있는 사람은 누구나 재설정을 할 수 있습니다. 휴대폰에는 재설정 메뉴가 없습니다.

새 비밀번호를 저장해도 기존 재고와 내역, 휴대폰 전용 링크는 그대로 유지됩니다. 기존 백업 파일의 암호는 바뀌지 않습니다. 재설정 후 새 비밀번호로 새 백업을 만들어 두세요.
