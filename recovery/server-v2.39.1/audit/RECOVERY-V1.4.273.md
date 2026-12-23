# 알파 PC 1.4.273 · 작업자 사진 등록 속도 개선

진행 중인 수주의 **출하사진 미리 등록**을 누르면 수주번호와 프로젝트명, 촬영과 앨범 선택 버튼이 먼저 나옵니다. 등록된 사진은 아래에서 확인합니다. 검사 승인 후 같은 수주의 출하기록으로 넘어가는 기준은 1.4.272와 같습니다.

작업자 사진 등록 화면에서 사용하는 정적 스타일과 스크립트만 버전별로 묶어 전송합니다. 브라우저가 지원할 때 gzip을 적용합니다. 업무 데이터, 사진, 접속 정보, 저장용 토큰은 묶음에 들어가지 않습니다. 사진을 불러올 때 브라우저의 지연 로딩을 사용합니다.

복구 빌드 방법은 1.4.272와 같습니다. Windows 빌드와 작업자 사진 등록 회귀 시험은 아래 명령으로 실행합니다.

```
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -H=windowsgui" -o AlphaWorkComplete-Recovered.exe .
WORKER_PHOTO_BROWSER=1 go test -count=1 -v -run 'TestWorkerEarly|TestWorkerFast' .
```
