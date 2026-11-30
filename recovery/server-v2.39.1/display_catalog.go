package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/template/parse"
	"unicode/utf8"
)

// Only literal template text is registered. Template actions (business values,
// account names, record quantities, etc.) never become appearance settings.
var displayTextGroups = map[string]string{}
var displayLeaf = regexp.MustCompile(`(?is)<(h[1-6]|button|a|summary|th|legend|label|span|strong|small|p)\b([^<>]*)>([^<>{}]+)</(h[1-6]|button|a|summary|th|legend|label|span|strong|small|p)\s*>`)
var displayIDAttribute = regexp.MustCompile(`(?i)\bid\s*=`)
var displayLabelPrefix = regexp.MustCompile(`(?is)<label\b([^<>]*)>([^<>{}]+)(<)`)
var displayRestricted = regexp.MustCompile(`(?i)</?(?:script|style|textarea|title)\b`)
var displayJSGroup = regexp.MustCompile(`menuGroup\(\x27([^\x27]+)\x27`)
var displayJSMenu = regexp.MustCompile(`\btext:\s*'([^'\\\r\n]+)'`)
var displayHasWord = regexp.MustCompile(`[가-힣A-Za-z]`)

func displayGroup(name string) string {
	for _, p := range []struct{ match, label string }{{"machining", "가공 작업"}, {"purchasing", "구매·ERP"}, {"inspection", "검사"}, {"shipping", "출하·출고 기록"}, {"community", "토크"}, {"talk", "토크"}, {"manual", "매뉴얼"}, {"announcement", "공지사항"}, {"account", "계정·권한"}, {"project", "수주·프로젝트"}, {"admin", "관리자·수주"}, {"work", "작업자"}, {"schedule", "출고일정"}, {"market", "출고일정"}, {"client", "거래처"}, {"backup", "백업"}, {"storage", "자료실"}, {"report", "성적서"}, {"tts", "음성 알림"}, {"settings", "설정"}, {"phone", "휴대폰 연결"}, {"mobile", "휴대폰 연결"}} {
		if strings.Contains(name, p.match) {
			return p.label
		}
	}
	return "기타 화면"
}
func displayCatalogKey(group, tag, value string) string {
	if group == "토크" && tag == "h1" && (value == "토크" || value == "토크 관리") {
		return "talk.title"
	}
	return fmt.Sprintf("screen.%x", sha256.Sum256([]byte(group+"\x00"+tag+"\x00"+value)))[:31]
}
func registerDisplayText(key, group, value string, max int) {
	if _, ok := displayTextGroups[key]; ok {
		return
	}
	displayTextGroups[key] = group
	displayTexts = append(displayTexts, DisplayTextDef{key, value, value, max})
}
func annotateDisplayChunk(data, group string) string {
	data = displayLeaf.ReplaceAllStringFunc(data, func(match string) string {
		parts := displayLeaf.FindStringSubmatch(match)
		if !strings.EqualFold(parts[1], parts[4]) || strings.Contains(parts[2], "data-ui-text") || displayIDAttribute.MatchString(parts[2]) {
			return match
		}
		value := strings.TrimSpace(html.UnescapeString(parts[3]))
		if value == "" || utf8.RuneCountInString(value) > 500 || !displayHasWord.MatchString(value) {
			return match
		}
		key := displayCatalogKey(group, strings.ToLower(parts[1]), value)
		registerDisplayText(key, group, value, 500)
		metadata, _ := json.Marshal(map[string]string{"key": key, "value": value, "tag": strings.ToLower(parts[1])})
		return `{{displayMarker "` + base64.RawURLEncoding.EncodeToString(metadata) + `"}}` + match
	})
	return displayLabelPrefix.ReplaceAllStringFunc(data, func(match string) string {
		parts := displayLabelPrefix.FindStringSubmatch(match)
		if strings.Contains(parts[1], "data-ui-text") || displayIDAttribute.MatchString(parts[1]) {
			return match
		}
		value := strings.TrimSpace(html.UnescapeString(parts[2]))
		if value == "" || utf8.RuneCountInString(value) > 500 || !displayHasWord.MatchString(value) {
			return match
		}
		key := displayCatalogKey(group, "label", value)
		registerDisplayText(key, group, value, 500)
		return "<label" + parts[1] + `><span data-ui-text="` + key + `" data-ui-default="` + html.EscapeString(value) + `">` + parts[2] + `</span><`
	})

}
func annotateDisplayLiteral(data []byte, group string, blocked *bool) []byte {
	s := string(data)
	var out strings.Builder
	pos := 0
	for _, pair := range displayRestricted.FindAllStringIndex(s, -1) {
		part := s[pos:pair[0]]
		if !*blocked {
			part = annotateDisplayChunk(part, group)
		}
		out.WriteString(part)
		tag := s[pair[0]:pair[1]]
		out.WriteString(tag)
		*blocked = !strings.HasPrefix(tag, "</")
		pos = pair[1]
	}
	tail := s[pos:]
	if !*blocked {
		tail = annotateDisplayChunk(tail, group)
	}
	out.WriteString(tail)
	return []byte(out.String())
}
func annotateDisplayList(list *parse.ListNode, group string, blocked *bool) {
	if list == nil {
		return
	}
	for _, node := range list.Nodes {
		switch n := node.(type) {
		case *parse.TextNode:
			n.Text = annotateDisplayLiteral(n.Text, group, blocked)
		case *parse.IfNode:
			b := *blocked
			annotateDisplayList(n.List, group, &b)
			b = *blocked
			annotateDisplayList(n.ElseList, group, &b)
		case *parse.RangeNode:
			b := *blocked
			annotateDisplayList(n.List, group, &b)
			b = *blocked
			annotateDisplayList(n.ElseList, group, &b)
		case *parse.WithNode:
			b := *blocked
			annotateDisplayList(n.List, group, &b)
			b = *blocked
			annotateDisplayList(n.ElseList, group, &b)
		}
	}
}
func initDisplayCatalog(t *template.Template) {
	t.Funcs(template.FuncMap{"displayMarker": func(encoded string) template.HTML {
		if _, err := base64.RawURLEncoding.DecodeString(encoded); err != nil {
			return ""
		}
		return template.HTML("<!--alpha-ui:" + encoded + "-->")
	}})

	for _, d := range displayTexts {
		switch {
		case strings.HasPrefix(d.Key, "out."):
			displayTextGroups[d.Key] = "미입고 현황"
		case strings.HasPrefix(d.Key, "nav."):
			displayTextGroups[d.Key] = "하단 메뉴"
		default:
			displayTextGroups[d.Key] = "공통 제목"
		}
	}
	all := t.Templates()
	sort.Slice(all, func(i, j int) bool { return all[i].Name() < all[j].Name() })
	for _, entry := range all {
		if entry.Tree == nil || entry.Name() == "ui-display-settings.html" || strings.Contains(entry.Name(), "login") || strings.Contains(entry.Name(), "entry-gate") || strings.Contains(entry.Name(), "passkey-enter") || strings.Contains(entry.Name(), "passkey-handoff") || strings.Contains(entry.Name(), "passkey-unregistered") {
			continue
		}
		blocked := false
		annotateDisplayList(entry.Tree.Root, displayGroup(entry.Name()), &blocked)
	}
	// Reparse only server-owned static trees so marker calls are real template
	// actions. Their trusted HTML comments survive auto-escaping and leave all
	// original tags/text intact for existing post-render enrichments and CSS.
	sources := map[string]string{}
	for _, entry := range all {
		if entry.Tree != nil && entry.Name() != "ui-display-settings.html" {
			sources[entry.Name()] = entry.Tree.Root.String()
		}
	}
	for _, entry := range all {
		if source, ok := sources[entry.Name()]; ok {
			template.Must(t.Parse("{{define " + strconv.Quote(entry.Name()) + "}}" + source + "{{end}}"))
		}
	}
	// Dynamic navigation is generated by the existing design script, not templates.
	data, _ := extras.ReadFile("extras/mobile-design-worker-v1.4.105.js")
	matches := append(displayJSMenu.FindAllStringSubmatch(string(data), -1), displayJSGroup.FindAllStringSubmatch(string(data), -1)...)
	for _, m := range matches {
		value := m[1]
		if utf8.RuneCountInString(value) <= 80 && displayHasWord.MatchString(value) {
			registerDisplayText("menu."+value, "전체 메뉴", value, 80)
		}
	}
	for _, value := range []string{"화면 꾸미기", "ERP 검사성적서 엑셀", "관리자 계정 관리", "내 비밀번호 변경", "관리자 앱", "내 계정", "업무 메뉴", "화면 설정", "화면 밝기", "지금 확인할 검사가 있어요", "출고 일정을 확인하세요", "출고 일정", "오늘 출고", "진행 중", "건 검사 신청 대기"} {
		registerDisplayText("menu."+value, "전체 메뉴", value, 80)
	}
}
