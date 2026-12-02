# PC153 메뉴·시간 보충과 사진자동선택
수정:nearby_food_naver.go(인용식당명 메뉴가격15+영업시간5/중복제거/기본사진원본+thumb),nearby_food_gemini.go(Google검색75초하위context/무JSON 1차+무도구JSON2차,동일이름주소구획과지원인용만자료추가,목록고정,토큰합산),nearby_food_image.go(원본timeout/403후저장thumb독립요청helper,기존UA/Referer보존),nearby_food.go(출처160/식당40/사진helper),HTML/production/test.
사진첫후보는실제내용일치보장아님,게시전사용자확인. 외부서버실패시사진성공보장금지. Google실패/출처·정확한식당근거없으면네이버자료만사용하고상태표시. 없는가격추정금지.
완료관련Go1.304초. 남음:보충검색인용/이름주소/목록추가거절·시간메뉴증거·timeoutfallback/브라우저/Go/race/build/vet/소스재빌드/공개검증. 실제키·계정지원/현장추출률미검증. 운영자료·키공개금지.

관련Go최종1.367초통과. Google실제인용→2차JSON입력→원화가격/시간보존/토큰합산/사진공백자동후보 end-to-end검증. camel/snake metadata/주소불일치/미인용/잘못된인덱스/중복ID/목록밖ID/검색실패근거제외검증. 원본timeout→저장thumb대체/위험URL차단검증.153JS/CSS실제로딩,2단계비용·대기안내수정. 전체Go/race/browser/build/vet진행중.

최종검증: 전체Go93.705초,race9.467초,실제Chromium13.018초320/390/430밝은·다크통과. 브라우저fixtureGoogle유효동일식당인용2건이초안표시/출처저장/게시됨확인,2회조사Google+JSON총4회,Naver11회검증. 원본403→thumb자동첨부/직접사진경쟁보존. Linux·Windowsbuild/양OSvet통과. 스크린샷API·사진·지도는전부가상. 소스ZIP재빌드/공개검증남음.
