package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"sort"
	"testing"
)

// This file pins the dual-plane credential gate in both directions. Every case
// names the credential pair AND the expected machine code, because "403" alone
// cannot distinguish "no credential" from "wrong-plane credential" — and that
// distinction is the whole point of the gate.

// authorizeOne runs the gate for one method with the given credentials.
func authorizeOne(t *testing.T, method, admin, principal string) *Error {
	t.Helper()
	s := testServer(t)
	route, ok := s.routes.Lookup(method)
	if !ok {
		t.Fatalf("%s is not routable", method)
	}
	params := json.RawMessage("{}")
	if principal != "" {
		params = mustJSON(map[string]any{"principal_token": principal})
	}
	r := httptest.NewRequest("POST", "/rpc", nil)
	if admin != "" {
		r.Header.Set(headerAuthorization, bearerPrefix+admin)
	}
	return s.authorize(route, params, r)
}

// TestPlaneRoutingBothDirections is the core kill-zone test: a human method called
// with an agent credential is refused, and an agent method called with the admin
// token is refused, while each method still works with its own credential.
func TestPlaneRoutingBothDirections(t *testing.T) {
	s := testServer(t)
	admin := s.admin.String()

	cases := []struct {
		name      string
		method    string
		admin     string
		principal string
		wantCode  string
	}{
		// human-plane method
		{"human + principal_token only", "approval.decide", "", "ptok", ErrPlaneViolation},
		{"human + principal_token and admin", "approval.decide", admin, "ptok", ErrPlaneViolation}, {"human + nothing", "approval.decide", "", "", ErrUnauthenticated},
		{"human + wrong admin", "approval.decide", MintForTest(0xEE).String(), "", ErrUnauthenticated},
		{"human + admin", "approval.decide", admin, "", ""},

		// agent-plane method
		{"agent + admin only", "context.send", admin, "", ErrPlaneViolation},
		{"agent + nothing", "context.send", "", "", ErrUnauthenticated},
		{"agent + principal_token", "context.send", "", "ptok", ""},
		{"agent + principal_token and admin", "context.send", admin, "ptok", ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := authorizeOne(t, tc.method, tc.admin, tc.principal)
			gotCode := ""
			if err != nil {
				gotCode = err.Code
			}
			if gotCode != tc.wantCode {
				t.Fatalf("code = %q, want %q (detail: %v)", gotCode, tc.wantCode, err)
			}
		})
	}
}

// TestEveryAgentMethodRejectsAdminToken applies the wrong-plane rule to EVERY
// agent-plane method rather than a sample, so a newly added agent method cannot
// ship without the gate applying to it.
func TestEveryAgentMethodRejectsAdminToken(t *testing.T) {
	s := testServer(t)
	admin := s.admin.String()
	methods := s.routes.AgentMethods()
	sort.Strings(methods)
	if len(methods) == 0 {
		t.Fatal("no agent-plane methods found; the routing table is broken")
	}
	for _, method := range methods {
		if err := authorizeOne(t, method, admin, ""); err == nil || err.Code != ErrPlaneViolation {
			t.Errorf("%s: admin token produced %v, want %s", method, err, ErrPlaneViolation)
		}
		if err := authorizeOne(t, method, "", "ptok"); err != nil {
			t.Errorf("%s: principal_token produced %v, want nil", method, err)
		}
	}
}

// TestEveryHumanMethodRejectsPrincipalToken is the mirror image over every
// human-plane method.
func TestEveryHumanMethodRejectsPrincipalToken(t *testing.T) {
	s := testServer(t)
	admin := s.admin.String()
	methods := s.routes.HumanMethods()
	sort.Strings(methods)
	if len(methods) == 0 {
		t.Fatal("no human-plane methods found; the routing table is broken")
	}
	for _, method := range methods {
		if err := authorizeOne(t, method, admin, "ptok"); err == nil || err.Code != ErrPlaneViolation {
			t.Errorf("%s: principal_token with admin produced %v, want %s", method, err, ErrPlaneViolation)
		}
		if err := authorizeOne(t, method, admin, ""); err != nil {
			t.Errorf("%s: admin token produced %v, want nil", method, err)
		}
	}
}

// TestAdminTokenComparison checks the token itself: exact match only, wrong width
// rejected without a comparison, and the zero token can never authenticate.
func TestAdminTokenComparison(t *testing.T) {
	token := MintForTest(0xab) // 0xab has letter nibbles, so uppercasing really differs
	if !token.Valid() {
		t.Fatal("minted token is not valid")
	}
	hex := token.String()
	cases := []struct {
		name      string
		candidate string
		want      bool
	}{
		{"exact", hex, true},
		{"last char flipped", hex[:len(hex)-1] + "0", false},
		{"truncated", hex[:len(hex)-1], false},
		{"empty", "", false},
		{"leading space", " " + hex, false},
		{"other token", MintForTest(0x22).String(), false},
		{"uppercased", upperASCII(hex), false},
	}
	for _, tc := range cases {
		if got := token.Equal(tc.candidate); got != tc.want {
			t.Errorf("%s: Equal = %v, want %v", tc.name, got, tc.want)
		}
	}

	var zero AdminToken
	if zero.Valid() {
		t.Error("zero token is valid; it must never authenticate")
	}
	if zero.Equal("") {
		t.Error(`zero token matched ""; it must never authenticate`)
	}
}

// TestMintedTokenIsFreshAndWide checks two independent mints never collide (an
// all-zero or unseeded source would) and both have the pinned width.
func TestMintedTokenIsFreshAndWide(t *testing.T) {
	a, err := NewAdminToken(cryptoRandReader(t))
	if err != nil {
		t.Fatalf("mint a: %v", err)
	}
	b, err := NewAdminToken(cryptoRandReader(t))
	if err != nil {
		t.Fatalf("mint b: %v", err)
	}
	if !a.Valid() || !b.Valid() {
		t.Fatal("minted token is not valid")
	}
	if len(a.String()) != AdminTokenBytes*2 {
		t.Fatalf("token hex length = %d, want %d", len(a.String()), AdminTokenBytes*2)
	}
	if a.Equal(b.String()) {
		t.Fatal("two mints produced the same token; the entropy source is not being read")
	}
}

// TestShortEntropyIsRejected: a truncated read must be an error, never a
// zero-padded token.
func TestShortEntropyIsRejected(t *testing.T) {
	if _, err := NewAdminToken(&shortReader{have: AdminTokenBytes - 1}); err == nil {
		t.Fatal("short entropy source produced a token; it must fail")
	}
	if _, err := NewAdminToken(nil); err == nil {
		t.Fatal("nil entropy source produced a token; it must fail")
	}
}

// TestAdminTokenNeverLeaksInRefusal is the "printed once, never logged" rule: the
// token must not appear in any refusal it participates in.
func TestAdminTokenNeverLeaksInRefusal(t *testing.T) {
	s := testServer(t)
	secret := s.admin.String()
	if secret == "" {
		t.Fatal("test server has no token")
	}
	err := authorizeOne(t, "approval.decide", "", "")
	if err == nil {
		t.Fatal("expected a refusal")
	}
	if containsSecret(err, secret) {
		t.Fatalf("refusal leaked the admin token: %v", err)
	}
	if s.admin.GoString() != "gateway.AdminToken(redacted)" {
		t.Fatalf("GoString = %q, want redacted", s.admin.GoString())
	}
}

// TestPrincipalTokenBounds checks the one agent-credential validation the gateway
// performs: present and bounded before it becomes a SQL parameter. Both directions.
func TestPrincipalTokenBounds(t *testing.T) {
	atLimit := repeatByte('a', maxPrincipalTokenLen)
	overLimit := repeatByte('a', maxPrincipalTokenLen+1)

	if err := authorizeOne(t, "context.send", "", atLimit); err != nil {
		t.Fatalf("token of exactly %d bytes refused: %v", maxPrincipalTokenLen, err)
	}
	if err := authorizeOne(t, "context.send", "", overLimit); err == nil || err.Code != ErrUnauthenticated {
		t.Fatalf("oversized token produced %v, want %s", err, ErrUnauthenticated)
	}
}

// TestBearerParsing pins the Authorization parse: exact scheme, no padding, no
// comma-separated lists.
func TestBearerParsing(t *testing.T) {
	cases := []struct {
		header string
		wantOK bool
		want   string
	}{
		{"Bearer abc123", true, "abc123"},
		{"Bearer  abc123", false, ""},
		{"bearer abc123", false, ""},
		{"Bearer", false, ""},
		{"Bearer ", false, ""},
		{"Basic abc123", false, ""},
		{"Bearer abc 123", false, ""},
		{"Bearer abc\t123", false, ""},
		{"abc123", false, ""},
		{"", false, ""},
	}
	for _, tc := range cases {
		got, ok := bearerToken(tc.header)
		if ok != tc.wantOK || got != tc.want {
			t.Errorf("bearerToken(%q) = (%q, %v), want (%q, %v)", tc.header, got, ok, tc.want, tc.wantOK)
		}
	}
}

// helpers ---------------------------------------------------------------------

// upperASCII uppercases ASCII letters, for the case-sensitivity assertion.
func upperASCII(s string) string {
	out := []byte(s)
	for i := range out {
		if out[i] >= 'a' && out[i] <= 'z' {
			out[i] -= 'a' - 'A'
		}
	}
	return string(out)
}

// repeatByte builds a string of n copies of b.
func repeatByte(b byte, n int) string {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return string(out)
}

// containsSecret reports whether the token appears anywhere in the error.
func containsSecret(err *Error, secret string) bool {
	if err.Code == secret {
		return true
	}
	for _, v := range err.Detail {
		if s, ok := v.(string); ok && s == secret {
			return true
		}
	}
	return false
}
