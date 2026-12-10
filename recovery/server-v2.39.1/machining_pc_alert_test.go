package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func TestMachiningPCPairUnreadAndAuthorization(t *testing.T) {
	a, e := desktopConfirmFixture179(t)
	recipient := memberInspectorCookie(a, "other179")
	session := a.sessions[hashToken(recipient.Value)]
	adminAccount(&a.state, "other179").Menus = &AdminMenus{Machining: true}
	second := *e.Machining
	second.ID = a.state.next()
	second.Part = "TEST-BASE-420L"
	a.state.TeamNotices = append(a.state.TeamNotices, second)
	assembly := second
	assembly.ID = a.state.next()
	assembly.TestKind = "assembly"
	assembly.Test = true
	a.state.TeamNotices = append(a.state.TeamNotices, assembly)
	if w := call(a, "POST", machiningPCSettings, url.Values{"action": {"pair"}}, recipient); w.Code != 403 {
		t.Fatalf("pairing bypassed CSRF: %d", w.Code)
	}
	w := call(a, "POST", machiningPCSettings, url.Values{"action": {"pair"}, "csrf": {session.CSRF}}, recipient)
	code := regexp.MustCompile(`id="code" readonly value="[^"]+#([A-Za-z0-9_-]+)"`).FindStringSubmatch(w.Body.String())
	if w.Code != 200 || len(code) != 2 {
		t.Fatalf("pairing code unavailable: %d", w.Code)
	}
	server := httptest.NewServer(a)
	defer server.Close()
	link, err := pairMachiningPC(context.Background(), server.URL+"#"+code[1])
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pairMachiningPC(context.Background(), server.URL+"#"+code[1]); !errors.Is(err, errMachiningPCDisconnected) {
		t.Fatal("pairing code could be used again", err)
	}
	if resp, err := server.Client().Get(server.URL + machiningPCPrefix + "notices"); err != nil {
		t.Fatal(err)
	} else {
		resp.Body.Close()
		if resp.StatusCode != 401 {
			t.Fatal("unauthorized notice request", resp.StatusCode)
		}
	}
	client := &machiningPCClient{link: link}
	events, err := client.notices(context.Background())
	if err != nil || len(events) != 2 || len(events[0].Recipients) != 0 || len(events[0].ReadBy) != 0 {
		t.Fatal("expected two scoped unread alerts", len(events), err)
	}
	if target, err := client.confirm(context.Background(), second.ID); err != nil || target != server.URL+machiningPCTarget {
		t.Fatal("could not confirm and locate receipt queue", target, err)
	}
	events, err = client.notices(context.Background())
	if err != nil || len(events) != 1 || events[0].ID != e.ID {
		t.Fatal("confirming one must leave the other unread", len(events), err)
	}
	a.mu.Lock()
	readBy := append([]string(nil), a.state.TeamNotices[1].ReadBy...)
	a.mu.Unlock()
	if !containsAccount(readBy, "other179") || containsAccount(readBy, "") {
		t.Fatal("PC confirmation did not preserve independent reads")
	}
	if ids, err := client.confirmAll(context.Background()); err != nil || len(ids) != 1 || ids[0] != e.ID {
		t.Fatal("could not acknowledge remaining machining alerts", ids, err)
	}
	if events, err := client.notices(context.Background()); err != nil || len(events) != 0 {
		t.Fatal("bulk acknowledgment left unread machining alerts", len(events), err)
	}
	a.mu.Lock()
	for i, n := range a.state.TeamNotices {
		if containsAccount(n.ReadBy, "") || containsAccount(n.ReadBy, "other179") != (i < 2) {
			t.Errorf("bulk acknowledgment affected another account or assembly alert: %d", i)
		}
	}
	a.mu.Unlock()
	w = call(a, "POST", machiningPCSettings, url.Values{"action": {"disconnect"}, "csrf": {session.CSRF}}, recipient)
	if w.Code != 303 {
		t.Fatalf("disconnect failed: %d", w.Code)
	}
	if _, err = client.confirmAll(context.Background()); !errors.Is(err, errMachiningPCDisconnected) {
		t.Fatal("disconnected PC can still acknowledge alerts", err)
	}
	if _, err = client.notices(context.Background()); !errors.Is(err, errMachiningPCDisconnected) {
		t.Fatal("disconnected PC can still receive alerts", err)
	}
}

func TestMachiningPCDoesNotAuthorizeAnUnverifiedOrigin(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			t.Error("PC credential sent before verifying server proof")
		}
		jsonReply(w, map[string]string{"signature": "invalid"})
	}))
	defer server.Close()
	client := &machiningPCClient{link: machiningPCLink{Origin: server.URL, AccountID: "synthetic", Secret: token()}}
	if _, err := client.notices(context.Background()); err == nil {
		t.Fatal("accepted an unverified server")
	}
}

func TestMachiningPCSetupBrowser204(t *testing.T) {
	if os.Getenv("PC204_BROWSER") != "1" {
		t.Skip("optional Chromium")
	}
	a, _ := desktopConfirmFixture179(t)
	adminAccount(&a.state, "other179").Menus = &AdminMenus{Machining: true}
	recipient := memberInspectorCookie(a, "other179")
	server := httptest.NewServer(a)
	defer server.Close()
	cmd := exec.Command("node", "audit/browser-machining-pc-v1.4.204.cjs", server.URL, recipient.Name, recipient.Value)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
}
