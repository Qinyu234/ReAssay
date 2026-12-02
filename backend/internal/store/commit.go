package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/reassay/reassay/internal/eh"
)

// ErrCommit reports a Phase-2 commit failure.
var ErrCommit = errors.New("store: commit tx_log")

// ErrStaleBranchHead reports a branch head that moved away from BaseSnapID.
var ErrStaleBranchHead = errors.New("store: stale branch head")

// TxCommit is one reversible Phase-2 batch after eh.Validate succeeds.
type TxCommit struct {
	WpID, BranchID, BaseSnapID, NewSnapID string
	StagedTxID                            string // staged_reads row to delete on success
	WriterPrincipal                       string
	HlcWallMs                             int64
	HlcCounter                            int64
	InvocationIDs                         []string
	WriteSet                              []eh.WriteOp
	ReadSet                               []eh.Predicate // usually from staged_reads
	// RootTreeSHA256 is the new snapshot Merkle root; nil reuses the base snap's tree.
	RootTreeSHA256 []byte
	// CompensationOps optional forward-comp ops (eh.rollback_to); default [].
	CompensationOps []eh.CompensationOp
	// IsReversible defaults to 1 when unset (0); set 1 explicitly for normal commits.
	IsReversible      int // 0 or 1; CommitTxLog forces 1 unless AllowIrreversible
	AllowIrreversible bool
}

// TxCommitResult is the append-only tx_log row identity.
type TxCommitResult struct {
	TxSeq     int64
	NewSnapID string
}

// CommitTxLog appends snapshots + tx_log and advances branches.head_snap_id
// inside an open BEGIN IMMEDIATE transaction.
//
// reassayd:
//
//	tx, _ := sqlite.BeginTx(ctx)
//	turn, _ := store.LoadStagedTurn(ctx, tx, id, now)
//	since, _ := store.LoadWritesSince(ctx, tx, filter)
//	reader := turn.Txn.AddWriteConflictRange(...)
//	if err := eh.Validate(reader, since); err != nil { rollback }
//	res, err := store.CommitTxLog(ctx, tx, store.TxCommit{...})
//	tx.Commit()
func CommitTxLog(ctx context.Context, tx Tx, c TxCommit) (TxCommitResult, error) {
	if err := validateTxCommit(c); err != nil {
		return TxCommitResult{}, err
	}
	head, ver, err := branchHead(ctx, tx, c.WpID, c.BranchID)
	if err != nil {
		return TxCommitResult{}, err
	}
	if head != c.BaseSnapID {
		return TxCommitResult{}, fmt.Errorf("%w: head %q, base %q", ErrStaleBranchHead, head, c.BaseSnapID)
	}
	rootTree, err := resolveRootTree(ctx, tx, c)
	if err != nil {
		return TxCommitResult{}, err
	}
	if err := ensureFileTree(ctx, tx, rootTree); err != nil {
		return TxCommitResult{}, err
	}
	if err := insertSnapshot(ctx, tx, c, rootTree); err != nil {
		return TxCommitResult{}, err
	}
	txSeq, err := insertTxLog(ctx, tx, c)
	if err != nil {
		return TxCommitResult{}, err
	}
	if _, err := tx.Exec(ctx,
		`UPDATE branches SET head_snap_id = ?, version_seq = ? WHERE wp_id = ? AND branch_id = ?`,
		c.NewSnapID, ver+1, c.WpID, c.BranchID,
	); err != nil {
		return TxCommitResult{}, fmt.Errorf("%w: advance branch: %v", ErrCommit, err)
	}
	if c.StagedTxID != "" {
		if _, err := tx.Exec(ctx, `DELETE FROM staged_reads WHERE tx_id = ?`, c.StagedTxID); err != nil {
			return TxCommitResult{}, fmt.Errorf("%w: delete staged_reads: %v", ErrCommit, err)
		}
	}
	return TxCommitResult{TxSeq: txSeq, NewSnapID: c.NewSnapID}, nil
}

func validateTxCommit(c TxCommit) error {
	switch {
	case c.WpID == "", c.BranchID == "", c.BaseSnapID == "", c.NewSnapID == "":
		return fmt.Errorf("%w: wp_id, branch_id, base_snap_id and new_snap_id are required", ErrCommit)
	case c.BaseSnapID == c.NewSnapID:
		return fmt.Errorf("%w: reversible commit requires base_snap_id <> new_snap_id", ErrCommit)
	case c.WriterPrincipal == "":
		return fmt.Errorf("%w: writer_principal is required", ErrCommit)
	case c.HlcWallMs < 0:
		return fmt.Errorf("%w: negative hlc_wall_ms", ErrCommit)
	}
	for i, w := range c.WriteSet {
		if err := eh.ValidateWriteOp(w); err != nil {
			return fmt.Errorf("%w: write_set[%d]: %v", ErrCommit, i, err)
		}
	}
	for i, p := range c.ReadSet {
		if p.Path == "" || p.Kind == "" {
			return fmt.Errorf("%w: read_set[%d] invalid", ErrCommit, i)
		}
	}
	return nil
}

func branchHead(ctx context.Context, tx Tx, wpID, branchID string) (head string, version int64, err error) {
	err = tx.QueryRow(ctx,
		`SELECT head_snap_id, version_seq FROM branches WHERE wp_id = ? AND branch_id = ?`,
		wpID, branchID,
	).Scan(&head, &version)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", 0, fmt.Errorf("%w: branch %q", ErrCommit, branchID)
		}
		return "", 0, fmt.Errorf("%w: branch head: %v", ErrCommit, err)
	}
	return head, version, nil
}

func resolveRootTree(ctx context.Context, tx Tx, c TxCommit) ([]byte, error) {
	if len(c.RootTreeSHA256) == 32 {
		return append([]byte(nil), c.RootTreeSHA256...), nil
	}
	var root []byte
	err := tx.QueryRow(ctx,
		`SELECT root_tree_sha256 FROM snapshots WHERE wp_id = ? AND snap_id = ?`,
		c.WpID, c.BaseSnapID,
	).Scan(&root)
	if err != nil {
		return nil, fmt.Errorf("%w: base snapshot tree: %v", ErrCommit, err)
	}
	return root, nil
}

func ensureFileTree(ctx context.Context, tx Tx, tree []byte) error {
	const q = `INSERT OR IGNORE INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`
	if _, err := tx.Exec(ctx, q, tree, `{}`); err != nil {
		return fmt.Errorf("%w: file_trees: %v", ErrCommit, err)
	}
	return nil
}

func insertSnapshot(ctx context.Context, tx Tx, c TxCommit, rootTree []byte) error {
	const q = `INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
		VALUES (?, ?, ?, ?, ?, ?)`
	_, err := tx.Exec(ctx, q, c.NewSnapID, c.WpID, c.BaseSnapID, rootTree, c.HlcWallMs, c.HlcCounter)
	if err != nil {
		return fmt.Errorf("%w: snapshots: %v", ErrCommit, err)
	}
	return nil
}

func insertTxLog(ctx context.Context, tx Tx, c TxCommit) (int64, error) {
	inv, err := json.Marshal(coalesceStrings(c.InvocationIDs))
	if err != nil {
		return 0, err
	}
	reads, err := json.Marshal(c.ReadSet)
	if err != nil {
		return 0, err
	}
	writes, err := json.Marshal(c.WriteSet)
	if err != nil {
		return 0, err
	}
	comp, err := json.Marshal(coalesceComp(c.CompensationOps))
	if err != nil {
		return 0, err
	}
	rev := 1
	if c.AllowIrreversible && c.IsReversible == 0 {
		rev = 0
	}
	const q = `INSERT INTO tx_log (wp_id, branch_id, base_snap_id, new_snap_id, writer_principal,
		invocation_ids_json, read_set_json, write_set_json, forward_ops_json, compensation_ops_json,
		hlc_wall_ms, hlc_counter, is_reversible)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, '[]', ?, ?, ?, ?)`
	res, err := tx.Exec(ctx, q,
		c.WpID, c.BranchID, c.BaseSnapID, c.NewSnapID, c.WriterPrincipal,
		string(inv), string(reads), string(writes), string(comp),
		c.HlcWallMs, c.HlcCounter, rev,
	)
	if err != nil {
		return 0, fmt.Errorf("%w: tx_log: %v", ErrCommit, err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%w: tx_seq: %v", ErrCommit, err)
	}
	return id, nil
}

func coalesceStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func coalesceComp(in []eh.CompensationOp) []eh.CompensationOp {
	if in == nil {
		return []eh.CompensationOp{}
	}
	return in
}
