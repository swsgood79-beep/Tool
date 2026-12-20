package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(t *testing.T, version int) (updater, []byte, []byte) {
	pub, private, _ := ed25519.GenerateKey(nil)
	payload := []byte("fixture")
	m := manifest{Version: version, Size: len(payload), SHA256: fmt.Sprintf("%x", sha256.Sum256(payload))}
	m.Signature = ed25519.Sign(private, []byte(fmt.Sprintf("ERP_AutoInput-v1\n%d\n%d\n%s", version, m.Size, m.SHA256)))
	raw, _ := json.Marshal(m)
	return updater{t.TempDir(), pub, func(name string, limit int) ([]byte, error) {
		switch name {
		case "erp-update.json":
			return raw, nil
		case fmt.Sprintf("ERP_AutoInput_0.%d.pyz", version):
			return payload, nil
		}
		return nil, errors.New("unknown file")
	}}, raw, payload
}
func TestUpgradeOfflineAndRepair(t *testing.T) {
	u, _, _ := fixture(t, bundled+1)
	base := release{bundled, "base"}
	r := u.start(base, time.Second)
	if r.version != bundled+1 || u.latest(base) != r {
		t.Fatal(r)
	}
	offline := u
	offline.fetch = func(string, int) ([]byte, error) { return nil, errors.New("offline") }
	if offline.start(base, time.Second) != r {
		t.Fatal("lost offline app")
	}
	os.WriteFile(r.file, []byte("corrupt"), 0600)
	if offline.start(base, time.Second) != base {
		t.Fatal("bad local package")
	}
	if u.refresh(base) != r {
		t.Fatal("repair failed")
	}
	os.WriteFile(filepath.Join(u.cache, fmt.Sprintf(".failed-%d", r.version)), nil, 0600)
	if u.start(base, time.Second) != base {
		t.Fatal("restarted failed app")
	}
}
func TestReject(t *testing.T) {
	base := release{bundled, "base"}
	for _, v := range []int{bundled - 1, bundled} {
		u, _, _ := fixture(t, v)
		if u.refresh(base) != base {
			t.Fatal("downgrade")
		}
	}
	u, raw, payload := fixture(t, bundled+1)
	payload[0] ^= 1
	if u.refresh(base) != base {
		t.Fatal("edited download")
	}
	payload[0] ^= 1
	raw[len(raw)-8] ^= 1
	if u.refresh(base) != base {
		t.Fatal("forged signature")
	}
	if _, ok := u.verify(make([]byte, maxManifest+1), 0); ok {
		t.Fatal("oversize")
	}
}
func TestSlow(t *testing.T) {
	u, _, _ := fixture(t, bundled+1)
	base := release{bundled, "base"}
	blocked := make(chan struct{})
	get := u.fetch
	u.fetch = func(n string, l int) ([]byte, error) { <-blocked; return get(n, l) }
	active := u.start(base, time.Millisecond)
	close(blocked)
	if active != base {
		t.Fatal("waited too long")
	}
	for i := 0; i < 200; i++ {
		if u.latest(base).version == bundled+1 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("did not stage update")
}

func TestManual(t *testing.T) {
	base := release{bundled, "base"}
	newer, _, _ := fixture(t, bundled+1)
	if newer.manual(base, bundled) != 10 || newer.manual(base, bundled+1) != 0 {
		t.Fatal("manual check")
	}
	newer.fetch = func(string, int) ([]byte, error) { return nil, errors.New("offline") }
	if newer.manual(base, bundled) != 10 || newer.manual(base, bundled+1) != 11 {
		t.Fatal("offline status")
	}
	same, _, _ := fixture(t, bundled)
	if same.manual(base, bundled) != 0 {
		t.Fatal("same version")
	}
	invalid, _, app := fixture(t, bundled+1)
	app[0] ^= 1
	if invalid.manual(base, bundled) != 11 {
		t.Fatal("corrupt update")
	}
}

func TestManualFreshRelease(t *testing.T) {
	pub, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	app := []byte("new release")
	signedManifest := func(version int) []byte {
		m := manifest{Version: version, Size: len(app), SHA256: fmt.Sprintf("%x", sha256.Sum256(app))}
		m.Signature = ed25519.Sign(private, []byte(fmt.Sprintf("ERP_AutoInput-v1\n%d\n%d\n%s", version, m.Size, m.SHA256)))
		raw, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	old := signedManifest(bundled)
	fresh := signedManifest(bundled + 1)
	forged := signedManifest(bundled + 2)
	forged = []byte(string(forged[:len(forged)-4]) + "bad}")
	source := func(raw []byte, canDownload bool) func(string, int) ([]byte, error) {
		return func(name string, _ int) ([]byte, error) {
			if name == manifestName && raw != nil {
				return raw, nil
			}
			if name != manifestName && canDownload {
				return app, nil
			}
			return nil, errors.New("unavailable")
		}
	}
	base := release{bundled, "base"}
	for _, tc := range []struct {
		name               string
		primary, alternate []byte
		status             int
	}{
		{"raw cache still old", old, fresh, 10},
		{"API cache still old", fresh, old, 10},
		{"raw unavailable", nil, fresh, 10},
		{"API unavailable", fresh, nil, 10},
		{"unverified higher release ignored", fresh, forged, 10},
		{"only old signature is valid", old, forged, 0},
		{"neither source available", nil, nil, 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			primary := updater{t.TempDir(), pub, source(tc.primary, false)}
			manual := primary.withAlternateSource(source(tc.alternate, true))
			if status := manual.manual(base, bundled); status != tc.status {
				t.Fatalf("status %d, expected %d", status, tc.status)
			}
			if tc.status == 10 && primary.latest(base).version != bundled+1 {
				t.Fatal("expected verified update in cache")
			}
		})
	}
}
