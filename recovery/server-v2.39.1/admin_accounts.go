package main

import (
	"errors"
	"html/template"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

type AdminAccount struct {
	ID, Username, Name, PasswordHash string
	Menus                            *AdminMenus `json:",omitempty"`
	PendingOff                       bool        `json:",omitempty"` // Older inspection accounts retain access.
	MenuRevision                     int64       `json:",omitempty"`
	MachiningPCSecretHash            string      `json:",omitempty"`
	Role                             string      `json:",omitempty"`
	Enabled                          bool
	Revision                         int64
}
type AdminAccountView struct {
	ID, Username, Name string
	Role               string
	Menus              AdminMenus
	MenuRevision       int64
	Manager            bool
	Pending            bool
	Enabled            bool
	Revision           int64
	PurchaseRecipient  bool
}

var accountUsername = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{2,31}$`)
var accountDummyHash = func() []byte {
	h, e := bcrypt.GenerateFromPassword([]byte(token()), 12)
	if e != nil {
		panic(e)
	}
	return h
}()

func adminAccount(s *State, id string) *AdminAccount {
	for i := range s.AdminAccounts {
		if s.AdminAccounts[i].ID == id {
			return &s.AdminAccounts[i]
		}
	}
	return nil
}
func adminAccountByUsername(s *State, username string) *AdminAccount {
	for i := range s.AdminAccounts {
		if s.AdminAccounts[i].Username == username {
			return &s.AdminAccounts[i]
		}
	}
	return nil
}
func validAccountSession(s *State, session Session) bool {
	if session.MachiningDeviceID != "" && !validDeviceSession(s, session) {
		return false
	}
	if session.NativeGrantID != "" {
		g := nativeLogin(s, session.NativeGrantID)
		if g == nil || !nativeLoginValid(s, *g) {
			return false
		}
	}
	if !session.Expires.After(time.Now()) {
		return false
	}
	if session.AccountID == "" {
		return true
	}
	u := adminAccount(s, session.AccountID)
	return u != nil && u.Enabled && u.Role != "worker" && u.Revision == session.AccountRevision
}
func ownerOnlyAdminPath(path string) bool {
	for _, prefix := range []string{"/ui-display-settings", "/android-admin-settings", "/admin-accounts", "/projects/trash", "/mobile-access", "/mobile-admin/passkey", "/settings", "/connection", "/backup", "/phone", "/data-storage", "/schedule", "/market-settings"} {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}
	return false
}
func accountPassword(password string) error {
	if utf8.RuneCountInString(password) < 8 {
		return errors.New("비밀번호는 8자 이상 입력해 주세요.")
	}
	if len(password) > 72 {
		return errors.New("비밀번호가 너무 깁니다. 조금 짧게 입력해 주세요.")
	}
	return nil
}
func (a *App) revokeAccountSessions(id string) {
	for key, s := range a.sessions {
		if s.AccountID == id {
			delete(a.sessions, key)
		}
	}
	for key, pair := range a.integration.MachiningPCPairs {
		if pair.AccountID == id {
			delete(a.integration.MachiningPCPairs, key)
		}
	}
}
func (a *App) issueAccountSession(w http.ResponseWriter, r *http.Request, u *AdminAccount) {
	for key, existing := range a.sessions {
		if !validAccountSession(&a.state, existing) {
			delete(a.sessions, key)
		}
	}
	value := token()
	session := Session{BrowserOrigin: browserSessionOrigin(r), CSRF: token(), Expires: time.Now().Add(8 * time.Hour), AccountID: u.ID, AccountRevision: u.Revision}
	if u.Role == "machining" && !a.testMode && (secureRequest(r) || localRequest(r)) {
		a.rememberMachiningBrowser(w, r, value, session)
		return
	}
	a.sessions[hashToken(value)] = session
	http.SetCookie(w, &http.Cookie{Name: a.sessionCookie(), Value: value, Path: "/", HttpOnly: true, Secure: secureRequest(r), SameSite: http.SameSiteStrictMode, MaxAge: 8 * 3600})
}
func validAccountRole(role string) bool {
	switch role {
	case "", "admin", "purchasing", "machining", "worker":
		return true
	default:
		return false
	}
}

func validNewAccountUsername(username string) bool {
	return accountUsername.MatchString(username) && username != ownerUsername &&
		username != "admin" && username != "administrator" && username != "owner" && username != "root"
}

func removeAccountConnections(s *State, id string) {
	s.MachiningDevices = slices.DeleteFunc(s.MachiningDevices, func(d MachiningDevice) bool { return d.AccountID == id })
	s.NativeAdminLogins = slices.DeleteFunc(s.NativeAdminLogins, func(v NativeAdminLogin) bool { return v.AccountID == id })
	if s.NativeAdminPush != nil {
		s.NativeAdminPush.Devices = slices.DeleteFunc(s.NativeAdminPush.Devices, func(v NativeAdminDevice) bool { return v.AccountID == id })
	}
}

func (a *App) editAdminAccount(r *http.Request, u *AdminAccount) error {
	id := u.ID
	if u.MenuRevision != number(r.FormValue("menu_revision")) {
		return errors.New("계정 권한이 다른 화면에서 변경됐습니다. 새로고침해 주세요")
	}
	if r.FormValue("action") == "delete" {
		if r.FormValue("confirm_delete") != "1" {
			return errors.New("계정을 삭제하려면 삭제 확인을 선택해 주세요")
		}
		err := a.commitAnnouncement(func(s *State) error {
			s.AdminAccounts = slices.DeleteFunc(s.AdminAccounts, func(v AdminAccount) bool { return v.ID == id })
			removeAccountConnections(s, id)
			s.MachiningTestRecipients = slices.DeleteFunc(s.MachiningTestRecipients, func(v string) bool { return v == id })
			s.AssemblyTestRecipients = slices.DeleteFunc(s.AssemblyTestRecipients, func(v string) bool { return v == id })
			if s.PurchasingRecipient == id {
				s.PurchasingRecipient = ""
			}
			return nil
		})
		if err == nil {
			a.revokeAccountSessions(id)
		}
		return err
	}
	name := strings.TrimSpace(r.FormValue("name"))
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	role := r.FormValue("role")
	if !validText(name, 40) {
		return errors.New("이름을 40자 이내로 입력해 주세요.")
	}
	if role == "" || !validAccountRole(role) {
		return errors.New("계정 권한을 확인해 주세요.")
	}
	if username != u.Username && !validNewAccountUsername(username) {
		return errors.New("아이디는 영문 소문자·숫자와 . _ - 로 3~32자 입력해 주세요. 관리자 예약 아이디는 사용할 수 없습니다.")
	}
	if existing := adminAccountByUsername(&a.state, username); existing != nil && existing.ID != id {
		return errors.New("이미 사용 중인 아이디입니다.")
	}
	roleChanged := (u.Role != role) && !(u.Role == "" && role == "admin")
	reauthenticate := roleChanged || username != u.Username
	err := a.commitAnnouncement(func(s *State) error {
		v := adminAccount(s, id)
		v.Name, v.Username, v.Role = name, username, role
		if roleChanged {
			v.Menus = nil
			v.PendingOff = true
			if s.PurchasingRecipient == id && role != "purchasing" {
				s.PurchasingRecipient = ""
			}
		}
		v.MenuRevision++
		if reauthenticate {
			v.Revision++
			v.MachiningPCSecretHash = ""
			removeAccountConnections(s, id)
		}
		return nil
	})
	if err == nil && reauthenticate {
		a.revokeAccountSessions(id)
	}
	return err
}

func (a *App) manageAdminAccount(r *http.Request) error {
	action := r.FormValue("action")
	if action == "owner-name" {
		name := strings.TrimSpace(r.FormValue("name"))
		if !validText(name, 40) {
			return errors.New("대표 관리자 이름을 40자 이내로 입력해 주세요")
		}
		return a.transaction(func(s *State) error {
			if r.FormValue("owner_original") != s.OwnerName {
				return errors.New("이름이 다른 화면에서 변경되었습니다. 새로고침 후 다시 저장하세요")
			}
			s.OwnerName = name
			return nil
		})
	}

	if action == "create" {
		role := r.FormValue("role")
		if !validAccountRole(role) {
			return errors.New("계정 권한을 확인해 주세요.")
		}
		name, username := strings.TrimSpace(r.FormValue("name")), strings.ToLower(strings.TrimSpace(r.FormValue("username")))
		if !validText(name, 40) {
			return errors.New("이름을 40자 이내로 입력해 주세요.")
		}
		if !validNewAccountUsername(username) {
			return errors.New("아이디는 영문 소문자·숫자와 . _ - 로 3~32자 입력해 주세요. 관리자 예약 아이디는 사용할 수 없습니다.")
		}
		if adminAccountByUsername(&a.state, username) != nil {
			return errors.New("이미 사용 중인 아이디입니다.")
		}
		pw := r.FormValue("password")
		if err := accountPassword(pw); err != nil {
			return err
		}
		if pw != r.FormValue("confirm") {
			return errors.New("비밀번호 확인이 다릅니다.")
		}
		if len(a.state.AdminAccounts) >= 50 {
			return errors.New("등록 가능한 계정 수를 초과했습니다.")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
		if err != nil {
			return err
		}
		return a.commitAnnouncement(func(s *State) error {
			s.AdminAccounts = append(s.AdminAccounts, AdminAccount{ID: token(), Name: name, Username: username, Role: role, PendingOff: true, PasswordHash: string(hash), Enabled: true, Revision: 1})
			if role == "purchasing" && s.PurchasingRecipient == "" {
				s.PurchasingRecipient = s.AdminAccounts[len(s.AdminAccounts)-1].ID
			}
			return nil
		})
	}
	u := adminAccount(&a.state, r.FormValue("id"))
	if u == nil {
		return errors.New("계정을 찾을 수 없습니다.")
	}
	if u.Revision != number(r.FormValue("revision")) {
		return errors.New("계정 정보가 변경되었습니다. 화면을 다시 확인해 주세요.")
	}
	if action == "disconnect-device" {
		return a.revokeMachiningDevice(r.FormValue("device"), u.ID)
	}
	if action == "edit" || action == "delete" {
		return a.editAdminAccount(r, u)
	}
	if action == "menus" {
		if u.Role != "" && u.Role != "admin" && u.Role != "purchasing" {
			return errors.New("전용 작업 계정의 역할은 변경하지 않습니다")
		}
		if u.MenuRevision != number(r.FormValue("menu_revision")) {
			return errors.New("메뉴 권한이 다른 화면에서 변경됐습니다. 새로고침해 주세요")
		}
		menus := AdminMenus{Purchasing: r.FormValue("menu_purchasing") == "1", Production: r.FormValue("menu_production") == "1", Machining: r.FormValue("menu_machining") == "1"}
		menus.MachiningAlertsOff = adminMenus(&a.state, Session{AccountID: u.ID}).MachiningAlertsOff
		if r.FormValue("menu_machining_alerts_present") == "1" {
			menus.MachiningAlertsOff = r.FormValue("menu_machining_alerts") != "1"
		}
		if u.Role == "purchasing" {
			menus.Purchasing, menus.Production = false, false
		}
		return a.commitAnnouncement(func(st *State) error {
			v := adminAccount(st, u.ID)
			v.Menus = &menus
			if r.FormValue("menu_pending_present") == "1" {
				v.PendingOff = v.Role == "purchasing" || r.FormValue("menu_pending") != "1"
			}
			v.MenuRevision++
			if !menus.Machining {
				v.MachiningPCSecretHash = ""
			}
			return nil
		})
	}
	id := u.ID
	hash := ""
	if action == "reset" {
		pw := r.FormValue("password")
		if err := accountPassword(pw); err != nil {
			return err
		}
		if pw != r.FormValue("confirm") {
			return errors.New("비밀번호 확인이 다릅니다.")
		}
		b, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
		if err != nil {
			return err
		}
		hash = string(b)
	} else if action != "disable" && action != "enable" {
		return errors.New("계정 관리 요청을 확인해 주세요.")
	}
	err := a.commitAnnouncement(func(s *State) error {
		u := adminAccount(s, id)
		if action == "reset" {
			u.PasswordHash = hash
		} else {
			u.Enabled = action == "enable"
		}
		u.Revision++
		u.MachiningPCSecretHash = ""
		return nil
	})
	if err == nil {
		a.revokeAccountSessions(id)
	}
	return err
}
func (a *App) accountHTTP(w http.ResponseWriter, r *http.Request, session Session) bool {
	path := r.URL.Path
	if path != "/admin-accounts" && path != "/my-password" {
		return false
	}
	if path == "/admin-accounts" && session.AccountID != "" {
		http.Error(w, "계정 관리는 대표 관리자만 사용할 수 있습니다.", 403)
		return true
	}
	message := ""
	problem := ""
	if r.Method == "POST" {
		var err error
		if path == "/admin-accounts" {
			err = a.manageAdminAccount(r)
			message = "계정 정보를 저장했습니다."
		} else {
			u := adminAccount(&a.state, session.AccountID)
			if u == nil {
				err = errors.New("대표 관리자 비밀번호는 ‘휴대폰 관리자 접속’ 설정에서 변경해 주세요.")
			} else if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(r.FormValue("current_password"))) != nil {
				err = errors.New("현재 비밀번호가 맞지 않습니다.")
			} else if err = accountPassword(r.FormValue("password")); err == nil {
				if r.FormValue("password") != r.FormValue("confirm") {
					err = errors.New("비밀번호 확인이 다릅니다.")
				} else {
					var hash []byte
					hash, err = bcrypt.GenerateFromPassword([]byte(r.FormValue("password")), 12)
					if err == nil {
						id := u.ID
						err = a.commitAnnouncement(func(s *State) error {
							u := adminAccount(s, id)
							u.PasswordHash = string(hash)
							u.Revision++
							u.MachiningPCSecretHash = ""
							return nil
						})
						if err == nil {
							a.revokeAccountSessions(id)
							a.issueAccountSession(w, r, adminAccount(&a.state, id))
							http.Redirect(w, r, "/my-password?changed=1", 303)
							return true
						}
					}
				}
			}
		}
		if err != nil {
			problem = err.Error()
		} else {
			http.Redirect(w, r, path+"?saved=1", 303)
			return true
		}
	}
	if r.URL.Query().Get("saved") == "1" {
		message = "계정 정보를 저장했습니다."
	}
	if r.URL.Query().Get("changed") == "1" {
		message = "내 비밀번호를 변경했습니다. 이 계정의 다른 기기는 다시 로그인해야 합니다."
	}
	v := a.view(session.CSRF)
	v["MachiningAccount"] = machiningSession(&a.state, session)
	v["AccountError"], v["AccountMessage"], v["PasswordOnly"], v["AccountOwner"] = problem, message, path == "/my-password", session.AccountID == ""
	rows := []AdminAccountView{}
	for _, u := range a.state.AdminAccounts {
		rows = append(rows, AdminAccountView{ID: u.ID, Username: u.Username, Name: u.Name, Role: u.Role, Enabled: u.Enabled, Revision: u.Revision, Menus: adminMenus(&a.state, Session{AccountID: u.ID}), MenuRevision: u.MenuRevision, Pending: pendingMenu(&a.state, Session{AccountID: u.ID}), Manager: u.Role == "" || u.Role == "admin", PurchaseRecipient: a.state.PurchasingRecipient == u.ID})
	}
	v["OwnerName"], v["OwnerOriginal"] = ownerDisplayName(&a.state), a.state.OwnerName
	v["Accounts"] = rows
	if path == "/admin-accounts" {
		v["Devices"] = deviceViews(&a.state)
	}
	v["AccountCount"] = len(rows) + 1
	if u := adminAccount(&a.state, session.AccountID); u != nil {
		v["AccountName"], v["AccountUsername"] = u.Name, u.Username
	}
	if !localRequest(r) || session.AccountID != "" {
		v["MobileAdmin"] = true
	}
	a.render(w, "admin-accounts.html", v)
	return true
}
func (a *App) accountMarkup(s, name string, value any) string {
	root, ok := value.(map[string]any)
	if !ok || !strings.Contains(s, "</body>") {
		return s
	}
	if name == "work.html" {
		if session, ok := root["WorkerMachiningSession"].(Session); ok && validAccountSession(&a.state, session) {
			// A machining-only manager starts on the worker board in a browser.
			if managerAccount(&a.state, session) && adminMenus(&a.state, session).machiningOnly() {
				bar := `<div class="team-home-toolbar">` + a.teamHomeLinks(session) + `</div>`
				s = strings.Replace(s, `<div class="worker-top">`, bar+`<div class="worker-top">`, 1)
			}
			return a.teamMarkup(s, session)
		}
	}
	csrf, _ := root["CSRF"].(string)
	if csrf == "" || equal(csrf, a.state.Board) {
		return s
	}
	var session Session
	found := false
	for _, candidate := range a.sessions {
		if equal(candidate.CSRF, csrf) && validAccountSession(&a.state, candidate) {
			session = candidate
			found = true
			break
		}
	}
	if !found {
		return s
	}
	label, username, owner := ownerUsername, ownerUsername, true
	if a.state.OwnerName != "" {
		label = a.state.OwnerName
	}
	if u := adminAccount(&a.state, session.AccountID); u != nil {
		label, username, owner = u.Name, u.Username, false
	}
	if name == "admin.html" {
		toolbar := `<div class="team-home-toolbar">`
		if owner {
			toolbar += `<nav class="team-home-settings" aria-label="ERP 자료 조회"><a class="button quiet" href="/machining-admin/erp-settings">ERP 연동 설정</a> <a class="button quiet" href="/machining-admin/certificates">ERP 검사성적서 엑셀</a> <a class="button quiet display-settings-link" href="/ui-display-settings">화면 꾸미기</a> <a class="button quiet" href="/projects/trash">수주 휴지통</a></nav>`
		}
		toolbar += a.teamHomeLinks(session) + `</div>`
		s = strings.Replace(s, "<main>", "<main>"+toolbar, 1)
	}
	if owner || adminMenus(&a.state, session).Machining {
		s = strings.Replace(s, "</body>", `<script defer src="/erp-settings-menu-v1.4.168.js"></script></body>`, 1)
	}
	marker := `<div id="admin-account-config" hidden data-owner="` + map[bool]string{true: "true", false: "false"}[owner] + `" data-label="` + template.HTMLEscapeString(label) + `" data-username="` + template.HTMLEscapeString(username) + `"></div>`
	s = strings.Replace(s, "</head>", `<link rel="stylesheet" href="/admin-accounts-v1.4.54.css"><script defer src="/action-feedback-v1.4.176.js"></script></head>`, 1)
	return a.teamMarkup(strings.Replace(s, "</body>", marker+"</body>", 1), session)
}
