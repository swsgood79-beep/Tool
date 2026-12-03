
## PC159 식당명 기반 네이버 자료→Gemini 블로그 개편 진행
기준3ae3595/work-pc-v1.4.159. 사용자요청: 기존env NAVER_CLIENT_ID/SECRET OpenAPI 지역5·후기10·이미지15병렬→500px실다운로드5선별→Gemini JSON1회(매장정보·후기·사진제목전달). ENV우선OpenAPI주소/X-Naver헤더,없는경우기존저장HUB키/주소NCP헤더유지(재입력없음). 후기없음/식당불일치면생성중단;사진실패는기존사진/안내보존. 수집자료없는가격시간/체험날조금지. 신schemaVersion2 Restaurant/Media5추가,legacy4사진/8태그초안·게시글호환유지. App메모리run/CSRF hash progress서버3단계실상태(키/원문무로그),부정한late응답권한·settings·draft검증유지. 기존실행/키보호/월횟수·검토후게시/취소정리·사진암호화보존. posted/preview5사진·정보카드/리치복사·no-referrer/JSonerror숨김(CSPinline금지유지).
변경 nearby_food_restaurant_{naver,blog,images}.go,blogHTTP/schema/main/model,food-blog159JS/CSS/이미지에러JS/template/nearbyhtml. 남음:compile/상세단위(API병렬·헤더·일치·사진폭/실패중복·JSON/근거·진행상태권한·저장rollback)/실브라우저/전체Go·race·vet/Windows·소스재빌드·공개배포. 실제API키미사용/실API현장성공미검증. 정식158유지.
