# PC1.4.150 네이버 OpenAPI 지역·블로그·이미지 + Gemini JSON 단일 호출
기준149:460d9c6. work-pc-v1.4.150. 사용자 최신 명시 요청으로 공급자 전면교체.
구현:nearby_food_places.go 및 구공급자전용 테스트/미사용JS·CSS삭제. FoodSettings에NaverClientIDCipher/NaverClientSecretCipher/Keywords,조사별Criteria/TargetNames는json:"-"인임시필드. 기존알수없는JSON필드는기본Unmarshal로무시. 새카카오/Google검색도구/SearchEntry필드없음. 기존수주/작업/검사/계정/권한/ERP조회전용보존,기존Food글이름·주소·사진은유지하고지도는이름주소검색으로표시.
네이버지역local.json(display5/comment,직접식당명별display1),지역명추출/HTML제거/도로명우선/정확한지정식당명확인/중복제거. 식당별blog.json(display5/sim),image(display3/sim/large),HTTPS후보/thumbnail저장. 인증은고정헤더,리다이렉트금지/본문2MB제한/실패를없음으로숨기지않음.
Gemini 단1회 JSON/LOW/8192,목록ID고정·누락/중복/추가거절,메뉴는블로그에실제있는이름만,가격은원문구절동시확인못하면가격확인필요,시간원문일치없으면방문전확인,사진은제공후보중에서만선택.
설정UI네이버ID/Secret/Gemini키보호/유지/개별삭제,후보최대5/기본키워드점심맛집. 이번criteria/target_names필드추가. 147.js요청파일수정+캐시방지150동일사본과150CSS실제로드. 지도항상펼침/src즉시/eager. 사진자동엔드포인트는저장초안의선택사진만허용/원본실패시저장된thumbnail만fallback. UA/Referer추가,기존HTTPS/DNS/privateIP차단유지. JS는후보별사진캐시/선택epoch로늦은응답·직접사진덮어쓰기방지,사진로딩중게시비활성. 
검증:첫Go build통과,기존공통권한/저장/게시/동시변경/사진검증을새설정으로이관중. 구공급자파서·Kakao테스트는현재실행경로에맞지않아삭제(과거Git/소스ZIP에보존). 새API/단일Gemini/가격근거/키보호/모바일/사진경쟁·fallback테스트추가예정. 
다음:구현소스+메모중간푸시→합성API단위/브라우저실제화면→전체Go/race/vet/Windows/build소스일치→150새배포/updater/공개검증. 실제네이버키/권한/실계정Hydrogen·사진서버/외부지도미검증. 실제키/회사주소/ERP자료공개저장소금지. 원래회사주소는로컬만,소스예시는가상주소. 
이전16384/Google검색2단계/카카오경로보다사용자이번8192/단일JSON지시우선. 143검사시각운영원인미확정유지. 

## 검증 체크포인트
전체 Go 테스트95.789초, 관련 race17.614초, Linux go build 통과. 합성 Naver 지역/블로그/이미지 헤더·검색어·지정식당·실패/빈결과·기존JSON호환·암호키유지/삭제·원문가격근거·추가식당거절·사진대체 단위검증 통과. 실제 Chromium 320/390/430 밝은/다크7개 시나리오 통과, 수동사진과 늦은 자동응답 경쟁/후보별사진캐시/게시·수정·좋아요·복제 보존 확인. PNG는 전부 가상 자료이며 지도/사진/외부API도 합성 응답. 실제 네이버/Google API 호출 없음. 남은 작업: Windows build/vet, 소스ZIP 재빌드, 정식 updater 공개검증.

## 배포 전 최종 검사
Windows amd64 GUI cross-build 및 Linux/Windows go vet 통과. 소스·브라우저 테스트 체크포인트 be3dbbe GitHub 저장 완료. package-pc-v1.4.150.py/verify-source-pc-v1.4.150.py로 새 파일만 패키징하고 ZIP 소스 재빌드와 embedded ERP 조회 helper/APK 해시를 확인합니다. 실제 Windows 실행/API 접속 검증은 현장 미확인. 다음 단계는 source archive와 Windows ZIP 게시·pc-update.json 갱신·공개 다운로드 해시 검증입니다.

## 패키징/소스 일치 검증
새150 Windows ZIP/전체소스 ZIP 및 SHA sidecar 생성. source ZIP의 SHA256SUMS 전부 일치, 압축소스 Windows 재빌드 EXE가 배포 EXE와 byte-identical. embedded ERP readonly helper 재빌드도 일치. APK1.0.11 원본해시 유지. 정식 공개 직전이며 updater와 ZIP 공개 확인 후만 완료 보고.
