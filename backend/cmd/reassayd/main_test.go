package main

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func TestRunBootsAndServes(t *testing.T) {
	stdout := &syncBuffer{}
	stderr := &syncBuffer{}
	go func() { _ = run(nil, stdout, stderr) }()

	port := waitForPort(t, stdout, 5*time.Second)
	token := waitForToken(t, stderr, 5*time.Second)
	if token == "" {
		t.Fatalf("daemon did not print an admin token; stderr:\n%s", stderr.String())
	}

	base := "http://" + bindHost + ":" + strconv.Itoa(port)
	body := `{"jsonrpc":"2.0","id":1,"method":"workspace.list_roots","params":{"wp_id":"w"}}`

	resp := doRPC(t, base+"/rpc", bindHost+":"+strconv.Itoa(port), base, token, body)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if !strings.Contains(string(raw), `"err":"ErrUnknownWorkspace"`) {
		t.Fatalf("NullBackend refusal missing from response: %s", raw)
	}

	resp2 := doRPC(t, base+"/rpc", "evil.com:"+strconv.Itoa(port), "http://evil.com:"+strconv.Itoa(port), token, body)
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("rebinding Host status = %d, want 403", resp2.StatusCode)
	}

	resp3 := doRPC(t, base+"/rpc", bindHost+":"+strconv.Itoa(port), "https://evil.com", token, body)
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site Origin status = %d, want 403", resp3.StatusCode)
	}

	resp4 := doRPC(t, base+"/rpc/events", bindHost+":"+strconv.Itoa(port), base, "", "")
	defer resp4.Body.Close()
	if resp4.StatusCode != http.StatusForbidden {
		t.Fatalf("unauthenticated SSE status = %d, want 403", resp4.StatusCode)
	}
}

func TestTokenIsExactlyOnce(t *testing.T) {
	stdout := &syncBuffer{}
	stderr := &syncBuffer{}
	go func() { _ = run(nil, stdout, stderr) }()

	waitForPort(t, stdout, 5*time.Second)
	token := waitForToken(t, stderr, 5*time.Second)
	if token == "" {
		t.Fatal("no token printed")
	}
	if n := strings.Count(stderr.String(), token); n != 1 {
		t.Fatalf("token appeared %d times on stderr, want exactly 1", n)
	}
	if strings.Contains(stdout.String(), token) {
		t.Fatal("token leaked to stdout; stdout must stay secret-free")
	}
}

func doRPC(t *testing.T, target, host, origin, token, body string) *http.Response {
	t.Helper()
	var req *http.Request
	var err error
	if body == "" {
		req, err = http.NewRequest(http.MethodGet, target, nil)
	} else {
		req, err = http.NewRequest(http.MethodPost, target, strings.NewReader(body))
	}
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Host = host
	req.Header.Set("Origin", origin)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("request to %s: %v", target, err)
	}
	return resp
}

func waitForPort(t *testing.T, stdout *syncBuffer, within time.Duration) int {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		for _, line := range strings.Split(stdout.String(), "\n") {
			if rest, ok := strings.CutPrefix(line, listeningPrefix); ok {
				if port, err := strconv.Atoi(strings.TrimSpace(rest)); err == nil && port > 0 {
					return port
				}
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("no listening line within %s; stdout:\n%s", within, stdout.String())
	return 0
}

func waitForToken(t *testing.T, stderr *syncBuffer, within time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(within)
	for time.Now().Before(deadline) {
		for _, field := range strings.Fields(stderr.String()) {
			if isAdminToken(field) {
				return field
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	return ""
}

func isAdminToken(s string) bool {
	if len(s) != 64 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}
