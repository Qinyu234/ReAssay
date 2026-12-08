package history

import (
	"fmt"
	"sort"
)

const (
	CompRebindPath = "comp.rebind_path"

	CompSetDir = "comp.set_dir"

	CompSetBranchHead = "comp.set_branch_head"
)

type CompensationOp struct {
	Op string `json:"op"`

	Path string `json:"path,omitempty"`

	Kind string `json:"kind,omitempty"`

	BlobHash string `json:"blob_sha256,omitempty"`
	TreeHash string `json:"tree_sha256,omitempty"`

	BranchID string `json:"branch_id,omitempty"`
	SnapID   string `json:"snap_id,omitempty"`
}

type RollbackPlan struct {
	NewSnapID string

	TargetSnapID string

	Ops []CompensationOp

	CrossedIrreversible []TxLogRow
}

type RollbackInput struct {
	BranchID string

	HeadSnapID string

	Target TxLogRow

	History []TxLogRow

	HeadRootTree Hash

	TargetRootTree Hash
}

func RollbackTo(loader TreeLoader, in RollbackInput) (RollbackPlan, error) {
	if err := assertBranchHead(in); err != nil {
		return RollbackPlan{}, err
	}

	headTree, err := FlattenTree(loader, in.HeadRootTree)
	if err != nil {
		return RollbackPlan{}, fmt.Errorf("history: rollback head: %w", err)
	}
	targetTree, err := FlattenTree(loader, in.TargetRootTree)
	if err != nil {
		return RollbackPlan{}, fmt.Errorf("history: rollback target: %w", err)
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

		ops = append(ops, op)
	}
	return ops
}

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

func hexOf(h Hash) string {
	const hexDigits = "0123456789abcdef"
	var buf [64]byte
	for i, b := range h {
		buf[i*2] = hexDigits[b>>4]
		buf[i*2+1] = hexDigits[b&0xf]
	}
	return string(buf[:])
}

func DerivedSnapID(purpose, a, b string) string {
	h := HashOf([]byte(purpose + "\x00" + a + "\x00" + b))
	return purpose + "-" + hexOf(h)[:32]
}

type ForkPlan struct {
	BranchID        string
	CopyID          string
	SourceSnapID    string
	NewSnapID       string
	TargetMountPath string
}

type ForkInput struct {
	SourceSnapID string

	SourceRootTree Hash

	TargetMountPath string

	SessionID string
}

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

var ErrMountPathCollision = fmt.Errorf("history: mount path collision")
