package main

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

var machiningPCClientHTTP = &http.Client{
	Timeout:       7 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}
var errMachiningPCDisconnected = errors.New("가공 PC 알림 연결을 다시 해 주세요")

func validMachiningPCOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || origin != u.Scheme+"://"+u.Host {
		return false
	}
	return u.Scheme == "https" || u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost")
}

func machiningPCRequest(ctx context.Context, method, endpoint string, form url.Values, link *machiningPCLink, out any) error {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if link != nil {
		req.Header.Set("Authorization", "Bearer "+link.Secret)
		req.Header.Set("X-Alpha-PC-Account", link.AccountID)
	}
	res, err := machiningPCClientHTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == 401 || res.StatusCode == 403 {
		return errMachiningPCDisconnected
	}
	if res.StatusCode != 200 {
		return errors.New("회사 알파 서버에 연결할 수 없습니다")
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1024*1024)).Decode(out)
}

func validMachiningPCLink(link machiningPCLink) bool {
	key, err := base64.RawURLEncoding.DecodeString(link.PublicKey)
	return validMachiningPCOrigin(link.Origin) && validPhotoID.MatchString(link.Secret) &&
		link.AccountID != "" && err == nil && len(key) == ed25519.PublicKeySize
}

func pairMachiningPC(ctx context.Context, code string) (machiningPCLink, error) {
	origin, secret, ok := strings.Cut(strings.TrimSpace(code), "#")
	if !ok || !validMachiningPCOrigin(origin) || !validPhotoID.MatchString(secret) {
		return machiningPCLink{}, errors.New("가공 관리에서 만든 연결 코드를 붙여 넣어 주세요")
	}
	var link machiningPCLink
	if err := machiningPCRequest(ctx, "POST", origin+machiningPCPrefix+"redeem", url.Values{"code": {secret}}, nil, &link); err != nil {
		return machiningPCLink{}, err
	}
	link.Origin = origin
	if !validMachiningPCLink(link) {
		return machiningPCLink{}, errors.New("연결 정보를 확인할 수 없습니다")
	}
	return link, nil
}

func saveMachiningPCLink(path string, link machiningPCLink) error {
	data, err := protect(jsonRaw(link))
	if err != nil {
		return err
	}
	return atomicFile(path, data)
}

func loadMachiningPCLink(path string) (machiningPCLink, error) {
	var link machiningPCLink
	protected, err := os.ReadFile(path)
	if err != nil {
		return link, err
	}
	data, err := unprotect(protected)
	if err != nil {
		return link, err
	}
	if json.Unmarshal(data, &link) != nil || !validMachiningPCLink(link) {
		return link, errors.New("저장한 PC 알림 연결을 읽을 수 없습니다")
	}
	return link, nil
}

type machiningPCClient struct {
	mu            sync.Mutex
	link          machiningPCLink
	nextDiscovery time.Time
}

func (c *machiningPCClient) verified(ctx context.Context, origin string) bool {
	nonce := token()
	var proof struct{ Signature string }
	if machiningPCRequest(ctx, "GET", origin+machiningPCPrefix+"proof?nonce="+nonce, nil, nil, &proof) != nil {
		return false
	}
	key, err := base64.RawURLEncoding.DecodeString(c.link.PublicKey)
	sig, sigErr := base64.RawURLEncoding.DecodeString(proof.Signature)
	return err == nil && sigErr == nil && len(key) == ed25519.PublicKeySize &&
		ed25519.Verify(ed25519.PublicKey(key), machiningPCProof(origin, nonce), sig)
}

// Never send the notification credential to a moved tunnel until the server
// proves possession of the installation key learned at pairing.
func (c *machiningPCClient) resolve(ctx context.Context) error {
	if c.verified(ctx, c.link.Origin) {
		return nil
	}
	if c.link.Installation != "" && time.Now().After(c.nextDiscovery) {
		c.nextDiscovery = time.Now().Add(20 * time.Second)
		var endpoint struct {
			Endpoint, Installation, Application string
			Online                              bool
			Version                             int
		}
		const endpointURL = "https://raw.githubusercontent.com/swsgood79-beep/Tool/main/qr-endpoint.json"
		if machiningPCRequest(ctx, "GET", endpointURL+"?pc="+token(), nil, nil, &endpoint) == nil &&
			endpoint.Online && endpoint.Version == 1 && endpoint.Application == "wanryotalk" &&
			equal(endpoint.Installation, c.link.Installation) && validBrowserReconnectOrigin(endpoint.Endpoint) &&
			c.verified(ctx, endpoint.Endpoint) {
			c.link.Origin = endpoint.Endpoint
			return nil
		}
	}
	return errors.New("회사 알파 서버 연결을 기다리는 중")
}

func (c *machiningPCClient) notices(ctx context.Context) ([]TeamNotice, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var notices []TeamNotice
	if err := c.resolve(ctx); err != nil {
		return nil, err
	}
	err := machiningPCRequest(ctx, "GET", c.link.Origin+machiningPCPrefix+"notices", nil, &c.link, &notices)
	return notices, err
}

func (c *machiningPCClient) confirm(ctx context.Context, id int64) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.resolve(ctx); err != nil {
		return "", err
	}
	var result struct{ OK bool }
	if err := machiningPCRequest(ctx, "POST", c.link.Origin+machiningPCPrefix+"confirm", url.Values{"id": {fmtID(id)}}, &c.link, &result); err != nil {
		return "", err
	}
	if !result.OK {
		return "", errors.New("알림 확인을 저장하지 못했습니다")
	}
	return c.link.Origin + machiningPCTarget, nil
}
