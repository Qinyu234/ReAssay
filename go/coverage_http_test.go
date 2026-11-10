package main

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func coverageClient() *http.Client {
	return &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

func coveragePost(t *testing.T, client *http.Client, target string, values url.Values) (*http.Response, string) {
	t.Helper()
	resp, err := client.PostForm(target, values)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	return resp, string(raw)
}

func coverageForm(t *testing.T, values url.Values) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/ui/registry/register", strings.NewReader(values.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if err := req.ParseForm(); err != nil {
		t.Fatal(err)
	}
	return req
}

func TestCoverageWriteErrorCodes(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
		code   string
	}{
		{"denied", deny(DenialNoGrant, "no grant"), http.StatusForbidden, "no_grant"},
		{"unknown-variant", fmt.Errorf("wrap: %w", ErrUnknownVar), http.StatusBadRequest, "unknown_variant"},
		{"mixed-input", fmt.Errorf("wrap: %w", ErrMixedInput), http.StatusBadRequest, "mixed_input"},
		{"missing-pin", fmt.Errorf("wrap: %w", ErrMissingPin), http.StatusBadRequest, "missing_pinned_input"},
		{"same-tool", fmt.Errorf("wrap: %w", ErrSameTool), http.StatusBadRequest, "no_variable_changed"},
		{"bad-claim", fmt.Errorf("wrap: %w", ErrClaim), http.StatusBadRequest, "claim_rejected"},
		{"bad-format", fmt.Errorf("wrap: %w", ErrFormat), http.StatusBadRequest, "unsupported_format"},
		{"unsupported", fmt.Errorf("wrap: %w", ErrUnsupported), http.StatusNotImplemented, "not_implemented"},
		{"plain", errors.New("plain failure"), http.StatusBadRequest, "bad_request"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			writeError(rec, tc.err)
			var payload map[string]any
			if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tc.status || payload["error"] != tc.code || payload["detail"] == "" {
				t.Fatalf("got %d / %v", rec.Code, payload)
			}
		})
	}
	rec := httptest.NewRecorder()
	writeJSON(rec, http.StatusOK, map[string]any{"bad": make(chan int)})
	if rec.Code != http.StatusOK {
		t.Fatalf("a failed encode must not change the already-written status, got %d", rec.Code)
	}
}

func TestCoverageGuardBranches(t *testing.T) {
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body == nil {
			w.Header().Set("X-Body", "nil")
		} else {
			w.Header().Set("X-Body", "set")
			_, _ = io.Copy(io.Discard, r.Body)
		}
		w.WriteHeader(http.StatusOK)
	})
	h := guardStateChangingRequests(inner)
	cases := []struct {
		name, method, origin string
		tls, nilBody         bool
		status               int
	}{
		{"get-is-untouched", http.MethodGet, "https://evil.example", false, false, http.StatusOK},
		{"post-cross-origin", http.MethodPost, "https://evil.example", false, false, http.StatusForbidden},
		{"put-cross-origin", http.MethodPut, "https://evil.example", false, false, http.StatusForbidden},
		{"patch-cross-origin", http.MethodPatch, "https://evil.example", false, false, http.StatusForbidden},
		{"delete-cross-origin", http.MethodDelete, "https://evil.example", false, false, http.StatusForbidden},
		{"unparsable-origin", http.MethodPost, "%", false, false, http.StatusForbidden},
		{"https-scheme-match", http.MethodPost, "https://example.com", true, false, http.StatusOK},
		{"scheme-mismatch", http.MethodPost, "https://example.com", false, false, http.StatusForbidden},
		{"host-mismatch", http.MethodPost, "http://other.example", false, false, http.StatusForbidden},
		{"nil-body-is-normalized", http.MethodPost, "", false, true, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "http://example.com/", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.tls {
				req.TLS = &tls.ConnectionState{}
			}
			if tc.nilBody {
				req.Body = nil
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.status {
				t.Fatalf("status=%d, want %d", rec.Code, tc.status)
			}
			if tc.nilBody && rec.Header().Get("X-Body") != "set" {
				t.Fatal("a nil request body must be normalized to http.NoBody")
			}
			if tc.status == http.StatusForbidden && !strings.Contains(rec.Body.String(), "cross_origin_denied") {
				t.Fatalf("cross-origin denial must be explicit, got %q", rec.Body.String())
			}
		})
	}
}

func TestCoverageHandlerMethodGuards(t *testing.T) {
	ts, _ := testHTTPServer(t)
	client := coverageClient()
	cases := []struct {
		method, path string
		status       int
		contains     string
	}{
		{http.MethodGet, "/ui/registry/register", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/registry/confirm", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/registry/breaking", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/registry/emit", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/registry/tombstone", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/edit/save", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/edit/input", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/edit/undo", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/edit/checkpoint", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/backtests", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/brief/compose", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/step", http.StatusOK, ""},
		{http.MethodGet, "/ui/cursor", http.StatusOK, ""},
		{http.MethodPost, "/ui/cursor", http.StatusMethodNotAllowed, ""},
		{http.MethodGet, "/ui/replay", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/ui/state", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/ui/registry", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/ui/step", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/brief", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/edit", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/ui/brief/model", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/ui/brief/file", http.StatusMethodNotAllowed, ""},
		{http.MethodPost, "/v1/snapshots/x/files/a.md", http.StatusMethodNotAllowed, "method_not_allowed"},
		{http.MethodGet, "/not-a-route", http.StatusNotFound, ""},
		{http.MethodGet, "/ui/state", http.StatusOK, "Chain verification"},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, ts.URL+tc.path, nil)
			if err != nil {
				t.Fatal(err)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tc.status {
				t.Fatalf("status=%d, want %d (%s)", resp.StatusCode, tc.status, raw)
			}
			if tc.contains != "" && !strings.Contains(string(raw), tc.contains) {
				t.Fatalf("response must contain %q, got %q", tc.contains, raw)
			}
		})
	}
}

func TestCoverageMalformedFormIsRejected(t *testing.T) {
	ts, _ := testHTTPServer(t)
	client := coverageClient()
	paths := []string{
		"/ui/registry/register", "/ui/registry/confirm", "/ui/registry/breaking",
		"/ui/registry/emit", "/ui/registry/tombstone", "/ui/backtests",
		"/ui/edit/save", "/ui/edit/input", "/ui/edit/undo", "/ui/edit/checkpoint",
		"/ui/brief/compose", "/ui/replay",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req, err := http.NewRequest(http.MethodPost, ts.URL+path, strings.NewReader("%zz"))
			if err != nil {
				t.Fatal(err)
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			resp, err := client.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("malformed form must be rejected before handling, got %d", resp.StatusCode)
			}
		})
	}
}

func TestCoverageRegistryHandlerBranches(t *testing.T) {
	ts, server := testHTTPServer(t)
	client := coverageClient()

	resp, body := coveragePost(t, client, ts.URL+"/ui/registry/confirm", url.Values{"decision": {"cancel"}})
	if resp.StatusCode != http.StatusOK || !strings.Contains(body, "registration cancelled") {
		t.Fatalf("cancel must say nothing was added, got %d / %q", resp.StatusCode, body)
	}
	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/confirm", url.Values{"decision": {"nonsense"}})
	if !strings.Contains(body, "unknown decision") {
		t.Fatalf("unknown decision must be reported, got %q", body)
	}
	if got := len(server.Registry.Filter("", "", "user")); got != 0 {
		t.Fatalf("cancel and unknown decision must not register anything, got %d", got)
	}

	coveragePost(t, client, ts.URL+"/ui/registry/breaking", url.Values{"commitment": {breakingCommitment}})
	if !server.Breaking.Load() {
		t.Fatal("breaking must be enabled before testing disable")
	}
	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/breaking", url.Values{"action": {"disable"}})
	if !strings.Contains(body, "disabled") || server.Breaking.Load() {
		t.Fatalf("disable must turn breaking off, got %q / %v", body, server.Breaking.Load())
	}
	found := false
	for _, c := range server.Journal.Confirms() {
		if c.Decision == "breaking-off" {
			found = true
		}
	}
	if !found {
		t.Fatal("disabling breaking must be recorded as a confirm event")
	}

	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T3"}, "id": {"app.noauth@v1"}, "channel": {"external"},
	})
	if !strings.Contains(body, "requires an explicit auth_ref") {
		t.Fatalf("external effects must require a credential, got %q", body)
	}
	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T3"}, "id": {"app.pending@v1"}, "channel": {"external"},
		"auth_ref": {"did:key:z"}, "effect": {"api_call"},
	})
	if !strings.Contains(body, "Allow once") {
		t.Fatalf("a credentialed external T3 must open the confirm card, got %q", body)
	}
	if _, ok := server.Registry.GetUser("app.pending@v1"); ok {
		t.Fatal("the confirm card must not register anything before a decision")
	}

	coveragePost(t, client, ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T0"}, "id": {"app.editme@v1"}, "abstraction": {"first"},
	})
	status, editPage := getBody(t, ts, "/ui/registry?edit=app.editme@v1")
	if status != http.StatusOK || !strings.Contains(editPage, "new version of app.editme@v1") {
		t.Fatalf("edit query must prefill the registration form, got %d / %q", status, editPage)
	}

	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/emit", url.Values{"id": {"missing@v1"}})
	if !strings.Contains(body, "not found") {
		t.Fatalf("unknown template must be reported, got %q", body)
	}
	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/emit", url.Values{"id": {"tool.fetch@v1"}})
	if !strings.Contains(body, "not a T3 event template") {
		t.Fatalf("a non-T3 manifest must not be emitted, got %q", body)
	}

	coveragePost(t, client, ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T3"}, "id": {"app.local@v1"}, "channel": {"local"},
	})
	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/emit", url.Values{"id": {"app.local@v1"}})
	if !strings.Contains(body, "blocked") || !strings.Contains(body, "no authorization recorded") {
		t.Fatalf("an unauthorized template must be blocked, got %q", body)
	}
	emissions := server.Journal.Emissions()
	if len(emissions) != 1 || emissions[0].Permit || emissions[0].Level != "L4" {
		t.Fatalf("a denied emission must still be recorded, got %+v", emissions)
	}
	resp, body = coveragePost(t, client, ts.URL+"/ui/registry/tombstone", url.Values{"id": {"missing@v1"}})
	if !strings.Contains(body, "not found") {
		t.Fatalf("tombstoning an unknown id must be reported, got %q", body)
	}
}

func TestCoverageRegistryFailurePaths(t *testing.T) {
	t.Run("emission-record-failure", func(t *testing.T) {
		ts, server := testHTTPServer(t)
		client := coverageClient()
		coveragePost(t, client, ts.URL+"/ui/registry/register", url.Values{
			"tier": {"T3"}, "id": {"app.recordfail@v1"}, "channel": {"local"},
		})
		server.Journal.path = t.TempDir()
		_, body := coveragePost(t, client, ts.URL+"/ui/registry/emit", url.Values{"id": {"app.recordfail@v1"}})
		if !strings.Contains(body, "emitted but failed to record") {
			t.Fatalf("a failed journal append must be reported, got %q", body)
		}
	})

	t.Run("persist-failure-is-reported", func(t *testing.T) {
		ts, server := testHTTPServer(t)
		client := coverageClient()
		coveragePost(t, client, ts.URL+"/ui/registry/register", url.Values{
			"tier": {"T0"}, "id": {"app.persistfail@v1"},
		})
		blocker := filepath.Join(t.TempDir(), "blocker")
		if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		server.RegistryPath = filepath.Join(blocker, "registry.json")
		_, body := coveragePost(t, client, ts.URL+"/ui/registry/tombstone", url.Values{"id": {"app.persistfail@v1"}})
		if !strings.Contains(body, "tombstoned but failed to persist") {
			t.Fatalf("a failed persistence must be reported, got %q", body)
		}
		if m, ok := server.Registry.GetUser("app.persistfail@v1"); !ok || !m.Tombstone {
			t.Fatal("the live registry reflects the tombstone even when persistence fails")
		}
	})
}

func TestCoverageDoRegisterBranches(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	cases := []struct {
		name   string
		values url.Values
		want   string
	}{
		{"missing-id", url.Values{"tier": {"T0"}}, "id is required"},
		{"bad-tier", url.Values{"tier": {"T9"}, "id": {"app.x@v1"}}, "tier must be"},
		{"unknown-supersedes", url.Values{"tier": {"T0"}, "supersedes": {"app.missing@v1"}}, "cannot edit"},
		{"pre-collision", url.Values{"tier": {"T0"}, "id": {"tool.fetch@v1"}}, "collides with pre-registry"},
		{"external-without-credential", url.Values{"tier": {"T3"}, "id": {"app.ext@v1"}, "channel": {"external"}}, "requires an explicit auth_ref"},
		{"unknown-parent", url.Values{"tier": {"T0"}, "id": {"app.inherit@v1"}, "inherits_from": {"app.nope@v1"}}, "not found"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			msg, ok, _ := server.doRegister(coverageForm(t, tc.values), "")
			if ok || !strings.Contains(msg, tc.want) {
				t.Fatalf("doRegister must fail with %q, got %q / %v", tc.want, msg, ok)
			}
		})
	}
	msg, ok, id := server.doRegister(coverageForm(t, url.Values{
		"tier": {"T0"}, "id": {"app.dup@v1"},
	}), "")
	if !ok || id != "app.dup@v1" {
		t.Fatalf("first registration must succeed, got %q / %v / %q", msg, ok, id)
	}
	msg, ok, _ = server.doRegister(coverageForm(t, url.Values{
		"tier": {"T0"}, "id": {"app.dup@v1"},
	}), "")
	if ok || !strings.Contains(msg, "already exists") {
		t.Fatalf("a second registration of the same id must fail, got %q / %v", msg, ok)
	}

	msg, ok, _ = server.doRegister(coverageForm(t, url.Values{
		"tier": {"T3"}, "id": {"app.once@v1"}, "channel": {"local"},
	}), "per_emission")
	if !ok {
		t.Fatalf("a local T3 must register: %q", msg)
	}
	once, _ := server.Registry.GetUser("app.once@v1")
	if once.Body.AuthConfirm != "per_emission" || once.ContractVersion != "1.0.0" {
		t.Fatalf("auth decision and default version must be persisted, got %+v", once)
	}

	msg, ok, _ = server.doRegister(coverageForm(t, url.Values{
		"tier": {"T0"}, "id": {"app.version@v3"},
	}), "")
	if !ok {
		t.Fatalf("version seed: %q", msg)
	}
	msg, ok, id = server.doRegister(coverageForm(t, url.Values{
		"supersedes": {"app.version@v3"},
	}), "")
	if !ok || id != "app.version@v4" {
		t.Fatalf("editing must bump the version id, got %q / %v / %q", msg, ok, id)
	}
	bumped, _ := server.Registry.GetUser("app.version@v4")
	if bumped.ContractVersion != "4.0.0" || bumped.Supersedes != "app.version@v3" {
		t.Fatalf("the derived version must match the bumped id, got %+v", bumped)
	}
	old, _ := server.Registry.GetUser("app.version@v3")
	if !old.Tombstone {
		t.Fatal("the superseded version must be tombstoned")
	}

	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	server.RegistryPath = filepath.Join(blocker, "registry.json")
	msg, ok, _ = server.doRegister(coverageForm(t, url.Values{
		"tier": {"T0"}, "id": {"app.nopersist@v1"},
	}), "")
	if ok || !strings.Contains(msg, "committed but failed to persist") {
		t.Fatalf("a failed persistence must be reported, got %q / %v", msg, ok)
	}
}

func TestCoverageValidEditPath(t *testing.T) {
	cases := map[string]bool{
		"a.md":        true,
		"dir/a.md":    true,
		"":            false,
		"/a.md":       false,
		"../a.md":     false,
		"dir/../a.md": false,
		"dir\\a.md":   false,
		"a\x00.md":    false,
	}
	for path, want := range cases {
		if got := validEditPath(path); got != want {
			t.Fatalf("validEditPath(%q)=%v, want %v", path, got, want)
		}
	}
}

func TestCoverageEditHandlerBranches(t *testing.T) {
	ts, server := testHTTPServer(t)
	client := coverageClient()
	for _, path := range []string{
		"/ui/edit/save", "/ui/edit/input", "/ui/edit/undo", "/ui/edit/checkpoint",
	} {
		t.Run("invalid-path "+path, func(t *testing.T) {
			resp, _ := coveragePost(t, client, ts.URL+path, url.Values{"path": {"../a.md"}})
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("invalid path must be rejected, got %d", resp.StatusCode)
			}
		})
	}

	resp, _ := coveragePost(t, client, ts.URL+"/ui/edit/undo", url.Values{"path": {"a.md"}})
	if resp.StatusCode != http.StatusSeeOther || !strings.Contains(resp.Header.Get("Location"), "nochange=1") {
		t.Fatalf("undo with no reversible frame must redirect to nochange, got %d / %q",
			resp.StatusCode, resp.Header.Get("Location"))
	}

	blob := server.Journal.Projected()["a.md"]
	body, err := server.Store.Get(blob)
	if err != nil {
		t.Fatal(err)
	}
	resp, _ = coveragePost(t, client, ts.URL+"/ui/edit/save", url.Values{
		"path": {"a.md"}, "body": {string(body)},
	})
	if resp.StatusCode != http.StatusSeeOther || !strings.Contains(resp.Header.Get("Location"), "nochange=1") {
		t.Fatalf("an unchanged save must not enter the two columns, got %d / %q",
			resp.StatusCode, resp.Header.Get("Location"))
	}

	before := len(server.Journal.Snapshots())
	resp, _ = coveragePost(t, client, ts.URL+"/ui/edit/checkpoint", url.Values{"path": {"a.md"}})
	if resp.StatusCode != http.StatusSeeOther || !strings.Contains(resp.Header.Get("Location"), "checkpointed=1") {
		t.Fatalf("checkpoint must redirect to its flash, got %d / %q",
			resp.StatusCode, resp.Header.Get("Location"))
	}
	if len(server.Journal.Snapshots()) != before+1 {
		t.Fatal("checkpoint must append exactly one trust anchor")
	}

	flashes := map[string]string{
		"saved=1":        "Recorded one minimal instruction.",
		"nochange=1":     "No change",
		"undone=1":       "Undone by replaying one backward delta.",
		"checkpointed=1": "Checkpoint sealed.",
	}
	for query, want := range flashes {
		t.Run(query, func(t *testing.T) {
			status, page := getBody(t, ts, "/edit?"+query)
			if status != http.StatusOK || !strings.Contains(page, want) {
				t.Fatalf("flash %s must be rendered, got %d / %q", query, status, page)
			}
		})
	}
}

func TestCoverageBriefAndUIBranches(t *testing.T) {
	ts, _ := testHTTPServer(t)
	client := coverageClient()
	cases := []struct {
		method, path, contains string
	}{
		{http.MethodGet, "/brief?frame=-5", "<html"},
		{http.MethodGet, "/brief?frame=9999", "<html"},
		{http.MethodGet, "/brief?frame=not-a-number", "<html"},
		{http.MethodGet, "/ui/brief/file?frame=-1", "No such path"},
		{http.MethodGet, "/ui/brief/file?frame=9999", "No such path"},
		{http.MethodGet, "/ui/brief/file", "No such path"},
		{http.MethodGet, "/ui/brief/file?frame=0&path=nope.md", "No such path"},
		{http.MethodGet, "/ui/brief/file?frame=0&path=a.md", "reader-head"},
		{http.MethodGet, "/ui/brief/model", "REASSAY_MODEL_URL"},
		{http.MethodGet, "/ui/step?i=-5", "step"},
		{http.MethodGet, "/ui/step?i=9999", "step"},
		{http.MethodGet, "/ui/brief/compose", "POST only"},
		{http.MethodPost, "/ui/brief/compose", "&lt;b&gt;"},
	}
	for _, tc := range cases {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			var resp *http.Response
			var err error
			if tc.method == http.MethodPost {
				resp, err = client.PostForm(ts.URL+tc.path, url.Values{"message": {"<b>x</b>"}})
			} else {
				resp, err = client.Get(ts.URL + tc.path)
			}
			if err != nil {
				t.Fatal(err)
			}
			raw, err := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != http.StatusOK && tc.method == http.MethodGet && tc.path != "/ui/brief/compose" {
				t.Fatalf("status=%d for %s", resp.StatusCode, tc.path)
			}
			if !strings.Contains(string(raw), tc.contains) {
				t.Fatalf("response must contain %q, got %q", tc.contains, raw)
			}
		})
	}

	empty := &Server{Journal: &Journal{}}
	view := empty.buildBriefView(0)
	if view.FormatVersion != FormatVersion || !strings.Contains(view.ModelLabel, "REASSAY_MODEL_URL") || len(view.Sessions) != 0 {
		t.Fatalf("an empty journal must still render a usable brief view, got %+v", view)
	}
	if got := empty.stepView(3); got.Total != 0 {
		t.Fatalf("an empty journal has no step view, got %+v", got)
	}
}

func TestCoverageRenderSnapshotFileBlobError(t *testing.T) {
	ts, server := testHTTPServer(t)
	id := server.Journal.Snapshots()[0].ID
	blob := server.Journal.Projected()["a.md"]
	if err := os.Remove(server.Store.ObjectPath(blob)); err != nil {
		t.Fatal(err)
	}
	status, payload := getJSON(t, ts.URL+"/v1/snapshots/"+id+"/files/a.md")
	if status != http.StatusInternalServerError || payload["error"] != "blob_error" {
		t.Fatalf("a missing blob must be reported, got %d / %v", status, payload)
	}
	status, page := getBody(t, ts, "/ui/brief/file?frame=0&path=a.md")
	if status != http.StatusOK || !strings.Contains(page, "Cannot read blob") {
		t.Fatalf("the brief reader must report the missing blob, got %d / %q", status, page)
	}
}

func TestCoverageRenderBriefWrongPath(t *testing.T) {
	rec := httptest.NewRecorder()
	(&Server{Journal: &Journal{}}).renderBrief(rec, httptest.NewRequest(http.MethodGet, "/not-brief", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("a non-brief path must 404, got %d", rec.Code)
	}
}

func TestCoverageEditInputBlobError(t *testing.T) {
	ts, server := testHTTPServer(t)
	blob := server.Journal.Projected()["a.md"]
	if err := os.Remove(server.Store.ObjectPath(blob)); err != nil {
		t.Fatal(err)
	}
	resp, _ := coveragePost(t, coverageClient(), ts.URL+"/ui/edit/input", url.Values{
		"path": {"a.md"}, "body": {"x"},
	})
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("a missing blob must fail the edit, got %d", resp.StatusCode)
	}
}

func TestCoverageEditAppendFailure(t *testing.T) {
	ts, server := testHTTPServer(t)
	server.Journal.path = t.TempDir()
	resp, _ := coveragePost(t, coverageClient(), ts.URL+"/ui/edit/save", url.Values{
		"path": {"a.md"}, "body": {"changed"},
	})
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("a failed journal append must fail the edit, got %d", resp.StatusCode)
	}
	before := len(server.Journal.Confirms())
	server.appendConfirm(ConfirmRecord{Decision: "audit"})
	if len(server.Journal.Confirms()) != before {
		t.Fatal("a failed confirm append must not change the in-memory journal")
	}
}
