# PC1.4.150 네이버 OpenAPI 지역·블로그·이미지 + Gemini JSON 단일 호출
기준149:460d9c6. work-pc-v1.4.150. 사용자 최신 명시 요청으로 공급자 전면교체.
구현:nearby_food_places.go 및 구공급자전용 테스트/미사용JS·CSS삭제. FoodSettings에NaverClientIDCipher/NaverClientSecretCipher/Keywords,조사별Criteria/TargetNames는json:"-"인임시필드. 기존알수없는JSON필드는기본Unmarshal로무시. 새카카오/Google검색도구/SearchEntry필드없음. 기존수주/작업/검사/계정/권한/ERP조회전용보존,기존Food글이름·주소·사진은유지하고지도는이름주소검색으로표시.
네이버지역local.json(display5/comment,직접식당명별display1),지역명추출/HTML제거/도로명우선/정확한지정식당명확인/중복제거。식당별blog.json(display5/sim),image(display3/sim/large),HTTPS후보/thumbnail저장. 인증은고정헤더,리다이렉트금지/본문2MB제한/실패를없음으로숨기지않음.
Gemini 단1회 JSON/LOW/8192,목록ID고정·누락/중복/추가거절,메뉴는블로그에실제있는이름만,가격은원문구절동시확인못하면가격확인필요,시간원문일치없으면방문전확인,사진은제공후보중에서만선택.
설정UI네이버ID/Secret/Gemini키보호/유지/개별삭제,후보최대5/기본키워드점심맛집。이번criteria/target_names필드추가。147.js요청파일수정+캐시방지150동일사본과150CSS실제로드。지도항상펼침/src즉시/eager。사진자동엔드포인트는저장초안의선택사진만허용/원본실패시저장된thumbnail만fallback。UA/Referer추가,기존HTTPS/DNS/privateIP차단유지。JS는후보별사진캐시/선택epoch로늦은응답·직접사진덮어쓰기방지,사진로딩중게시비활성。
검증:첫Go build통과,기존공통권한/저장/게시/동시변경/사진검증을새설정으로이관중。구공급자파서·Kakao테스트는현재실행경로에맞지않아삭제(과거Git/소스ZIP에보존)。새API/단일Gemini/가격근거/키보호/모바일/사진경쟁·fallback테스트추가예정。
다음:구현소스+메모중간푸시→합성API단위/브라우저실제화면→전체Go/race/vet/Windows/build소스일치→150새배포/updater/공개검증。실제네이버키/권한/실계정Hydrogen·사진서버/외부지도미검증。실제키/회사주소/ERP자료공개저장소금지。원래회사주소는로컬만,소스예시는가상주소。
이전16384/Google검색2단계/카카오경로보다사용자이번8192/단일JSON지시우선。143검사시각운영원인미확정유지。
