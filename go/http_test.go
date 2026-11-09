package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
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
	// The table is closed but not single-capability: it names one implementation
	// per (name, capability) pair, and every row must belong to a known group.
	groups := map[string]int{}
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok || row["name"] == "" {
			t.Fatalf("each variant must name one implementation: %v", raw)
		}
		capability, ok := row["capability"].(string)
		if !ok || (capability != CapabilityRead && capability != CapabilityWrite) {
			t.Fatalf("each variant must declare a known capability: %v", raw)
		}
		groups[capability]++
	}
	if groups[CapabilityRead] < 2 {
		t.Fatalf("the read capability needs at least two versions to swap, got %v", groups)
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
	status, body := postJSON(t, ts.URL+"/v1/backtests", `{"variant":"read@v2","mode":"replay"}`)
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

	status, body = postJSON(t, ts.URL+"/v1/backtests",
		`{"variant":"read@v2","mode":"replay","code":"package main; func main(){}"}`)
	if status != http.StatusOK {
		t.Fatalf("extra fields must be ignored, not executed: %d / %v", status, body)
	}
}

func TestBacktestRejectsUnknownMode(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := postJSON(t, ts.URL+"/v1/backtests", `{"variant":"read@v2","mode":"magic"}`)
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

func TestBriefRendersRealSessionsAndReadsFiles(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, page := getRaw(t, ts.URL+"/brief")
	if status != http.StatusOK {
		t.Fatalf("/brief must be 200, got %d", status)
	}
	if !strings.Contains(page, "Sessions") || !strings.Contains(page, "a.md") {
		t.Fatalf("/brief must list real sessions and files, got a slice of %q", page)
	}

	status, frag := getRaw(t, ts.URL+"/ui/brief/file?frame=0&path=a.md")
	if status != http.StatusOK || !strings.Contains(frag, "alpha line one") {
		t.Fatalf("/ui/brief/file must serve real content, got %d / %q", status, frag)
	}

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

func TestBriefComposeIsHonestWithoutModelOrScript(t *testing.T) {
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
	blob := string(raw)
	if !strings.Contains(blob, "REASSAY_MODEL_URL") && !strings.Contains(blob, "scripted") {
		t.Fatalf("compose must explain how to run the agent, got %q", blob)
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("non-instruction compose must not write history: %d -> %d", before, after)
	}
}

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

func TestBriefModelPickerNamesScriptedOrNetwork(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getRaw(t, ts.URL+"/ui/brief/model")
	if status != http.StatusOK || !strings.Contains(body, "REASSAY_MODEL_URL") {
		t.Fatalf("model picker must name the Network config, got %d / %q", status, body)
	}
}

func TestSnapshotFileRejectsUnknownFrame(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getJSON(t, ts.URL+"/v1/snapshots/deadbeef/files/a.md")
	if status != http.StatusNotFound || body["error"] != "no_such_frame" {
		t.Fatalf("unknown frame must 404 with no_such_frame, got %d / %v", status, body)
	}
}

func TestSnapshotFileRejectsUnknownPath(t *testing.T) {
	ts, _ := testHTTPServer(t)
	_, snaps := getJSON(t, ts.URL+"/v1/snapshots")
	id := snaps["snapshots"].([]any)[0].(map[string]any)["id"].(string)
	status, body := getJSON(t, ts.URL+"/v1/snapshots/"+id+"/files/nope.md")
	if status != http.StatusNotFound || body["error"] != "no_such_path" {
		t.Fatalf("unknown path must 404 with no_such_path, got %d / %v", status, body)
	}
}

func TestRegistryBreakingRequiresVerbatimCommitment(t *testing.T) {
	ts, server := testHTTPServer(t)

	resp, _ := http.PostForm(ts.URL+"/ui/registry/breaking", url.Values{"commitment": {"no match"}})
	resp.Body.Close()
	if server.Breaking.Load() {
		t.Fatal("breaking must not enable on a mismatched phrase")
	}

	resp, _ = http.PostForm(ts.URL+"/ui/registry/breaking", url.Values{"commitment": {breakingCommitment}})
	resp.Body.Close()
	if !server.Breaking.Load() {
		t.Fatal("breaking must enable after the verbatim commitment")
	}

	found := false
	for _, c := range server.Journal.Confirms() {
		if c.Decision == "breaking" {
			found = true
		}
	}
	if !found {
		t.Fatal("enabling breaking must record a high-severity audit confirm event")
	}
}

func TestRegistryEmitRecordsJournalEvent(t *testing.T) {
	ts, server := testHTTPServer(t)

	resp, _ := http.PostForm(ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T3"}, "id": {"app.notify@v1"}, "version": {"1.0.0"},
		"channel": {"external"}, "effect": {"api_call"}, "target": {"model.call@v1"},
		"auth_ref": {"did:key:zUserA"},
	})
	resp.Body.Close()

	resp, _ = http.PostForm(ts.URL+"/ui/registry/confirm", url.Values{
		"tier": {"T3"}, "id": {"app.notify@v1"}, "version": {"1.0.0"},
		"channel": {"external"}, "effect": {"api_call"}, "target": {"model.call@v1"},
		"auth_ref": {"did:key:zUserA"}, "decision": {"authorize"},
	})
	resp.Body.Close()

	preauth := false
	for _, c := range server.Journal.Confirms() {
		if c.Decision == "preauthorized" && c.Template == "app.notify@v1" {
			preauth = true
		}
	}
	if !preauth {
		t.Fatal("authorizing a T3 must record a preauthorized confirm event")
	}

	resp, _ = http.PostForm(ts.URL+"/ui/registry/emit", url.Values{"id": {"app.notify@v1"}})
	resp.Body.Close()

	emissions := server.Journal.Emissions()
	if len(emissions) != 1 {
		t.Fatalf("exactly one emission event must be recorded, got %d", len(emissions))
	}
	e := emissions[0]
	if e.Template != "app.notify@v1" || !e.Permit || e.Level != "L2" {
		t.Fatalf("emission event must capture the L2 permitted decision, got %+v", e)
	}
}

func TestRegistryFilterQuery(t *testing.T) {
	ts, _ := testHTTPServer(t)

	resp, _ := http.PostForm(ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T0"}, "id": {"app.alpha@v1"}, "version": {"1.0.0"},
		"abstraction": {"fetch news"},
	})
	resp.Body.Close()
	resp, _ = http.PostForm(ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T1"}, "id": {"app.beta@v1"}, "version": {"1.0.0"},
		"abstraction": {"summarise"},
	})
	resp.Body.Close()

	_, all := getRaw(t, ts.URL+"/ui/registry")
	if !strings.Contains(all, "app.alpha@v1") || !strings.Contains(all, "app.beta@v1") {
		t.Fatal("unfiltered view must list both user entries")
	}

	_, filtered := getRaw(t, ts.URL+"/ui/registry?q=news")
	if !strings.Contains(filtered, "app.alpha@v1") {
		t.Fatal("filter q=news must keep app.alpha@v1")
	}
	if strings.Contains(filtered, "app.beta@v1") {
		t.Fatal("filter q=news must drop app.beta@v1")
	}

	_, onlyUser := getRaw(t, ts.URL+"/ui/registry?store=user")
	if strings.Contains(onlyUser, "dsh.atomic.read@v1") {
		t.Fatal("filter store=user must drop pre entries")
	}
}

func TestRegistryTombstonePersists(t *testing.T) {
	ts, server := testHTTPServer(t)

	resp, _ := http.PostForm(ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T0"}, "id": {"app.del@v1"}, "version": {"1.0.0"},
	})
	resp.Body.Close()

	resp, _ = http.PostForm(ts.URL+"/ui/registry/tombstone", url.Values{"id": {"app.del@v1"}})
	resp.Body.Close()

	m, ok := server.Registry.GetUser("app.del@v1")
	if !ok || !m.Tombstone {
		t.Fatal("tombstoned entry must remain flagged in registry")
	}
	found := false
	for _, c := range server.Journal.Confirms() {
		if c.Decision == "tombstone" && c.Template == "app.del@v1" {
			found = true
		}
	}
	if !found {
		t.Fatal("tombstoning must record a confirm event")
	}

	raw, err := os.ReadFile(server.RegistryPath)
	if err != nil {
		t.Fatal(err)
	}
	var list []Manifest
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	persisted := false
	for _, x := range list {
		if x.ID == "app.del@v1" && x.Tombstone {
			persisted = true
		}
	}
	if !persisted {
		t.Fatal("tombstone flag must survive to registry.json (not erased)")
	}
}

func TestRegistryEditNewVersion(t *testing.T) {
	ts, server := testHTTPServer(t)

	resp, _ := http.PostForm(ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T0"}, "id": {"app.edit@v1"}, "version": {"1.0.0"},
		"abstraction": {"original"},
	})
	resp.Body.Close()

	resp, _ = http.PostForm(ts.URL+"/ui/registry/register", url.Values{
		"tier": {"T0"}, "supersedes": {"app.edit@v1"}, "abstraction": {"revised"},
	})
	resp.Body.Close()

	if _, ok := server.Registry.GetUser("app.edit@v2"); !ok {
		t.Fatal("edit must create a new version app.edit@v2")
	}
	old, ok := server.Registry.GetUser("app.edit@v1")
	if !ok || !old.Tombstone {
		t.Fatal("old version must be tombstoned (not erased)")
	}
	if newM, ok := server.Registry.GetUser("app.edit@v2"); !ok || newM.Supersedes != "app.edit@v1" || newM.Body.Abstraction != "revised" {
		t.Fatal("new version must carry supersedes + edited fields")
	}

	raw, err := os.ReadFile(server.RegistryPath)
	if err != nil {
		t.Fatal(err)
	}
	var list []Manifest
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("registry.json must keep both versions, got %d", len(list))
	}
}

func TestRegistryEditT3ExternalThroughConfirm(t *testing.T) {
	ts, server := testHTTPServer(t)

	base := url.Values{
		"tier": {"T3"}, "id": {"app.notify@v1"}, "version": {"1.0.0"},
		"channel": {"external"}, "effect": {"api_call"}, "target": {"model.call@v1"},
		"auth_ref": {"did:key:zUserA"},
	}
	resp, _ := http.PostForm(ts.URL+"/ui/registry/register", base)
	resp.Body.Close()
	confirm := cloneValues(base)
	confirm.Set("decision", "authorize")
	resp, _ = http.PostForm(ts.URL+"/ui/registry/confirm", confirm)
	resp.Body.Close()

	if _, ok := server.Registry.GetUser("app.notify@v1"); !ok {
		t.Fatal("initial T3 registration failed")
	}

	edit := url.Values{
		"tier": {"T3"}, "id": {"app.notify@v1"}, "version": {"1.0.0"},
		"supersedes": {"app.notify@v1"}, "abstraction": {"revised notify"},
		"channel": {"external"}, "effect": {"api_call"}, "target": {"model.call@v1"},
		"auth_ref": {"did:key:zUserA"},
	}
	resp, _ = http.PostForm(ts.URL+"/ui/registry/register", edit)
	resp.Body.Close()

	editConfirm := cloneValues(edit)
	editConfirm.Set("decision", "authorize")
	resp, _ = http.PostForm(ts.URL+"/ui/registry/confirm", editConfirm)
	resp.Body.Close()

	if _, ok := server.Registry.GetUser("app.notify@v2"); !ok {
		t.Fatal("editing a T3 external through the confirm card must create v2")
	}
	if old, ok := server.Registry.GetUser("app.notify@v1"); !ok || !old.Tombstone {
		t.Fatal("old v1 must be tombstoned")
	}
	newM, _ := server.Registry.GetUser("app.notify@v2")
	if newM.Supersedes != "app.notify@v1" || newM.Body.Abstraction != "revised notify" {
		t.Fatalf("edit fields must survive the confirm card, got %+v", newM)
	}
	audit := false
	for _, c := range server.Journal.Confirms() {
		if c.Decision == "preauthorized" && c.Template == "app.notify@v2" {
			audit = true
		}
	}
	if !audit {
		t.Fatal("confirm audit must reference the effective new id, not the superseded one")
	}
}

func cloneValues(v url.Values) url.Values {
	out := url.Values{}
	for k, vals := range v {
		out[k] = append([]string(nil), vals...)
	}
	return out
}

func TestConcurrentRegistryRegistrationsPersist(t *testing.T) {
	ts, server := testHTTPServer(t)
	const n = 24
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			resp, err := http.PostForm(ts.URL+"/ui/registry/register", url.Values{
				"tier":        {"T0"},
				"id":          {fmt.Sprintf("app.par%d@v1", i)},
				"abstraction": {"concurrent"},
			})
			if err != nil {
				t.Errorf("register %d: %v", i, err)
				return
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusOK {
				t.Errorf("register %d: status %d", i, resp.StatusCode)
			}
		}(i)
	}
	wg.Wait()

	raw, err := os.ReadFile(server.RegistryPath)
	if err != nil {
		t.Fatal(err)
	}
	var list []Manifest
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("registry.json corrupted by concurrent saves: %v", err)
	}
	if len(list) != n {
		t.Fatalf("concurrent saves lost entries: got %d, want %d", len(list), n)
	}
	ids := make([]string, len(list))
	for i, m := range list {
		ids[i] = m.ID
		if _, ok := server.Registry.GetUser(m.ID); !ok {
			t.Fatalf("persisted id %s is missing from the live snapshot", m.ID)
		}
	}
	if !sort.StringsAreSorted(ids) {
		t.Fatalf("registry.json must have a stable id order, got %v", ids)
	}
}

func postFormWith(t *testing.T, target string, form url.Values, headers map[string]string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, target, strings.NewReader(form.Encode()))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestConfirmPathCannotRegisterExternalWithoutCredential(t *testing.T) {
	for _, channel := range []string{"external", "EXTERNAL", " External ", "eXtErNaL"} {
		t.Run(channel, func(t *testing.T) {
			ts, server := testHTTPServer(t)
			resp := postFormWith(t, ts.URL+"/ui/registry/confirm", url.Values{
				"tier":     {"T3"},
				"id":       {"app.bypass@v1"},
				"channel":  {channel},
				"effect":   {"api_call"},
				"target":   {"model.call@v1"},
				"decision": {"authorize"},
				"auth_ref": {""},
			}, nil)
			defer resp.Body.Close()
			if _, ok := server.Registry.GetUser("app.bypass@v1"); ok {
				t.Fatalf("confirm path registered an external T3 (%q) with no auth_ref", channel)
			}
		})
	}
}

func TestConfirmPathWithCredentialRegisters(t *testing.T) {
	ts, server := testHTTPServer(t)
	resp := postFormWith(t, ts.URL+"/ui/registry/confirm", url.Values{
		"tier":     {"T3"},
		"id":       {"app.credentialed@v1"},
		"channel":  {"external"},
		"effect":   {"api_call"},
		"target":   {"model.call@v1"},
		"decision": {"authorize"},
		"auth_ref": {"did:key:zUserA"},
	}, nil)
	defer resp.Body.Close()
	if _, ok := server.Registry.GetUser("app.credentialed@v1"); !ok {
		t.Fatal("a credentialed external T3 must still register through the confirm card")
	}
}

func TestCrossOriginPostIsRejected(t *testing.T) {
	ts, server := testHTTPServer(t)
	resp := postFormWith(t, ts.URL+"/ui/registry/breaking",
		url.Values{"commitment": {breakingCommitment}},
		map[string]string{"Origin": "https://evil.example"})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin state-changing POST must be rejected, got %d", resp.StatusCode)
	}
	if server.Breaking.Load() {
		t.Fatal("cross-origin POST must not enable breaking")
	}
}

func TestSameOriginPostIsAllowed(t *testing.T) {
	ts, server := testHTTPServer(t)
	resp := postFormWith(t, ts.URL+"/ui/registry/breaking",
		url.Values{"commitment": {breakingCommitment}},
		map[string]string{"Origin": ts.URL})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("same-origin POST must be allowed, got %d", resp.StatusCode)
	}
	if !server.Breaking.Load() {
		t.Fatal("same-origin POST must still enable breaking")
	}
}

func TestOversizedFormIsRejected(t *testing.T) {
	ts, _ := testHTTPServer(t)
	resp := postFormWith(t, ts.URL+"/ui/brief/compose",
		url.Values{"message": {strings.Repeat("x", maxRequestBody+1)}}, nil)
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		t.Fatal("an oversized form must be rejected before parsing")
	}
}
