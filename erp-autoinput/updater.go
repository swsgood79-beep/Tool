package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const bundled = 57
const repository = "https://raw.githubusercontent.com/swsgood79-beep/Tool/erp-autoinput/"
const releaseKey = "abd34aa28089312628989255b78e9d5af132442bf4761bf16317da5b1f4fb9b8"
const manifestName = "erp-update.json"
const githubContents = "https://api.github.com/repos/swsgood79-beep/Tool/contents/"
const manifestTimeout = 3 * time.Second
const maxManifest = 4096
const maxApp = 4 << 20

type manifest struct {
	Version   int    `json:"version"`
	Size      int    `json:"size"`
	SHA256    string `json:"sha256"`
	Signature []byte `json:"signature"`
}
type release struct {
	version int
	file    string
}
type updater struct {
	cache  string
	public ed25519.PublicKey
	fetch  func(string, int) ([]byte, error)
}

func (u updater) verify(raw []byte, min int) (manifest, bool) {
	var m manifest
	if len(raw) > maxManifest || json.Unmarshal(raw, &m) != nil || m.Version <= min || m.Size <= 0 || m.Size > maxApp || len(m.SHA256) != 64 {
		return manifest{}, false
	}
	message := fmt.Sprintf("ERP_AutoInput-v1\n%d\n%d\n%s", m.Version, m.Size, m.SHA256)
	return m, ed25519.Verify(u.public, []byte(message), m.Signature)
}
func (m manifest) matches(b []byte) bool {
	return len(b) == m.Size && fmt.Sprintf("%x", sha256.Sum256(b)) == m.SHA256
}

func fetchRelease(name string, limit int) ([]byte, error) {
	timeout := 12 * time.Second
	if name == manifestName {
		name += fmt.Sprintf("?t=%d", time.Now().UnixNano())
		timeout = manifestTimeout
	}
	return fetchUpdateFile(repository+name, "", limit, timeout)
}

func fetchViaGitHubAPI(name string, limit int) ([]byte, error) {
	timeout := 8 * time.Second
	if name == manifestName {
		timeout = manifestTimeout
	}
	return fetchUpdateFile(githubContents+name+"?ref=erp-autoinput", "application/vnd.github.raw+json", limit, timeout)
}

func fetchUpdateFile(url, accept string, limit int, timeout time.Duration) ([]byte, error) {
	client := http.Client{Timeout: timeout, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("Cache-Control", "no-cache")
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > int64(limit) {
		return nil, errors.New("release unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if len(data) > limit {
		return nil, errors.New("size limit")
	}
	return data, err
}

// The raw CDN and the GitHub API may see a release at different times.
func (u updater) withAlternateSource(alternate func(string, int) ([]byte, error)) updater {
	primary := u.fetch
	verified := u
	verified.fetch = func(name string, limit int) ([]byte, error) {
		if name != manifestName {
			data, err := primary(name, limit)
			if err == nil {
				return data, nil
			}
			return alternate(name, limit)
		}
		responses := make(chan []byte, 2)
		for _, source := range []func(string, int) ([]byte, error){primary, alternate} {
			go func(source func(string, int) ([]byte, error)) {
				data, err := source(name, limit)
				if err != nil {
					data = nil
				}
				responses <- data
			}(source)
		}
		var freshest []byte
		latestVersion := 0
		for count := 0; count < 2; count++ {
			data := <-responses
			if update, ok := u.verify(data, latestVersion); ok {
				freshest, latestVersion = data, update.Version
			}
		}
		if freshest == nil {
			return nil, errors.New("no verified update manifest")
		}
		return freshest, nil
	}
	return verified
}

func (u updater) read(dir string, version int) (release, bool) {
	info := filepath.Join(dir, "erp-update.json")
	file := filepath.Join(dir, "app.pyz")
	if stat, err := os.Stat(info); err != nil || stat.Size() > maxManifest {
		return release{}, false
	}
	raw, err := os.ReadFile(info)
	if err != nil {
		return release{}, false
	}
	m, ok := u.verify(raw, bundled)
	if !ok || m.Version != version {
		return release{}, false
	}
	if stat, err := os.Stat(file); err != nil || stat.Size() != int64(m.Size) {
		return release{}, false
	}
	b, err := os.ReadFile(file)
	return release{version, file}, err == nil && m.matches(b)
}

// Only complete, signed versions can be selected. Never write to the running app.
func (u updater) latest(best release) release {
	entries, _ := os.ReadDir(u.cache)
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		ver, err := strconv.Atoi(entry.Name())
		if err != nil || ver <= best.version || strconv.Itoa(ver) != entry.Name() {
			continue
		}
		if _, err := os.Stat(filepath.Join(u.cache, ".failed-"+entry.Name())); err == nil {
			continue
		}
		if r, ok := u.read(filepath.Join(u.cache, entry.Name()), ver); ok {
			best = r
		}
	}
	return best
}

func (u updater) refresh(active release) release {
	next, _ := u.check(active)
	return next
}

func (u updater) check(active release) (release, bool) {
	raw, err := u.fetch(manifestName, maxManifest)
	if err != nil {
		return active, false
	}
	m, ok := u.verify(raw, 0)
	if !ok {
		return active, false
	}
	if m.Version <= active.version {
		return active, true
	}
	if _, err := os.Stat(filepath.Join(u.cache, ".failed-"+strconv.Itoa(m.Version))); err == nil {
		return active, false
	}
	app, err := u.fetch(fmt.Sprintf("ERP_AutoInput_0.%d.pyz", m.Version), m.Size)
	if err != nil || !m.matches(app) {
		return active, false
	}
	if os.MkdirAll(u.cache, 0700) != nil {
		return active, false
	}
	temp, err := os.MkdirTemp(u.cache, ".install-")
	if err != nil {
		return active, false
	}
	defer os.RemoveAll(temp)
	if os.WriteFile(filepath.Join(temp, "app.pyz"), app, 0600) != nil ||
		os.WriteFile(filepath.Join(temp, "erp-update.json"), raw, 0600) != nil {
		return active, false
	}
	dir := filepath.Join(u.cache, strconv.Itoa(m.Version))
	// A different process may have won the rename. Verify whatever is on disk.
	if _, err := os.Lstat(dir); err == nil {
		if existing, ok := u.read(dir, m.Version); ok {
			return existing, true
		}
		if os.Rename(dir, dir+fmt.Sprintf(".bad-%d", time.Now().UnixNano())) != nil {
			return active, false
		}
	}
	os.Rename(temp, dir)
	if r, ok := u.read(dir, m.Version); ok {
		return r, true
	}
	return active, false
}

// Manual check status. 0 means current, 10 staged, 11 unavailable.
func (u updater) manual(base release, running int) int {
	cached := u.latest(base)
	if cached.version > running {
		return 10
	}
	next, ok := u.check(cached)
	if next.version > running {
		return 10
	}
	if !ok || next.version < running {
		return 11
	}
	return 0
}

func (u updater) start(base release, wait time.Duration) release {
	active := u.latest(base)
	ready := make(chan release, 1)
	go func() { ready <- u.refresh(active) }()
	select {
	case next := <-ready:
		return next
	case <-time.After(wait):
		return active
	}
}
