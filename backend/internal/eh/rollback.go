package eh

import (
	"fmt"
	"sort"
)

// Rollback and fork computation.
//
// Neither function writes anything. docs/research/storage_history.md item 11
// keeps tx_log linear and append-only, so rollback is a *forward compensating
// commit*: the functions below compute the ops and snapshots to commit, and the
// gateway performs the INSERT. Fork likewise returns the records an eh.fork
// should insert into branches / workspace_copy_mounts.

// Compensation op kinds, matching tx_log.compensation_ops_json's documented
// vocabulary (schema_and_contracts.md §1.2: comp.rebind_path / comp.set_dir /
// comp.set_branch_head).
const (
	// CompRebindPath rebinds a path to a CAS pointer (file blob or dir tree).
	CompRebindPath = "comp.rebind_path"
	// CompSetDir sets a directory's entry set.
	CompSetDir = "comp.set_dir"
	// CompSetBranchHead moves a branch head.
	CompSetBranchHead = "comp.set_branch_head"
)

// CompensationOp is one entry of compensation_ops_json.
type CompensationOp struct {
	Op string `json:"op"`
	// Path is the workspace-relative path the op rebinds.
	Path string `json:"path,omitempty"`
	// Kind is "file" or "dir" for CompRebindPath.
	Kind string `json:"kind,omitempty"`
	// BlobHash / TreeHash are the CAS pointers, hex-encoded.
	BlobHash string `json:"blob_sha256,omitempty"`
	TreeHash string `json:"tree_sha256,omitempty"`
	// BranchID / SnapID drive CompSetBranchHead.
	BranchID string `json:"branch_id,omitempty"`
	SnapID   string `json:"snap_id,omitempty"`
}

// RollbackPlan is the computed forward compensating commit.
type RollbackPlan struct {
	// NewSnapID is the snapshot the compensating commit produces. It is derived
	// from the target root tree so the plan is a pure function (recomputing it
	// yields the same id).
	NewSnapID string
	// TargetSnapID is the snapshot being restored.
	TargetSnapID string
	// Ops are the CAS pointer rebinds, one per path that differs.
	Ops []CompensationOp
	// CrossedIrreversible lists every irreversible commit between the target
	// and the current head, in ascending (hlc, tx_seq) order. api_contract.md
	// §1.2 returns these so the human can confirm; the ordering is the order the
	// human would have to reason about them.
	CrossedIrreversible []TxLogRow
}

// RollbackInput is everything RollbackTo needs.
type RollbackInput struct {
	// BranchID is the branch being rewound.
	BranchID string
	// HeadSnapID is the branch's current head; the caller asserts it has not
	// moved (ErrStaleBranch otherwise).
	HeadSnapID string
	// Target is the commit to return to.
	Target TxLogRow
	// History is the branch's tx_log rows.
	History []TxLogRow
	// HeadRootTree is the root tree of HeadSnapID.
	HeadRootTree Hash
	// TargetRootTree is the root tree of Target.NewSnapID.
	TargetRootTree Hash
}

// RollbackTo computes the forward compensating commit that rewinds a branch to
// target.
//
// # Crossed irreversible
//
// A commit is "crossed" when it sits strictly after the target and at or before
// the head, has is_reversible = 0, and is on the same branch. They are returned
// in ascending (hlc_wall_ms, hlc_counter, tx_seq) order — the order they
// actually happened — because that is the order in which the human must confirm
// external side effects were acceptable. Returning them unsorted would invite a
// UI that shows the most recent first and buries the earliest.
//
// # Staleness
//
// The caller supplies the head it believes is current. If the history contains a
// later commit on the branch, the plan is refused with ErrStaleBranch instead of
// silently rewinding a head someone else moved — the compare-and-swap that
// concurrency.md §2 requires.
func RollbackTo(loader TreeLoader, in RollbackInput) (RollbackPlan, error) {
	if err := assertBranchHead(in); err != nil {
		return RollbackPlan{}, err
	}

	headTree, err := FlattenTree(loader, in.HeadRootTree)
	if err != nil {
		return RollbackPlan{}, fmt.Errorf("eh: rollback head: %w", err)
	}
	targetTree, err := FlattenTree(loader, in.TargetRootTree)
	if err != nil {
		return RollbackPlan{}, fmt.Errorf("eh: rollback target: %w", err)
	}

	ops := rebindOps(headTree, targetTree)
	crossed := crossedIrreversible(in.History, in.Target.Key(), in.BranchID)

	return RollbackPlan{
		NewSnapID:           DerivedSnapID("rollback", in.Target.NewSnapID, in.HeadSnapID),
		TargetSnapID:        in.Target.NewSnapID,
		Ops:                 ops,
		CrossedIrreversible: crossed,
	}, nil
}

// rebindOps computes the minimal pointer rebinds turning head into target.
//
// Only paths whose blob differs are rebound; a path present in one tree and
// absent in the other becomes a rebind to the absent state, which the gateway
// applies as a delete. Paths are emitted in lexicographic order so a plan is
// reproducible and a test can assert the exact sequence.
func rebindOps(head, target map[string]Hash) []CompensationOp {
	paths := unionPaths(head, target)
	ops := make([]CompensationOp, 0, len(paths))
	for _, p := range paths {
		oldH, inHead := head[p]
		newH, inTarget := target[p]
		if inHead && inTarget && oldH == newH {
			continue
		}
		op := CompensationOp{Op: CompRebindPath, Path: p, Kind: KindFile}
		if inTarget {
			op.BlobHash = hexOf(newH)
		}
		// An absent target hash means "this file must not exist"; the empty
		// pointer is the documented delete form of comp.rebind_path.
		ops = append(ops, op)
	}
	return ops
}

// assertBranchHead refuses a plan whose believed head is no longer the branch's
// newest commit.
func assertBranchHead(in RollbackInput) error {
	latest, ok := latestCommitOn(in.History, in.BranchID)
	if !ok {
		return fmt.Errorf("%w: branch %q has no history", ErrMissingHistory, in.BranchID)
	}
	if latest.NewSnapID != in.HeadSnapID {
		return fmt.Errorf("%w: branch %q head is %s, caller believed %s",
			ErrStaleBranch, in.BranchID, latest.NewSnapID, in.HeadSnapID)
	}
	return nil
}

// latestCommitOn returns the highest-keyed commit on branch.
func latestCommitOn(history []TxLogRow, branch string) (TxLogRow, bool) {
	var best TxLogRow
	var found bool
	for _, r := range history {
		if r.BranchID != branch {
			continue
		}
		if !found || best.Key().Before(r.Key()) {
			best, found = r, true
		}
	}
	return best, found
}

// crossedIrreversible returns the irreversible commits strictly after targetKey
// on branch, ordered ascending.
func crossedIrreversible(history []TxLogRow, targetKey Key, branch string) []TxLogRow {
	var out []TxLogRow
	for _, r := range history {
		if r.BranchID != branch || r.IsReversible {
			continue
		}
		if r.Key().Compare(targetKey) <= 0 {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Key().Before(out[j].Key()) })
	return out
}

// hexOf renders a hash as lowercase hex.
func hexOf(h Hash) string {
	const hexDigits = "0123456789abcdef"
	var buf [64]byte
	for i, b := range h {
		buf[i*2] = hexDigits[b>>4]
		buf[i*2+1] = hexDigits[b&0xf]
	}
	return string(buf[:])
}

// DerivedSnapID builds a deterministic snapshot id from its inputs.
//
// Snapshot ids are opaque text in the schema, so deriving them from content
// keeps eh pure: recomputing a plan yields the same id, which is what lets a
// caller retry a rollback without minting a second snapshot.
func DerivedSnapID(purpose, a, b string) string {
	h := HashOf([]byte(purpose + "\x00" + a + "\x00" + b))
	return purpose + "-" + hexOf(h)[:32]
}

// ForkPlan is the record set an eh.fork must insert.
type ForkPlan struct {
	BranchID        string
	CopyID          string
	SourceSnapID    string
	NewSnapID       string
	TargetMountPath string
}

// ForkInput is everything Fork needs.
type ForkInput struct {
	// SourceSnapID is the snapshot being forked.
	SourceSnapID string
	// SourceRootTree is that snapshot's root tree; the fork starts as an
	// identical tree, so the new branch shares every blob and subtree (O(1)
	// structural sharing, docs/execution_history.md §1).
	SourceRootTree Hash
	// TargetMountPath is the virtual mount path for the isolated copy.
	TargetMountPath string
	// SessionID is the session that requested the fork.
	SessionID string
}

// Fork computes the branch + copy-mount records for an independent copy.
//
// docs/execution_history.md §2: eh.fork pulls out an independent copy branch
// recorded in workspace_copy_mounts, never mutating meta_workspace_roots. The
// new branch's head equals its fork point, so the copy is initially identical
// to the source snapshot — the copy-on-write property that makes fork O(1).
func Fork(in ForkInput) (ForkPlan, error) {
	if in.SourceSnapID == "" {
		return ForkPlan{}, fmt.Errorf("%w: fork without a source snapshot", ErrMissingHistory)
	}
	if in.TargetMountPath == "" {
		return ForkPlan{}, fmt.Errorf("%w: fork without a target mount path", ErrMountPathCollision)
	}
	return ForkPlan{
		BranchID:        DerivedSnapID("branch", in.SourceSnapID, in.TargetMountPath),
		CopyID:          DerivedSnapID("copy", in.SourceSnapID, in.TargetMountPath),
		SourceSnapID:    in.SourceSnapID,
		NewSnapID:       in.SourceSnapID,
		TargetMountPath: in.TargetMountPath,
	}, nil
}

// ErrMountPathCollision reports a fork target that already exists.
var ErrMountPathCollision = fmt.Errorf("eh: mount path collision")
