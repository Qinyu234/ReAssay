package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/reassay/reassay/internal/eh"
)

func TestCommitTxLogEndToEnd(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "commit.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatal(err)
	}
	if err := seedCommitFixture(ctx, s.DB()); err != nil {
		t.Fatal(err)
	}
	const stagedID = "tx-commit-1"
	if err := seedStagedTurn(ctx, s.DB(), stagedID,
		`[{"kind":"ContentRead","os_path":"/z"}]`, time.Now().Add(time.Hour).UnixMilli()); err != nil {
		t.Fatal(err)
	}
	// Re-stage at snap-1 (head) for a fresh commit base.
	if _, err := s.Exec(ctx, `UPDATE staged_reads SET base_snap_id = ? WHERE tx_id = ?`, "snap-1", stagedID); err != nil {
		t.Fatal(err)
	}

	dbTx, err := s.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UnixMilli()
	turn, err := LoadStagedTurn(ctx, dbTx, stagedID, now)
	if err != nil {
		_ = dbTx.Rollback()
		t.Fatal(err)
	}
	since, err := LoadWritesSince(ctx, dbTx, WritesSinceFilter{
		WpID: turn.WpID, BranchID: turn.BranchID, BaseSnapID: turn.BaseSnapID,
	})
	if err != nil {
		_ = dbTx.Rollback()
		t.Fatal(err)
	}
	write := eh.WriteOp{Path: "/d", Op: eh.OpCreate}
	reader := turn.Txn.AddWriteConflictRange(write)
	if err := eh.Validate(reader, since); err != nil {
		_ = dbTx.Rollback()
		t.Fatalf("validate before commit: %v", err)
	}
	res, err := CommitTxLog(ctx, dbTx, TxCommit{
		WpID: turn.WpID, BranchID: turn.BranchID, BaseSnapID: turn.BaseSnapID,
		NewSnapID: "snap-2", StagedTxID: stagedID, WriterPrincipal: "session:test",
		HlcWallMs: 300, HlcCounter: 0,
		InvocationIDs: []string{"inv-new"},
		WriteSet:      []eh.WriteOp{write},
		ReadSet:       turn.Txn.Reads,
	})
	if err != nil {
		_ = dbTx.Rollback()
		t.Fatal(err)
	}
	if err := dbTx.Commit(); err != nil {
		t.Fatal(err)
	}
	if res.TxSeq != 2 || res.NewSnapID != "snap-2" {
		t.Fatalf("result = %+v", res)
	}

	after, err := LoadWritesSince(ctx, s, WritesSinceFilter{
		WpID: "wp-test", BranchID: "main", BaseSnapID: "snap-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(after) != 1 {
		t.Fatalf("writes since snap-1 after commit = %d, want 1", len(after))
	}
	if len(after[0].Writes) != 1 || after[0].Writes[0].Path != "/d" {
		t.Fatalf("new write set = %+v", after[0].Writes)
	}
	_, err = LoadStagedTurn(ctx, s, stagedID, now)
	if !errors.Is(err, ErrStagedReadMissing) {
		t.Fatalf("staged should be gone: %v", err)
	}
}

func seedCommitFixture(ctx context.Context, db *sql.DB) error {
	stmts := []struct {
		q string
		a []any
	}{
		{
			`INSERT INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter)
			 VALUES (?, ?, ?, ?, ?)`,
			[]any{"wp-test", "test", "{}", int64(1), int64(0)},
		},
		{
			`INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`,
			[]any{zeroTreeSHA, `{}`},
		},
		{
			`INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
			 VALUES (?, ?, NULL, ?, ?, ?)`,
			[]any{"snap-0", "wp-test", zeroTreeSHA, int64(1), int64(0)},
		},
		{
			`INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			[]any{"snap-1", "wp-test", "snap-0", zeroTreeSHA, int64(2), int64(0)},
		},
		{
			`INSERT INTO branches (branch_id, wp_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq)
			 VALUES (?, ?, NULL, ?, ?, ?)`,
			[]any{"main", "wp-test", "snap-0", "snap-1", int64(1)},
		},
		{
			`INSERT INTO tx_log (wp_id, branch_id, base_snap_id, new_snap_id, writer_principal,
			 invocation_ids_json, write_set_json, hlc_wall_ms, hlc_counter)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			[]any{
				"wp-test", "main", "snap-0", "snap-1", "session:a",
				`["inv-1"]`, `[{"os_path":"/a","op":"modify"}]`, int64(100), int64(0),
			},
		},
	}
	for i, s := range stmts {
		if _, err := db.ExecContext(ctx, s.q, s.a...); err != nil {
			return fmt.Errorf("seed commit stmt %d: %w", i+1, err)
		}
	}
	return nil
}
