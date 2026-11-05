// HTTP black-box contract tests for the Assay face.
//
// These go through the real ServeMux returned by Server.handler(), so they
// validate the wire shape a client actually sees rather than internal calls.
// No process is spawned and no port is reserved: httptest owns the listener.
//
// Pinned here: the health/format/stub surface, the embedded UI, read-only
// replay views, the closed variant table, error codes, and the fact that a
// POST /v1/backtests accepts names only (never executable code).

package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testHTTPServer(t *testing.T) (*httptest.Server, *Server) {
	t.Helper()
	const now = int64(1000)
	server, err := OpenServer(t.TempDir(), "", func() int64 { return now })
	if err != nil {
		t.Fatalf("open server: %v", err)
	}
	ts := httptest.NewServer(server.handler())
	t.Cleanup(ts.Close)
	t.Cleanup(server.Close)
	return ts, server
}

func getJSON(t *testing.T, url string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return decode(t, resp)
}

func postJSON(t *testing.T, url, body string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return decode(t, resp)
}

func decode(t *testing.T, resp *http.Response) (int, map[string]any) {
	t.Helper()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("endpoint must return a JSON object, got %q: %v", raw, err)
	}
	return resp.StatusCode, payload
}

func TestHealthExposesFormatVersionAndDeclaredStubs(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getJSON(t, ts.URL+"/v1/health")
	if status != http.StatusOK {
		t.Fatalf("health must be 200, got %d", status)
	}
	if body["ok"] != true || body["face"] != "assay" {
		t.Fatalf("health must identify the assay face, got %v", body)
	}
	if got, ok := body["format_version"].(float64); !ok || int(got) != FormatVersion {
		t.Fatalf("health must publish the on-disk format version, got %v", body["format_version"])
	}
	if body["has_checkpoint"] != true {
		t.Fatal("a fresh state root must be seeded with a checkpoint")
	}
	stubs, ok := body["stubs"].([]any)
	if !ok || len(stubs) != len(Stubs) {
		t.Fatalf("health must list every declared stub, got %v", body["stubs"])
	}
	for _, raw := range stubs {
		stub, ok := raw.(map[string]any)
		if !ok || stub["status"] != "stub" || stub["why"] == "" {
			t.Fatalf("a stub must say why it is empty: %v", raw)
		}
	}
}

func TestEmbeddedUINeedsNoExternalFiles(t *testing.T) {
	ts, _ := testHTTPServer(t)
	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("the embedded UI must be served, got %d", resp.StatusCode)
	}
	if !strings.Contains(strings.ToLower(string(raw)), "<html") {
		t.Fatalf("the root route must serve the embedded HTML, got %q", raw)
	}
}

func TestVariantsEndpointIsAClosedTable(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getJSON(t, ts.URL+"/v1/variants")
	if status != http.StatusOK {
		t.Fatalf("variants must be 200, got %d", status)
	}
	if body["baseline"] != BaselineVariant {
		t.Fatalf("baseline must be %q, got %v", BaselineVariant, body["baseline"])
	}
	rows, ok := body["variants"].([]any)
	if !ok || len(rows) < 2 {
		t.Fatalf("a closed variant table needs at least two rows, got %v", body["variants"])
	}
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok || row["name"] == "" || row["capability"] != CapabilityRead {
			t.Fatalf("each variant must name one implementation of the same capability: %v", raw)
		}
	}
}

func TestReadOnlyEndpointsDoNotCreateHistory(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())

	for _, path := range []string{"/v1/health", "/v1/snapshots", "/v1/runs", "/v1/variants", "/"} {
		resp, err := http.Get(ts.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s must be a read-only 200, got %d", path, resp.StatusCode)
		}
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("replay views must not add snapshots: %d -> %d", before, after)
	}
}

func TestRunsEndpointShowsThePinnedFactualArm(t *testing.T) {
	ts, _ := testHTTPServer(t)
	_, body := getJSON(t, ts.URL+"/v1/runs")
	runs, ok := body["runs"].([]any)
	if !ok || len(runs) == 0 {
		t.Fatalf("a seeded state must expose its factual run, got %v", body["runs"])
	}
	found := false
	for _, raw := range runs {
		run := raw.(map[string]any)
		if run["arm"] == ArmBaseline {
			found = true
			if run["input_origin"] != OriginPin {
				t.Fatalf("the factual arm must pin its inputs, got %v", run["input_origin"])
			}
		}
	}
	if !found {
		t.Fatal("the factual arm is missing from /v1/runs")
	}
}

func TestBacktestReplayOverHTTP(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := postJSON(t, ts.URL+"/v1/backtests", `{"variant":"read@2","mode":"replay"}`)
	if status != http.StatusOK {
		t.Fatalf("a valid replay must be 200, got %d / %v", status, body)
	}
	if body["reproducibility"] != ReproducibilityVerified {
		t.Fatalf("an unchanged seeded world must be verified, got %v", body["reproducibility"])
	}
	if body["input_origin"] != OriginPin {
		t.Fatalf("replay must declare pinned inputs, got %v", body["input_origin"])
	}
	conclusion, ok := body["conclusion"].(map[string]any)
	if !ok {
		t.Fatal("a verified replay with a swap must produce a conclusion")
	}
	if conclusion["claim"] != ClaimAttribution {
		t.Fatalf("the wire claim must be attribution, got %v", conclusion["claim"])
	}
	if diff, ok := body["diff"].([]any); !ok || len(diff) == 0 {
		t.Fatal("the report must carry an observable diff")
	}
}

func TestBacktestAcceptsNamesOnly(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := postJSON(t, ts.URL+"/v1/backtests", `{"variant":"read@999"}`)
	if status != http.StatusBadRequest || body["error"] != "unknown_variant" {
		t.Fatalf("an off-table variant must be refused by name, got %d / %v", status, body)
	}
	// A field that looks like code must not change anything: the route only
	// ever resolves a name from the closed table.
	status, body = postJSON(t, ts.URL+"/v1/backtests",
		`{"variant":"read@2","mode":"replay","code":"package main; func main(){}"}`)
	if status != http.StatusOK {
		t.Fatalf("extra fields must be ignored, not executed: %d / %v", status, body)
	}
}

func TestBacktestRejectsUnknownMode(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := postJSON(t, ts.URL+"/v1/backtests", `{"variant":"read@2","mode":"magic"}`)
	if status != http.StatusNotImplemented || body["error"] != "not_implemented" {
		t.Fatalf("an unknown mode must be refused with 501, got %d / %v", status, body)
	}
}

func TestBacktestRejectsBadMethodAndBadJSON(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getJSON(t, ts.URL+"/v1/backtests")
	if status != http.StatusMethodNotAllowed || body["error"] != "method_not_allowed" {
		t.Fatalf("GET must be refused, got %d / %v", status, body)
	}
	status, body = postJSON(t, ts.URL+"/v1/backtests", `{not json`)
	if status != http.StatusBadRequest || body["error"] != "bad_json" {
		t.Fatalf("malformed JSON must be refused, got %d / %v", status, body)
	}
}

func TestDeclaredStubsRefuseRatherThanPretend(t *testing.T) {
	if _, err := H5Redact([]byte("api-key")); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("an H5 stub must refuse, not silently return data: %v", err)
	}
}
