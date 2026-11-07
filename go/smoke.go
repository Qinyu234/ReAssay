package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func runSmoke(now func() int64) error {
	if err := smokeSeeded(now); err != nil {
		return fmt.Errorf("seeded world: %w", err)
	}
	if err := smokeImportSource(now); err != nil {
		return fmt.Errorf("import source: %w", err)
	}
	fmt.Println("\nall checks passed")
	return nil
}

// toolNamed builds an arm by manifest id, so smoke exercises the same table
// every other caller uses instead of constructing implementations inline.
func toolNamed(name string) Tool {
	variant, err := LookupVariant(name)
	if err != nil {
		return unbuildable{name: name, capability: CapabilityRead, why: err}
	}
	return variant.Build()
}

func scratch(prefix string) (string, error) {
	dir, err := os.MkdirTemp("", prefix)
	if err == nil {
		return dir, nil
	}
	return os.MkdirTemp(".", "."+prefix)
}

func smokeSeeded(now func() int64) error {
	root, err := scratch("reassay-seeded-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)

	server, err := OpenServer(root, "", now)
	if err != nil {
		return err
	}

	report, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "replay"})
	if err != nil {
		return fmt.Errorf("replay read@v2: %w", err)
	}
	if report.Reproducibility != ReproducibilityVerified {
		return fmt.Errorf("replay must reproduce a freshly seeded world")
	}
	if report.Conclusion == nil {
		return fmt.Errorf("swapping read@v1 -> read@v2 must produce a diff")
	}
	if report.Conclusion.Claim != ClaimAttribution {
		return fmt.Errorf("claim must be %q, got %q", ClaimAttribution, report.Conclusion.Claim)
	}
	if report.Arms[0].Executed {
		return fmt.Errorf("replay must reuse the recorded baseline arm, not re-run it")
	}
	if !report.Arms[1].Executed {
		return fmt.Errorf("the variant arm must actually run")
	}
	if len(report.Diff) != len(report.Arms[0].Obs) {
		return fmt.Errorf("every key should differ, got %d of %d", len(report.Diff), len(report.Arms[0].Obs))
	}
	fmt.Printf("replay read@v1 -> read@v2: %d/%d differ, claim=%s\n",
		len(report.Diff), len(report.Arms[0].Obs), report.Conclusion.Claim)

	if _, err := server.runBacktest(backtestRequest{Variant: "read@v3", Mode: "replay"}); err != nil {
		return fmt.Errorf("replay read@v3: %w", err)
	}

	if _, err := server.runBacktest(backtestRequest{Variant: "rm -rf", Mode: "replay"}); !errors.Is(err, ErrUnknownVar) {
		return fmt.Errorf("unknown variant must be rejected, got %v", err)
	}
	fmt.Println("unknown variant rejected: OK")

	bad := Conclusion{Claim: "selection", Diverged: true}
	if err := bad.Validate(); !errors.Is(err, ErrClaim) {
		return fmt.Errorf("claim=selection must be rejected, got %v", err)
	}
	fmt.Println("claim=selection rejected: OK")

	snapshot, ok := server.Journal.LatestSnapshot()
	if !ok {
		return fmt.Errorf("no snapshot")
	}
	late := Grant{
		GrantID:    "g-late",
		Capability: CapabilityRead,
		Version:    "read@v2",
		IssuedBy:   "human:local",
		IssuedAt:   snapshot.At + 1,
	}
	var denied Denied
	if err := late.Authorize(toolNamed("read@v2"), snapshot.At, snapshot.At+1); !errors.As(err, &denied) ||
		denied.Denial != DenialNotCausal {
		return fmt.Errorf("grant issued after the checkpoint must be not_causal, got %v", err)
	}
	fmt.Println("not_causal enforced: OK")

	same := Backtest{
		Checkpoint: snapshot.ID,
		Mode:       ModeReplay,
		Inputs:     InputSet{Origin: OriginPin, Obs: []Observation{{Key: "a", In: snapshot.ID}}},
		Baseline:   toolNamed("read@v1"),
		Variant:    toolNamed("read@v1"),
		Store:      server.Store,
	}
	if _, err := same.Run(); !errors.Is(err, ErrSameTool) {
		return fmt.Errorf("swapping a tool for itself must be refused, got %v", err)
	}
	fmt.Println("no_variable_changed enforced: OK")

	reopened, err := OpenServer(root, "", now)
	if err != nil {
		return fmt.Errorf("reopen: %w", err)
	}
	if len(reopened.Journal.Snapshots()) != 1 {
		return fmt.Errorf("snapshot count after reopen: %d", len(reopened.Journal.Snapshots()))
	}
	if len(reopened.Journal.Conclusions()) == 0 {
		return fmt.Errorf("conclusions must survive a restart")
	}
	fmt.Printf("reopen: %d snapshots, %d run records, %d conclusions (format v%d)\n",
		len(reopened.Journal.Snapshots()), len(reopened.Journal.Runs()),
		len(reopened.Journal.Conclusions()), FormatVersion)
	return nil
}

// smokeImportSource proves I-R5: a -world directory is an import source, not
// the world. Its bytes enter history once, and later edits on disk change
// nothing — no absorbing, no drift, no divergence.
func smokeImportSource(now func() int64) error {
	root, err := scratch("reassay-state-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)

	worldDir, err := scratch("reassay-world-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(worldDir)

	if err := os.WriteFile(filepath.Join(worldDir, "note.md"), []byte("first\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(worldDir, "todo.md"), []byte("second\n"), 0o644); err != nil {
		return err
	}

	server, err := OpenServer(root, worldDir, now)
	if err != nil {
		return err
	}
	defer server.Close()

	imported, ok := server.Journal.LatestSnapshot()
	if !ok || imported.Origin != "import" {
		return fmt.Errorf("a mounted world must be committed once with origin=import, got %q", imported.Origin)
	}
	fmt.Printf("import: %d file(s) committed from the mounted directory\n", len(imported.Files))

	if grants := server.Journal.Grants(); len(grants) != 0 {
		return fmt.Errorf("a mounted deployment must start with no self-issued grants, got %d", len(grants))
	}
	if _, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "explore"}); err == nil {
		return fmt.Errorf("explore without a grant must be denied")
	}
	fmt.Println("no self-issued grants: denied until a human grants: OK")

	// The grant a mounted deployment needs is a recorded human action, not a
	// startup side effect.
	if err := server.mutate(func() error {
		return server.Journal.Append(Grant{
			V: FormatVersion, Kind: KindGrant,
			GrantID:    "g-smoke-read@v2",
			Capability: CapabilityRead,
			Version:    "read@v2",
			Paths:      []string{"**"},
			IssuedBy:   "human:smoke",
			IssuedAt:   server.Now(),
		})
	}); err != nil {
		return fmt.Errorf("grant: %w", err)
	}
	fmt.Println("grant issued by hand: OK")

	explore, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "explore"})
	if err != nil {
		return fmt.Errorf("explore: %w", err)
	}
	if !explore.Arms[0].Executed || !explore.Arms[1].Executed {
		return fmt.Errorf("explore must run both arms")
	}
	if explore.InputOrigin != OriginAcquire {
		return fmt.Errorf("explore must acquire its inputs, got origin %q", explore.InputOrigin)
	}
	if explore.Reproducibility != ReproducibilityNotClaimed {
		return fmt.Errorf("explore must not claim reproducibility, got %q", explore.Reproducibility)
	}
	fmt.Printf("explore: both arms ran over %d acquired input(s), %d differ\n",
		len(explore.Arms[0].Obs), len(explore.Diff))

	// The external edit. Under I-R5 this must be invisible: the world is what
	// the journal says it is, not what the disk currently holds.
	if err := os.WriteFile(filepath.Join(worldDir, "note.md"), []byte("first, edited\n"), 0o644); err != nil {
		return err
	}

	after, err := server.runBacktest(backtestRequest{Variant: "read@v2", Mode: "replay"})
	if err != nil {
		return fmt.Errorf("replay after an external edit: %w", err)
	}
	if after.Reproducibility != ReproducibilityVerified {
		return fmt.Errorf("an external edit must not reach the committed world: %+v", after.Divergences)
	}
	if len(after.Divergences) != 0 {
		return fmt.Errorf("an external edit must produce no divergence, got %+v", after.Divergences)
	}
	fmt.Println("external edit after import: invisible to replay (I-R5): OK")

	// Nothing was absorbed, so the frame count is unchanged: exactly the one
	// import frame. A second import would mean the disk got back in.
	frames := len(server.Journal.Snapshots())
	if frames != 1 {
		return fmt.Errorf("the external edit must not be absorbed: %d frame(s), want 1", frames)
	}
	// Close the first server before reopening: two writers on one journal
	// would both import, and the file is append-only by design.
	server.Close()
	reopened, err := OpenServer(root, worldDir, now)
	if err != nil {
		return fmt.Errorf("reopen: %w", err)
	}
	defer reopened.Close()

	// The reopened server sees an edited disk. It must NOT absorb it: an
	// import never silently adds files nobody asked for. Only an explicit
	// action may extend the committed world.
	if got := len(reopened.Journal.Snapshots()); got != frames {
		return fmt.Errorf("reopening must not re-absorb the disk: %d frames, was %d", got, frames)
	}
	fmt.Printf("reopen: still %d frame(s), no re-import: OK\n", frames)

	// The reopened server must still read the committed bytes, not the edited
	// file on disk (I-R5).
	committed, err := reopened.World.Current()
	if err != nil {
		return fmt.Errorf("reopened world: %w", err)
	}
	body, err := reopened.Store.Get(committed["note.md"])
	if err != nil {
		return err
	}
	if string(body) != "first\n" {
		return fmt.Errorf("reopening must not re-read the disk, got %q", body)
	}
	fmt.Println("reopen: reads the committed bytes, not the edited file: OK")

	resumed, err := reopened.runBacktest(backtestRequest{Variant: "read@v2", Mode: "explore"})
	if err != nil {
		return fmt.Errorf("explore after the external edit: %w", err)
	}
	if resumed.Conclusion == nil {
		return fmt.Errorf("explore after the external edit should still compare the committed world")
	}
	fmt.Println("explore after external edit: still compares the committed world: OK")
	return nil
}
