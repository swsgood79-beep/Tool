# PC154 자동 플레이스 및 붙여넣기
완료구현: chromedp추가/nearby_food_scrape.go, nearby_food.go+gemini.go멀티모달parse-paste, HTML/147JS+154JS/CSS, model foodPaste주입점, main240초/production154.
브라우저는기존Chrome창/로그인프로필을건드리지않는격리headless. 첫검색결과다른지점차단/이름전체주소불일치면API로fallback. CAPTCHA해제·우회하지않음. 메뉴/사진/시간원문우선. 이미지대표후보는실물일치보장아님.
붙여넣기는명시버튼만AI1회/월횟수차감. 텍스트·사진은요청메모리에서만분석,자동게시없음,게시사진첨부별도버튼. 응답지연/다른식당/편집변경결과덮어쓰기금지. 기존메뉴는성공결과로교체후사용자확인게시.
검증예정:정상/권한/CSRF/잘못된이미지/과대용량/키보호/저장실패/동시변경,Chrome로컬fixture home+menu/captcha/잘못된주소/검색fallback/사진필터,실제편집UI·모바일스크린샷,Go/build/race/vet/소스일치/공개updater. 공개153유지중.

중간검증: Linux go build 통과. 실제 chromedp를로컬가상home/menu검색페이지에연결하여3.263초테스트통과(430x900/mobile/ko-KR/WindowsUA,사진pstatic필터,메뉴·홈합치기,CAPTCHA/주소불일치/기한초과빈값,검색fallback). 붙여넣기API권한·CSRF·이미지/한도·키가림·저장실패·동시변경·JSON멀티모달통과. 실제Chromium편집흐름13.973초통과(텍스트/클립보드캡처OCR합성응답/첨부·사진2장게시/메뉴교체/늦은응답보존/월횟수6/출처플레이스우선). API·지도·사진·OCR는합성자료이며실제Naver차단/외부OCR정확도미확인. 다음:마지막사진fallback보완검증/전체Go/race/vet/Windowsbuild/전체소스재빌드/공개배포.
