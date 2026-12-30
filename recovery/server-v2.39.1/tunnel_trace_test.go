package main

import (
	"strings"
	"sync"
	"testing"
)

func TestTunnelTracePrivacy(t *testing.T) {
	tr := &tunnelTrace{attempt: 1}
	data := "ERR failed to request quick Tunnel: status code: 429 https://secret-name.trycloudflare.com/work/PRIVATEKEY\nERR lookup api.trycloudflare.com: no such host 10.0.0.1 bearer SECRET\nERR x509: certificate signed by unknown authority\n"
	ch := make(chan string, 1)
	if e := scanCloudLog(strings.NewReader(data), ch, tr); e != nil {
		t.Fatal(e)
	}
	s := tr.snapshot()
	for _, bad := range []string{"SECRET", "secret-name", "PRIVATEKEY", "10.0.0.1", "trycloudflare.com"} {
		if strings.Contains(s, bad) {
			t.Fatal("private value in trace")
		}
	}
	for _, want := range []string{"429", "DNS", "인증서", "#1"} {
		if !strings.Contains(s, want) {
			t.Fatal(s)
		}
	}
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 150; j++ {
				tr.record("test")
				tr.snapshot()
			}
		}()
	}
	wg.Wait()
	if len(tr.entries) != 96 {
		t.Fatal("history not bounded")
	}
}
