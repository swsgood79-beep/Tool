
## PC158 사전 출하사진 구현 진행
사용자승인: 관리자수주카드검사버튼옆출하사진추가. 완료전관리자사진과완료후작업자사진을동일수주출하기록에누적,수량/차수추가기능없음,업로드사람기록없음. State.ShippingPhotoDrafts(사진/중복방지키/ProjectID만)로암호화보관,검사승인capture에서원자적으로스냅샷Photos에이동. 관리자추가가검사/수주상태를바꾸지않고기존pending/archived기록에는append. 작업자초기사진저장은기존사진append,기존사진만있으면확인보관도가능. 승인취소pending사진은draft로되돌려유실방지. draft도prune참조에포함. 관리자production권한/CSRF/사진revision/업로드중복키/최대30장유지. 기존Excel분할차수는기존pending기록우선,없으면다음승인으로보관. 아직테스트/배포전,정식157유지.
수정 shipping_early_photos.go/model/main/community/mobile_design/shipping_records/cancel,새earlyHTML158CSS/JS,기존사진JS158. 다음durable상태복구/중복/취소/저장실패/권한/병합/30장/사진만보관/실서버모바일테마/관리자카드·캘린더검증→Windows/sourceZIP재빌드→공개배포. ERP조회전용/운영기록권한/APK불변.
