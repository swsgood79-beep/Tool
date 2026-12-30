package main

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Separate from App.mu so draining the child pipe never waits on application I/O.
// Only fixed diagnostic labels and numeric codes are retained. No raw lines.
type tunnelTrace struct {
	mu      sync.Mutex
	entries []string
	attempt int
}

func (t *tunnelTrace) record(msg string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(t.entries) >= 96 {
		copy(t.entries, t.entries[1:])
		t.entries = t.entries[:95]
	}
	t.entries = append(t.entries, fmt.Sprintf("%s #%d %s", time.Now().Format("15:04:05"), t.attempt, msg))
}
func (t *tunnelTrace) snapshot() string {
	head := "알파 PC " + releaseVersion + " · 연결 상세 로그 · 최신순 (PC 시각)\r\n"
	if t == nil {
		return head + "연결 시도 기록 없음"
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	var b strings.Builder
	b.WriteString(head)
	for i := len(t.entries) - 1; i >= 0; i-- {
		b.WriteString(t.entries[i])
		b.WriteString("\r\n")
	}
	return b.String()
}
func (a *App) connectionLog() string {
	a.mu.Lock()
	t := a.integration.trace
	a.mu.Unlock()
	return t.snapshot()
}

var tunnelHTTPCode = regexp.MustCompile(`(?i)(?:status(?: code|code)?|http(?:/[0-9.]+)?|response code|error code|code|returned)[ :=]+([1-5][0-9]{2})\b|\b(400|401|403|404|407|408|429|500|502|503|504|530) (?:bad|unauthorized|forbidden|not found|too many|internal|service|gateway|proxy)`)
var tunnelLabels = [][2]string{
	{"requesting new quick tunnel", "임시 터널 발급 요청"},
	{"failed to request quick tunnel", "임시 터널 발급 요청 실패"},
	{"failed to unmarshal", "서버 응답 해석 실패"}, {"invalid character", "응답 형식 오류"},
	{"registered tunnel connection", "엣지 연결 등록 완료"}, {"failed to dial", "서버 연결 실패"},
	{"failed to serve", "터널 서비스 실패"}, {"failed to connect", "연결 실패"},
	{"no such host", "DNS 호스트 없음"}, {"server misbehaving", "DNS 서버 오류"}, {"lookup ", "DNS 조회"},
	{"tls handshake", "TLS 협상"}, {"x509", "인증서 검증 오류"}, {"certificate signed by unknown", "신뢰되지 않은 인증서"},
	{"i/o timeout", "입출력 시간 초과"}, {"context deadline exceeded", "요청 시간 초과"},
	{"connection refused", "연결 거부"}, {"actively refused", "연결 거부"}, {"connection reset", "연결 초기화"},
	{"forcibly closed", "원격 연결 종료"}, {"access is denied", "접근 거부"}, {"network is unreachable", "네트워크 도달 불가"},
	{"proxyconnect", "프록시 연결 오류"}, {"too many requests", "요청 횟수 제한"}, {"rate limit", "호출 제한"},
	{"failed to resolve", "주소 확인 실패"}, {"unable to reach the origin", "PC 서버 접근 실패"},
	{"unexpected eof", "응답 중단"}, {"flag provided but not defined", "지원하지 않는 실행 옵션"},
	{"address already in use", "포트 사용 중"}, {"panic:", "프로그램 내부 오류"}, {"fatal", "치명적 오류"},
	{"unable to establish", "터널 연결 실패"}, {"protocol quic", "QUIC"}, {"http2", "HTTP/2"},
}

func (t *tunnelTrace) cloudLine(raw string) {
	if t == nil {
		return
	}
	s := strings.ToLower(raw)
	var parts []string
	if m := tunnelHTTPCode.FindStringSubmatch(s); m != nil {
		parts = append(parts, "HTTP "+m[1]+m[2])
	}
	for _, pair := range tunnelLabels {
		if strings.Contains(s, pair[0]) {
			parts = append(parts, pair[1])
		}
	}
	if len(parts) == 0 {
		if !strings.Contains(s, "err") && !strings.Contains(s, "warn") && !strings.Contains(s, "failed") {
			return
		}
		parts = append(parts, "미분류 경고 또는 오류")
	}
	t.record("cloudflared · " + strings.Join(parts, " · "))
}
