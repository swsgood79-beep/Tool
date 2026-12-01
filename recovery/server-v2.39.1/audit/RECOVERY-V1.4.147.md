# PC1.4.147 사용자 지정 Hydrogen Google Search 2단계 호출

기준 공개146:370cd6c. work-pc-v1.4.147. 사용자가 카카오 대신 기존 Gemini 키로 Google만 사용하고, gemini-4-hydrogen/REST google_search/검색과JSON 완전분리/필드camel+snake지원/검색어또는출처OR성공/누락시raw metadata·model·tools 출력 지시.

코드에서 확인한 기존 상태:146 기본모델3.5 Flash-Lite, 실제 실행경로Kakao, Google 검색 파서는 테스트 helper로 남아 있었음. 최신 지시로 실행경로까지 교체.

구현:
- 기본 gemini-4-hydrogen. 1차 generateContent REST tools=[{"google_search":{}}], 일반텍스트, MIME/schema 없음. 사용자 지정 검색문구/주소·반경·후보수(기본5) 전달.
- 2차에 1차 텍스트와 실제 groundingChunks/검증URL을 입력, tools 없이 JSON MIME/schema만 적용. 자동 재시도/모델 자동전환 없음,최대2회.
- candidate groundingMetadata/grounding_metadata, webSearchQueries/web_search_queries, groundingChunks/grounding_chunks와searchEntry snake 지원. 원본 메타데이터 RawMessage 및 chunks 원본 보존. 검색어 OR chunks 한쪽이면 검색 성공으로2차 진행. 출처URL을 끝내 확보하지 못하면 SEARCH_NOT_USED가 아닌 출처부족으로 구분해 저장·게시 중단.
- 검색어0 또는 chunks0이면 모델ID/실제 고정 tools/groundingMetadata 원본을 서버콘솔에 출력. 검색 실패/사용가능URL없음 오류에도 동일 원본을 대표관리자 오류문구로 제공. API키/인증헤더/전체요청/응답본문은 출력하지 않음. 이 원본에는 실제 검색어·원문링크가 포함될 수 있으므로 운영 로그/화면을 공개 GitHub에 올리지 않음. 사용자 명시 요청으로 기존 개수만 출력 정책보다 이 원본 진단을 우선함.
- 카카오 키 요구/입력UI/생산조회 제거, 기존 Gemini 키·주소 및 카카오 저장키/기존 장소좌표 글은 보존. 새 Google초안은 좌표추정 금지, 기존 API좌표 글과 메뉴·사진 수동추가/검토 후게시/좋아요보존 유지.

수정:nearby_food_gemini.go,nearby_food.go,extras/nearby-food.html,extras/nearby-food-v1.4.147.js,production.go,nearby_food147_test.go. 이전145/146 합성테스트는 새모델/사용자원본진단 정책에 맞게 갱신.
검증:진행 중. payload 분리/두표기/한쪽필드성공/raw로그/기존키만으로 실제production라우트2회호출 단위테스트 추가. 실 API 키 없음으로 현장 Hydrogen 모델권한/Google검색 성공 미확인.
다음:단위/브라우저/전체Go/race/vet/Windows빌드→소스/메모 중간푸시→147 패키징/아카이브재빌드/공개다운로드. 최종답변에 수정경로와1차payload/파싱코드 직접 제시. 운영자료/권한/ERP/기존검사시각/APK1.0.11 유지.143 검사시각 운영원인 미확정도 유지.

초기 구현d7f492b GitHub 푸시 확인. 단위3.162s/전체Go77.886s/race6.238s/브라우저15.273s 통과. Camel/snake·혼합필드·소스만/검색어만·0/0,1차MIME/schema없음·2차tools없음·rawmetadata입력/진단/키비노출·기존키만production2회호출·미리보기/등록/수정/복제/모바일6조합 확인. 공개로그/화면은 모두합성. 실계정 Hydrogen/Google검색성공 미검증. 다음소스저장/WindowsZIP·소스재빌드·공개다운로드 검증.

검증소스3010db0 GitHub 저장. WindowsGUI빌드/양쪽vet 통과. 새147 WindowsZIP·전체소스ZIP 생성, 전체해시·아카이브 Windows EXE/읽기전용 ERP 브리지 재빌드 일치. 원본57web/APK1.0.11 유지. 다음정식업데이터·공개전체다운로드 확인. 실 계정 Hydrogen/검색성공은 미확인.
