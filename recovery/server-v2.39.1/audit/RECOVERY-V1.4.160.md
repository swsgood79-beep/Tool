
## PC160 플레이스 방문자·업체 사진 우선 수집 진행
기준f559ef6/work-pc-v1.4.160. 실제프로젝트는Go서버이며기존chromedp/설치된Chrome·Edge사용,Python별도서버·pip설치를요구하지않도록동일headless모바일수집확장. 검색IDrestaurant/place추출→home이름·주소대조→visitor/photo최대10후보(방문자pup우선)·프로필/아이콘/지도/200px작은사진제외·knownNaverresize1200→기존500px실다운로드5선별. 3장미만/브라우저·CAPTCHA·다운로드실패시일치하는Naver블로그본문이미지후보→기존API사진대체. 사진단계60초/Place25초/blog15초내,본문·quota/기존정확한사진보존·미사용새파일정리. 이미지프록시새개방대신기존백엔드다운로드/보호로컬URL+no-referrer/onerror유지,PlaceReferer=m.place/블로그=m.blog.
새파일nearby_food_place_photos.go/테스트,restaurant선택/모델Origin옵션/사진새로찾기/Referer/식당JS160연결. 로컬단위1.161초/실Chrome가상DOM3.624초통과(정상8후보/캡차/틀린주소/2장부족),실서비스아님. 실제네이버접속은Cloud네트워크허용목록부재로CONNECT403확인(네이버자체차단이라고판정하지않음). 남음최종UI/전체/race/Windows·source·공개,실식당테스트는필요도메인허용최종승인후진행. 운영자료/계정/키/ERP조회/APK/기존글보존. 100%사진내용·지점일치보장불가.
