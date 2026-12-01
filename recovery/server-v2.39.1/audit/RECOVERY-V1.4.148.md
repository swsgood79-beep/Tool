# PC1.4.148 Gemini 타임아웃/원본 연결·HTTP 오류 표시

기준 정식147:a6568f5. 별도 work-pc-v1.4.148에서 작업. review-food-code-v1.4.147 코드MD 브랜치는 별도 보존.

사용자 명시 요구: http.Client55→120초, 검색 전체context110→180초, client.Do 원본오류 로그/사용자원인표시, 비200응답 본문최대500바이트 로그 및400/404상세메시지, main http.Server WriteTimeout60→180초.

구현 완료:
- nearby_food_gemini.go:위 시간값 변경, 원본 연결오류를 [food-gemini] request error 로그와(원인:...)로 표시. 비200은본문을최대500바이트만읽고상태+본문을기록,완전한Google JSON이면error.message를사용하고아니면본문앞부분을400/404원인표시에사용. 401/403/429등도본문로그확인가능. 응답항상close. 키가원인/본문에섞이면가림.
- main.go WriteTimeout180초, 다른서버timeout유지.
- 화면대기안내최대3분(새148JS), production.go148.

검증 진행:
nearby_food148_test.go에실제기다리지않고요청Contextdeadline으로120/180예산확인,연결TLS오류원인·로그보존,400/401/403/404/429/500/302본문로그·400/404상세UI·500바이트read상한·키마스킹·bodyclose 검증 추가.

다음:단위/브라우저합성화면/전체Go/race/vet/Windows빌드,소스+메모중간푸시,148신규ZIP/소스재빌드/공개다운로드검증. 최종답변에두파일변경코드제시. 실API/회사PC연결오류원인은실제에러상세가없어아직미확정.운영로그/실제주소/키/DB결과공개금지. 기존Gemini키/주소/계정/권한/수주/작업/검사시각/ERP조회전용/APK1.0.11 유지.143검사시각운영원인미확정유지.
