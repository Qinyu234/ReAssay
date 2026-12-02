package store

import (
	"context"
	"fmt"

	"github.com/reassay/reassay/internal/cas"
)

// SeedEHFixture inserts a minimal workspace with two snapshots and one changed file
// at proj/a.txt for eh.diff / fs_cat integration tests.
func SeedEHFixture(ctx context.Context, q Querier, dataDir string) error {
	bs, err := OpenCASBlobStore(dataDir)
	if err != nil {
		return err
	}
	contentA := []byte("line1\nline2")
	contentB := []byte("line1\nchanged")
	blobA, err := bs.Put(contentA)
	if err != nil {
		return err
	}
	blobB, err := bs.Put(contentB)
	if err != nil {
		return err
	}
	projA := cas.Tree{Entries: []cas.Entry{{Name: "a.txt", Kind: cas.KindFile, Hash: blobA}}}
	projB := cas.Tree{Entries: []cas.Entry{{Name: "a.txt", Kind: cas.KindFile, Hash: blobB}}}
	rootA := cas.Tree{Entries: []cas.Entry{{Name: "proj", Kind: cas.KindDir, Hash: projA.Hash()}}}
	rootB := cas.Tree{Entries: []cas.Entry{{Name: "proj", Kind: cas.KindDir, Hash: projB.Hash()}}}
	trees := []cas.Tree{projA, projB, rootA, rootB}

	stmts := []struct {
		q string
		a []any
	}{
		{
			`INSERT OR IGNORE INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter)
			 VALUES (?, ?, ?, ?, ?)`,
			[]any{"wp-test", "test", "{}", int64(1), int64(0)},
		},
		{
			`INSERT OR IGNORE INTO meta_workspace_roots (wp_id, mount_path, host_path, mount_mode)
			 VALUES (?, ?, ?, ?)`,
			[]any{"wp-test", "mount/fs_1", "/tmp/host", "live"},
		},
	}
	for _, s := range stmts {
		if _, err := q.Exec(ctx, s.q, s.a...); err != nil {
			return fmt.Errorf("seed stmt: %w", err)
		}
	}
	for _, tr := range trees {
		raw, err := tr.EntriesJSON()
		if err != nil {
			return err
		}
		h := tr.Hash()
		if _, err := q.Exec(ctx,
			`INSERT OR IGNORE INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`,
			h[:], string(raw),
		); err != nil {
			return fmt.Errorf("seed tree: %w", err)
		}
	}
	rows := []struct {
		q string
		a []any
	}{
		{
			`INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
			 VALUES (?, ?, NULL, ?, ?, ?)`,
			func() []any {
				h := rootA.Hash()
				return []any{"snap-a", "wp-test", h[:], int64(10), int64(0)}
			}(),
		},
		{
			`INSERT INTO snapshots (snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			func() []any {
				h := rootB.Hash()
				return []any{"snap-b", "wp-test", "snap-a", h[:], int64(20), int64(0)}
			}(),
		},
		{
			`INSERT INTO branches (branch_id, wp_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq)
			 VALUES (?, ?, NULL, ?, ?, ?)`,
			[]any{"main", "wp-test", "snap-a", "snap-b", int64(1)},
		},
		{
			`INSERT INTO tx_log (wp_id, branch_id, base_snap_id, new_snap_id, writer_principal,
			 invocation_ids_json, write_set_json, hlc_wall_ms, hlc_counter)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			[]any{"wp-test", "main", "snap-a", "snap-b", "session:a",
				`[]`, `[{"os_path":"/proj/a.txt","op":"modify"}]`, int64(20), int64(0)},
		},
	}
	for _, row := range rows {
		if _, err := q.Exec(ctx, row.q, row.a...); err != nil {
			return fmt.Errorf("seed row: %w", err)
		}
	}
	return nil
}
