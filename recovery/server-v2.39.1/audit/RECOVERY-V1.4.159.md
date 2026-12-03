
## PC159 식당명 기반 네이버 자료→Gemini 블로그 개편 진행
기준3ae3595/work-pc-v1.4.159. 사용자요청: 기존env NAVER_CLIENT_ID/SECRET OpenAPI 지역5·후기10·이미지15병렬→500px실다운로드5선별→Gemini JSON1회(매장정보·후기·사진제목전달). ENV우선OpenAPI주소/X-Naver헤더,없는경우기존저장HUB키/주소NCP헤더유지(재입력없음). 후기없음/식당불일치면생성중단;사진실패는기존사진/안내보존. 수집자료없는가격시간/체험날조금지. 신schemaVersion2 Restaurant/Media5추가,legacy4사진/8태그초안·게시글호환유지. App메모리run/CSRF hash progress서버3단계실상태(키/원문무로그),부정한late응답권한·settings·draft검증유지. 기존실행/키보호/월횟수·검토후게시/취소정리·사진암호화보존. posted/preview5사진·정보카드/리치복사·no-referrer/JSonerror숨김(CSPinline금지유지).
변경 nearby_food_restaurant_{naver,blog,images}.go,blogHTTP/schema/main/model,food-blog159JS/CSS/이미지에러JS/template/nearbyhtml. 남음:compile/상세단위(API병렬·헤더·일치·사진폭/실패중복·JSON/근거·진행상태권한·저장rollback)/실브라우저/전체Go·race·vet/Windows·소스재빌드·공개배포. 실제API키미사용/실API현장성공미검증. 정식158유지.

PC159 중간검증: 실제3API병렬장벽·OpenAPI주소/header/query/display검증,동명후보중제목/지역일치선택,HTML제거,후기10개/이미지15개파싱. 실제500px/로고·광고·중복sha/실패원본thumbnail/없는사진기존보존테스트통과. Gemini1JSON/LOW/16384·자료10후기/5제목전달·없는가격/불완본문/마커/태그거부. 실제Chromium progress1→2→3,기본정보카드·5사진·10태그·500px·리치clipboard·게시·사진만교체(본문/횟수/AI불변),320/390/430양테마·이미지onerror/no-referrer·legacy8태그글호환통과(12.321초). UI구식주변조사/메뉴도구는보존하되접어서새식당명생성기만주요동선. 최신HTTP저장실패/설정변경/재시작/사진갱신추가검증중. 실제키/네이버/Gemini호출없음. 남음최종브라우저·전체/race/vet/Windows/source일치·공개검증.

PC159 최종검증: 전체Go72.211초/관련Food+Restaurant race23.116초/상세단위1.256초/최종브라우저12.504초/양OSvet무오류. PC·320/390/430밝음·다크·보호사진500px5장/정보카드/본문3~4section·10tags/실진행단계/리치복사5dataURI/검토게시/본문불변사진만교체/레거시4사진8태그호환/운영상태불변검증. 기존도구접힘으로월횟수표시가숨는문제를새주요화면횟수표시로해결(양쪽카운터동기화). 최종WindowsGUI빌드완료. 다음:현재소스커밋기준immutable ZIP/source재빌드·공개업데이트full다운로드검증. 실제키/Naver/Gemini/외부블로그편집기성공은현장미확인. 공개사진은합성색상PNG/가상식당데이터.

PC159 배포전검증완료: source8d88abf기준Windows/전체소스ZIP생성,전체SHA·sourceWindows재빌드실행파일byte-identical. ERP조회helper동일/APK1.0.11동일/기존web57동일. 공개branch158/3ae3595확인. 다음159승격후공개updater·소스/Windows전체다운로드·SHA/EXE검증. 실키API성공현장미확인유지.

## PC159 공개 배포·검증 완료
배포9e6ec8c. 공개Windows/전체소스ZIPfull다운로드·SHA/압축/EXE·소스재빌드일치. 일반/query/커밋고정updater1.4.159/headAPI일치. 공개가상화면PNG3개일치. 상세PUBLIC-PC-v1.4.159.json. work-pc-v1.4.159+recovery-v2.39.1에전체소스/복구메모저장. 기존PC업데이트확인으로159설치.
최신기능: 식당이름→Naver local5/blog10/image15병렬·실선별500px5사진→Gemini JSON1회(실제매장·후기/사진제목전달)→매장정보/3~4소제목각4문장/5IMG·캡션/10tags/총평추천. 실서버진행1~3/전체복사/사진재선택(본문·AI횟수유지)/검토게시. 기존env/protectedkey/실행방식/기존글·초안/계정·수주·사진/ERP조회전용/APK1.0.11불변. 원문은후기검색요약최대10이며후기전문·모든메뉴/시간보장아님. 자료없으면지어내지않음,후기0/local불일치실패/사진부족안내. 기존주변도구는접어서유지. 실키Naver/Gemini/회사PC실행/네이버블로그편집기붙여넣기는현장미검증(테스트는가상API·합성사진·실Go/Chromium/Windowscrossbuild).
PC158 출하사전사진누적기능은유지하고새수량입력/분할차수등록은추가안함. 기존143검사시각운영이슈는별도증거미확정유지.
