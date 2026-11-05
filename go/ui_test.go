// Contract tests for the Go + htmx UI.
//
// The server must return HTML *fragments* for hx-* endpoints (never a whole
// page), embed every asset in the binary, keep the /v1 API intact, and never
// write history on a read-only view.

package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func getBody(t *testing.T, ts *httptest.Server, path string) (int, string) {
	t.Helper()
	resp, err := http.Get(ts.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(raw)
}

func postForm(t *testing.T, ts *httptest.Server, path string, values url.Values) (int, string) {
	t.Helper()
	resp, err := http.PostForm(ts.URL+path, values)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(raw)
}

func TestAssayPageIsHtmxDrivenAndHasThreeFaces(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getBody(t, ts, "/")
	if status != http.StatusOK {
		t.Fatalf("assay must be 200, got %d", status)
	}
	for _, want := range []string{
		"<html", "/static/htmx.min.js", "hx-boost=\"true\"",
		"hx-post=\"/ui/backtests\"", "hx-target=\"#report\"",
		"href=\"/\"", "href=\"/edit\"", "href=\"/brief\"",
		"Declared stubs",
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("assay page is missing %q", want)
		}
	}
}

func TestStaticAssetsAreEmbeddedInTheBinary(t *testing.T) {
	ts, _ := testHTTPServer(t)
	cases := []struct {
		path string
		want string
	}{
		{"/static/htmx.min.js", "htmx"},
		{"/static/style.css", "--surface-0"},
	}
	for _, tc := range cases {
		status, body := getBody(t, ts, tc.path)
		if status != http.StatusOK || !strings.Contains(body, tc.want) {
			t.Fatalf("%s must be served from the embedded FS, got %d / %q", tc.path, status, body[:min(len(body), 80)])
		}
	}
}

// The UI is a port of the accepted design package
// (docs/design/assets/tokens/tokens.json, light-first, deep-teal signal).
// This test exists because a previous rewrite silently replaced it with an
// ad-hoc GitHub-dark palette. Visual tokens are a contract, not a preference.
func TestUIHonoursDesignSystem(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, css := getBody(t, ts, "/static/style.css")
	if status != http.StatusOK {
		t.Fatalf("stylesheet must be served, got %d", status)
	}
	for _, want := range []string{
		"color-scheme: light",
		"--surface-0: #fafaf8",
		"--signal: #0e6b5c",
		"--font-mono",
		"prefers-reduced-motion",
	} {
		if !strings.Contains(css, want) {
			t.Fatalf("stylesheet lost design token %q", want)
		}
	}
	for _, banned := range []string{"#0d1117", "#58a6ff", "#161b22"} {
		if strings.Contains(css, banned) {
			t.Fatalf("stylesheet reintroduced the ad-hoc dark palette: %q", banned)
		}
	}
	for _, path := range []string{"/", "/edit", "/brief"} {
		status, body := getBody(t, ts, path)
		if status != http.StatusOK || !strings.Contains(body, "/static/style.css") {
			t.Fatalf("%s must use the shared design system, got %d", path, status)
		}
	}
}

func TestEditAndBriefAreDeclaredPlaceholders(t *testing.T) {
	ts, _ := testHTTPServer(t)
	for path, want := range map[string]string{
		"/edit":  "Edit — stage 2",
		"/brief": "Brief — stage 3",
	} {
		status, body := getBody(t, ts, path)
		if status != http.StatusOK || !strings.Contains(body, want) {
			t.Fatalf("%s must be a declared placeholder, got %d", path, status)
		}
		if !strings.Contains(body, "/static/htmx.min.js") {
			t.Fatalf("%s must use the same Go + htmx stack", path)
		}
	}
}

func TestHtmxBacktestReturnsAFragment(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := postForm(t, ts, "/ui/backtests", url.Values{
		"variant": {"read@2"},
		"mode":    {"replay"},
	})
	if status != http.StatusOK {
		t.Fatalf("a valid paired test must be 200, got %d / %q", status, body)
	}
	if strings.Contains(strings.ToLower(body), "<html") {
		t.Fatal("hx-post must swap a fragment, not a whole page")
	}
	for _, want := range []string{"Report", ReproducibilityVerified, ClaimAttribution, "baseline"} {
		if !strings.Contains(body, want) {
			t.Fatalf("fragment is missing %q: %q", want, body)
		}
	}
}

func TestHtmxBacktestShowsRefusalAsAFragment(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := postForm(t, ts, "/ui/backtests", url.Values{
		"variant": {"read@999"},
		"mode":    {"replay"},
	})
	if status != http.StatusOK {
		t.Fatalf("the UI must render the refusal, got %d", status)
	}
	if !strings.Contains(body, "class=\"error\"") || !strings.Contains(body, "Nothing was concluded") {
		t.Fatalf("a refusal must be visible in the fragment, got %q", body)
	}
	if strings.Contains(strings.ToLower(body), "<html") {
		t.Fatal("even an error response must stay a fragment")
	}
}

func TestHtmxStateFragmentIsReadOnly(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())
	status, body := getBody(t, ts, "/ui/state")
	if status != http.StatusOK {
		t.Fatalf("state fragment must be 200, got %d", status)
	}
	if strings.Contains(strings.ToLower(body), "<html") {
		t.Fatal("hx-get must swap a fragment, not a whole page")
	}
	for _, want := range []string{"Snapshot chain", "Runs", `hx-get="/ui/state"`, `hx-target="#state"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("state fragment is missing %q", want)
		}
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("refreshing state must not create snapshots: %d -> %d", before, after)
	}
}

func TestUIGetViewsDoNotWriteHistory(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())
	for _, path := range []string{"/", "/edit", "/brief", "/ui/state", "/v1/health"} {
		status, _ := getBody(t, ts, path)
		if status != http.StatusOK {
			t.Fatalf("GET %s must be a read-only 200, got %d", path, status)
		}
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("GET views must not add snapshots: %d -> %d", before, after)
	}
}

func TestKernelAPIIsNotShadowedByTheUI(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getJSON(t, ts.URL+"/v1/health")
	if status != http.StatusOK || body["face"] != "assay" {
		t.Fatalf("the catch-all UI route must not shadow /v1, got %d / %v", status, body)
	}
}
