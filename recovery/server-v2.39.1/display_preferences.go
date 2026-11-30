package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

type DisplayPreferences struct {
	Texts  map[string]string            `json:"texts,omitempty"`
	Fonts  map[string]float64           `json:"fonts,omitempty"`
	Colors map[string]map[string]string `json:"colors,omitempty"`
	Styles map[string]DisplayTextStyle  `json:"styles,omitempty"`
}
type DisplayTextStyle struct {
	Size  float64 `json:"size,omitempty"`
	Light string  `json:"light,omitempty"`
	Dark  string  `json:"dark,omitempty"`
}
type DisplayTextDef struct {
	Key, Label, Default string
	Max                 int
}
type DisplayFontDef struct {
	Key, Label        string
	Min, Max, Default float64
}
type DisplayColorDef struct{ Key, Label, Light, Dark string }

var displayTexts = []DisplayTextDef{{"out.title", "미입고 창 제목", "미입고 현황", 16}, {"out.open", "미입고 보기 버튼", "미입고 현황 보기", 16}, {"out.item", "품명 열 제목", "품명", 4}, {"out.part", "품번 열 제목", "품번", 4}, {"out.qty", "수량 열 제목", "수량", 4}, {"out.vendor", "거래처 열 제목", "거래처", 4}, {"out.due", "입고 날짜 열 제목", "입고예정", 4}, {"out.refresh", "새로고침 버튼", "새로고침", 10}, {"out.close", "닫기 버튼", "닫기", 10}, {"out.search", "검색 버튼", "검색", 10}, {"out.wide", "큰 글씨 보기 버튼", "큰 글씨로 보기", 16}, {"out.fit", "한눈에 보기 버튼", "한눈에 보기", 16}, {"nav.home", "하단 홈 메뉴", "홈", 4}, {"nav.orders", "하단 수주 메뉴", "수주", 4}, {"nav.work", "하단 작업 메뉴", "작업", 4}, {"nav.calendar", "하단 출고일정 메뉴", "출고 일정", 8}, {"nav.directory", "하단 업체 특이사항 메뉴", "업체 특이사항", 8}, {"nav.inspection", "하단 검사 메뉴", "검사", 4}, {"nav.community", "하단 토크 메뉴", "토크", 4}, {"nav.menu", "하단 전체 메뉴", "전체", 4}, {"orders.title", "수주 목록 제목", "수주 목록", 20}, {"work.title", "작업자 수주 제목", "진행 중인 수주", 20}, {"talk.title", "토크 게시판 제목", "토크", 20}}
var displayFonts = []DisplayFontDef{{"body", "본문 글씨", 12, 22, 16}, {"heading", "제목·로봇품번", 14, 28, 20}, {"table", "표 글씨", 11, 18, 12.5}, {"button", "버튼 글씨", 12, 20, 15}, {"nav", "하단 메뉴 글씨", 10, 16, 11}}
var displayColors = []DisplayColorDef{{"bg", "화면 배경", "#f3f5f8", "#10141c"}, {"surface", "카드·창 배경", "#ffffff", "#1b2330"}, {"text", "본문 글자", "#293547", "#e2e9f4"}, {"ink", "제목 글자", "#172030", "#f1f5fc"}, {"action", "버튼 배경", "#1764cf", "#1e62c6"}, {"link", "링크·강조 글자", "#1764cf", "#9dc3ff"}, {"line", "테두리", "#e0e6ef", "#344156"}, {"subtle", "표 제목 배경", "#f0f3f7", "#252f3f"}, {"robot-bg", "로봇품번 배경", "#edf6ff", "#15364b"}, {"robot-text", "로봇품번 글자", "#154d8b", "#a9edff"}, {"robot-border", "로봇품번 테두리", "#bfd8f4", "#378ba9"}, {"robot-accent", "로봇품번 강조선", "#1764cf", "#44d3ed"}}

func validateDisplay(p DisplayPreferences) error {
	for k, v := range p.Texts {
		found := false
		for _, d := range displayTexts {
			if d.Key == k {
				found = true
				if strings.TrimSpace(v) != v || v == "" || utf8.RuneCountInString(v) > d.Max {
					return fmt.Errorf("%s: 1~%d글자로 입력해 주세요", d.Label, d.Max)
				}
				for _, c := range v {
					if unicode.IsControl(c) {
						return fmt.Errorf("문구에는 줄바꿈을 넣을 수 없습니다")
					}
				}
			}
		}
		if !found {
			return fmt.Errorf("지원하지 않는 문구 항목입니다")
		}
	}
	for k, v := range p.Fonts {
		found := false
		for _, d := range displayFonts {
			if k == d.Key {
				found = true
				if v < d.Min || v > d.Max || v*2 != float64(int(v*2)) {
					return fmt.Errorf("%s: %.0f~%.0f 범위에서 선택해 주세요", d.Label, d.Min, d.Max)
				}
			}
		}
		if !found {
			return fmt.Errorf("지원하지 않는 글씨 항목입니다")
		}
	}
	for mode, colors := range p.Colors {
		if mode != "light" && mode != "dark" {
			return fmt.Errorf("지원하지 않는 화면 모드입니다")
		}
		for k, v := range colors {
			found := false
			for _, d := range displayColors {
				if k == d.Key {
					found = true
				}
			}
			if !found || len(v) != 7 || v[0] != '#' || strings.Trim(v[1:], "0123456789abcdefABCDEF") != "" {
				return fmt.Errorf("색상 값을 확인해 주세요")
			}
		}
	}
	for key, style := range p.Styles {
		if _, ok := displayTextGroups[key]; !ok {
			return fmt.Errorf("지원하지 않는 문구 스타일입니다")
		}
		if style.Size != 0 && (style.Size < 10 || style.Size > 32 || style.Size*2 != float64(int(style.Size*2))) {
			return fmt.Errorf("개별 글씨는 10~32 범위로 입력해 주세요")
		}
		for _, v := range []string{style.Light, style.Dark} {
			if v != "" && (len(v) != 7 || v[0] != '#' || strings.Trim(v[1:], "0123456789abcdefABCDEF") != "") {
				return fmt.Errorf("개별 글자 색상을 확인해 주세요")
			}
		}
	}
	return nil
}
func (a *App) displayPayload() map[string]any {
	return map[string]any{"revision": a.state.DisplayRevision, "preferences": a.state.Display, "texts": displayTexts, "fonts": displayFonts, "colors": displayColors, "groups": displayTextGroups}
}
func (a *App) displayHTTP(w http.ResponseWriter, r *http.Request) bool {
	if strings.HasPrefix(r.URL.Path, "/ui-display/") {
		if r.Method != "GET" {
			http.Error(w, "GET 요청이 필요합니다", 405)
		} else if !equal(strings.TrimPrefix(r.URL.Path, "/ui-display/"), a.state.Board) {
			http.NotFound(w, r)
		} else {
			w.Header().Set("Cache-Control", "no-store")
			jsonReply(w, a.displayRuntimePayload())
		}
		return true
	}
	if r.URL.Path != "/ui-display-settings" {
		return false
	}
	session, ok := a.admin(w, r)
	if !ok {
		return true
	}
	if session.AccountID != "" {
		http.Error(w, "대표관리자만 변경할 수 있습니다", 403)
		return true
	}
	if r.Method == "GET" {
		a.render(w, "ui-display-settings.html", map[string]any{"CSRF": session.CSRF, "WorkerURL": "/work/" + a.state.Board, "Board": a.state.Board, "DisplayJSON": string(jsonRaw(a.displayPayload()))})
		return true
	}
	if r.Method != "POST" {
		http.Error(w, "POST 요청이 필요합니다", 405)
		return true
	}
	fail := func(message string, code int) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(code)
		jsonReply(w, map[string]any{"ok": false, "error": message})
	}
	if number(r.FormValue("revision")) != a.state.DisplayRevision {
		fail("다른 화면에서 설정이 바뀌었습니다. 새로고침 후 다시 확인해 주세요.", 409)
		return true
	}
	var next *DisplayPreferences
	switch r.FormValue("action") {
	case "undo":
		next = a.state.DisplayUndo
	case "save":
		raw := r.FormValue("preferences")
		if len(raw) > 524288 {
			fail("설정이 너무 큽니다", 400)
			return true
		}
		p := DisplayPreferences{}
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&p); err != nil {
			fail("설정 형식을 확인해 주세요", 400)
			return true
		}
		if err := decoder.Decode(new(any)); err != io.EOF {
			fail("설정 형식을 확인해 주세요", 400)
			return true
		}
		if err := validateDisplay(p); err != nil {
			fail(err.Error(), 400)
			return true
		}
		next = &p
	default:
		fail("지원하지 않는 요청입니다", 400)
		return true
	}
	if err := a.commitAnnouncement(func(s *State) error { s.DisplayUndo = s.Display; s.Display = next; s.DisplayRevision++; return nil }); err != nil {
		fail("저장하지 못했습니다. 기존 설정을 유지합니다.", 500)
		return true
	}
	reply := a.displayPayload()
	reply["ok"] = true
	jsonReply(w, reply)
	return true
}
func (a *App) displayRuntimePayload() map[string]any {
	return map[string]any{"revision": a.state.DisplayRevision, "preferences": a.state.Display}
}
func (a *App) displayMarkup(s, name string, v any) string {
	if !strings.Contains(s, `id="alpha-design"`) {
		data, ok := v.(map[string]any)
		if !ok {
			return s
		}
		csrf, _ := data["CSRF"].(string)
		authorized := csrf != "" && equal(csrf, a.state.Board)
		for _, session := range a.sessions {
			if csrf != "" && equal(csrf, session.CSRF) && validAccountSession(&a.state, session) {
				authorized = true
				break
			}
		}
		if !authorized || !strings.Contains(s, "</head>") {
			return s
		}
	}
	data := a.displayRuntimePayload()
	if name == "ui-display-settings.html" {
		data = a.displayPayload()
	}
	payload := template.HTMLEscapeString(string(jsonRaw(data)))
	meta := `<meta id="alpha-display-config" data-values="` + payload + `" data-endpoint="/ui-display/` + template.HTMLEscapeString(a.state.Board) + `">`
	return strings.Replace(s, "<head>", `<head>`+meta+`<link rel="stylesheet" href="/display-preferences-v1.4.143.css"><script defer src="/display-preferences-v1.4.143.js"></script>`, 1)
}
