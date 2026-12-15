package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Only public keys are persisted on the PC. Neither the public board nor
// the worker screen's anonymous identities can authenticate an account.
type MachiningDevice struct {
	ID, Public, AccountID, Platform string
	Revision, AccessRevision        int64
	Registered, Expires             time.Time
}

type deviceChallenge struct {
	Public, Origin, Message, Grant string
	Expires                        time.Time
}

func (d MachiningDevice) valid(s *State) bool {
	u := adminAccount(s, d.AccountID)
	return d.ID != "" && d.Public != "" && d.Expires.After(time.Now()) && s.Integration.MobileEnabled &&
		d.AccessRevision == s.Integration.Revision && u != nil && u.Enabled && u.Role == "machining" && u.Revision == d.Revision
}

func machiningDevice(s *State, public string) MachiningDevice {
	for _, d := range s.MachiningDevices {
		if d.Public == public && d.valid(s) {
			return d
		}
	}
	return MachiningDevice{}
}

func validDeviceSession(s *State, session Session) bool {
	for _, d := range s.MachiningDevices {
		if d.ID == session.MachiningDeviceID && d.AccountID == session.AccountID && d.valid(s) {
			return true
		}
	}
	return false
}

func (a *App) revokeMachiningDevice(id, account string) error {
	if id == "" {
		return errors.New("기기를 선택해 주세요.")
	}
	err := a.commitAnnouncement(func(s *State) error {
		count := len(s.MachiningDevices)
		s.MachiningDevices = slices.DeleteFunc(s.MachiningDevices, func(d MachiningDevice) bool { return d.ID == id && d.AccountID == account })
		if len(s.MachiningDevices) == count {
			return errors.New("기기 연결이 이미 해제되었습니다.")
		}
		return nil
	})
	if err == nil {
		for k, s := range a.sessions {
			if s.MachiningDeviceID == id {
				delete(a.sessions, k)
			}
		}
	}
	return err
}

func (a *App) issueDeviceSession(w http.ResponseWriter, r *http.Request, d MachiningDevice) {
	for k, s := range a.sessions {
		if s.MachiningDeviceID == d.ID || !validAccountSession(&a.state, s) {
			delete(a.sessions, k)
		}
	}
	a.rememberMachiningBrowser(w, r, token(), Session{MachiningDeviceID: d.ID, AccountID: d.AccountID, AccountRevision: d.Revision, CSRF: token(), BrowserOrigin: browserSessionOrigin(r)})
	http.Redirect(w, r, "/machining", http.StatusSeeOther)
}

func devicePlatform(ua string) string {
	switch {
	case strings.Contains(ua, "Android"):
		return "Android"
	case strings.Contains(ua, "iPhone") || strings.Contains(ua, "iPad"):
		return "iPhone / iPad"
	case strings.Contains(ua, "Windows"):
		return "Windows"
	default:
		return "브라우저"
	}
}

// Only reached after a successful password login with a server-side login
// ticket created by the signed top-level worker-app request.
func (a *App) enrollMachiningDevice(w http.ResponseWriter, r *http.Request, u *AdminAccount, public string) {
	now := time.Now()
	d := MachiningDevice{ID: token(), Public: public, AccountID: u.ID, Platform: devicePlatform(r.UserAgent()), Revision: u.Revision,
		AccessRevision: a.state.Integration.Revision, Registered: now, Expires: now.Add(machiningLoginLifetime)}
	err := a.commitAnnouncement(func(s *State) error {
		s.MachiningDevices = slices.DeleteFunc(s.MachiningDevices, func(v MachiningDevice) bool { return !v.valid(s) || v.Public == public })
		count := 0
		for _, v := range s.MachiningDevices {
			if v.AccountID == u.ID {
				count++
			}
		}
		if count >= 16 {
			return errors.New("기기 등록 한도")
		}
		s.MachiningDevices = append(s.MachiningDevices, d)
		return nil
	})
	if err != nil {
		http.Error(w, "기기 등록에 실패했습니다. 관리자에게 등록 기기와 저장 상태를 확인해 달라고 요청하세요. 기기 등록 없이 로그인하려면 /login 을 열어 주세요.", 500)
		return
	}
	a.issueDeviceSession(w, r, d)
}

func (a *App) deviceOriginAllowed(origin string) bool {
	c := a.state.Integration.Connection
	return !a.testMode && validPhotoID.MatchString(a.state.MachiningPCSeed) && a.state.PasswordHash != "" && a.state.Integration.MobileEnabled && c.Provider == "pages" && c.PublicURL == origin && validBrowserReconnectOrigin(origin)
}

var deviceEncoding = base64.RawURLEncoding.Strict()

func parseDevicePublic(encoded string) *ecdsa.PublicKey {
	b, e := deviceEncoding.DecodeString(encoded)
	if e != nil || len(b) != 65 || deviceEncoding.EncodeToString(b) != encoded {
		return nil
	}
	pub, _ := ecdsa.ParseUncompressedPublicKey(elliptic.P256(), b)
	return pub
}

// P-256 is available on older mobile browsers. Domain-separate the PC's
// signing key from the keys used by the open-tab reconnect feature.
func devicePCKey(s *State) *ecdsa.PrivateKey {
	seed := sha256.Sum256([]byte("alpha-device-pc-v1\n" + s.Board + "\n" + s.MachiningPCSeed))
	for {
		if k, e := ecdsa.ParseRawPrivateKey(elliptic.P256(), seed[:]); e == nil {
			return k
		}
		seed = sha256.Sum256(seed[:])
	}
}
func deviceDigest(role, message string) [32]byte {
	return sha256.Sum256([]byte("alpha-machining-" + role + "-v1\n" + message))
}

func (a *App) startDeviceChallenge(w http.ResponseWriter, r *http.Request, origin string) {
	client, public := r.PostForm.Get("client"), r.PostForm.Get("public")
	if !validPhotoID.MatchString(client) || parseDevicePublic(public) == nil {
		http.Error(w, "기기 확인 요청 오류", 400)
		return
	}
	now := time.Now()
	if a.deviceChallenges == nil {
		a.deviceChallenges = map[string]deviceChallenge{}
	}
	for k, c := range a.deviceChallenges {
		if !c.Expires.After(now) {
			delete(a.deviceChallenges, k)
		}
	}
	if len(a.deviceChallenges) >= 256 {
		http.Error(w, "잠시 후 다시 시도해 주세요.", 429)
		return
	}
	nonce := token()
	msg := strings.Join([]string{workerAppOrigin, origin, a.state.Board, public, client, nonce}, "\n")
	pc := devicePCKey(&a.state)
	hash := deviceDigest("pc", msg)
	x, y, err := ecdsa.Sign(rand.Reader, pc, hash[:])
	if err != nil {
		w.WriteHeader(500)
		return
	}
	sig := make([]byte, 64)
	x.FillBytes(sig[:32])
	y.FillBytes(sig[32:])
	pk, err := pc.PublicKey.Bytes()
	if err != nil {
		w.WriteHeader(500)
		return
	}
	a.deviceChallenges[nonce] = deviceChallenge{Public: public, Origin: origin, Message: msg, Grant: machiningDevice(&a.state, public).ID, Expires: now.Add(time.Minute)}
	w.Header().Set("Access-Control-Allow-Origin", workerAppOrigin)
	w.Header().Set("Vary", "Origin")
	jsonReply(w, map[string]string{"nonce": nonce, "pc": deviceEncoding.EncodeToString(pk), "signature": deviceEncoding.EncodeToString(sig)})
}

// These two endpoints are the only cross-origin exceptions for the app.
// The challenge cannot set cookies. Its single-use answer must navigate the
// top-level window, so a new cookie never depends on third-party storage.
func (a *App) machiningDeviceHTTP(w http.ResponseWriter, r *http.Request) bool {
	path := r.URL.Path
	if path != "/machining-device/challenge" && path != "/machining-device/open" {
		return false
	}
	origin := browserSessionOrigin(r)
	if r.Method != "POST" || r.Header.Get("Origin") != workerAppOrigin || nativeAdminAgent(r) || r.URL.RawQuery != "" {
		http.Error(w, "알파 앱에서 로그인해 주세요.", 403)
		return true
	}
	r.Body = http.MaxBytesReader(w, r.Body, 2048)
	if r.ParseForm() != nil {
		w.WriteHeader(400)
		return true
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.deviceOriginAllowed(origin) || !equal(r.PostForm.Get("board"), a.state.Board) {
		http.Error(w, "작업장 연결을 다시 확인해 주세요.", 403)
		return true
	}
	if path == "/machining-device/challenge" {
		a.startDeviceChallenge(w, r, origin)
		return true
	}
	if r.Header.Get("Sec-Fetch-Dest") != "document" || r.Header.Get("Sec-Fetch-Mode") != "navigate" {
		w.WriteHeader(403)
		return true
	}
	nonce := r.PostForm.Get("nonce")
	c, ok := a.deviceChallenges[nonce]
	delete(a.deviceChallenges, nonce)
	pub := parseDevicePublic(c.Public)
	sig, err := deviceEncoding.DecodeString(r.PostForm.Get("signature"))
	hash := deviceDigest("phone", c.Message)
	if !ok || !c.Expires.After(time.Now()) || c.Origin != origin || pub == nil || err != nil || len(sig) != 64 ||
		!ecdsa.Verify(pub, hash[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		http.Error(w, "인증 시간이 지났습니다. 알파 앱을 다시 열어 주세요.", 403)
		return true
	}
	d := machiningDevice(&a.state, c.Public)
	if d.ID != "" && d.ID == c.Grant {
		if time.Until(d.Expires) < machiningLoginLifetime-30*24*time.Hour {
			d.Expires = time.Now().Add(machiningLoginLifetime)
			if err := a.commitAnnouncement(func(s *State) error {
				for i := range s.MachiningDevices {
					if s.MachiningDevices[i].ID == d.ID {
						s.MachiningDevices[i] = d
						return nil
					}
				}
				return errors.New("기기 정보 변경")
			}); err != nil {
				http.Error(w, "기기 인증 갱신 실패", 500)
				return true
			}
		}
		a.issueDeviceSession(w, r, d)
	} else {
		a.loginForm(w, r, "", "", c.Public)
	}
	return true
}

type machiningDeviceView struct {
	ID, AccountID, Platform, Date, Name string
	Revision                            int64
}

func deviceViews(s *State) []machiningDeviceView {
	var rows []machiningDeviceView
	for _, d := range s.MachiningDevices {
		if d.valid(s) {
			u := adminAccount(s, d.AccountID)
			rows = append(rows, machiningDeviceView{ID: d.ID, AccountID: d.AccountID, Revision: d.Revision, Name: u.Name + " (" + u.Username + ")", Platform: d.Platform, Date: d.Registered.Local().Format("2006-01-02 15:04")})
		}
	}
	return rows
}
