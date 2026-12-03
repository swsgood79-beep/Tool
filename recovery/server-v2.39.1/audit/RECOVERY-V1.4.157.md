
## PC157 출하기록 사급품 다크 표 수정 진행
기준b08768e,work-pc-v1.4.157. 공통web/style.css의tr:nth-child(even) td=#fafcff가사급품표에남아다크글자와대비소실. 원본web57개불변,새shipment-materials-v1.4.157.css를출하관련화면에연결하고표thead/odd/even셀의배경·글자·테두리를테마변수로함께지정. 수동light/dark시스템우선순위유지. 자료/계정/ERP/사진/엑셀/APK변경없음. 남음:실서버Chromium작업자·관리자/PC·모바일/시스템·수동테마대비/스크린샷,관련테스트/Windowsbuild/sourceZIP재빌드/공개다운로드검증.

범위확대: 사용자가완료기록수정화면추가제보+전체점검요청. 사급품표16테마/화면조합대비검증통과. edit.html note-full/edit-panel/danger-panel/h1의기존밝은고정색확인,공통theme-surfaces CSS로테마토큰연결. 관리자·작업자주요37GET화면기준스캔중. 자료변경·테스트UI버튼저장/삭제실행없음. 기존157첫빌드는최종본아님,새CSS후재빌드/테스트필요. 정식배포아직156유지.
