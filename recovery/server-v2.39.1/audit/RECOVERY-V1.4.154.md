# PC154 자동 플레이스 및 붙여넣기
완료구현: chromedp추가/nearby_food_scrape.go, nearby_food.go+gemini.go멀티모달parse-paste, HTML/147JS+154JS/CSS, model foodPaste주입점, main240초/production154.
브라우저는기존Chrome창/로그인프로필을건드리지않는격리headless. 첫검색결과다른지점차단/이름전체주소불일치면API로fallback. CAPTCHA해제·우회하지않음. 메뉴/사진/시간원문우선. 이미지대표후보는실물일치보장아님.
붙여넣기는명시버튼만AI1회/월횟수차감. 텍스트·사진은요청처리에만사용(큰multipart는임시파일후응답시삭제),자동게시없음,게시사진첨부별도버튼. 응답지연/다른식당/편집변경결과덮어쓰기금지. 기존메뉴는성공결과로교체후사용자확인게시.
검증예정:정상/권한/CSRF/잘못된이미지/과대용량/키보호/저장실패/동시변경,Chrome로컬fixture home+menu/captcha/잘못된주소/검색fallback/사진필터,실제편집UI·모바일스크린샷,Go/build/race/vet/소스일치/공개updater. 공개153유지중.

중간검증: Linux go build 통과. 실제 chromedp를로컬가상home/menu검색페이지에연결하여3.263초테스트통과(430x900/mobile/ko-KR/WindowsUA,사진pstatic필터,메뉴·홈합치기,CAPTCHA/주소불일치/기한초과빈값,검색fallback). 붙여넣기API권한·CSRF·이미지/한도·키가림·저장실패·동시변경·JSON멀티모달통과. 실제Chromium편집흐름13.973초통과(텍스트/클립보드캡처OCR합성응답/첨부·사진2장게시/메뉴교체/늦은응답보존/월횟수6/출처플레이스우선). API·지도·사진·OCR는합성자료이며실제Naver차단/외부OCR정확도미확인. 다음:마지막사진fallback보완검증/전체Go/race/vet/Windowsbuild/전체소스재빌드/공개배포.

추가경계검증4.096초통과: 실제Chrome의HTTP500메뉴페이지도전체실패없이빈수집으로fallback. chromedp v0.24.2 최신generic Run/Evaluate API적용. 모바일붙여넣기편집화면320/390/430밝은·다크검증추가완료대기. 다음전체Go/race/브라우저/최종Windowsbuild·소스검증/배포.

최종검증:전체Go111.430초/race8.779초/실제chromedp로컬fixture19.445초/최종관련Go2.913초/Linux·WindowsGUI빌드/양OSvet통과. 실제브라우저편집·게시·모바일20.227초통과. 편집main+하단nav의content-box패딩이320px폭을344px로만드는원인을scoped border-box로수정,320/390/430밝은·다크붙여넣기편집/게시물가로넘침없음검증. 실제회사주소·키·캡처·운영자료없이전부가상,블루블록은합성캡처. 새HTTP500skip/정확한검색화면출처명/본문시간원문표기지시보완.
남음:소스/로그/이미지GitHub체크포인트→새154 immutable패키징/전체소스재빌드→updater공개·full ZIP/SHA검증. 현장Chrome/Edge·실제Naver자동수집/OCR정확도미검증.
