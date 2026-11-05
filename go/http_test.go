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
	"net/url"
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

// getRaw fetches a non-JSON (HTML fragment) endpoint and returns the body as text.
func getRaw(t *testing.T, url string) (int, string) {
	t.Helper()
	resp, err := http.Get(url)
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

// ---------- Brief (stage 3) ----------

// Brief must render the real session list and read real file content — no
// synthesised evidence, even though it is the "delegate" face.
func TestBriefRendersRealSessionsAndReadsFiles(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, page := getRaw(t, ts.URL+"/brief")
	if status != http.StatusOK {
		t.Fatalf("/brief must be 200, got %d", status)
	}
	if !strings.Contains(page, "Sessions") || !strings.Contains(page, "a.md") {
		t.Fatalf("/brief must list real sessions and files, got a slice of %q", page)
	}

	// The htmx fragment reads a real blob from the seeded frame.
	status, frag := getRaw(t, ts.URL+"/ui/brief/file?frame=0&path=a.md")
	if status != http.StatusOK || !strings.Contains(frag, "alpha line one") {
		t.Fatalf("/ui/brief/file must serve real content, got %d / %q", status, frag)
	}

	// The spec's JSON read endpoint, resolved by snapshot id.
	_, snaps := getJSON(t, ts.URL+"/v1/snapshots")
	rows := snaps["snapshots"].([]any)
	id := rows[0].(map[string]any)["id"].(string)
	status, file := getJSON(t, ts.URL+"/v1/snapshots/"+id+"/files/a.md")
	if status != http.StatusOK {
		t.Fatalf("read endpoint must be 200, got %d", status)
	}
	if file["content"] != "alpha line one\nalpha line two\n" {
		t.Fatalf("read endpoint must return the real blob, got %v", file["content"])
	}

	if after := len(server.Journal.Snapshots()); after != 1 {
		t.Fatalf("reading must not create snapshots: %d", after)
	}
}

// The composer is a documented stub: it returns an honest denial and writes
// nothing to the journal. No second dialect, no fake agent reply.
func TestBriefComposeIsHonestStub(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())

	resp, err := http.PostForm(ts.URL+"/ui/brief/compose", url.Values{"message": {"delegate: summarise a.md"}})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("compose must be 200, got %d", resp.StatusCode)
	}
	if !strings.Contains(string(raw), "not wired") {
		t.Fatalf("compose must say it is not wired, got %q", raw)
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("compose must not write to the journal: %d -> %d", before, after)
	}
}

// A path that does not exist in the frame shows a 404 copy, never a blank pane.
func TestBriefFileMissingPathShows404Copy(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())
	status, frag := getRaw(t, ts.URL+"/ui/brief/file?frame=0&path=missing.md")
	if status != http.StatusOK || !strings.Contains(frag, "404") || !strings.Contains(frag, "No such path") {
		t.Fatalf("missing path must show a 404 copy, got %d / %q", status, frag)
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("a 404 read must not create history: %d -> %d", before, after)
	}
}

// The model picker is a clickable placeholder that is honest about being unwired.
func TestBriefModelPickerIsStub(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getRaw(t, ts.URL+"/ui/brief/model")
	if status != http.StatusOK || !strings.Contains(body, "not wired") {
		t.Fatalf("model picker must be an honest stub, got %d / %q", status, body)
	}
}

// The spec's JSON read endpoint must refuse an unknown frame, not fabricate one.
func TestSnapshotFileRejectsUnknownFrame(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getJSON(t, ts.URL+"/v1/snapshots/deadbeef/files/a.md")
	if status != http.StatusNotFound || body["error"] != "no_such_frame" {
		t.Fatalf("unknown frame must 404 with no_such_frame, got %d / %v", status, body)
	}
}

// The spec's JSON read endpoint must refuse an unknown path within a real frame.
func TestSnapshotFileRejectsUnknownPath(t *testing.T) {
	ts, _ := testHTTPServer(t)
	_, snaps := getJSON(t, ts.URL+"/v1/snapshots")
	id := snaps["snapshots"].([]any)[0].(map[string]any)["id"].(string)
	status, body := getJSON(t, ts.URL+"/v1/snapshots/"+id+"/files/nope.md")
	if status != http.StatusNotFound || body["error"] != "no_such_path" {
		t.Fatalf("unknown path must 404 with no_such_path, got %d / %v", status, body)
	}
}
