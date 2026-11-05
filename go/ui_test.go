// Contract tests for the Go + htmx UI.
//
// The server must return HTML *fragments* for hx-* endpoints (never a whole
// page), embed every asset in the binary, keep the /v1 API intact, and never
// write history on a read-only view.

package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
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
		"id=\"step\"", "Step replay", "/ui/step",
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

// Stage 2 turned Edit into a working face. Brief is still a declared
// Both Edit and Brief are now working minimal faces. Brief reads real journal
// data (sessions/files) and labels its lack of an agent backend honestly.
func TestEditAndBriefAreWorkingFaces(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, edit := getBody(t, ts, "/edit")
	if status != http.StatusOK {
		t.Fatalf("edit must be 200, got %d", status)
	}
	for _, want := range []string{
		`name="body"`, `/ui/edit/input`, `hx-trigger="input changed delay:400ms"`,
		"Instruction trace", "/ui/edit/undo", "/ui/edit/checkpoint",
		"Checkpoint chain", "/static/htmx.min.js",
	} {
		if !strings.Contains(edit, want) {
			t.Fatalf("edit face is missing %q", want)
		}
	}
	status, brief := getBody(t, ts, "/brief")
	if status != http.StatusOK || !strings.Contains(brief, "Sessions") {
		t.Fatalf("brief must render real sessions, got %d", status)
	}
	for _, want := range []string{"Reader", "/ui/brief/file", "not wired", "/static/htmx.min.js"} {
		if !strings.Contains(brief, want) {
			t.Fatalf("brief face is missing %q", want)
		}
	}
}

func postFormNoRedirect(t *testing.T, ts *httptest.Server, path string, values url.Values) (int, string) {
	t.Helper()
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.PostForm(ts.URL+path, values)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	return resp.StatusCode, resp.Header.Get("Location")
}

// One save = exactly one snapshot, with the gesture compiled into instruction
// text and the parent line left untouched. This is the stage-2 completion rule.
func TestEditSaveAppendsExactlyOneSnapshot(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := server.Journal.Snapshots()
	wantBody := "alpha line one\nalpha line two\nEDITED\n"
	status, location := postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
		"path": {"a.md"}, "body": {wantBody},
	})
	if status != http.StatusSeeOther || !strings.Contains(location, "saved=1") {
		t.Fatalf("save must redirect to the rebuilt page, got %d %q", status, location)
	}
	after := server.Journal.Snapshots()
	if len(after) != len(before)+1 {
		t.Fatalf("one save must append one frame: %d -> %d", len(before), len(after))
	}
	if after[0].ID != before[0].ID {
		t.Fatal("the parent line must not be rewritten")
	}
	last := after[len(after)-1]
	if last.Parent != before[len(before)-1].ID {
		t.Fatal("the new frame must point at the previous head")
	}
	if last.Origin != "edit" || last.Instruction == "" {
		t.Fatalf("the gesture must be recorded as instruction text, got %+v", last)
	}
	seedBody, err := server.Store.Get(before[0].Files["a.md"])
	if err != nil {
		t.Fatal(err)
	}
	wantInstruction := EditInstruction("a.md", minimalEdit(string(seedBody), wantBody))
	if last.Instruction != wantInstruction {
		t.Fatalf("instruction must be the minimal edit, got %q want %q", last.Instruction, wantInstruction)
	}
	if len(last.Forward) != 1 || last.Forward[0].Path != "a.md" {
		t.Fatalf("a save must record exactly one forward delta, got %+v", last.Forward)
	}
	stored, err := server.Store.Get(last.Forward[0].After)
	if err != nil || string(stored) != wantBody {
		t.Fatalf("the edited bytes must be readable from the object store: %v / %q", err, stored)
	}
}

func TestEditSaveFeedsTheReplayTimeline(t *testing.T) {
	ts, server := testHTTPServer(t)
	postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
		"path": {"a.md"}, "body": {"a different body\n"},
	})
	total := len(server.Journal.Snapshots())
	if total < 2 {
		t.Fatalf("expected a two-frame chain, got %d", total)
	}
	_, fragment := getBody(t, ts, fmt.Sprintf("/ui/step?i=%d", total-1))
	for _, want := range []string{"a.md", "changed", "Changed paths"} {
		if !strings.Contains(fragment, want) {
			t.Fatalf("the new frame must show its real diff, missing %q", want)
		}
	}
}

// Editing appends frames with no factual arm. The paired test must stay on
// the baseline frame that does have one, and report the world change through
// F8 rather than collapsing into "missing pinned input".
func TestPairedTestSurvivesEditFrames(t *testing.T) {
	ts, server := testHTTPServer(t)
	postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
		"path": {"a.md"}, "body": {"edited bytes\n"},
	})
	if len(server.Journal.Snapshots()) < 2 {
		t.Fatal("expected an extra frame after saving")
	}
	status, body := postForm(t, ts, "/ui/backtests", url.Values{
		"variant": {"read@2"}, "mode": {"replay"},
	})
	if status != http.StatusOK || strings.Contains(body, "missing_pinned_input") {
		t.Fatalf("paired test must still run after editing, got %d / %q", status, body[:min(len(body), 200)])
	}
	if !strings.Contains(body, "Report") ||
		!(strings.Contains(body, ReproducibilityVerified) || strings.Contains(body, ReproducibilityDiverged)) {
		t.Fatalf("the report must state a reproducibility state, got %q", body[:min(len(body), 300)])
	}
}

func TestFixturePanelsAreFilledAndLabelled(t *testing.T) {
	ts, _ := testHTTPServer(t)
	_, assay := getBody(t, ts, "/")
	for _, want := range []string{
		"FIXTURES ON", "Task set", "Dimensions", "Policy",
		"T-104", "read@1 / read@2 / read@3", "understand, not select",
		FixtureNotice,
	} {
		if !strings.Contains(assay, want) {
			t.Fatalf("assay fixture panel is missing %q", want)
		}
	}
	_, state := getBody(t, ts, "/ui/state")
	for _, want := range []string{"Eval", "Approvals", "paired runs", "A-21", FixtureNotice} {
		if !strings.Contains(state, want) {
			t.Fatalf("state fixture panel is missing %q", want)
		}
	}
}

// The whole point of the boundary: synthetic planning data may fill the UI,
// but no fabricated value may ever reach the append-only journal.
func TestFixturesNeverEnterTheJournal(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())
	for _, path := range []string{"/", "/ui/state", "/ui/step?i=0", "/edit"} {
		status, _ := getBody(t, ts, path)
		if status != http.StatusOK {
			t.Fatalf("GET %s must be 200, got %d", path, status)
		}
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("rendering fixtures must not append snapshots: %d -> %d", before, after)
	}
	raw, err := os.ReadFile(server.Journal.Path())
	if err != nil {
		t.Fatal(err)
	}
	for _, banned := range []string{"T-104", "paired runs", "synthetic", "A-21"} {
		if strings.Contains(string(raw), banned) {
			t.Fatalf("fabricated value %q leaked into journal.jsonl", banned)
		}
	}
}

func TestFixturesCanBeSwitchedOff(t *testing.T) {
	t.Setenv("REASSAY_FIXTURES", "off")
	ts, _ := testHTTPServer(t)
	_, assay := getBody(t, ts, "/")
	if strings.Contains(assay, "T-104") || strings.Contains(assay, "FIXTURES ON") {
		t.Fatal("REASSAY_FIXTURES=off must remove every synthetic value")
	}
	for _, want := range []string{"No task set yet", "No dimensions yet", "stage 2"} {
		if !strings.Contains(assay, want) {
			t.Fatalf("the honest empty state must come back, missing %q", want)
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

// Step replay is a read-only projection: every frame is an htmx fragment and
// scrubbing must never append a snapshot, whatever the caller sends.
func TestStepReplayReturnsAReadOnlyFragment(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())
	for _, query := range []string{"", "?i=0", "?i=-5", "?i=9999", "?i=abc"} {
		status, body := getBody(t, ts, "/ui/step"+query)
		if status != http.StatusOK {
			t.Fatalf("/ui/step%s must be 200, got %d", query, status)
		}
		if strings.Contains(strings.ToLower(body), "<html") {
			t.Fatalf("/ui/step%s must swap a fragment, not a whole page", query)
		}
		for _, want := range []string{
			"Step replay", "Changed paths", "Evidence", `hx-get="/ui/step`,
			`hx-target="#step"`, "class=\"strip\"",
		} {
			if !strings.Contains(body, want) {
				t.Fatalf("/ui/step%s is missing %q", query, want)
			}
		}
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("scrubbing must not write history: %d -> %d", before, after)
	}
}

func TestStepReplayClampsOutOfRange(t *testing.T) {
	ts, server := testHTTPServer(t)
	total := len(server.Journal.Snapshots())
	if total == 0 {
		t.Fatal("a seeded server must have at least one frame")
	}
	last := total - 1
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"?i=-5", 0}, {"?i=0", 0}, {"?i=9999", last}, {"?i=abc", last},
	} {
		_, body := getBody(t, ts, "/ui/step"+tc.query)
		want := fmt.Sprintf("STEP %d / %d", tc.want, last)
		if !strings.Contains(body, want) {
			t.Errorf("/ui/step%s must clamp to %q, got %q", tc.query, want, body[:min(len(body), 200)])
		}
	}
}

// The replay timeline reads the delta recorded at write time. It must not
// compare two full file tables — that is exactly what the two columns replace.
func TestFrameChangesComeFromRecordedDeltas(t *testing.T) {
	frame := SnapshotRecord{
		Origin: "edit",
		Forward: []Change{
			{Path: "edited", Before: "b", After: "B"},
			{Path: "gone", Before: "c", After: ""},
			{Path: "new", Before: "", After: "d"},
		},
	}
	want := []pathChange{
		{"edited", "changed", ShortID("B")},
		{"gone", "removed", ShortID("c")},
		{"new", "added", ShortID("d")},
	}
	if got := frameChanges(frame); !reflect.DeepEqual(got, want) {
		t.Fatalf("changes must come from the recorded forward column\ngot  %+v\nwant %+v", got, want)
	}
	anchor := SnapshotRecord{Files: map[string]string{"a.md": "x", "b.md": "y"}}
	if got := frameChanges(anchor); len(got) != 2 || got[0].Kind != "added" {
		t.Fatalf("an anchor frame is the initial set of additions, got %+v", got)
	}
}
