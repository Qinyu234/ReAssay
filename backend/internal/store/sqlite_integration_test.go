package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/reassay/reassay/internal/eh"
)

func TestBootstrapOnRealSQLite(t *testing.T) {
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatalf("ResolveSchemaDoc: %v", err)
	}
	dbPath := filepath.Join(t.TempDir(), "reassay.db")
	s, err := OpenSQLiteFile(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLiteFile: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })

	ctx := context.Background()
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if err := VerifySchema(ctx, s, mustSchemaBlocks(t, path)); err != nil {
		t.Fatalf("VerifySchema after Bootstrap: %v", err)
	}
}

func TestLoadTxLogRowsAndQueryWire(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatalf("ResolveSchemaDoc: %v", err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "eh.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if err := seedMinimalHistory(ctx, s.DB()); err != nil {
		t.Fatalf("seed: %v", err)
	}

	rows, err := LoadTxLogRows(ctx, s, TxLogFilter{WpID: "wp-test"})
	if err != nil {
		t.Fatalf("LoadTxLogRows: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rows[0].ChangedPathCount != 1 {
		t.Errorf("row0 changed_path_count = %d, want 1", rows[0].ChangedPathCount)
	}
	if rows[1].ChangedPathCount != 2 {
		t.Errorf("row1 changed_path_count = %d, want 2", rows[1].ChangedPathCount)
	}

	limit := 1
	res, err := eh.QueryWire(rows, eh.WireQueryParams{WPID: "wp-test", Limit: &limit})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 1 || !res.HasMore {
		t.Fatalf("QueryWire page: %+v", res)
	}
}

func TestLoadBranches(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatalf("ResolveSchemaDoc: %v", err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "branches.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if err := seedMinimalHistory(ctx, s.DB()); err != nil {
		t.Fatalf("seed: %v", err)
	}

	branches, err := LoadBranches(ctx, s, "wp-test")
	if err != nil {
		t.Fatalf("LoadBranches: %v", err)
	}
	if len(branches) != 2 {
		t.Fatalf("branches = %d, want 2", len(branches))
	}
	if branches[0].BranchID != "fork-a" || branches[0].ParentBranchID != "main" {
		t.Errorf("fork-a: %+v", branches[0])
	}
	if branches[1].BranchID != "main" || branches[1].ParentBranchID != "" {
		t.Errorf("main: %+v", branches[1])
	}
	if branches[1].HeadSnapID != "snap-1" || branches[1].ForkSnapID != "snap-0" {
		t.Errorf("main snaps: %+v", branches[1])
	}
	if branches[1].VersionSeq != 1 {
		t.Errorf("main version_seq = %d, want 1", branches[1].VersionSeq)
	}
}

func mustSchemaBlocks(t *testing.T, path string) []Block {
	t.Helper()
	blocks, err := Script(path)
	if err != nil {
		t.Fatal(err)
	}
	return blocks
}

// zeroTreeSHA is a valid 32-byte file_trees key for fixture inserts.
var zeroTreeSHA = make([]byte, 32)

// seedMinimalHistory inserts the smallest FK chain that allows two tx_log rows.
func seedMinimalHistory(ctx context.Context, db *sql.DB) error {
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
			`INSERT INTO branches (branch_id, wp_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			[]any{"fork-a", "wp-test", "main", "snap-0", "snap-1", int64(0)},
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
		{
			`INSERT INTO tx_log (wp_id, branch_id, base_snap_id, new_snap_id, writer_principal,
			 invocation_ids_json, write_set_json, hlc_wall_ms, hlc_counter)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			[]any{
				"wp-test", "main", "snap-1", "snap-1", "session:b",
				`["inv-2","inv-3"]`,
				`[{"os_path":"/b","op":"create"},{"os_path":"/c","op":"create"}]`,
				int64(200), int64(0),
			},
		},
	}
	for i, s := range stmts {
		if _, err := db.ExecContext(ctx, s.q, s.a...); err != nil {
			return fmt.Errorf("seed stmt %d: %w", i+1, err)
		}
	}
	return nil
}
