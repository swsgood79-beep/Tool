# PC179 가공 알림 확인

원인확인: Windows팝업버튼이저장없이open만실행, safeNext에서team-menu경로누락으로첫화면이동. 명시확인버튼은owner수신알림만비동기저장후badge갱신/브라우저이동없음. 실패시팝업·미읽음유지/재시도,처리중중복차단/타이머유지. body클릭은기존알림본문이동(수정safeNext),×/자동닫기는읽음아님. 웹POST와공유수신자별읽음저장·운영작업자료그대로.
검증/Windows/source/public남음,정식178유지.

검증: 전체Go69.401초/관련race57.822초/실제Chromium팀·관리회귀+native1회handoff12.079초,독립handoff4.525초통과. native명시확인공유함수저장/배지1→0/재시작/중복/실패복구재시도/잘못된알림·철회·수신자격리/작업원문보존검증. 브라우저handoff목적지notice보존/웹2→1/실제native처리함수테스트호출1→0·전화면0확인. 합성fixture의bcrypt유효hash사용(테스트초기fakehash는저장실패해교체). 양OSvet/WindowsGUI교차빌드통과. Windows실제클릭runtime미실행. 소스재빌드·공개검증남음.

WindowsGUI·전체source EXE재빌드동일/APK불변확인. immutable179ZIP/source/업데이터준비,공개다운로드검증남음. Windows실창마우스는현장미확인.

정식공개검증완료 release6e7f790. PUBLIC-PC-v1.4.179.json: updaterHEAD고정manifest/공개Windows·source SHA/EXE재빌드동일/합성확인후0·handoff·팀알림PNG확인. 기존PC업데이트179적용후확인. 실제Windows클릭runtime미확인(교차빌드와공통처리/브라우저테스트완료). ERP계정권한·작업수량시각·원본자료·APK불변.
