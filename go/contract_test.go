// Contract tests for the Go rewrite.
//
// These pin invariants, not implementation details. Whoever writes the main
// code may reorganise anything as long as these keep passing:
//
//   - on-disk state carries an explicit format version and refuses a mismatch
//   - content addressing is stable; a tampered object is not evidence
//   - grants deny by named reason: version / window / causality / approver
//   - replay and explore never mix their input origin (F4)
//   - replay that cannot reproduce the recorded history refuses to conclude (F8)
//   - both arms share a checkpoint and only one implementation version changes
//   - the runtime attributes; it never selects
//   - the journal is append-only and rebuildable by re-scanning
//
// No placeholder/skipped tests: a test that cannot assert anything is not
// written. Tests requiring an interface the main code has not exposed yet
// belong to a later round.

package main

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---------- helpers ----------

func testStore(t *testing.T) *Store {
	t.Helper()
	s, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	return s
}

func testJournal(t *testing.T) *Journal {
	t.Helper()
	j, err := OpenJournal(filepath.Join(t.TempDir(), JournalFile))
	if err != nil {
		t.Fatalf("open journal: %v", err)
	}
	return j
}

func mustVariant(t *testing.T, name string) Tool {
	t.Helper()
	v, err := LookupVariant(name)
	if err != nil {
		t.Fatalf("lookup variant %q: %v", name, err)
	}
	return v.Build()
}

func denialCode(t *testing.T, err error) Denial {
	t.Helper()
	var d Denied
	if !errors.As(err, &d) {
		t.Fatalf("expected a named Denied, got %v", err)
	}
	return d.Denial
}

func validGrant(tool Tool, checkpointAt int64) Grant {
	return Grant{
		V:          FormatVersion,
		Kind:       KindGrant,
		GrantID:    "g-contract",
		Capability: tool.Capability(),
		Version:    tool.Name(),
		IssuedBy:   "human:local",
		IssuedAt:   checkpointAt - 10,
		ExpiresAt:  checkpointAt + 100,
	}
}

type foreignTool struct{}

func (foreignTool) Name() string       { return "other@1" }
func (foreignTool) Capability() string { return "other" }
func (foreignTool) Run(in []byte) ([]byte, error) {
	return in, nil
}

// ---------- on-disk contract ----------

func TestFormatVersionIsWrittenAndEnforced(t *testing.T) {
	root := t.TempDir()
	if _, err := OpenStore(root); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, FormatFile))
	if err != nil {
		t.Fatalf("format.json must exist: %v", err)
	}
	var format Format
	if err := json.Unmarshal(raw, &format); err != nil {
		t.Fatalf("format.json must be readable JSON: %v", err)
	}
	if format.FormatVersion != FormatVersion {
		t.Fatalf("written version %d != build version %d", format.FormatVersion, FormatVersion)
	}

	format.FormatVersion++
	changed, _ := json.Marshal(format)
	if err := os.WriteFile(filepath.Join(root, FormatFile), changed, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenStore(root); !errors.Is(err, ErrFormat) {
		t.Fatalf("a mismatched format must be refused loudly, got %v", err)
	}
}

func TestStoreIsContentAddressed(t *testing.T) {
	s := testStore(t)
	a, err := s.Put([]byte("alpha"))
	if err != nil {
		t.Fatal(err)
	}
	again, _ := s.Put([]byte("alpha"))
	other, _ := s.Put([]byte("beta"))

	if a != again {
		t.Fatalf("same bytes must yield the same id: %s != %s", a, again)
	}
	if a == other {
		t.Fatal("different bytes must yield different ids")
	}
	if _, err := hex.DecodeString(a); err != nil || len(a) != 64 {
		t.Fatalf("id must be a sha256 hex digest, got %q", a)
	}
	if got, err := s.Get(a); err != nil || string(got) != "alpha" {
		t.Fatalf("Get must return the original bytes, got %q err=%v", got, err)
	}
	if !s.Has(a) {
		t.Fatal("Has must see a written object")
	}
	if _, err := s.Get(strings.Repeat("0", 64)); !errors.Is(err, ErrNoBlob) {
		t.Fatalf("a missing object must be ErrNoBlob, got %v", err)
	}
}

func TestStoreRejectsTamperedObject(t *testing.T) {
	s := testStore(t)
	id, err := s.Put([]byte("alpha"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.ObjectPath(id), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(id); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("a tampered object must not be returned as evidence, got %v", err)
	}
}

func TestJournalIsAppendOnlyAndRebuildable(t *testing.T) {
	j := testJournal(t)
	if err := j.Append(SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot, ID: "s1", At: 100, Origin: "seed",
		Files: map[string]string{"a.md": "blob"},
	}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(RunRecord{
		V: FormatVersion, Kind: KindRun, RunID: "r1", Checkpoint: "s1",
		Arm: ArmBaseline, Tool: BaselineVariant, Capability: CapabilityRead,
		Mode: ModeReplay, InputOrigin: OriginPin,
		Samples: []Observation{{Key: "a.md", In: "blob", Out: "out"}}, At: 100,
	}); err != nil {
		t.Fatal(err)
	}
	if len(j.Snapshots()) != 1 || len(j.Runs()) != 1 {
		t.Fatal("appended records must be visible immediately")
	}

	reopened, err := OpenJournal(j.Path())
	if err != nil {
		t.Fatal(err)
	}
	if len(reopened.Snapshots()) != 1 || len(reopened.Runs()) != 1 {
		t.Fatal("the in-memory index must be rebuildable by re-scanning the file")
	}
	if run, ok := reopened.FactualRun("s1"); !ok || run.RunID != "r1" {
		t.Fatal("the factual arm must be findable by checkpoint")
	}
}

// ---------- authorisation contract ----------

func TestGrantDeniesByNamedReason(t *testing.T) {
	tool := mustVariant(t, "read@2")
	const checkpoint, now = int64(1000), int64(1000)
	base := validGrant(tool, checkpoint)

	// Authorize checks the time window before causality, so a grant issued
	// after the checkpoint can only be judged as not_causal once `at` has
	// reached its issuance time. Otherwise not_yet correctly fires first.
	cases := []struct {
		name   string
		mutate func(*Grant)
		at     int64
		want   Denial
	}{
		{"wrong version", func(g *Grant) { g.Version = "read@1" }, now, DenialNoGrant},
		{"wrong capability", func(g *Grant) { g.Capability = "other" }, now, DenialNoGrant},
		{"no approver", func(g *Grant) { g.IssuedBy = "" }, now, DenialApprover},
		{"too early", func(g *Grant) { g.IssuedAt = now + 1 }, now, DenialNotYet},
		{"expired", func(g *Grant) { g.ExpiresAt = now }, now, DenialExpired},
		{"revoked", func(g *Grant) { g.RevokedAt = now - 1 }, now, DenialExpired},
		{"after checkpoint", func(g *Grant) { g.IssuedAt = checkpoint + 1; g.ExpiresAt = 0 }, now + 2, DenialNotCausal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := base
			tc.mutate(&g)
			if got := denialCode(t, g.Authorize(tool, checkpoint, tc.at)); got != tc.want {
				t.Fatalf("want denial %s, got %s", tc.want, got)
			}
		})
	}
	if err := base.Authorize(tool, checkpoint, now); err != nil {
		t.Fatalf("a valid grant must be accepted: %v", err)
	}
}

func TestAuthorizerPermitIsDefaultDeny(t *testing.T) {
	tool := mustVariant(t, "read@2")
	g := validGrant(tool, 1000)
	allowed, err := NewAuthorizer([]Grant{g}).Permit(tool, 1000, 1000)
	if err != nil || allowed.GrantID != g.GrantID {
		t.Fatalf("a matching grant must be returned, got %+v err=%v", allowed, err)
	}
	if _, err := NewAuthorizer(nil).Permit(tool, 1000, 1000); denialCode(t, err) != DenialNoGrant {
		t.Fatal("no grant must mean no permission")
	}
}

// ---------- input / mode contract (F4) ----------

func TestModeDecidesInputOrigin(t *testing.T) {
	replay, err := ParseMode("replay")
	if err != nil || replay.Origin() != OriginPin {
		t.Fatalf("replay must pin inputs, got %q err=%v", replay.Origin(), err)
	}
	explore, err := ParseMode("explore")
	if err != nil || explore.Origin() != OriginAcquire {
		t.Fatalf("explore must acquire inputs, got %q err=%v", explore.Origin(), err)
	}
	if _, err := ParseMode("whatever"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("an unknown mode must be refused, got %v", err)
	}
}

func TestInputSetPreservesObservationOrder(t *testing.T) {
	in := InputSet{Origin: OriginPin, Obs: []Observation{
		{Key: "b.md"}, {Key: "a.md"}, {Key: "c.md"},
	}}
	keys := in.Keys()
	if len(keys) != 3 || keys[0] != "b.md" || keys[1] != "a.md" || keys[2] != "c.md" {
		t.Fatalf("paired comparison relies on stable arm order, got %v", keys)
	}
}

func TestVariantsShareOneCapabilityAndAreUnique(t *testing.T) {
	names := VariantNames()
	if len(names) < 2 {
		t.Fatal("an AB test needs at least two implementations")
	}
	foundBaseline := false
	seen := map[string]bool{}
	for _, v := range Variants() {
		if v.Name == BaselineVariant {
			foundBaseline = true
		}
		if seen[v.Name] {
			t.Fatalf("duplicate variant name %q", v.Name)
		}
		seen[v.Name] = true
		if v.Capability != CapabilityRead {
			t.Fatalf("variant %q changes the capability, so it is not one variable", v.Name)
		}
		if built := v.Build(); built.Name() != v.Name || built.Capability() != v.Capability {
			t.Fatalf("Build must produce the declared tool for %q", v.Name)
		}
	}
	if !foundBaseline {
		t.Fatal("the baseline variant must be in the table")
	}
	if _, err := LookupVariant("does-not-exist"); !errors.Is(err, ErrUnknownVar) {
		t.Fatalf("an unknown variant must be refused, got %v", err)
	}
}

// ---------- conclusion / emitter contract ----------

func TestConclusionOnlyAttributes(t *testing.T) {
	if err := (Conclusion{Claim: ClaimAttribution}).Validate(); err != nil {
		t.Fatalf("attribution must be admissible: %v", err)
	}
	for _, claim := range []string{"selection", "winner", "recommendation", ""} {
		if err := (Conclusion{Claim: claim}).Validate(); !errors.Is(err, ErrClaim) {
			t.Fatalf("claim %q must be refused with ErrClaim, got %v", claim, err)
		}
	}
}

func TestEmitterUsesOriginZeroAndIsAppendOnly(t *testing.T) {
	e := &Emitter{}
	e.Raise(1, "OBSERVATION", "first")
	e.Raise(3, "ACT", "second")
	e.Raise(4, "OBSERVATION", "third")

	events := e.Events()
	if len(events) != 3 {
		t.Fatalf("expected 3 events, got %d", len(events))
	}
	for i, ev := range events {
		if ev.Origin != 0 {
			t.Fatalf("event %d must have origin 0, got %d", i, ev.Origin)
		}
		if i > 0 && ev.Delta <= events[i-1].Delta {
			t.Fatal("deltas must advance from the same origin")
		}
	}
	counts := e.Counts()
	if counts["OBSERVATION"] != 2 || counts["ACT"] != 1 {
		t.Fatalf("unexpected event counts: %v", counts)
	}
	events[0].Kind = "mutated"
	if e.Events()[0].Kind == "mutated" {
		t.Fatal("Events must return a copy; emitted events are immutable")
	}
}

// ---------- backtest contract ----------

func exploreBacktest(t *testing.T, s *Store) Backtest {
	t.Helper()
	ids := make([]string, 0, 3)
	for _, text := range []string{"alpha", "beta", "gamma"} {
		id, err := s.Put([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	inputs := InputSet{Origin: OriginAcquire, Obs: []Observation{
		{Key: "a.md", In: ids[0]}, {Key: "b.md", In: ids[1]}, {Key: "c.md", In: ids[2]},
	}}
	return Backtest{
		RunID: "contract-explore", Checkpoint: "checkpoint-1", CheckpointAt: 1000,
		Mode: ModeExplore, Inputs: inputs,
		Baseline: mustVariant(t, BaselineVariant), Variant: mustVariant(t, "read@2"),
		Store: s, Now: 1000,
	}
}

func TestBacktestValidateRejectsUncomparableRuns(t *testing.T) {
	s := testStore(t)
	valid := exploreBacktest(t, s)

	cases := []struct {
		name   string
		mutate func(*Backtest)
		want   error
	}{
		{"mixed input origin", func(b *Backtest) { b.Mode = ModeReplay; b.Inputs.Origin = OriginAcquire }, ErrMixedInput},
		{"same tool on both arms", func(b *Backtest) { b.Variant = b.Baseline }, ErrSameTool},
		{"different capability", func(b *Backtest) { b.Variant = foreignTool{} }, ErrSameTool},
		{"no checkpoint", func(b *Backtest) { b.Checkpoint = "" }, nil},
		{"no store", func(b *Backtest) { b.Store = nil }, nil},
		{"no observations", func(b *Backtest) { b.Inputs = InputSet{Origin: OriginAcquire} }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := valid
			tc.mutate(&b)
			_, err := b.Run()
			if err == nil {
				t.Fatal("an uncomparable run must be refused")
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
		})
	}
}

func TestExploreRunProducesPairedAttribution(t *testing.T) {
	report, err := exploreBacktest(t, testStore(t)).Run()
	if err != nil {
		t.Fatal(err)
	}
	if report.Reproducibility != ReproducibilityNotClaimed {
		t.Fatalf("explore acquires fresh inputs, so it must not claim reproducibility, got %q", report.Reproducibility)
	}
	if len(report.Arms) != 2 {
		t.Fatalf("a paired run needs exactly two arms, got %d", len(report.Arms))
	}
	for _, arm := range report.Arms {
		if !arm.Executed {
			t.Fatalf("arm %s must actually run in explore mode", arm.Arm)
		}
		if len(arm.Obs) != len(report.Arms[0].Obs) {
			t.Fatal("both arms must see the same number of inputs")
		}
	}
	if report.Conclusion == nil {
		t.Fatal("swapping read@1 -> read@2 must produce an attribution")
	}
	if err := report.Conclusion.Validate(); err != nil {
		t.Fatal(err)
	}
	if !report.Conclusion.Diverged || len(report.Diff) == 0 {
		t.Fatal("the diff must be observable")
	}
	for _, row := range report.Diff {
		if len(row.Baseline) != 64 || len(row.Variant) != 64 || row.Baseline == row.Variant {
			t.Fatalf("diff must compare content fingerprints, got %+v", row)
		}
	}
}

func TestReplayRefusesToConcludeOnDrift(t *testing.T) {
	s := testStore(t)
	j := testJournal(t)
	const now = int64(1000)

	snapshot, err := SeedDemo(s, j, now)
	if err != nil {
		t.Fatal(err)
	}
	factual, ok := j.FactualRun(snapshot.ID)
	if !ok {
		t.Fatal("SeedDemo must record the factual arm")
	}
	inputs, err := PinnedInputs(factual)
	if err != nil {
		t.Fatal(err)
	}
	if inputs.Origin != OriginPin {
		t.Fatal("a replay must pin the recorded inputs")
	}

	b := Backtest{
		RunID: "contract-replay", Checkpoint: snapshot.ID, CheckpointAt: snapshot.At,
		Mode: ModeReplay, Inputs: inputs,
		Baseline: mustVariant(t, BaselineVariant), Variant: mustVariant(t, "read@2"),
		Store: s, CurrentWorld: snapshot.Files, Now: now + 1,
	}
	clean, err := b.Run()
	if err != nil {
		t.Fatal(err)
	}
	if clean.Reproducibility != ReproducibilityVerified || len(clean.Divergences) != 0 {
		t.Fatalf("an unchanged world must be verified, got %q / %+v", clean.Reproducibility, clean.Divergences)
	}

	drifted := snapshot.Files
	for key := range drifted {
		changed, err := s.Put([]byte("drifted " + key))
		if err != nil {
			t.Fatal(err)
		}
		drifted[key] = changed
		break
	}
	b.CurrentWorld = drifted
	dirty, err := b.Run()
	if err != nil {
		t.Fatal(err)
	}
	if dirty.Reproducibility != ReproducibilityDiverged || len(dirty.Divergences) == 0 {
		t.Fatalf("a drifted world must be reported as diverged, got %q / %+v", dirty.Reproducibility, dirty.Divergences)
	}
	if dirty.Conclusion != nil {
		t.Fatal("a non-reproducible replay must not produce a conclusion")
	}
}

func TestSeedDemoGrantsAreCausal(t *testing.T) {
	s := testStore(t)
	j := testJournal(t)
	const now = int64(1000)
	snapshot, err := SeedDemo(s, j, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := SeedDemoGrants(j, snapshot.At, now); err != nil {
		t.Fatal(err)
	}
	grants := j.Grants()
	if len(grants) == 0 {
		t.Fatal("SeedDemoGrants must issue grants for the variants")
	}
	for _, g := range grants {
		if g.IssuedAt > snapshot.At {
			t.Fatalf("grant %s is issued after the checkpoint it explains", g.GrantID)
		}
		tool, err := LookupVariant(g.Version)
		if err != nil {
			t.Fatal(err)
		}
		if err := g.Authorize(tool.Build(), snapshot.At, now); err != nil {
			t.Fatalf("seeded grant %s must be valid: %v", g.GrantID, err)
		}
	}
}

func TestPinnedInputsRejectsMissingSamples(t *testing.T) {
	if _, err := PinnedInputs(RunRecord{RunID: "empty"}); !errors.Is(err, ErrMissingPin) {
		t.Fatalf("a factual run without samples cannot pin inputs, got %v", err)
	}
}
