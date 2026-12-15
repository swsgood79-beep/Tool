package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestMachiningDevicePWA(t *testing.T) {
	if os.Getenv("MACHINING243_BROWSER") != "1" {
		t.Skip("Chromium profile on virtual PC hosts")
	}
	a := machiningLoginFixture(t)
	profile := t.TempDir()
	board := a.state.Board
	for step := 1; step <= 5; step++ {
		if step != 1 {
			var err error
			a, err = newApp(a.dir)
			if err != nil {
				t.Fatal(err)
			}
		}
		if step == 5 {
			a.state.MachiningPCSeed = token()
		}
		a.state.Integration.Connection.Provider = "pages"
		a.state.Integration.Connection.PublicURL = fmt.Sprintf("https://pwa-%d.trycloudflare.com", step)
		shell := http.StripPrefix("/Tool/app/", http.FileServer(http.Dir("worker-pwa-v1.4.243")))
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if "https://"+r.Host == workerAppOrigin {
				if strings.HasPrefix(r.URL.Path, "/Tool/app/") {
					shell.ServeHTTP(w, r)
					return
				}
				switch r.URL.Path {
				case "/Tool/talk-reader.html":
					http.ServeFile(w, r, "extras/talk-reader-bridge-v1.4.47.html")
				case "/Tool/talk-reader-v1.4.47.js":
					http.ServeFile(w, r, "extras/talk-reader-bridge-v1.4.47.js")
				default:
					w.WriteHeader(http.StatusNoContent)
				}
				return
			}
			a.ServeHTTP(w, r)
		}))
		pin := sha256.Sum256(srv.Certificate().RawSubjectPublicKeyInfo)
		cmd := exec.Command("node", "audit/browser-device-v1.4.243.cjs", srv.URL, profile, accountMemberPassword, board, base64.StdEncoding.EncodeToString(pin[:]), fmt.Sprint(step))
		out, err := cmd.CombinedOutput()
		srv.Close()
		if err != nil {
			t.Fatalf("step %d: %v: %s", step, err, out)
		}
		t.Log(strings.TrimSpace(string(out)))
		if (step < 3) != (len(a.state.MachiningDevices) == 1) {
			t.Fatal("unexpected registrations", step, len(a.state.MachiningDevices))
		}
	}
}

const deviceHost = "https://machining-test.trycloudflare.com"

func devicePost(a *App, path, from string, v url.Values) *httptest.ResponseRecorder {
	r := httptest.NewRequest("POST", a.state.Integration.Connection.PublicURL+"/machining-device/"+path, strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Origin", from)
	r.Header.Set("Sec-Fetch-Mode", "navigate")
	r.Header.Set("Sec-Fetch-Dest", "document")
	w := httptest.NewRecorder()
	a.ServeHTTP(w, r)
	return w
}

func TestMachiningDeviceSecurity(t *testing.T) {
	a := machiningLoginFixture(t)
	a.state.Integration.Connection.Provider = "pages"
	a.state.Integration.Connection.PublicURL = deviceHost
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := key.PublicKey.Bytes()
	public := deviceEncoding.EncodeToString(pub)
	v := url.Values{"board": {a.state.Board}, "public": {public}, "client": {token()}}
	challenge := func() url.Values {
		t.Helper()
		w := devicePost(a, "challenge", workerAppOrigin, v)
		var info struct{ Nonce, PC, Signature string }
		if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") != workerAppOrigin || json.Unmarshal(w.Body.Bytes(), &info) != nil || len(w.Result().Cookies()) > 0 {
			t.Fatal("invalid challenge response", w.Code)
		}
		msg := strings.Join([]string{workerAppOrigin, a.state.Integration.Connection.PublicURL, a.state.Board, public, v.Get("client"), info.Nonce}, "\n")
		pc := parseDevicePublic(info.PC)
		proof, _ := deviceEncoding.DecodeString(info.Signature)
		h := deviceDigest("pc", msg)
		if pc == nil || len(proof) != 64 || !ecdsa.Verify(pc, h[:], new(big.Int).SetBytes(proof[:32]), new(big.Int).SetBytes(proof[32:])) {
			t.Fatal("PC identity")
		}
		h = deviceDigest("phone", msg)
		x, y, e := ecdsa.Sign(rand.Reader, key, h[:])
		if e != nil {
			t.Fatal(e)
		}
		sig := make([]byte, 64)
		x.FillBytes(sig[:32])
		y.FillBytes(sig[32:])
		return url.Values{"board": {a.state.Board}, "nonce": {info.Nonce}, "signature": {deviceEncoding.EncodeToString(sig)}}
	}
	for _, from := range []string{"", "null", deviceHost, workerAppOrigin + ".invalid"} {
		if w := devicePost(a, "challenge", from, v); w.Code != 403 {
			t.Fatal("foreign origin", w.Code)
		}
	}
	answer := challenge()
	if w := devicePost(a, "open", workerAppOrigin, answer); w.Code != 200 || !strings.Contains(w.Body.String(), "name=\"password\"") || len(a.state.MachiningDevices) != 0 {
		t.Fatal("unregistered key bypassed login")
	}
	d := MachiningDevice{ID: token(), Public: public, AccountID: "mach242", Revision: 1, AccessRevision: a.state.Integration.Revision, Registered: time.Now(), Expires: time.Now().Add(24 * time.Hour)}
	a.state.MachiningDevices = []MachiningDevice{d}
	answer = challenge()
	if w := devicePost(a, "open", "https://untrusted.invalid", answer); w.Code != 403 {
		t.Fatal("foreign restore")
	}
	w := devicePost(a, "open", workerAppOrigin, answer)
	if w.Code != 303 || w.Header().Get("Location") != "/machining" || len(w.Result().Cookies()) != 1 {
		t.Fatal("no session", w.Code)
	}
	cookie := w.Result().Cookies()[0]
	sess := a.sessions[hashToken(cookie.Value)]
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteLaxMode || !validAccountSession(&a.state, sess) || sess.MachiningDeviceID != d.ID || time.Until(a.state.MachiningDevices[0].Expires) < 360*24*time.Hour {
		t.Fatal("invalid cookie or renewal")
	}
	if w := devicePost(a, "open", workerAppOrigin, answer); w.Code != 403 {
		t.Fatal("replay")
	}
	bad := challenge()
	bad.Set("signature", answer.Get("signature"))
	if w := devicePost(a, "open", workerAppOrigin, bad); w.Code != 403 {
		t.Fatal("wrong challenge")
	}
	expired := challenge()
	c := a.deviceChallenges[expired.Get("nonce")]
	c.Expires = time.Now().Add(-time.Minute)
	a.deviceChallenges[expired.Get("nonce")] = c
	if w := devicePost(a, "open", workerAppOrigin, expired); w.Code != 403 {
		t.Fatal("expired")
	}
	other := challenge()
	a.state.Integration.Connection.PublicURL = "https://other-test.trycloudflare.com"
	if w := devicePost(a, "open", workerAppOrigin, other); w.Code != 403 {
		t.Fatal("wrong destination")
	}
	a.state.Integration.Connection.PublicURL = deviceHost
	invalid := func() {
		t.Helper()
		if validAccountSession(&a.state, sess) || machiningDevice(&a.state, public).ID != "" {
			t.Fatal("registration should be invalid")
		}
	}
	u := adminAccount(&a.state, d.AccountID)
	u.Revision++
	invalid()
	u.Revision--
	u.Enabled = false
	invalid()
	u.Enabled = true
	u.Role = "admin"
	invalid()
	u.Role = "machining"
	a.state.Integration.Revision++
	invalid()
	a.state.Integration.Revision--
	a.state.Integration.MobileEnabled = false
	invalid()
	if w := devicePost(a, "challenge", workerAppOrigin, v); w.Code != 403 {
		t.Fatal("mobile disabled")
	}
	a.state.Integration.MobileEnabled = true
	pending := challenge()
	admin := adminCookie(a)
	if w := call(a, "GET", "/admin-accounts", nil, admin); w.Code != 200 || !strings.Contains(w.Body.String(), "기기 해제") || strings.Contains(w.Body.String(), public) {
		t.Fatal("owner controls", w.Code)
	}
	form := url.Values{"action": {"disconnect-device"}, "device": {d.ID}, "id": {d.AccountID}, "revision": {"1"}, "csrf": {"admin-csrf"}}
	if w := call(a, "POST", "/admin-accounts", form, admin); w.Code >= 400 || len(a.state.MachiningDevices) != 0 {
		t.Fatal("disconnect", w.Code)
	}
	invalid()
	if w := devicePost(a, "open", workerAppOrigin, pending); w.Code != 200 || !strings.Contains(w.Body.String(), "name=\"password\"") {
		t.Fatal("pending challenge after revoke")
	}
}
