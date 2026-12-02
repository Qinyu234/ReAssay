package eh

import (
	"errors"
	"testing"
)

// TestRollbackToCrossedIrreversibleExactOrder is the directive's explicit
// requirement: assert the EXACT set membership AND ordering, not just a length.
func TestRollbackToCrossedIrreversibleExactOrder(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()

	base := buildSnapshot(t, trees, blobs, map[string]string{"a.txt": "v1\n"})
	mid := buildSnapshot(t, trees, blobs, map[string]string{"a.txt": "v2\n"})
	head := buildSnapshot(t, trees, blobs, map[string]string{"a.txt": "v3\n"})
	baseID, midID, headID := hexOf(base), hexOf(mid), hexOf(head)

	// History deliberately shuffled: crossed_irreversible must sort by
	// (hlc_wall_ms, hlc_counter, tx_seq), not by input order.
	history := []TxLogRow{
		{TxSeq: 6, BranchID: "main", HlcWallMs: 400, HlcCounter: 0, IsReversible: false, NewSnapID: headID, WriterPrincipal: "app.x"},
		{TxSeq: 1, BranchID: "main", HlcWallMs: 100, HlcCounter: 0, IsReversible: true, NewSnapID: baseID},
		{TxSeq: 2, BranchID: "main", HlcWallMs: 200, HlcCounter: 0, IsReversible: false, NewSnapID: midID, WriterPrincipal: "git.push"},
		{TxSeq: 4, BranchID: "main", HlcWallMs: 300, HlcCounter: 1, IsReversible: false, NewSnapID: midID, WriterPrincipal: "curl"},
		{TxSeq: 3, BranchID: "main", HlcWallMs: 300, HlcCounter: 0, IsReversible: true, NewSnapID: midID},
		{TxSeq: 5, BranchID: "side", HlcWallMs: 350, HlcCounter: 0, IsReversible: false, NewSnapID: headID, WriterPrincipal: "other-branch"},
		{TxSeq: 7, BranchID: "main", HlcWallMs: 500, HlcCounter: 0, IsReversible: true, NewSnapID: headID},
	}

	plan, err := RollbackTo(trees, RollbackInput{
		BranchID:       "main",
		HeadSnapID:     headID,
		Target:         history[1], // the reversible commit at 100.0
		History:        history,
		HeadRootTree:   head,
		TargetRootTree: base,
	})
	if err != nil {
		t.Fatalf("RollbackTo: %v", err)
	}

	// EXACT ordering: 200.0#2, then 300.1#4, then 400.0#6. The side-branch
	// commit at 350 and the reversible rows must not appear; neither may the
	// target itself. Note #6 counts: it is an irreversible marker on this branch
	// strictly after the target, even though (per the schema CHECK) its
	// new_snap_id equals its base and so it never advanced the head.
	wantSeq := []int64{2, 4, 6}
	if len(plan.CrossedIrreversible) != len(wantSeq) {
		t.Fatalf("crossed count = %d, want %d: %+v",
			len(plan.CrossedIrreversible), len(wantSeq), plan.CrossedIrreversible)
	}
	for i, wantTxSeq := range wantSeq {
		got := plan.CrossedIrreversible[i]
		if got.TxSeq != wantTxSeq {
			t.Fatalf("crossed[%d].TxSeq = %d, want %d (full order %v)",
				i, got.TxSeq, wantTxSeq, crossedSeqs(plan.CrossedIrreversible))
		}
		if got.IsReversible {
			t.Fatalf("crossed[%d] is a reversible commit", i)
		}
		if got.BranchID != "main" {
			t.Fatalf("crossed[%d] is from branch %q", i, got.BranchID)
		}
	}
	if got := crossedSeqs(plan.CrossedIrreversible); got[0] != 2 || got[1] != 4 || got[2] != 6 {
		t.Fatalf("crossed order = %v, want [2 4 6]", got)
	}
	// The exact writer principals must be preserved for the confirmation UI.
	wantWriters := []string{"git.push", "curl", "app.x"}
	for i, want := range wantWriters {
		if got := plan.CrossedIrreversible[i].WriterPrincipal; got != want {
			t.Fatalf("writers[%d] = %q, want %q", i, got, want)
		}
	}
}

func crossedSeqs(rows []TxLogRow) []int64 {
	out := make([]int64, len(rows))
	for i, r := range rows {
		out[i] = r.TxSeq
	}
	return out
}

// TestRollbackToCompensationOpsExactSequence pins the rebind op list exactly.
func TestRollbackToCompensationOpsExactSequence(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()

	headRoot := buildSnapshot(t, trees, blobs, map[string]string{
		"same.txt":  "unchanged\n",
		"mod.txt":   "head version\n",
		"only-head": "new in head\n",
	})
	targetRoot := buildSnapshot(t, trees, blobs, map[string]string{
		"same.txt":    "unchanged\n",
		"mod.txt":     "target version\n",
		"only-target": "was deleted later\n",
	})

	history := []TxLogRow{
		{TxSeq: 1, BranchID: "main", HlcWallMs: 100, HlcCounter: 0, IsReversible: true, NewSnapID: "snap-target"},
		{TxSeq: 2, BranchID: "main", HlcWallMs: 200, HlcCounter: 0, IsReversible: true, NewSnapID: "snap-head"},
	}

	plan, err := RollbackTo(trees, RollbackInput{
		BranchID:       "main",
		HeadSnapID:     "snap-head",
		Target:         history[0],
		History:        history,
		HeadRootTree:   headRoot,
		TargetRootTree: targetRoot,
	})
	if err != nil {
		t.Fatalf("RollbackTo: %v", err)
	}

	if len(plan.Ops) != 3 {
		t.Fatalf("op count = %d, want 3: %+v", len(plan.Ops), plan.Ops)
	}
	// Lexicographic path order.
	wantPaths := []string{"mod.txt", "only-head", "only-target"}
	for i, want := range wantPaths {
		if plan.Ops[i].Path != want {
			t.Fatalf("ops[%d].Path = %q, want %q (order %v)",
				i, plan.Ops[i].Path, want, opPaths(plan.Ops))
		}
		if plan.Ops[i].Op != CompRebindPath {
			t.Fatalf("ops[%d].Op = %q, want %q", i, plan.Ops[i].Op, CompRebindPath)
		}
		if plan.Ops[i].Kind != KindFile {
			t.Fatalf("ops[%d].Kind = %q, want %q", i, plan.Ops[i].Kind, KindFile)
		}
	}
	// mod.txt rebinds to the TARGET's blob, not the head's.
	if plan.Ops[0].BlobHash == "" {
		t.Fatal("mod.txt op carries no blob pointer")
	}
	targetFlat, err := FlattenTree(trees, targetRoot)
	if err != nil {
		t.Fatalf("FlattenTree: %v", err)
	}
	if got, want := plan.Ops[0].BlobHash, hexOf(targetFlat["mod.txt"]); got != want {
		t.Fatalf("mod.txt pointer = %s, want the target blob %s", got, want)
	}
	// only-head must be rebound to ABSENT (empty pointer = delete).
	if plan.Ops[1].BlobHash != "" {
		t.Fatalf("only-head should rebind to absent, got %q", plan.Ops[1].BlobHash)
	}
	// only-target must be restored.
	if got, want := plan.Ops[2].BlobHash, hexOf(targetFlat["only-target"]); got != want {
		t.Fatalf("only-target pointer = %s, want %s", got, want)
	}
	// same.txt is untouched and must NOT appear.
	for _, op := range plan.Ops {
		if op.Path == "same.txt" {
			t.Fatal("unchanged path emitted a compensation op")
		}
	}
}

func opPaths(ops []CompensationOp) []string {
	out := make([]string, len(ops))
	for i, o := range ops {
		out[i] = o.Path
	}
	return out
}

// TestRollbackToRefusesAStaleHead pins the compare-and-swap.
func TestRollbackToRefusesAStaleHead(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	root := buildSnapshot(t, trees, blobs, map[string]string{"a": "1\n"})

	history := []TxLogRow{
		{TxSeq: 1, BranchID: "main", HlcWallMs: 100, IsReversible: true, NewSnapID: "snap-old"},
		{TxSeq: 2, BranchID: "main", HlcWallMs: 200, IsReversible: true, NewSnapID: "snap-newer"},
		{TxSeq: 3, BranchID: "main", HlcWallMs: 300, IsReversible: true, NewSnapID: "snap-newest"},
	}
	_, err := RollbackTo(trees, RollbackInput{
		BranchID:       "main",
		HeadSnapID:     "snap-newer", // stale: snap-newest landed after
		Target:         history[0],
		History:        history,
		HeadRootTree:   root,
		TargetRootTree: root,
	})
	if !errors.Is(err, ErrStaleBranch) {
		t.Fatalf("err = %v, want ErrStaleBranch", err)
	}
}

// TestRollbackToIsDeterministic pins purity: the same input yields a byte-identical
// plan, including the derived snapshot id.
func TestRollbackToIsDeterministic(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	head := buildSnapshot(t, trees, blobs, map[string]string{"a": "head\n"})
	target := buildSnapshot(t, trees, blobs, map[string]string{"a": "target\n"})
	history := []TxLogRow{
		{TxSeq: 1, BranchID: "main", HlcWallMs: 100, IsReversible: true, NewSnapID: "t"},
		{TxSeq: 2, BranchID: "main", HlcWallMs: 200, IsReversible: true, NewSnapID: "h"},
	}
	in := RollbackInput{
		BranchID: "main", HeadSnapID: "h", Target: history[0],
		History: history, HeadRootTree: head, TargetRootTree: target,
	}

	first, err := RollbackTo(trees, in)
	if err != nil {
		t.Fatalf("RollbackTo: %v", err)
	}
	second, err := RollbackTo(trees, in)
	if err != nil {
		t.Fatalf("RollbackTo (again): %v", err)
	}
	if first.NewSnapID != second.NewSnapID {
		t.Fatalf("derived snap id is not deterministic: %q vs %q", first.NewSnapID, second.NewSnapID)
	}
	if len(first.Ops) != len(second.Ops) {
		t.Fatalf("op counts differ: %d vs %d", len(first.Ops), len(second.Ops))
	}
	for i := range first.Ops {
		if first.Ops[i] != second.Ops[i] {
			t.Fatalf("ops[%d] differ: %+v vs %+v", i, first.Ops[i], second.Ops[i])
		}
	}
}

// TestRollbackToZeroCrossedWhenTargetIsHead pins the boundary.
func TestRollbackToZeroCrossedWhenTargetIsHead(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	root := buildSnapshot(t, trees, blobs, map[string]string{"a": "1\n"})
	history := []TxLogRow{
		{TxSeq: 1, BranchID: "main", HlcWallMs: 100, IsReversible: true, NewSnapID: "h"},
		{TxSeq: 2, BranchID: "main", HlcWallMs: 200, IsReversible: false, NewSnapID: "h"},
	}
	plan, err := RollbackTo(trees, RollbackInput{
		BranchID: "main", HeadSnapID: "h", Target: history[1],
		History: history, HeadRootTree: root, TargetRootTree: root,
	})
	if err != nil {
		t.Fatalf("RollbackTo: %v", err)
	}
	if len(plan.CrossedIrreversible) != 0 {
		t.Fatalf("target-is-head crossed %d irreversible commits, want 0", len(plan.CrossedIrreversible))
	}
	if len(plan.Ops) != 0 {
		t.Fatalf("rolling back to the head produced %d ops, want 0", len(plan.Ops))
	}
}

// TestForkIsIndependentAndSharesTrees pins the O(1) sharing property.
func TestForkIsIndependentAndSharesTrees(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	root := buildSnapshot(t, trees, blobs, map[string]string{"a": "1\n", "d/b": "2\n"})

	plan, err := Fork(ForkInput{
		SourceSnapID:    "snap-source",
		SourceRootTree:  root,
		TargetMountPath: "proj/fs_2",
		SessionID:       "sess-1",
	})
	if err != nil {
		t.Fatalf("Fork: %v", err)
	}
	if plan.SourceSnapID != "snap-source" {
		t.Fatalf("source = %q", plan.SourceSnapID)
	}
	// The copy starts identical: no new snapshot bytes are produced.
	if plan.NewSnapID != plan.SourceSnapID {
		t.Fatalf("new snap = %q, want the source snap (a fork starts identical)", plan.NewSnapID)
	}
	if plan.BranchID == "" || plan.CopyID == "" {
		t.Fatal("fork produced an empty branch or copy id")
	}
	if plan.BranchID == plan.CopyID {
		t.Fatal("branch id and copy id must differ")
	}
	if plan.TargetMountPath != "proj/fs_2" {
		t.Fatalf("mount path = %q", plan.TargetMountPath)
	}

	// A second fork of the same snapshot to a different mount is a distinct
	// branch.
	other, err := Fork(ForkInput{SourceSnapID: "snap-source", SourceRootTree: root, TargetMountPath: "proj/fs_3"})
	if err != nil {
		t.Fatalf("Fork(second): %v", err)
	}
	if other.BranchID == plan.BranchID {
		t.Fatal("two forks to different mounts share a branch id")
	}
	// Forking the same snapshot to the SAME mount is idempotent, not a collision
	// at the computation layer.
	again, err := Fork(ForkInput{SourceSnapID: "snap-source", SourceRootTree: root, TargetMountPath: "proj/fs_2"})
	if err != nil {
		t.Fatalf("Fork(repeat): %v", err)
	}
	if again != plan {
		t.Fatalf("repeated fork differs: %+v vs %+v", again, plan)
	}
}

func TestForkRejectsIncompleteInput(t *testing.T) {
	var root Hash
	if _, err := Fork(ForkInput{SourceRootTree: root, TargetMountPath: "m"}); !errors.Is(err, ErrMissingHistory) {
		t.Fatalf("missing source err = %v, want ErrMissingHistory", err)
	}
	if _, err := Fork(ForkInput{SourceSnapID: "s"}); !errors.Is(err, ErrMountPathCollision) {
		t.Fatalf("missing mount err = %v, want ErrMountPathCollision", err)
	}
}
