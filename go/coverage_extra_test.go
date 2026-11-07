package main

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func submitForm(client *http.Client, target string, vals url.Values) (int, string) {
	resp, err := client.PostForm(target, vals)
	if err != nil {
		return 0, ""
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body)
}

func TestCoverageStoreIndexMalformedKinds(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		line string
	}{
		{"snapshot", `{"v":2,"kind":"snapshot","files":"not-a-map"}`},
		{"run", `{"v":2,"kind":"run","samples":"x"}`},
		{"grant", `{"v":2,"kind":"grant","capability":1}`},
		{"conclusion", `{"v":2,"kind":"conclusion","conclusion":"x"}`},
		{"confirm", `{"v":2,"kind":"confirm","template":1}`},
		{"emission", `{"v":2,"kind":"emission","template":1}`},
		{"unknown", `{"v":2,"kind":"bogus"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(dir, "journal-"+c.name+".jsonl")
			if err := os.WriteFile(p, []byte(c.line+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := OpenJournal(p); err == nil {
				t.Fatalf("%s: a malformed journal line must be rejected", c.name)
			}
		})
	}
}

func TestCoverageWorldErrors(t *testing.T) {
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := OpenWorld(store, filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("a missing world dir must error")
	}
	file := filepath.Join(t.TempDir(), "afile")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenWorld(store, file); err == nil {
		t.Fatal("a plain file passed as world dir must error")
	}
	bad := &World{Store: store, Imp: &ImportSource{Store: store, Dir: filepath.Join(t.TempDir(), "missing")}}
	if _, err := bad.Read(); err == nil {
		t.Fatal("Read on a missing import dir must error")
	}
	if _, err := (&World{Store: store, Files: map[string]string{}}).Read(); !errors.Is(err, ErrNoImport) {
		t.Fatalf("Read without a mounted dir must report no_import_source, got %v", err)
	}
}

func TestCoverageEditBranches(t *testing.T) {
	s := &Server{Journal: &Journal{}, Registry: seedPreRegistry()}
	files, path := editFiles(map[string]string{"a.md": "x"}, "missing.md")
	if path != "a.md" {
		t.Fatalf("editFiles must fall back to the first file, got %q", path)
	}
	_ = files
	if v := s.editView("x"); v.Error != "no checkpoint yet" {
		t.Fatalf("empty server editView must report no checkpoint, got %q", v.Error)
	}
	if err := s.applyEdit(&editCmd{op: "bogus"}); err == nil {
		t.Fatal("an unknown edit op must error")
	}
}

func TestCoverageEditUndoCheckpointBranches(t *testing.T) {
	s, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ts := httptest.NewServer(s.handler())
	defer ts.Close()
	client := ts.Client()
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		return http.ErrUseLastResponse
	}

	if code, _ := submitForm(client, ts.URL+"/ui/edit/undo", url.Values{"path": {"../x"}}); code != http.StatusBadRequest {
		t.Fatalf("undo with an invalid path must 400, got %d", code)
	}
	resp, _ := client.PostForm(ts.URL+"/ui/edit/undo", url.Values{"path": {"a.md"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("undo with nothing to undo must redirect, got %d", resp.StatusCode)
	}
	if !strings.Contains(resp.Header.Get("Location"), "nochange=1") {
		t.Fatalf("undo with nothing to undo must report nochange, got %q", resp.Header.Get("Location"))
	}
	resp.Body.Close()
	if code, _ := submitForm(client, ts.URL+"/ui/edit/checkpoint", url.Values{"path": {"../x"}}); code != http.StatusBadRequest {
		t.Fatalf("checkpoint with an invalid path must 400, got %d", code)
	}
}

func TestCoverageRunBacktestErrors(t *testing.T) {
	s, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.runBacktest(backtestRequest{Mode: "bogus"}); err == nil {
		t.Fatal("an unknown mode must error")
	}
	if _, err := s.runBacktest(backtestRequest{Variant: "zzz-not-a-real-variant"}); err == nil {
		t.Fatal("an unknown variant must error")
	}
	if _, err := s.runBacktest(backtestRequest{Checkpoint: "nope"}); err == nil {
		t.Fatal("a missing checkpoint must error")
	}
	s.World = &World{Store: s.Store, Files: map[string]string{}}
	if _, err := s.runBacktest(backtestRequest{Mode: "explore"}); err == nil {
		t.Fatal("explore over an empty committed world must error")
	}
}

func TestCoverageV1BacktestsHandler(t *testing.T) {
	s, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ts := httptest.NewServer(s.handler())
	defer ts.Close()
	client := ts.Client()

	resp, _ := client.Get(ts.URL + "/v1/backtests")
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /v1/backtests must 405, got %d", resp.StatusCode)
	}
	resp.Body.Close()

	bad, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/backtests", strings.NewReader("not-json"))
	bad.Header.Set("Content-Type", "application/json")
	r2, _ := client.Do(bad)
	if r2.StatusCode != http.StatusBadRequest {
		t.Fatalf("a non-JSON body must 400, got %d", r2.StatusCode)
	}
	r2.Body.Close()

	unknown, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/backtests", strings.NewReader(`{"variant":"zzz-not-a-real-variant"}`))
	unknown.Header.Set("Content-Type", "application/json")
	r3, _ := client.Do(unknown)
	if r3.StatusCode != http.StatusBadRequest {
		t.Fatalf("an unknown variant must map to 400, got %d", r3.StatusCode)
	}
	r3.Body.Close()
}

func TestCoverageReadStateErrors(t *testing.T) {
	if err := readState(filepath.Join(t.TempDir(), "nope")); err == nil {
		t.Fatal("readState on a missing root must error")
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, FormatFile), []byte(`{"format_version":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := readState(root); err == nil {
		t.Fatal("readState with no journal must error")
	}
	if err := os.WriteFile(filepath.Join(root, JournalFile), []byte("not-json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := readState(root); err == nil {
		t.Fatal("readState with a malformed journal line must error")
	}
	if err := os.WriteFile(filepath.Join(root, JournalFile), []byte(`{"v":1,"kind":"snapshot","files":"oops"}`+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := readState(root); err == nil {
		t.Fatal("readState with a malformed snapshot frame must error")
	}
}

func TestCoverageAuthorizerDenyReturnsLast(t *testing.T) {
	a := NewAuthorizer([]Grant{{Capability: CapabilityRead, Version: "read@v1", Paths: []string{"**"}, IssuedBy: ""}})
	if _, err := a.Permit(toolNamed("read@v1"), 0, 1); err == nil {
		t.Fatal("a grant with no approver must be denied and surface its error")
	}
}

func TestCoverageBacktestMissingBlob(t *testing.T) {
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b := Backtest{
		Mode:     ModeExplore,
		Inputs:   InputSet{Origin: OriginAcquire, Obs: []Observation{{Key: "a", In: "missing-blob"}}},
		Baseline: toolNamed("read@v1"), Variant: toolNamed("read@v2"),
		Store: store, Now: 1,
	}
	if _, err := b.runBaseline(); err == nil {
		t.Fatal("a baseline over a missing blob must error")
	}
	if _, err := b.runVariant(); err == nil {
		t.Fatal("a variant over a missing blob must error")
	}
}

func TestCoverageRegistryBranches(t *testing.T) {
	r := seedPreRegistry()
	if err := r.Commit(Manifest{ID: "user.ghost@v1", Store: "user", Body: Body{Kind: "atomic"}}, "user.absent@v1"); err == nil {
		t.Fatal("Commit with an unknown supersedes must error")
	}
	s := &registryState{
		user: map[string]Manifest{
			"user.a@v1": {ID: "user.a@v1", Store: "user", InheritsFrom: "user.b@v1", Body: Body{Kind: "atomic"}},
			"user.b@v1": {ID: "user.b@v1", Store: "user", InheritsFrom: "user.a@v1", Body: Body{Kind: "atomic"}},
		},
	}
	if err := inheritanceChainError(s, s.user["user.a@v1"]); err == nil {
		t.Fatal("an inheritance cycle must be rejected")
	}
	if err := seedPreRegistry().ValidateInheritance(Manifest{
		ID: "user.orphan@v1", Store: "user", InheritsFrom: "user.nonexistent@v1", Body: Body{Kind: "atomic"},
	}); err == nil {
		t.Fatal("ValidateInheritance with a missing parent must error")
	}
}

func TestCoverageRunBacktestNoFactualRun(t *testing.T) {
	s, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	snap := SnapshotRecord{
		V:      FormatVersion,
		Kind:   KindSnapshot,
		ID:     SnapshotID("", map[string]string{"x.md": "x"}),
		At:     2000,
		Origin: "seed",
		Files:  map[string]string{"x.md": "x"},
	}
	if err := s.Journal.Append(snap); err != nil {
		t.Fatal(err)
	}
	if _, err := s.runBacktest(backtestRequest{Checkpoint: snap.ID, Mode: "replay"}); err == nil {
		t.Fatal("a replay with no factual run must error")
	}
}

func TestCoverageRunBacktestExploreEmptyWorld(t *testing.T) {
	worldDir := t.TempDir()
	s, err := OpenServer(t.TempDir(), worldDir, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.runBacktest(backtestRequest{Mode: "explore"}); err == nil {
		t.Fatal("explore over an empty world must error")
	}
}

func TestCoverageRegistryConfirmOnce(t *testing.T) {
	s, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	ts := httptest.NewServer(s.handler())
	defer ts.Close()
	client := ts.Client()
	code, body := submitForm(client, ts.URL+"/ui/registry/confirm", url.Values{
		"decision": {"once"},
		"id":       {"app.once@v1"},
		"tier":     {"T3"},
	})
	if code != http.StatusOK {
		t.Fatalf("the once decision must reach doRegister, got %d: %s", code, body)
	}
	if !strings.Contains(body, "per_emission") && !strings.Contains(body, "registered") && !strings.Contains(body, "required") {
		t.Fatalf("the once branch output is unexpected: %s", body)
	}
}

func TestCoverageAssayViewNoFactualCheckpoint(t *testing.T) {
	dir := t.TempDir()
	j, err := OpenJournal(filepath.Join(dir, JournalFile))
	if err != nil {
		t.Fatal(err)
	}
	snap := SnapshotRecord{
		V:      FormatVersion,
		Kind:   KindSnapshot,
		ID:     SnapshotID("", map[string]string{"x.md": "x"}),
		At:     2000,
		Origin: "seed",
		Files:  map[string]string{"x.md": "x"},
	}
	if err := j.Append(snap); err != nil {
		t.Fatal(err)
	}
	// Pre-seeded journal means OpenServer will not plant its own demo, so no
	// snapshot carries a factual run and baselineCheckpoint must fall back.
	s, err := OpenServer(dir, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	view := s.assayView()
	if view.Checkpoint != snap.ID {
		t.Fatalf("assayView must fall back to the latest snapshot when no factual run exists, got %q want %q", view.Checkpoint, snap.ID)
	}
}

func TestCoverageRunBacktestNoCheckpoint(t *testing.T) {
	j, err := OpenJournal(filepath.Join(t.TempDir(), JournalFile))
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{Journal: j}
	if _, err := s.runBacktest(backtestRequest{Variant: BaselineVariant}); err == nil {
		t.Fatal("a backtest with no checkpoint and no snapshots must error")
	}
}

func TestCoverageRunBacktestAuthorizerDeny(t *testing.T) {
	dir := t.TempDir()
	store, err := OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	j, err := OpenJournal(filepath.Join(dir, JournalFile))
	if err != nil {
		t.Fatal(err)
	}
	snap := SnapshotRecord{
		V:      FormatVersion,
		Kind:   KindSnapshot,
		ID:     SnapshotID("", map[string]string{"x.md": "x"}),
		At:     2000,
		Origin: "seed",
		Files:  map[string]string{"x.md": "x"},
	}
	if err := j.Append(snap); err != nil {
		t.Fatal(err)
	}
	s := &Server{Store: store, Journal: j, Now: func() int64 { return 1000 }}
	if _, err := s.runBacktest(backtestRequest{Checkpoint: snap.ID, Variant: BaselineVariant, Mode: "replay"}); err == nil {
		t.Fatal("runBacktest must fail when no grant authorizes the variant")
	}
}

func TestCoverageReadStateSuccess(t *testing.T) {
	dir := t.TempDir()
	s, err := OpenServer(dir, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	snap := SnapshotRecord{
		V:      FormatVersion,
		Kind:   KindSnapshot,
		ID:     SnapshotID("", map[string]string{"x.md": "x"}),
		At:     2000,
		Origin: "seed",
		Files:  map[string]string{"x.md": "x"},
	}
	if err := s.Journal.Append(snap); err != nil {
		t.Fatal(err)
	}
	forward := Change{Path: "x.md", Before: "x", After: "y"}
	backward := forward.Invert()
	latest, ok := s.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("the seed must leave a checkpoint")
	}
	if err := s.World.commitFrame(s.Journal, SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID:          DeltaID(latest.ID, []Change{forward}, []Change{backward}, "edit x"),
		Parent:      latest.ID,
		At:          2000,
		Origin:      "edit",
		Instruction: "edit x",
		Forward:     []Change{forward},
		Backward:    []Change{backward},
	}); err != nil {
		t.Fatal(err)
	}
	if err := readState(dir); err != nil {
		t.Fatalf("readState over a valid seeded root must succeed, got %v", err)
	}
}
