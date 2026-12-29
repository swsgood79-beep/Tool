package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"
)

func TestPartsCounterBrowser(t *testing.T) {
	if os.Getenv("COUNTER_BROWSER") != "1" {
		t.Skip("optional browser")
	}
	a := fixture(t)
	owner := adminCookie(a)
	srv := httptest.NewServer(a)
	defer srv.Close()
	cfg, _ := json.Marshal(map[string]any{"cookie": map[string]string{"name": owner.Name, "value": owner.Value}, "board": a.state.Board})
	cmd := exec.Command("node", "audit/browser-counter-v283.cjs", srv.URL, string(cfg))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if e := cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
func TestPartsCounter(t *testing.T) {
	a := fixture(t)
	for _, tc := range []struct {
		path, method string
		code         int
	}{
		{"/parts-counter", "GET", 303}, {"/parts-counter/wrong", "GET", 404},
		{"/parts-counter/" + a.state.Board, "GET", 200}, {"/parts-counter", "POST", 405},
		{"/parts-counter/" + a.state.Board + "/other", "GET", 404},
	} {
		if got := call(a, tc.method, tc.path, nil).Code; got != tc.code {
			t.Fatal(tc, got)
		}
	}
	if !workerFramePath("/parts-counter/"+a.state.Board, a.state.Board) || workerFramePath("/parts-counter", a.state.Board) || workerFramePath("/parts-counter/wrong", a.state.Board) {
		t.Fatal("frame permissions")
	}
	if w := call(a, "GET", "/parts-counter", nil, adminCookie(a)); w.Code != 200 {
		t.Fatal(w.Code)
	}
}
