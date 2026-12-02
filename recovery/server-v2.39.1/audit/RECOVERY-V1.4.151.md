# PC151 NAVER API HUB 인증/주소 교정
완료: 세검색경로와format=json, NCP키헤더 적용. 비200 최대300바이트 원문+상태를 기존안내뒤표시, 자격증명반사마스킹. 기존저장키·Gemini단일JSON/사진·지도/권한·자료/APK유지. 수정파일nearby_food_naver.go/test.go,production.go,nearby-food.html,NEARBY-FOOD.md.
검증예정: 전검색종류헤더/주소/format,400/401/403/404/429/500 상세/300바이트/키가림, 전체Go/race/browser/vet/Linux·Windowsbuild/소스일치/공개updater. 실제키/원문운영오류는공개하지않음. 다음: 테스트후151패키징·공개검증.

검증체크포인트: Linux go build,Windows GUI cross-build,양OS vet,관련race5.830초,실제Chromium 합성전체흐름21.132초통과. API HUB 헤더/주소/format 세종류검증,오류6상태/최대300바이트/키반사 가림/호출자쿼리보존검증통과. 실제화면PNG는가상자료(지도/사진/API합성). 전체Go와패키징/소스재빌드/공개검증남음.

최종 검증: 전체Go95.752초통과. 오류원문 정확히300바이트까지만읽는별도회귀검증0.345초통과. 소스체크포인트후패키징/소스재빌드/공개updater검증진행. 실제HUB실패원문은수집하지않았고합성오류만검증.
