package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// This file holds the mandated fuzz targets. Each encodes a SEMANTIC invariant
// (style.md §6.2), not "does not panic": a target that only asserted no-panic would
// pass for a parser that accepts everything.
//
// The anti-fake invariant for the envelope parser is the strongest: EVERY input must
// yield either a valid Request or an Error that renders to the api_contract.md §3
// shape. That makes "garbage in, empty success out" impossible.

// FuzzParseRequest is target (a): the envelope parser over arbitrary bytes.
func FuzzParseRequest(f *testing.F) {
	seeds := []string{
		`{"jsonrpc":"2.0","id":1,"method":"eh.query","params":{}}`,
		`{"jsonrpc":"2.0","id":"a","method":"fs_cat"}`,
		`{"jsonrpc":"2.0","id":1,"method":"fs_cat","params":{"path":"p","base_snap_id":"s"}}`,
		`[{"jsonrpc":"2.0","id":1,"method":"eh.query"}]`,
		`[]`,
		`{}`,
		`null`,
		``,
		`{"jsonrpc":"1.0","id":1,"method":"eh.query"}`,
		`{"jsonrpc":"2.0","method":"eh.query"}`,
		`{"jsonrpc":"2.0","id":1,"method":""}`,
		`{"jsonrpc":"2.0","id":1,"method":"eh.query","params":[]}`,
		`{"jsonrpc":"2.0","id":1,"method":"eh.query","result":{}}`,
		`{"jsonrpc":"2.0","id":{},"method":"eh.query"}`,
		`{"jsonrpc":"2.0","id":1,"method":"eh.query"} trailing`,
		`{"jsonrpc":"2.0","id":1e400,"method":"eh.query"}`,
		`{"jsonrpc":"2.0","id":1,"method":"eh\u0000query"}`,
		`{"jsonrpc":"2.0","id":1,"method":"eh.query","params":{"limit":201}}`,
		"\xff\xfe\x00",
		`{"jsonrpc":"2.0","id":1,"method":"eh.query","params":{"cursor":"%"}}`,
		`{"jsonrpc":"2.0","id":1,"method":"eh.query","params":null}`,
		`{"jsonrpc":"2.0","id":true,"method":"eh.query"}`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}

	f.Fuzz(func(t *testing.T, raw []byte) {
		req, err := ParseRequest(raw)

		// (2) exactly one outcome.
		if (req == nil) == (err == nil) {
			t.Fatalf("ParseRequest returned req=%v err=%v; exactly one must be non-nil", req, err)
		}

		if err != nil {
			assertEnvelopeShape(t, err)
			trimmed := trimLeftSpace(raw)
			if len(trimmed) > 0 && trimmed[0] == '[' && err.Code != ErrBatchUnsupported {
				t.Fatalf("batch input produced %q, want %q", err.Code, ErrBatchUnsupported)
			}
			if _, mErr := json.Marshal(ErrorResponse(nil, err)); mErr != nil {
				t.Fatalf("error envelope is not marshalable: %v", mErr)
			}
			return
		}

		// (3) a successful parse is usable.
		if req.Method == "" {
			t.Fatal("parsed request has an empty method")
		}
		if len(req.ID) == 0 || !json.Valid(req.ID) {
			t.Fatalf("parsed request id is not valid JSON: %q", req.ID)
		}
		if req.HasParams && !json.Valid(req.Params) {
			t.Fatalf("parsed request params are not valid JSON: %q", req.Params)
		}
		if got := normalizeID(req.ID); string(got) != string(req.ID) {
			t.Fatalf("id echo = %s, want %s", got, req.ID)
		}
	})
}

// trimLeftSpace drops leading ASCII whitespace, so the batch assertion does not
// depend on importing bytes into the test file.
func trimLeftSpace(raw []byte) []byte {
	i := 0
	for i < len(raw) {
		switch raw[i] {
		case ' ', '\t', '\n', '\r':
			i++
			continue
		}
		break
	}
	return raw[i:]
}

// assertEnvelopeShape is the api_contract.md §3 shape contract applied to every
// error the parser can produce.
func assertEnvelopeShape(t *testing.T, err *Error) {
	t.Helper()
	if err.Code == "" {
		t.Fatal("error has an empty machine code")
	}
	env := ErrorResponse(json.RawMessage("1"), err)
	if env.JSONRPC != version2 {
		t.Fatalf(`jsonrpc = %q, want "2.0"`, env.JSONRPC)
	}
	if env.Error == nil {
		t.Fatal("error envelope has no error member")
	}
	if env.Error.Code != CodeServerError &&
		env.Error.Code != CodeParseError &&
		env.Error.Code != CodeInvalidRequest {
		t.Fatalf("envelope code = %d, outside the pinned bands", env.Error.Code)
	}
	if env.Error.Message != err.Code {
		t.Fatalf("message %q != data.err %q; clients branch on data.err", env.Error.Message, err.Code)
	}
	if env.Error.Data == nil || env.Error.Data.Code == "" {
		t.Fatal("envelope data.err is empty")
	}
	if env.Error.Data.Code != err.Code {
		t.Fatalf("data.err %q != error code %q", env.Error.Data.Code, err.Code)
	}
	if env.Result != nil {
		t.Fatal("error envelope also carries a result")
	}
}

// FuzzHostOriginGate is target (b): the Host/Origin gate over arbitrary authorities.
//
// Invariant: an authority is accepted ONLY when it is byte-identical (after ASCII
// lowercasing) to an allowlist entry. The oracle below is written independently of
// allows(), so no clever normalisation can creep in unnoticed.
func FuzzHostOriginGate(f *testing.F) {
	seeds := []string{
		"127.0.0.1:53121", "localhost:53121", "[::1]:53121", "LOCALHOST:53121",
		"127.0.0.1", "127.0.0.1:1", "127.0.0.1.evil.com:53121", "evil.com:53121",
		"localhost.:53121", "127.0.0.1.:53121", "127.0.0.1:53121/", "127.0.0.1:053121",
		"127.0.0.1:53121 ", " 127.0.0.1:53121", "127.0.0.1:53121@evil.com",
		"127.0.0.1:53121,evil.com", "", "\x00", "localhost:53121\x00",
		"l0calh0st:53121", "xn--lcalhst-9db:53121", "::1:53121", "[[::1]]:53121",
		"127.0.0.1:65536", "127.0.0.1:-1",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	allow, err := NewHostAllow(testPort)
	if err != nil {
		f.Fatalf("NewHostAllow: %v", err)
	}
	originPolicy := NewOriginPolicy(allow)

	f.Fuzz(func(t *testing.T, authority string) {
		got := allow.allows(authority)
		want := isExactAllowlistedAuthority(authority)
		if got != want {
			t.Fatalf("allows(%q) = %v, want %v (exact-match invariant)", authority, got, want)
		}
		if originPolicy.check("http://"+authority) && !got {
			t.Fatalf("origin accepted for a non-allowlisted authority %q", authority)
		}
	})
}

// isExactAllowlistedAuthority is the independent oracle for FuzzHostOriginGate.
func isExactAllowlistedAuthority(authority string) bool {
	switch asciiLower(authority) {
	case "127.0.0.1:53121", "localhost:53121", "[::1]:53121":
		return true
	}
	return false
}

// asciiLower lowercases ASCII letters only, which is exactly what the Host rule
// permits (no Unicode folding, no IDN mapping).
func asciiLower(s string) string {
	out := []byte(s)
	for i := range out {
		if out[i] >= 'A' && out[i] <= 'Z' {
			out[i] += 'a' - 'A'
		}
	}
	return string(out)
}

// FuzzPagination is target (c): limit and cursor parsing over arbitrary values.
func FuzzPagination(f *testing.F) {
	valid := EncodeCursor("2026-01-01T00:00:00Z", 17, 3)
	seeds := []struct {
		limit  int
		cursor string
	}{
		{1, ""}, {200, ""}, {201, ""}, {0, ""}, {-1, ""}, {1 << 31, ""},
		{50, valid}, {50, "!!!"}, {50, "e30"}, {50, "eyJrIjpbXX0"},
	}
	for _, s := range seeds {
		f.Add(s.limit, s.cursor)
	}

	f.Fuzz(func(t *testing.T, limit int, cursor string) {
		page, err := ParsePage(&limit, &cursor)

		switch {
		case limit < 1:
			if err == nil || err.Code != ErrInvalidParams {
				t.Fatalf("limit %d produced %v, want %s", limit, err, ErrInvalidParams)
			}
			return
		case limit > MaxPageSize:
			if err == nil || err.Code != ErrPageLimitExceeded {
				t.Fatalf("limit %d produced %v, want %s", limit, err, ErrPageLimitExceeded)
			}
			return
		}
		if err != nil {
			if err.Code != ErrInvalidCursor {
				t.Fatalf("valid limit %d with cursor %q produced %s, want %s or nil",
					limit, cursor, err.Code, ErrInvalidCursor)
			}
			return
		}
		if page.Limit != limit {
			t.Fatalf("page limit = %d, want %d (never clamped)", page.Limit, limit)
		}
		if page.Cursor != "" {
			tuple, dErr := DecodeCursor(page.Cursor)
			if dErr != nil {
				t.Fatalf("accepted cursor %q failed to decode: %s", page.Cursor, dErr.Code)
			}
			if len(tuple) == 0 {
				t.Fatalf("accepted cursor %q decoded to an empty tuple", page.Cursor)
			}
		}
	})
}

// TestHandlerHostGateAgreesWithPredicate closes the gap between the pure predicate
// and the wired handler: an allowlisted Host must not 403, a foreign one must.
func TestHandlerHostGateAgreesWithPredicate(t *testing.T) {
	s := testServer(t)
	h := s.Handler()

	cases := []struct {
		host       string
		wantForbid bool
	}{
		{"127.0.0.1:53121", false},
		{"localhost:53121", false},
		{"[::1]:53121", false},
		{"evil.com:53121", true},
		{"127.0.0.1.evil.com:53121", true},
		{"127.0.0.1:53122", true},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		req.Host = tc.host
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if got := rec.Code == http.StatusForbidden; got != tc.wantForbid {
			t.Errorf("Host %q: forbidden = %v, want %v (status %d)", tc.host, got, tc.wantForbid, rec.Code)
		}
	}
}
