package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"html/template"
	"net/http"
	"strings"
	"time"
)

const (
	machiningPCSettings = "/machining-admin/pc-alert"
	machiningPCPrefix   = "/machining-pc/"
	machiningPCTarget   = "/machining-admin?filter=receipt"
)

type machiningPCPair struct {
	AccountID              string
	Revision, MenuRevision int64
	Expires                time.Time
}

type machiningPCLink struct {
	Origin, AccountID, Secret, PublicKey, Installation string
}

func (a *App) machiningPCAccount(s Session) *AdminAccount {
	u := adminAccount(&a.state, s.AccountID)
	if u == nil || !u.Enabled || u.Revision != s.AccountRevision || !adminMenus(&a.state, s).ReceivesMachiningAlerts() {
		return nil
	}
	return u
}

func (a *App) machiningPCSettingsHTTP(w http.ResponseWriter, r *http.Request, session Session) bool {
	if r.URL.Path != machiningPCSettings {
		return false
	}
	u := a.machiningPCAccount(session)
	if u == nil {
		http.Error(w, "가공 완료 알림을 받도록 설정된 개인 관리자 계정이 필요합니다.", 403)
		return true
	}
	origin := browserSessionOrigin(r)
	if !validMachiningPCOrigin(origin) {
		http.Error(w, "HTTPS 접속 주소로 다시 열어 주세요.", 403)
		return true
	}
	requested := ""
	if r.Method == "POST" {
		action := r.FormValue("action")
		if action != "pair" && action != "disconnect" {
			http.Error(w, "연결 요청을 확인해 주세요.", 400)
			return true
		}
		now := time.Now()
		for key, pair := range a.integration.MachiningPCPairs {
			if pair.AccountID == u.ID || !pair.Expires.After(now) {
				delete(a.integration.MachiningPCPairs, key)
			}
		}
		if action == "disconnect" {
			id := u.ID
			if err := a.commitAnnouncement(func(s *State) error {
				adminAccount(s, id).MachiningPCSecretHash = ""
				return nil
			}); err != nil {
				http.Error(w, "연결 해제를 저장하지 못했습니다.", 500)
				return true
			}
			http.Redirect(w, r, machiningPCSettings, 303)
			return true
		}
		if a.integration.MachiningPCPairs == nil {
			a.integration.MachiningPCPairs = make(map[string]machiningPCPair)
		}
		if len(a.integration.MachiningPCPairs) >= 64 {
			http.Error(w, "잠시 뒤 다시 시도해 주세요.", 429)
			return true
		}
		code := token()
		a.integration.MachiningPCPairs[hashToken(code)] = machiningPCPair{u.ID, u.Revision, u.MenuRevision, now.Add(10 * time.Minute)}
		requested = origin + "#" + code
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = machiningPCSettingsPage.Execute(w, map[string]any{
		"CSRF": session.CSRF, "Connected": u.MachiningPCSecretHash != "", "Code": requested,
		"WindowsZip": "https://raw.githubusercontent.com/swsgood79-beep/Tool/recovery-v2.39.1/recovery/server-builds/AlphaWorkComplete-Recovered-Windows-x64-v" + releaseVersion + ".zip",
	})
	return true
}

var machiningPCSettingsPage = template.Must(template.New("machining-pc").Parse(`<!doctype html><html lang="ko"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>가공 PC 알림 연결</title><link rel="stylesheet" href="/machining-v1.4.103.css"><main><p><a href="/machining-admin">← 가공 작업 관리</a></p><h1>가공 PC 알림 연결</h1><p>알림을 받을 PC에서 <a href="{{.WindowsZip}}">PC 알림 파일</a>을 받아 압축을 푼 뒤 <strong>Start-Machining-PC-Alerts.cmd</strong>를 실행하세요. 연결 코드를 만들어 알파 알림 창에 붙여 넣으면 됩니다.</p>{{if .Connected}}<p>이 계정의 가공 PC 알림이 연결되어 있습니다. 새 PC를 연결하면 이전 연결은 해제됩니다.</p>{{end}}{{if .Code}}<label for="code">일회용 연결 코드 · 10분 유효</label><input id="code" readonly value="{{.Code}}" style="width:100%;margin:8px 0">{{end}}<form method="post"><input type="hidden" name="csrf" value="{{.CSRF}}"><button name="action" value="pair">연결 코드 만들기</button>{{if .Connected}} <button name="action" value="disconnect">PC 알림 연결 해제</button>{{end}}</form></main></html>`))

func (a *App) machiningPCPublicHTTP(w http.ResponseWriter, r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, machiningPCPrefix) {
		return false
	}
	if !localRequest(r) && (!secureRequest(r) || !a.state.Integration.MobileEnabled) {
		http.Error(w, "원격 접속이 허용되지 않았습니다.", 403)
		return true
	}
	action := strings.TrimPrefix(r.URL.Path, machiningPCPrefix)
	switch action {
	case "proof":
		nonce := r.URL.Query().Get("nonce")
		if r.Method != "GET" || !validPhotoID.MatchString(nonce) {
			http.Error(w, "잘못된 연결 확인 요청입니다.", 400)
			return true
		}
		signature := ed25519.Sign(browserReconnectKey(&a.state), machiningPCProof(browserSessionOrigin(r), nonce))
		jsonReply(w, map[string]string{"signature": base64.RawURLEncoding.EncodeToString(signature)})
	case "redeem":
		if r.Method != "POST" {
			http.Error(w, "지원하지 않는 요청입니다.", 405)
			return true
		}
		r.Body = http.MaxBytesReader(w, r.Body, 2048)
		key := hashToken(r.FormValue("code"))
		pair, exists := a.integration.MachiningPCPairs[key]
		u := a.machiningPCAccount(Session{AccountID: pair.AccountID, AccountRevision: pair.Revision})
		if !exists || !pair.Expires.After(time.Now()) || u == nil || u.MenuRevision != pair.MenuRevision {
			http.Error(w, "연결 코드가 만료되었습니다. 새 코드를 만들어 주세요.", 403)
			return true
		}
		secret := token()
		id := u.ID
		if err := a.commitAnnouncement(func(s *State) error {
			adminAccount(s, id).MachiningPCSecretHash = hashToken(secret)
			return nil
		}); err != nil {
			http.Error(w, "PC 알림 연결을 저장하지 못했습니다.", 500)
			return true
		}
		delete(a.integration.MachiningPCPairs, key)
		connection := machiningPCLink{AccountID: id, Secret: secret, PublicKey: base64.RawURLEncoding.EncodeToString(browserReconnectKey(&a.state).Public().(ed25519.PublicKey))}
		if a.state.Integration.Connection.Provider == "pages" {
			connection.Installation = browserReconnectInstallation(a.state.Board)
		}
		jsonReply(w, connection)
	case "notices", "confirm", "confirm-all":
		if action == "notices" && r.Method != "GET" || action != "notices" && r.Method != "POST" {
			http.Error(w, "지원하지 않는 요청입니다.", 405)
			return true
		}
		user := adminAccount(&a.state, r.Header.Get("X-Alpha-PC-Account"))
		secret, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if user == nil || !user.Enabled || !validPhotoID.MatchString(secret) ||
			!equal(user.MachiningPCSecretHash, hashToken(secret)) {
			http.Error(w, "PC 알림 연결을 다시 해 주세요.", 401)
			return true
		}
		session := Session{AccountID: user.ID, AccountRevision: user.Revision}
		if !adminMenus(&a.state, session).Machining {
			http.Error(w, "가공 관리 권한이 필요합니다.", 403)
			return true
		}
		if action == "confirm-all" {
			ids, err := a.acknowledgeAllMachiningNotices(session)
			if err != nil {
				http.Error(w, "알림 확인을 저장하지 못했습니다.", 500)
				return true
			}
			jsonReply(w, struct{ IDs []int64 }{IDs: ids})
			return true
		}
		if action == "confirm" {
			r.Body = http.MaxBytesReader(w, r.Body, 2048)
			id := number(r.FormValue("id"))
			for _, n := range a.state.TeamNotices {
				if n.ID == id && n.TestKind != "assembly" && teamNoticeVisible(&a.state, n, session) {
					if err := a.acknowledgeTeamNotice(id, session); err != nil {
						http.Error(w, "알림 확인을 저장하지 못했습니다.", 500)
						return true
					}
					jsonReply(w, map[string]bool{"ok": true})
					return true
				}
			}
			http.NotFound(w, r)
			return true
		}
		notices := make([]TeamNotice, 0)
		received := indexReceivedMachiningRuns(&a.state)
		for _, n := range a.state.TeamNotices {
			if n.TestKind != "assembly" && !received.includes(n) && teamNoticeVisible(&a.state, n, session) && !containsAccount(n.ReadBy, user.ID) {
				n.ReadBy, n.Recipients = nil, nil
				notices = append(notices, n)
				if len(notices) == 100 {
					break
				}
			}
		}
		jsonReply(w, notices)
	default:
		http.NotFound(w, r)
	}
	return true
}

func machiningPCProof(origin, nonce string) []byte {
	return []byte("alpha-machining-pc-v1\n" + origin + "\n" + nonce)
}
