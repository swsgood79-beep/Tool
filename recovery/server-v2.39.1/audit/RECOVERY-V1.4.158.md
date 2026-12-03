
## PC158 사전 출하사진 구현 진행
사용자승인: 관리자수주카드검사버튼옆출하사진추가. 완료전관리자사진과완료후작업자사진을동일수주출하기록에누적,수량/차수추가기능없음,업로드사람기록없음. State.ShippingPhotoDrafts(사진/중복방지키/ProjectID만)로암호화보관,검사승인capture에서원자적으로스냅샷Photos에이동. 관리자추가가검사/수주상태를바꾸지않고기존pending/archived기록에는append. 작업자초기사진저장은기존사진append,기존사진만있으면확인보관도가능. 승인취소pending사진은draft로되돌려유실방지. draft도prune참조에포함. 관리자production권한/CSRF/사진revision/업로드중복키/최대30장유지. 기존Excel분할차수는기존pending기록우선,없으면다음승인으로보관. 아직테스트/배포전,정식157유지.
수정 shipping_early_photos.go/model/main/community/mobile_design/shipping_records/cancel,새earlyHTML158CSS/JS,기존사진JS158. 다음durable상태복구/중복/취소/저장실패/권한/병합/30장/사진만보관/실서버모바일테마/관리자카드·캘린더검증→Windows/sourceZIP재빌드→공개배포. ERP조회전용/운영기록권한/APK불변.

PC158 검증: 단위0.898초(관리자2+작업자3=동일기록5장/재시작복구/검사불변/중복·CSRF·production권한/최대30장/기존사진만보관/취소복구/저장실패cleanup),전체Go93.475초/race44.981초/기존모바일업로드23.117초통과. 최종PC·390모바일양테마브라우저13.047초통과,관리자루트카드/캘린더진입및검사버튼과사진버튼같은행확인/worker최종5장(기존사진만확인2장포함)/사진blob미리보기/누가올렸는지표시없음. 새사진URL은관리자전용,승인후기존worker사진URL로연결. 원본57webassets불변. 테스트자료/가상사진만촬영. 남음최종Windows빌드/소스ZIP재빌드/공개updater/download검증.

PC158 배포전검증완료: source8c9f9d0의immutable Windows/source ZIP생성,전체소스SHA확인/WindowsGUI소스재빌드실행파일byte-identical. ERP조회helper재빌드동일/APK1.0.11동일. 기존web57hash유지. 공개branch최신157/d645de2확인,정식158승격후공개full다운로드/updater검증예정.

## PC158 공개 배포·검증 완료
배포f2ae180. 공개Windows/전체소스ZIPfull다운로드·SHA/압축/실행파일검증,source재빌드byte-identical. 일반/query/커밋고정updater1.4.158/headAPI일치. 공개실화면PNG4개일치. APK1.0.11/ERP조회helper/원본web57파일동일. work-pc-v1.4.158+recovery-v2.39.1에전체소스·복구메모저장,기존PC업데이트확인으로158설치.
최신사용자승인기능은관리자카드·달력검사옆출하사진추가→검사전저장→승인후같은출하기록으로연결→작업자사진누적(관리자2+작업자3=한기록5장). 검사상태는사진등록으로변경안함. 사진Uploader/Actor/업로드사람기록없음. 수량입력·새분할차수절차없음. 승인취소시사진보존,사진만이미있으면기존사진확인/완료가능. 실제회사PC/실기기파일제공자현장확인은미실시,Chromium모바일+WebView시뮬레이션/Windowscrossbuild/source일치검증. 이전3/6단계부분출하이미지는적용된기능아님.
