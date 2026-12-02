package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// This file is the Host/Origin rejection matrix. It is the DNS-rebinding and CSRF
// gate, so every case asserts BOTH the rejection (403 plus the contract envelope)
// and the acceptance of the exactly-right header — a gate that rejects everything
// would pass a rejection-only test.

// TestHostAllowlistMatrix is the Host rejection matrix. Each case names the exact
// technique it defends against, because a bare "403" would not tell a future reader
// whether the gate is still guarding the right thing.
func TestHostAllowlistMatrix(t *testing.T) {
	allow, err := NewHostAllow(testPort)
	if err != nil {
		t.Fatalf("NewHostAllow: %v", err)
	}

	accepted := []string{
		"127.0.0.1:53121",
		"localhost:53121",
		"[::1]:53121",
		"LOCALHOST:53121", // DNS names are case-insensitive by RFC 7230
	}
	for _, h := range accepted {
		if !allow.allows(h) {
			t.Errorf("Host %q must be accepted", h)
		}
	}

	rejected := map[string]string{
		"":                         "missing Host",
		"127.0.0.1":                "no port (the allowlist is always host:port)",
		"127.0.0.1:1":              "wrong port",
		"127.0.0.1:53122":          "off-by-one port",
		"0.0.0.0:53121":            "wildcard-bind spelling is not a client authority",
		"127.0.0.1.evil.com:53121": "DNS suffix trick (rebinding)",
		"evil.com:53121":           "foreign name",
		"localhost.:53121":         "trailing dot is a different name",
		"127.0.0.1.:53121":         "trailing dot on the IP",
		"127.0.0.1:53121/":         "path smuggled into Host",
		"127.0.0.1:53121@evil.com": "userinfo trick",
		"127.0.0.1:053121":         "zero-padded port",
		"127.0.0.1:53121 ":         "trailing space (header-injection shape)",
		" 127.0.0.1:53121":         "leading space",
		"127.0.0.1:53121,evil.com": "comma-separated multi-host",
		"l0calh0st:53121":          "leet lookalike",
		"localhost:53121.":         "trailing dot on the port",
		"xn--lcalhst-9db:53121":    "punycode lookalike",
		"127.0.0.1:65535":          "unrelated high port",
		"::1:53121":                "IPv6 without brackets",
	}
	for h, why := range rejected {
		if allow.allows(h) {
			t.Errorf("Host %q must be rejected (%s)", h, why)
		}
	}
}

// TestOriginPolicyMatrix pins the origin gate's accepted form: exactly
// `http://<allowlisted-authority>`, and nothing else.
func TestOriginPolicyMatrix(t *testing.T) {
	allow, err := NewHostAllow(testPort)
	if err != nil {
		t.Fatalf("NewHostAllow: %v", err)
	}
	policy := NewOriginPolicy(allow)

	accepted := []string{
		"http://127.0.0.1:53121",
		"http://localhost:53121",
		"http://[::1]:53121",
		"http://LOCALHOST:53121",
	}
	for _, o := range accepted {
		if !policy.check(o) {
			t.Errorf("Origin %q must be accepted", o)
		}
	}

	rejected := map[string]string{
		"":                                 "missing Origin",
		"null":                             "opaque origin (sandboxed iframe)",
		"https://127.0.0.1:53121":          "wrong scheme",
		"http://127.0.0.1:53121/":          "trailing slash",
		"http://127.0.0.1:53121/path":      "path appended",
		"http://127.0.0.1":                 "no port",
		"http://127.0.0.1:1":               "wrong port",
		"http://127.0.0.1.evil.com:53121":  "suffix trick",
		"http://evil.com:53121":            "foreign origin",
		"http://user:pass@127.0.0.1:53121": "userinfo",
		"HTTP://127.0.0.1:53121":           "scheme case is not normalised",
		"http://localhost.:53121":          "trailing dot",
		"http://127.0.0.1:53121#frag":      "fragment",
		"http://127.0.0.1:53121?q=1":       "query",
		"127.0.0.1:53121":                  "missing scheme",
		"file://127.0.0.1:53121":           "file scheme",
	}
	for o, why := range rejected {
		if policy.check(o) {
			t.Errorf("Origin %q must be rejected (%s)", o, why)
		}
	}
}

// TestHTTPHostOriginRejection drives the real handler and asserts the 403 plus the
// contract envelope shape, because a 403 with an HTML body would break the client's
// error handling just as badly as no check at all.
func TestHTTPHostOriginRejection(t *testing.T) {
	s := testServer(t)
	h := s.Handler()
	body := `{"jsonrpc":"2.0","id":1,"method":"workspace.list_roots","params":{"wp_id":"w1"}}`
	admin := s.admin.String()

	cases := []struct {
		name       string
		host       string
		origin     string
		wantStatus int
	}{
		{"good host, no origin is refused (CSRF)", "127.0.0.1:53121", "", http.StatusForbidden},
		{"good host, good origin", "127.0.0.1:53121", "http://127.0.0.1:53121", http.StatusOK},
		{"localhost host", "localhost:53121", "http://localhost:53121", http.StatusOK},
		{"rebinding host", "evil.com:53121", "", http.StatusForbidden},
		{"suffix trick host", "127.0.0.1.evil.com:53121", "", http.StatusForbidden},
		{"wrong port host", "127.0.0.1:1", "", http.StatusForbidden},
		{"missing host", "", "", http.StatusForbidden},
		{"foreign origin", "127.0.0.1:53121", "https://evil.com", http.StatusForbidden},
		{"null origin", "127.0.0.1:53121", "null", http.StatusForbidden},
		{"origin trailing slash", "127.0.0.1:53121", "http://127.0.0.1:53121/", http.StatusForbidden},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:53121/rpc", strings.NewReader(body))
			req.Host = tc.host
			if tc.origin != "" {
				req.Header.Set(headerOrigin, tc.origin)
			}
			if tc.origin == "" {
				// Every unsafe method must present an allowlisted Origin; a missing
				// one is what a non-browser CSRF attempt looks like. The stdlib
				// cross-origin gate would also refuse it, so this asserts our own
				// layer, not the dependency's.
				req.Header.Set("Sec-Fetch-Site", "cross-site")
			}
			// The human plane needs the admin token, so an accepted request reaches
			// the backend and a rejected one stops at the transport gate.
			req.Header.Set(headerAuthorization, bearerPrefix+admin)

			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d (body %s)", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus == http.StatusOK {
				// The accepted arm must be a well-formed envelope. NullBackend
				// refuses every method, so the contract-shaped refusal is the
				// success case here: what matters is that the request cleared the
				// transport gate and reached dispatch.
				got := decodeEnvelopeError(t, rec.Body.Bytes(), true)
				if got.Code != CodeServerError {
					t.Fatalf("envelope code = %d, want %d", got.Code, CodeServerError)
				}
				return
			}
			got := decodeEnvelopeError(t, rec.Body.Bytes(), true)
			if got.Code != CodeServerError {
				t.Fatalf("envelope code = %d, want %d", got.Code, CodeServerError)
			}
			if got.Message != got.Data.Err {
				t.Fatalf("message %q must equal data.err %q", got.Message, got.Data.Err)
			}
		})
	}
}

// envelopeError is the decoded "error" member, used to assert the contract shape.
type envelopeError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		Err    string         `json:"err"`
		Detail map[string]any `json:"detail"`
	} `json:"data"`
}

// decodeEnvelopeError asserts the envelope's shape. With wantErr it requires an
// error member and a non-empty data.err; without, it requires a result member and
// no error member. Both arms are asserted so neither success nor failure can be
// faked by an empty body.
func decodeEnvelopeError(t *testing.T, raw []byte, wantErr bool) envelopeError {
	t.Helper()
	var env struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Error   *envelopeError  `json:"error"`
		Result  json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("response is not JSON: %v (%s)", err, raw)
	}
	if env.JSONRPC != version2 {
		t.Fatalf(`jsonrpc = %q, want "2.0"`, env.JSONRPC)
	}
	if !wantErr {
		if env.Error != nil {
			t.Fatalf("success envelope carries an error member: %s", raw)
		}
		if len(env.Result) == 0 {
			t.Fatalf("success envelope has no result member: %s", raw)
		}
		return envelopeError{}
	}
	if len(env.Result) != 0 {
		t.Fatalf("error response also carries a result: %s", raw)
	}
	if env.Error == nil {
		t.Fatalf("response has no error member: %s", raw)
	}
	if env.Error.Data.Err == "" {
		t.Fatalf("error envelope has an empty data.err: %s", raw)
	}
	return *env.Error
}
