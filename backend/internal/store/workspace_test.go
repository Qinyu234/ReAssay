package store

import (
	"context"
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

func TestWorkspaceExistsAndLoadRoots(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatalf("ResolveSchemaDoc: %v", err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "workspace.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if err := seedMinimalHistory(ctx, s.DB()); err != nil {
		t.Fatalf("seed history: %v", err)
	}
	if err := seedWorkspaceRoots(ctx, s.DB()); err != nil {
		t.Fatalf("seed roots: %v", err)
	}

	ok, err := WorkspaceExists(ctx, s, "wp-test")
	if err != nil || !ok {
		t.Fatalf("exists wp-test: ok=%v err=%v", ok, err)
	}
	ok, err = WorkspaceExists(ctx, s, "missing")
	if err != nil || ok {
		t.Fatalf("missing wp: ok=%v err=%v", ok, err)
	}

	roots, err := LoadWorkspaceRoots(ctx, s, "wp-test")
	if err != nil {
		t.Fatalf("LoadWorkspaceRoots: %v", err)
	}
	if len(roots) != 3 {
		t.Fatalf("roots = %+v, want 3", roots)
	}
	if roots[0].MountPath != "a/fs_1" || roots[0].Live != true || roots[0].HostPath != "/host/a" {
		t.Errorf("roots[0] = %+v", roots[0])
	}
	if roots[1].MountPath != "m/fork" || roots[1].Live != false || roots[1].CopyOfSnapID != "snap-0" || roots[1].HostPath != "" {
		t.Errorf("roots[1] = %+v", roots[1])
	}
	if roots[2].MountPath != "z/fs_2" {
		t.Errorf("roots[2] = %+v", roots[2])
	}

	empty, err := LoadWorkspaceRoots(ctx, s, "wp-empty")
	if err != nil {
		t.Fatalf("empty wp roots: %v", err)
	}
	if empty == nil || len(empty) != 0 {
		t.Fatalf("empty slice = %v, want non-nil len 0", empty)
	}
}

func seedWorkspaceRoots(ctx context.Context, db *sql.DB) error {
	stmts := []struct {
		q string
		a []any
	}{
		{
			`INSERT INTO meta_workspace_roots (wp_id, mount_path, host_path, mount_mode)
			 VALUES (?, ?, ?, ?)`,
			[]any{"wp-test", "z/fs_2", "/host/z", "live"},
		},
		{
			`INSERT INTO meta_workspace_roots (wp_id, mount_path, host_path, mount_mode)
			 VALUES (?, ?, ?, ?)`,
			[]any{"wp-test", "a/fs_1", "/host/a", "live"},
		},
		{
			`INSERT INTO workspace_copy_mounts (copy_id, wp_id, mount_path, branch_id, source_snap_id,
			 created_hlc_wall_ms, created_hlc_counter)
			 VALUES (?, ?, ?, ?, ?, ?, ?)`,
			[]any{"copy-1", "wp-test", "m/fork", "main", "snap-0", int64(1), int64(0)},
		},
		{
			`INSERT INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter, is_private)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			[]any{"wp-empty", "empty", "{}", int64(1), int64(0), 0},
		},
	}
	for i, s := range stmts {
		if _, err := db.ExecContext(ctx, s.q, s.a...); err != nil {
			return fmt.Errorf("seed roots stmt %d: %w", i+1, err)
		}
	}
	return nil
}
