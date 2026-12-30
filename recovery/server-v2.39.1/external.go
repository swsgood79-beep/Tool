package main

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const cloudflaredSHA = "2493dbc168923bb3e59e5e7716f71deced92992eea9acd6e9d74f84ac7751343"

var cloudURL = regexp.MustCompile(`https://[a-z0-9]+(?:-[a-z0-9]+)*\.trycloudflare\.com`)

func (a *App) allowedRequest(r *http.Request) bool {
	if localRequest(r) {
		return true
	}
	a.mu.Lock()
	raw := a.state.Integration.Connection.PublicURL
	a.mu.Unlock()
	return requestMatchesTunnel(r, raw)
}

func requestMatchesTunnel(r *http.Request, raw string) bool {
	u, e := url.Parse(raw)
	if e != nil || raw == "" || r.Host != u.Host {
		return false
	}
	origin := r.Header.Get("Origin")
	return origin == "" || origin == raw
}
func (a *App) cloudTool(ctx context.Context) (string, error) {
	path := filepath.Join(a.dir, "cloudflared-2026.10.7.exe")
	if b, e := os.ReadFile(path); e == nil {
		if digest(b) != cloudflaredSHA {
			return "", errors.New("기존 인터넷 도구 체크섬이 다릅니다. 파일을 유지했습니다")
		}
		return path, nil
	}
	r, e := http.NewRequestWithContext(ctx, "GET", "https://github.com/cloudflare/cloudflared/releases/download/2026.10.7/cloudflared-windows-amd64.exe", nil)
	if e != nil {
		return "", e
	}
	res, e := a.httpClient().Do(r)
	if e != nil {
		return "", e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return "", fmt.Errorf("인터넷 도구 다운로드 HTTP %d", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, (128<<20)+1))
	if e != nil {
		return "", e
	}
	if digest(b) != cloudflaredSHA {
		return "", errors.New("인터넷 도구 체크섬 불일치")
	}
	return path, atomicFile(path, b)
}
func (a *App) startTunnel() {
	if a.testMode {
		a.mu.Lock()
		a.integration.TunnelStatus = "격리 테스트판에서는 외부 접속을 시작하지 않습니다"
		a.mu.Unlock()
		return
	}

	a.mu.Lock()
	if a.integration.CancelTunnel != nil || time.Now().Before(a.limitLocked().Until) {
		a.mu.Unlock()
		return
	}
	parent := context.Background()
	if a.internetAuto != nil {
		if a.internetAuto.Paused || a.internetAuto.Restoring {
			a.mu.Unlock()
			return
		}
		if a.internetAuto.Context != nil {
			parent = a.internetAuto.Context
		}
	}
	if parent.Err() != nil {
		a.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(parent)
	if a.internetAuto != nil {
		a.internetAuto.Attempt = time.Now()
		a.internetAuto.Failures++
		a.internetAuto.Next = time.Now().Add(internetRetryDelay(a.internetAuto.Failures))
	}
	if a.integration.trace == nil {
		a.integration.trace = &tunnelTrace{}
	}
	trace := a.integration.trace
	trace.mu.Lock()
	trace.attempt++
	trace.mu.Unlock()
	fixed := a.fixedLocked()
	if fixed {
		trace.record("고정 터널 시작 · Windows 서비스")
	} else {
		trace.record("연결 시작 · cloudflared 2026.10.7 · HTTP/2")
	}
	a.integration.CancelTunnel = cancel
	a.integration.TunnelStatus = "인터넷 연결 준비 중"
	a.integration.TunnelSession = token()
	base := a.localURL
	if base == "" {
		base = "http://127.0.0.1:18791"
	}
	a.mu.Unlock()
	go func() {
		defer func() {
			cancel()
			a.mu.Lock()
			defer a.mu.Unlock()
			a.integration.CancelTunnel = nil
			if a.internetAuto != nil {
				if parent.Err() != nil {
					a.integration.TunnelStatus = "인터넷 연결 종료"
				} else if a.internetAuto.Paused {
					a.integration.TunnelStatus = "인터넷 연결 끔 · 다음 실행 시 자동 연결"
				} else {
					a.internetAuto.Next = time.Now().Add(internetRetryDelay(a.internetAuto.Failures))
					a.integration.TunnelStatus += " · 자동 재연결 대기"
				}
			}
		}()
		if fixed {
			a.runFixedTunnel(ctx, trace)
			return
		}
		tool, e := a.cloudTool(ctx)
		if e != nil {
			a.mu.Lock()
			trace.record("도구 준비 실패 · " + networkReason(e))
			a.integration.TunnelStatus = e.Error()
			a.mu.Unlock()
			return
		}
		cmd := exec.CommandContext(ctx, tool, "tunnel", "--url", base, "--no-autoupdate", "--protocol", "http2")
		hideChildWindow(cmd)
		pipe, e := cmd.StderrPipe()
		if e != nil {
			trace.record("로그 채널 열기 실패")
			return
		}
		cmd.Stdout = cmd.Stderr
		if e = cmd.Start(); e != nil {
			trace.record("프로세스 실행 실패")
			a.mu.Lock()
			a.integration.TunnelStatus = "연결 프로세스 시작 실패"
			a.mu.Unlock()
			return
		}
		started := time.Now()
		trace.record("프로세스 실행 완료 · 주소 발급 대기")
		release, err := manageChild(cmd)
		if err != nil {
			cancel()
			cmd.Wait()
			a.mu.Lock()
			trace.record("프로세스 관리 실패")
			a.integration.TunnelStatus = "인터넷 프로세스 관리 실패"
			a.mu.Unlock()
			return
		}
		defer release()
		// Drain cloudflared while HTTPS verification and GitHub publication run.
		// A full Windows pipe must never block tunnel registration.
		urls := make(chan string, 1)
		drained := make(chan struct{})
		limited := false
		go func() {
			defer close(drained)
			if err := scanIssuance(pipe, urls, trace, &limited); err != nil {
				trace.record("로그 읽기 실패")
			} else {
				trace.record("로그 스트림 끝")
			}
			cancel()
		}()
		published := ""
		lastFailure := ""
		select {
		case <-time.After(60 * time.Second):
			trace.record("발급 제한 시간 60초 초과 · 앱에서 종료 요청")
			lastFailure = "Cloudflare 주소 발급 시간 초과"
		case <-ctx.Done():
			if parent.Err() == nil {
				lastFailure = "Cloudflare 프로세스 종료"
			}
		case endpoint := <-urls:
			trace.record("임시 주소 수신")
			a.mu.Lock()
			e = a.transaction(func(s *State) error { s.Integration.Connection.PublicURL = endpoint; return nil })
			provider := a.state.Integration.Connection.Provider
			a.mu.Unlock()
			if e != nil {
				lastFailure = "연결 정보 저장 실패"
				trace.record(lastFailure)
			} else {
				if provider == "pages" {
					published = endpoint
				}
				if err := a.connectExternal(ctx, endpoint, provider); err != nil {
					lastFailure = err.Error()
					trace.record("검증 또는 게시 중단 · " + lastFailure)
				} else {
					lastFailure = a.watchExternal(ctx, endpoint, 30*time.Second, 8*time.Second)
					if lastFailure != "" {
						trace.record(lastFailure)
					}
				}
			}
		}
		if ctx.Err() == nil {
			trace.record("앱에서 터널 종료 요청")
		}
		cancel()
		<-drained
		cmd.Wait()
		if st := cmd.ProcessState; st != nil {
			trace.record(fmt.Sprintf("프로세스 종료 코드 %d (0x%08X) · 실행 %.1f초", st.ExitCode(), uint32(st.ExitCode()), time.Since(started).Seconds()))
		} else {
			trace.record("종료 코드 없음")
		}
		a.mu.Lock()
		if limited {
			a.throttleLocked(time.Now())
			lastFailure = "Cloudflare HTTP 429 · 요청 제한"
		}
		a.state.Integration.Connection.PublicURL = ""
		if lastFailure != "" {
			a.integration.TunnelStatus = "연결 실패: " + lastFailure
		} else {
			a.integration.TunnelStatus = "인터넷 연결 종료"
		}
		a.mu.Unlock()
		if published != "" {
			c, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			a.publishPointer(c, false)
			cancel()
		}
	}()
}
func (a *App) publishPointer(ctx context.Context, online bool) error {
	a.mu.Lock()
	c := a.state.Integration.Connection
	session := a.integration.TunnelSession
	installation := browserReconnectInstallation(a.state.Board)
	if session == "" {
		session = token()
		a.integration.TunnelSession = session
	}
	a.mu.Unlock()
	if c.GitHubToken == "" {
		return errors.New("GitHub 연결키가 없습니다")
	}
	path := "/repos/" + repository + "/contents/qr-endpoint.json"
	b, status, e := a.github(ctx, "GET", path+"?ref=main", c.GitHubToken, nil, "")
	if e != nil {
		return e
	}
	var old struct{ SHA, Content string }
	if status == 200 {
		if e = json.Unmarshal(b, &old); e != nil {
			return e
		}
		if !online {
			decoded, e := base64.StdEncoding.DecodeString(strings.ReplaceAll(old.Content, "\n", ""))
			if e != nil {
				return e
			}
			var pointer struct{ Session string }
			if e = json.Unmarshal(decoded, &pointer); e != nil {
				return e
			}
			if pointer.Session != session {
				return nil
			}
		}
	} else if status != 404 {
		return fmt.Errorf("GitHub 주소 확인 HTTP %d", status)
	}
	endpoint := c.PublicURL
	if !online {
		endpoint = ""
	}
	pointer, _ := json.Marshal(map[string]any{"application": "wanryotalk", "version": 1, "online": online, "endpoint": endpoint, "session": session, "installation": installation, "updated_at": time.Now().UTC().Format(time.RFC3339)})
	body, _ := json.Marshal(map[string]any{"message": "Update current PC connection", "branch": "main", "sha": old.SHA, "content": base64.StdEncoding.EncodeToString(pointer)})
	_, status, e = a.github(ctx, "PUT", path, c.GitHubToken, body, "application/json")
	if e != nil {
		return e
	}
	if status != 200 && status != 201 {
		return fmt.Errorf("GitHub 주소 게시 HTTP %d", status)
	}
	return nil
}

func scanTunnel(reader io.Reader, urls chan<- string) { scanCloudLog(reader, urls, nil) }
func scanCloudLog(reader io.Reader, urls chan<- string, trace *tunnelTrace) error {
	return scanIssuance(reader, urls, trace, nil)
}
func scanIssuance(reader io.Reader, urls chan<- string, trace *tunnelTrace, limited *bool) error {
	scan := bufio.NewScanner(reader)
	scan.Buffer(make([]byte, 4096), 128<<10)
	found := false
	for scan.Scan() {
		trace.cloudLine(scan.Text())
		if found {
			continue
		}
		if limited != nil && issuanceLimited(scan.Text()) {
			*limited = true
			continue
		}
		for _, endpoint := range cloudURL.FindAllString(scan.Text(), -1) {
			if strings.Contains(endpoint, "-") {
				if limited != nil {
					*limited = false
				}
				urls <- endpoint
				found = true
				break
			}
		}
	}
	return scan.Err()
}
func (a *App) progress(ctx context.Context, msg string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if ctx.Err() == nil {
		if msg == "외부 접속 연결됨" {
			a.clearThrottleLocked()
		}
		if a.internetAuto != nil && (a.integration.TunnelStatus == "외부 접속 연결됨" && msg != "외부 접속 연결됨" || strings.HasPrefix(msg, "외부 주소 확인")) {
			a.internetAuto.Attempt = time.Now()
		}
		a.integration.trace.record(msg)
		a.integration.TunnelStatus = msg
	}
}
func networkReason(err error) string {
	var fallback *tunnelDNSError
	if errors.As(err, &fallback) {
		return fallback.reason
	}
	var dns *net.DNSError
	var cert *tls.CertificateVerificationError
	var ne net.Error
	switch {
	case errors.As(err, &dns):
		return "DNS 주소 조회 실패"
	case errors.As(err, &cert):
		return "보안 인증서 확인 실패"
	case errors.As(err, &ne) && ne.Timeout():
		return "응답 시간 초과"
	default:
		return "네트워크 연결 실패"
	}
}
func (a *App) probeAddress(ctx context.Context, endpoint, board, session string) string {
	started := time.Now()
	path := "/ready/" + board
	if endpoint == fixedOrigin {
		path = "/ready-fixed"
	}
	req, err := http.NewRequestWithContext(ctx, "GET", endpoint+path, nil)
	if err != nil {
		return "주소 형식 오류"
	}
	req.Header.Set("Cache-Control", "no-cache")
	client := *a.httpClient()
	if client.Transport == nil && cloudURL.FindString(endpoint) == endpoint && endpoint != "" {
		// Only replace DNS for the direct readiness connection. Keep HTTPS hostname, certificate and proxy checks.
		tr := http.DefaultTransport.(*http.Transport).Clone()
		tr.DialContext = withTunnelDNS(req.URL.Hostname(), tr.DialContext, tunnelDNSQuery)
		client.Transport = tr
		defer tr.CloseIdleConnections()
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Do(req)
	if err != nil {
		return networkReason(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Sprintf("Cloudflare HTTP %d", res.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 2048))
	if err != nil {
		return "응답 읽기 실패"
	}
	var v struct {
		Application, Session string
		PCMs                 int64
	}
	if json.Unmarshal(data, &v) != nil || v.Application != "wanryotalk" {
		return "알파 PC 응답 확인 실패"
	}
	if session == "" || !equal(v.Session, session) {
		return "연결 세션 불일치"
	}
	if endpoint == fixedOrigin {
		total := time.Since(started).Milliseconds()
		a.mu.Lock()
		trace := a.integration.trace
		a.mu.Unlock()
		trace.record(fmt.Sprintf("응답 확인 · PC 내부 %dms · Cloudflare 경유 전체 %dms", v.PCMs, total))
	}
	return ""
}
func (a *App) connectExternal(ctx context.Context, endpoint, provider string) error {
	a.mu.Lock()
	board, session := a.state.Board, a.integration.TunnelSession
	a.mu.Unlock()
	deadline := time.Now().Add(90 * time.Second)
	reason := "응답 대기"
	for i := 1; ; i++ {
		a.progress(ctx, fmt.Sprintf("외부 주소 확인 %d회 · %s", i, reason))
		shot, end := context.WithTimeout(ctx, 14*time.Second)
		result := a.probeAddress(shot, endpoint, board, session)
		end()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if result == "" {
			break
		}
		reason = result
		if result == "Cloudflare HTTP 429" {
			if !a.waitLimitedProbe(ctx) {
				return ctx.Err()
			}
			deadline = time.Now().Add(90 * time.Second)
			continue
		}
		delay := time.Second
		if time.Now().After(deadline) {
			if !strings.Contains(reason, "DNS") {
				return errors.New("외부 주소 · " + reason)
			}
			delay = 20 * time.Second
		}
		a.mu.Lock()
		if a.internetAuto != nil {
			a.internetAuto.Attempt = time.Now()
		}
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
	}
	if provider != "pages" {
		return nil
	}
	for i := 1; i <= 3; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if i == 1 {
			a.mu.Lock()
			if a.internetAuto != nil {
				a.internetAuto.Attempt = time.Now()
			}
			a.mu.Unlock()
		}
		a.progress(ctx, fmt.Sprintf("GitHub 고정 QR 연결 중 %d/3", i))
		publish, end := context.WithTimeout(ctx, 25*time.Second)
		err := a.publishPointer(publish, true)
		end()
		if err == nil {
			return nil
		}
		msg := err.Error()
		if !strings.HasPrefix(msg, "GitHub ") {
			msg = "GitHub · " + networkReason(err)
		}
		if i == 3 || strings.HasSuffix(msg, " 401") || strings.HasSuffix(msg, " 403") || strings.HasSuffix(msg, " 422") {
			return errors.New(msg)
		}
		a.progress(ctx, msg+" · 같은 주소로 재시도")
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(i) * 2 * time.Second):
		}
	}
	return errors.New("GitHub 게시 실패")
}

// Probe the live tunnel, even when cloudflared is running but no longer forwarding.
// Only the owning goroutine stops the child. The existing backoff handles restarts.
func (a *App) watchExternal(ctx context.Context, endpoint string, normal, retry time.Duration) string {
	a.mu.Lock()
	board, session := a.state.Board, a.integration.TunnelSession
	a.mu.Unlock()
	a.progress(ctx, "외부 접속 연결됨")
	delay := normal
	failures := 0
	for {
		select {
		case <-ctx.Done():
			return ""
		case <-time.After(delay):
		}
		shot, end := context.WithTimeout(ctx, 14*time.Second)
		reason := a.probeAddress(shot, endpoint, board, session)
		end()
		if ctx.Err() != nil {
			return ""
		}
		if reason == "" {
			if failures > 0 {
				a.progress(ctx, "외부 접속 연결됨")
			}
			delay = normal
			failures = 0
			continue
		}
		if reason == "Cloudflare HTTP 429" {
			a.progress(ctx, "외부 연결 재확인 · HTTP 429")
			if !a.waitLimitedProbe(ctx) {
				return ""
			}
			a.mu.Lock()
			if a.internetAuto != nil {
				a.internetAuto.Attempt = time.Now()
			}
			a.mu.Unlock()
			failures = 1
			delay = 0
			continue
		}
		failures++
		if failures >= 3 {
			return "외부 연결 3회 연속 실패 · " + reason
		}
		delay = retry
		a.progress(ctx, fmt.Sprintf("연결 재확인 %d/3 · %s", failures, reason))
	}
}

const fixedHost = "server.alphaworkapp.com"
const fixedOrigin = "https://" + fixedHost

var fixedServiceAvailable = func() bool { return false }

func (a *App) fixedLocked() bool {
	return !a.testMode && a.state.Integration.Connection.Provider == "pages" && fixedServiceAvailable()
}

// Windows owns the connector. Only publish after the external probe returns this PC's session.
func (a *App) runFixedTunnel(ctx context.Context, trace *tunnelTrace) {
	a.mu.Lock()
	a.state.Integration.Connection.PublicURL = fixedOrigin
	a.mu.Unlock()
	reason := ""
	if err := a.connectExternal(ctx, fixedOrigin, "pages"); err != nil {
		reason = err.Error()
	} else {
		trace.record("고정 주소 검증 및 QR 게시 완료")
		reason = a.watchExternal(ctx, fixedOrigin, 30*time.Second, 8*time.Second)
	}
	a.mu.Lock()
	a.state.Integration.Connection.PublicURL = ""
	a.integration.TunnelStatus = "인터넷 연결 종료"
	if reason != "" && ctx.Err() == nil {
		a.integration.TunnelStatus = "연결 실패: " + reason
		trace.record("고정 터널 · " + reason)
	}
	a.mu.Unlock()
	cleanup, end := context.WithTimeout(context.Background(), 15*time.Second)
	defer end()
	a.publishPointer(cleanup, false)
}
