package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// This file raises coverage on the small functions the CRAP gate scores. Each test
// asserts a CONTRACT property, not merely that a call returns: a coverage test that
// asserts nothing is exactly the fake test the directive forbids.

// TestMapErrorPaths asserts backend errors map to their contract code and unknown
// errors map to ErrInternal without leaking the backend message.
func TestMapErrorPaths(t *testing.T) {
	if e := mapError(errorf(ErrTicketExpired, "ticket_id", "t")); e.Code != ErrTicketExpired {
		t.Fatalf("contract error mapped to %q", e.Code)
	}
	e := mapError(errors.New("secret /home/user/.ssh/id_rsa"))
	if e.Code != ErrInternal {
		t.Fatalf("unknown error mapped to %q, want %q", e.Code, ErrInternal)
	}
	if len(e.Detail) != 0 {
		t.Fatalf("unknown error leaked detail: %v", e.Detail)
	}
}

// TestResultResponseNilResult asserts a nil result serialises as JSON null, which
// JSON-RPC requires the member to be present for.
func TestResultResponseNilResult(t *testing.T) {
	env := ResultResponse(json.RawMessage("7"), nil)
	if string(env.Result) != "null" {
		t.Fatalf("result = %s, want null", env.Result)
	}
	if string(env.ID) != "7" {
		t.Fatalf("id = %s, want 7", env.ID)
	}
	if env.Error != nil {
		t.Fatalf("success envelope carries an error: %+v", env.Error)
	}
}

// TestResultResponsePaths covers the nil arm and the unmarshallable-result arm.
func TestResultResponsePaths(t *testing.T) {
	if got := ResultResponse(json.RawMessage(`"x"`), nil); string(got.Result) != "null" {
		t.Fatalf("nil result = %s", got.Result)
	}
	bad := ResultResponse(json.RawMessage("1"), make(chan int))
	if bad.Error == nil || bad.Error.Data.Code != ErrInternal {
		t.Fatalf("unmarshallable result = %+v, want %s", bad.Error, ErrInternal)
	}
}

// TestAsErrorAndErrCodeOf covers unwrap and the fallback paths.
func TestAsErrorAndErrCodeOf(t *testing.T) {
	if AsError(nil) != nil {
		t.Fatal("AsError(nil) != nil")
	}
	if got := ErrCodeOf(wrappedError{errorf(ErrPlaneViolation)}); got != ErrPlaneViolation {
		t.Fatalf("ErrCodeOf(wrapped) = %q", got)
	}
	if AsError(errors.New("plain")).Code != ErrInternal {
		t.Fatal("plain error did not map to ErrInternal")
	}
	if got := ErrCodeOf(errors.New("plain")); got != "" {
		t.Fatalf("ErrCodeOf(plain) = %q, want empty", got)
	}
	if _, ok := asError(errors.New("plain")); ok {
		t.Fatal("asError accepted a plain error")
	}
}

// wrappedError is an error chain link for the unwrap test.
type wrappedError struct{ err error }

func (w wrappedError) Error() string { return "wrapped: " + w.err.Error() }
func (w wrappedError) Unwrap() error { return w.err }

// TestBearerHeaderAndExtract covers the wrong-plane detection helpers.
func TestBearerHeaderAndExtract(t *testing.T) {
	if _, ok := bearerHeader(json.RawMessage(`{"authorization":"Bearer x"}`)); !ok {
		t.Fatal("bearerHeader missed an authorization member")
	}
	if _, ok := bearerHeader(json.RawMessage(`{}`)); ok {
		t.Fatal("bearerHeader invented an authorization member")
	}
	if _, ok := bearerHeader(json.RawMessage(`not json`)); ok {
		t.Fatal("bearerHeader accepted invalid JSON")
	}
	if tok, ok := extractPrincipalToken(json.RawMessage(`{"principal_token":"p"}`)); !ok || tok != "p" {
		t.Fatalf("extractPrincipalToken = %q,%v", tok, ok)
	}
	if _, ok := extractPrincipalToken(json.RawMessage(`{}`)); ok {
		t.Fatal("extractPrincipalToken invented a token")
	}
	if _, ok := extractPrincipalToken(json.RawMessage(`{"principal_token":123}`)); ok {
		t.Fatal("extractPrincipalToken accepted a non-string token")
	}
}

// TestPlaneString covers both plane names and the zero value.
func TestPlaneString(t *testing.T) {
	if PlaneHuman.String() != "human" || PlaneAgent.String() != "agent" {
		t.Fatal("plane names drifted from the manifest")
	}
	if PlaneUnknown.String() != "unknown" {
		t.Fatalf("PlaneUnknown = %q", PlaneUnknown.String())
	}
}

// TestCrossOriginGateFailsClosed asserts the stdlib gate refuses when it could not
// register its trusted origin, rather than silently allowing traffic.
func TestCrossOriginGateFailsClosed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/rpc", nil)
	if (crossOriginGate{failClosed: true}).allows(req) {
		t.Fatal("a gate that failed to register its origin allowed a request")
	}
	if (crossOriginGate{}).allows(req) {
		t.Fatal("a nil-protection gate allowed a request")
	}
	if !(newCrossOriginGate("http://127.0.0.1:53121")).allows(req) {
		t.Fatal("a correctly configured gate refused a non-browser request")
	}
}

// TestRemoteIsLoopback asserts the peer check on loopback, remote and garbage peers.
func TestRemoteIsLoopback(t *testing.T) {
	loop := httptest.NewRequest(http.MethodGet, "/", nil)
	loop.RemoteAddr = "127.0.0.1:1234"
	if !remoteIsLoopback(loop) {
		t.Fatal("loopback peer reported as remote")
	}
	remote := httptest.NewRequest(http.MethodGet, "/", nil)
	remote.RemoteAddr = "10.0.0.1:1234"
	if remoteIsLoopback(remote) {
		t.Fatal("remote peer reported as loopback")
	}
	bad := httptest.NewRequest(http.MethodGet, "/", nil)
	bad.RemoteAddr = "garbage"
	if remoteIsLoopback(bad) {
		t.Fatal("unparsable RemoteAddr reported as loopback")
	}
}

// TestEntityOf asserts the meta method → DDL stem mapping.
func TestEntityOf(t *testing.T) {
	cases := map[string]string{
		"meta.workspaces.list":     "workspaces",
		"meta.presets.upsert":      "presets",
		"meta.roots.add":           "roots",
		"meta.app_connectors.list": "app_connectors",
		"not-meta":                 "",
		"meta.":                    "",
	}
	for in, want := range cases {
		if got := entityOf(in); got != want {
			t.Errorf("entityOf(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestHostAllowPortAndBounds covers the diagnostic accessor and port validation.
func TestHostAllowPortAndBounds(t *testing.T) {
	allow, err := NewHostAllow(testPort)
	if err != nil {
		t.Fatalf("NewHostAllow: %v", err)
	}
	if got := allow.Port(); got != testPort {
		t.Fatalf("Port() = %d, want %d", got, testPort)
	}
	var zeroAllow HostAllow
	if got := zeroAllow.Port(); got != 0 {
		t.Fatalf("zero HostAllow Port() = %d, want 0", got)
	}
	if _, err := NewHostAllow(0); err == nil {
		t.Fatal("NewHostAllow(0) accepted a wildcard port")
	}
	if _, err := NewHostAllow(70000); err == nil {
		t.Fatal("NewHostAllow(70000) accepted an impossible port")
	}
}

// TestOrderString covers the pagination order names.
func TestOrderString(t *testing.T) {
	cases := map[Order]string{
		OrderHistory: "hlc_wall_ms,hlc_counter,tx_seq",
		OrderSeq:     "seq",
		OrderPath:    "path",
		OrderUnknown: "unknown",
	}
	for o, want := range cases {
		if got := o.String(); got != want {
			t.Errorf("Order(%d) = %q, want %q", o, got, want)
		}
	}
}

// TestCursorHasPosition covers both arms of the cursor predicate.
func TestCursorHasPosition(t *testing.T) {
	if (Cursor{}).HasPosition() {
		t.Fatal("empty cursor claims a position")
	}
	seq := int64(1)
	if !(Cursor{Seq: &seq}).HasPosition() {
		t.Fatal("seq cursor reports no position")
	}
	if !(Cursor{Hlc: &Hlc{}}).HasPosition() {
		t.Fatal("hlc cursor reports no position")
	}
	off := int64(0)
	if !(Cursor{offset: &off}).HasPosition() {
		t.Fatal("offset cursor reports no position")
	}
}

// TestDecodeParamsInto covers the shared decode helper's error arms directly.
func TestDecodeParamsInto(t *testing.T) {
	var dst ListRootsParams
	if err := decodeParamsInto([]byte(`{"wp_id":"w"}`), &dst); err != nil {
		t.Fatalf("valid params refused: %v", err)
	}
	if dst.WPID != "w" {
		t.Fatalf("wp_id = %q", dst.WPID)
	}
	if err := decodeParamsInto([]byte(`not json`), &dst); err == nil {
		t.Fatal("invalid JSON accepted")
	}
	if err := decodeParamsInto([]byte(`{"unknown":1}`), &dst); err == nil {
		t.Fatal("unknown field accepted")
	}
	if err := decodeParamsInto(nil, &ListRootsParams{}); err != nil {
		t.Fatalf("nil params should decode as empty: %v", err)
	}
}

// TestDecodeMetaBody covers the opaque meta body capture.
func TestDecodeMetaBody(t *testing.T) {
	var body json.RawMessage
	if err := decodeMetaBody(json.RawMessage(`{"a":1}`), &body); err != nil {
		t.Fatalf("valid meta body refused: %v", err)
	}
	if string(body) != `{"a":1}` {
		t.Fatalf("body = %s", body)
	}
	if err := decodeMetaBody(json.RawMessage(`[]`), &body); err == nil {
		t.Fatal("array accepted as a meta body")
	}
	if err := decodeMetaBody(json.RawMessage(`not json`), &body); err == nil {
		t.Fatal("invalid JSON accepted as a meta body")
	}
}

// TestHubSnapshot covers the retained-window snapshot: stream.delta must be absent.
func TestHubSnapshot(t *testing.T) {
	h := NewHub(fixedClock())
	if len(h.Snapshot()) != 0 {
		t.Fatal("empty hub has a snapshot")
	}
	seq := int64(1)
	h.Publish(NotifySessionChanged, mustJSON(map[string]string{"session_id": "s"}), &seq, &Hlc{WallMs: 1})
	h.Publish(NotifyStreamDelta, mustJSON(map[string]string{"delta": "x"}), nil, nil)
	snap := h.Snapshot()
	if len(snap) != 1 {
		t.Fatalf("snapshot has %d events, want 1 (stream.delta is ephemeral)", len(snap))
	}
	if snap[0].Name != NotifySessionChanged {
		t.Fatalf("snapshot event = %q", snap[0].Name)
	}
	if h.Head() != 2 {
		t.Fatalf("head = %d, want 2", h.Head())
	}
}

// TestParseCursorParam covers the SSE cursor forms, including malformed ones.
func TestParseCursorParam(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		header  string
		wantErr string
		wantNil bool
	}{
		{"no cursor", "", "", "", true},
		{"seq cursor", `{"seq":5}`, "", "", false},
		{"hlc cursor", `{"hlc":{"wall_ms":1,"counter":2}}`, "", "", false},
		{"empty object", `{}`, "", ErrInvalidCursor, false},
		{"not json", `nope`, "", ErrInvalidCursor, false},
		{"last event id", "", "42", "", false},
		{"bad last event id", "", "abc", ErrInvalidCursor, false},
		{"negative last event id", "", "-1", ErrInvalidCursor, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			target := "/rpc/events"
			if tc.query != "" {
				target += "?" + queryLastSeen + "=" + tc.query
			}
			req := httptest.NewRequest(http.MethodGet, target, nil)
			if tc.header != "" {
				req.Header.Set(headerLastEventID, tc.header)
			}
			cur, err := parseCursorParam(req)
			if tc.wantErr != "" {
				if err == nil || err.Code != tc.wantErr {
					t.Fatalf("err = %v, want %s", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantNil && cur != nil {
				t.Fatalf("cursor = %+v, want nil", cur)
			}
			if !tc.wantNil && cur == nil {
				t.Fatal("expected a cursor")
			}
		})
	}
}

// TestServeShutsDownOnCancel covers the Serve shutdown arm: cancel and assert a clean
// nil return rather than an error.
func TestServeShutsDownOnCancel(t *testing.T) {
	s := testServer(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx, ln) }()
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Serve returned %v on cancellation", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("Serve did not return after cancellation")
	}
}

// TestHardenedRejectsEmptyOriginOnPost asserts a POST with no Origin is refused: a
// browser always sends one, so its absence is the non-browser attacker shape.
func TestHardenedRejectsEmptyOriginOnPost(t *testing.T) {
	s := testServer(t)
	body := `{"jsonrpc":"2.0","id":1,"method":"workspace.list_roots","params":{"wp_id":"w"}}`
	req := httptest.NewRequest(http.MethodPost, "/rpc", strings.NewReader(body))
	req.Host = "127.0.0.1:" + itoaPort(testPort)
	req.Header.Set(headerAuthorization, bearerPrefix+s.admin.String())
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("POST without Origin status = %d, want 403", rec.Code)
	}
}

// itoaPort renders a port without importing strconv at each call site.
func itoaPort(p int) string {
	if p == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for p > 0 {
		i--
		buf[i] = byte('0' + p%10)
		p /= 10
	}
	return string(buf[i:])
}
