package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

type tunnelDNSError struct{ reason string }

func (e *tunnelDNSError) Error() string { return e.reason }

func publicTunnelIPs(r io.Reader, host string) ([]string, error) {
	var reply struct {
		Status *int
		Answer []struct {
			Name string
			Type int
			Data string
		}
	}
	data, err := io.ReadAll(io.LimitReader(r, 32769))
	if err != nil || len(data) > 32768 || json.Unmarshal(data, &reply) != nil || reply.Status == nil {
		return nil, &tunnelDNSError{"보안 DNS 응답 오류"}
	}
	if *reply.Status == 3 {
		return nil, &tunnelDNSError{"보안 DNS에도 임시 주소 없음"}
	}
	if *reply.Status != 0 {
		return nil, &tunnelDNSError{fmt.Sprintf("보안 DNS 응답 코드 %d", *reply.Status)}
	}
	var ips []string
	for _, v := range reply.Answer {
		if v.Type != 1 || !strings.EqualFold(strings.TrimSuffix(v.Name, "."), host) {
			continue
		}
		ip, e := netip.ParseAddr(v.Data)
		if e != nil || !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) || ip.As4()[0] == 0 || ip.As4()[0] >= 240 {
			continue
		}
		ips = append(ips, ip.String())
	}
	if len(ips) == 0 {
		return nil, &tunnelDNSError{"보안 DNS에 사용 가능한 IP 없음"}
	}
	return ips, nil
}

func tunnelDNSQuery(ctx context.Context, host string) ([]string, error) {
	if cloudURL.FindString("https://"+host) != "https://"+host {
		return nil, &tunnelDNSError{"임시 주소 형식 오류"}
	}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://cloudflare-dns.com/dns-query?type=A&name="+url.QueryEscape(host), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/dns-json")
	tr := http.DefaultTransport.(*http.Transport).Clone()
	defer tr.CloseIdleConnections()
	tr.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		d := net.Dialer{Timeout: 2 * time.Second}
		if address != "cloudflare-dns.com:443" {
			return d.DialContext(ctx, network, address)
		}
		c, e := d.DialContext(ctx, "tcp4", "1.1.1.1:443")
		if e != nil {
			return d.DialContext(ctx, "tcp4", "1.0.0.1:443")
		}
		return c, nil
	}
	res, e := tr.RoundTrip(req)
	if e != nil {
		return nil, &tunnelDNSError{"보안 DNS 접속 실패"}
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, &tunnelDNSError{fmt.Sprintf("보안 DNS HTTP %d", res.StatusCode)}
	}
	return publicTunnelIPs(res.Body, host)
}

type tunnelDial func(context.Context, string, string) (net.Conn, error)

func withTunnelDNS(host string, dial tunnelDial, lookup func(context.Context, string) ([]string, error)) tunnelDial {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := dial(ctx, network, address)
		var dns *net.DNSError
		if err == nil || ctx.Err() != nil || !errors.As(err, &dns) || address != net.JoinHostPort(host, "443") || !strings.EqualFold(strings.TrimSuffix(dns.Name, "."), host) {
			return conn, err
		}
		ips, e := lookup(ctx, host)
		if e != nil {
			return nil, e
		}
		for _, ip := range ips {
			attempt, end := context.WithTimeout(ctx, 2200*time.Millisecond)
			conn, e = dial(attempt, "tcp4", net.JoinHostPort(ip, "443"))
			end()
			if e == nil {
				return conn, nil
			}
			if ctx.Err() != nil {
				break
			}
		}
		return nil, &tunnelDNSError{"보안 DNS 조회 성공 · 외부 IP 연결 실패"}
	}
}
