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

// This file proves the boot contract: the daemon binds loopback, announces the port
// on stdout exactly once, prints the admin token on stderr exactly once, and then
// serves the hardened JSON-RPC surface.

// syncBuffer is a goroutine-safe buffer, because run writes from its own goroutine
// while the test polls.
type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

// Write implements io.Writer.
func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

// String returns everything written so far.
func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// TestRunBootsAndServes drives the daemon through its own run() body.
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

	// A well-formed human-plane call reaches NullBackend and gets its refusal.
	resp := doRPC(t, base+"/rpc", bindHost+":"+strconv.Itoa(port), base, token, body)
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if !strings.Contains(string(raw), `"err":"ErrUnknownWorkspace"`) {
		t.Fatalf("NullBackend refusal missing from response: %s", raw)
	}

	// A rebinding Host is refused before any credential is examined.
	resp2 := doRPC(t, base+"/rpc", "evil.com:"+strconv.Itoa(port), "http://evil.com:"+strconv.Itoa(port), token, body)
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusForbidden {
		t.Fatalf("rebinding Host status = %d, want 403", resp2.StatusCode)
	}

	// A cross-site Origin on the correct Host is also refused.
	resp3 := doRPC(t, base+"/rpc", bindHost+":"+strconv.Itoa(port), "https://evil.com", token, body)
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-site Origin status = %d, want 403", resp3.StatusCode)
	}

	// The SSE endpoint requires the admin token.
	resp4 := doRPC(t, base+"/rpc/events", bindHost+":"+strconv.Itoa(port), base, "", "")
	defer resp4.Body.Close()
	if resp4.StatusCode != http.StatusForbidden {
		t.Fatalf("unauthenticated SSE status = %d, want 403", resp4.StatusCode)
	}
}

// TestTokenIsExactlyOnce pins the emission rule: the token appears exactly once on
// stderr, and never on stdout (which must stay machine-readable and secret-free).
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

// ---------------------------------------------------------------- helpers --

// doRPC sends one request with an explicit Host and Origin. An empty body sends GET.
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

// waitForPort polls stdout for the machine-readable listening line.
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

// waitForToken extracts the 64-hex admin token from stderr.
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

// isAdminToken reports whether s is a 64-character lowercase hex string.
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
