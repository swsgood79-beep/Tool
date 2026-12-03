
## PC160 플레이스 방문자·업체 사진 우선 수집 진행
기준f559ef6/work-pc-v1.4.160. 실제프로젝트는Go서버이며기존chromedp/설치된Chrome·Edge사용,Python별도서버·pip설치를요구하지않도록동일headless모바일수집확장. 검색IDrestaurant/place추출→home이름·주소대조→visitor/photo최대10후보(방문자pup우선)·프로필/아이콘/지도/200px작은사진제외·knownNaverresize1200→기존500px실다운로드5선별. 3장미만/브라우저·CAPTCHA·다운로드실패시일치하는Naver블로그본문이미지후보→기존API사진대체. 사진단계60초/Place25초/blog15초내,본문·quota/기존정확한사진보존·미사용새파일정리. 이미지프록시새개방대신기존백엔드다운로드/보호로컬URL+no-referrer/onerror유지,PlaceReferer=m.place/블로그=m.blog.
새파일nearby_food_place_photos.go/테스트,restaurant선택/모델Origin옵션/사진새로찾기/Referer/식당JS160연결. 로컬단위1.161초/실Chrome가상DOM3.624초통과(정상8후보/캡차/틀린주소/2장부족),실서비스아님. 실제네이버접속은Cloud네트워크허용목록부재로CONNECT403확인(네이버자체차단이라고판정하지않음). 남음최종UI/전체/race/Windows·source·공개,실식당테스트는필요도메인허용최종승인후진행. 운영자료/계정/키/ERP조회/APK/기존글보존. 100%사진내용·지점일치보장불가.

PC160 구현·로컬검증·Windows빌드완료: 전체Go73.098초/race33.947초/실Chrome가상DOM및단위9.983초/포스팅UI·progress·500px5사진·클립보드·6모바일테마11.540초/양OSvet무오류. 내장collector모바일UA/PlaceID두경로/업체이름·주소대조/visitor우선·중복·소형·프로필제외/블로그fallback/사진새로뽑기에서도이전정확한Place사진보존검증. 임의외부URL프록시는추가하지않고기존저장형proxy를유지,허용된정확Naver이미지호스트만기존환경proxy사용(그외URL의DNS/내부IP차단그대로). 실제사진/캡처는공개GitHub에넣지않는opt-in TestPlacePhoto160Live추가(공개식당1곳,유료API호출없음). 남은필수실제테스트: Cloud정책에*.naver.com/*.pstatic.net허용(package_managers유지)승인후새연결로재검증→해운대밀양순대돼지국밥실DOM·사진실다운로드·실UI표시검증. 승인대기전실서비스성공주장금지/정식159유지.

사용자 업데이트 요청으로 PC160 배포 진행. 실식당 재시도는 net::ERR_TUNNEL_CONNECTION_FAILED로 Cloud 프록시 연결 단계 실패: 네이버 자체 차단/수집 성공으로 판정하지 않음. 실제 사진 화면 검증 미완료를 명시하고 로컬 검증 완료 기능 및 안전한 fallback을 배포. 사진 내용 정확도100% 보장하지 않음.
