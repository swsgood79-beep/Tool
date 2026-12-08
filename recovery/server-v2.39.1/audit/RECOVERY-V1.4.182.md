# PC182 작은 알림 확인 저장

181에서UI대기는분리했으나ack가전체State clone·원본6파일체크/투영·저널저장을사용. 이번엔DPAPI보호작은team-notice-receipts-v1.dat만atomic 저장후ReadBy메모리반영,수주/가공/원본파일쓰기없음. BoardHash+State checkpoint 난수Epoch결합으로정상checkpoint후자동교체/복원·재사용ID에오래된읽음적용방지. 재시작원본로드후overlay→기존persist로ReadBy합침. 기존백업State에메모리ReadBy포함,독립원본backups불변. 실패시미확인유지. nativeApp.mu초기대기는3초한도로명확재시도표시,결과메시지누락대비250ms타이머도수신채널drain. 개인정보없는wait/save시간만로컬로그.
회사실제대기원인미측정,확인전체저장은소스에서확인한불필요비용. 새파일재시작/백업/교차자료/실패/속도검증·Windows/source/public남음,정식181.
