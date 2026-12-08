package main

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

func TestStoreBackendUnknownWorkspace(t *testing.T) {
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })

	sb := b.(*storeBackend)
	_, err = sb.ListBranches(context.Background(), gateway.ListBranchesParams{WPID: "missing"})
	if gateway.ErrCodeOf(err) != gateway.ErrUnknownWorkspace {
		t.Fatalf("branch.list code = %q, want %q", gateway.ErrCodeOf(err), gateway.ErrUnknownWorkspace)
	}
	_, err = sb.Query(context.Background(), gateway.QueryParams{WPID: "missing"})
	if gateway.ErrCodeOf(err) != gateway.ErrUnknownWorkspace {
		t.Fatalf("history.query code = %q, want %q", gateway.ErrCodeOf(err), gateway.ErrUnknownWorkspace)
	}
	_, err = sb.ListRoots(context.Background(), gateway.ListRootsParams{WPID: "missing"})
	if gateway.ErrCodeOf(err) != gateway.ErrUnknownWorkspace {
		t.Fatalf("workspace.list_roots code = %q, want %q", gateway.ErrCodeOf(err), gateway.ErrUnknownWorkspace)
	}
}

func TestStoreBackendEmptyWorkspace(t *testing.T) {
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })

	sqlite, err := store.OpenSQLiteFile(filepath.Join(dir, "reassay.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlite.Close() })
	if _, err := sqlite.Exec(context.Background(),
		`INSERT INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter)
		 VALUES (?, ?, ?, ?, ?)`,
		"w1", "test", "{}", 1, 0,
	); err != nil {
		t.Fatalf("seed workspace: %v", err)
	}

	sb := b.(*storeBackend)
	br, err := sb.ListBranches(context.Background(), gateway.ListBranchesParams{WPID: "w1"})
	if err != nil {
		t.Fatalf("branch.list: %v", err)
	}
	if len(br.Branches) != 0 {
		t.Fatalf("branches = %d, want 0", len(br.Branches))
	}
	q, err := sb.Query(context.Background(), gateway.QueryParams{WPID: "w1"})
	if err != nil {
		t.Fatalf("history.query: %v", err)
	}
	if len(q.Items) != 0 || q.HasMore {
		t.Fatalf("query = %+v, want empty page", q)
	}

	roots, err := sb.ListRoots(context.Background(), gateway.ListRootsParams{WPID: "w1"})
	if err != nil {
		t.Fatalf("workspace.list_roots: %v", err)
	}
	if len(roots.Roots) != 0 {
		t.Fatalf("roots = %d, want 0", len(roots.Roots))
	}
}

func TestStoreBackendListRoots(t *testing.T) {
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })

	sqlite, err := store.OpenSQLiteFile(filepath.Join(dir, "reassay.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlite.Close() })
	ctx := context.Background()
	if _, err := sqlite.Exec(ctx,
		`INSERT INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter)
		 VALUES (?, ?, ?, ?, ?)`,
		"w1", "test", "{}", 1, 0,
	); err != nil {
		t.Fatalf("seed workspace: %v", err)
	}
	if _, err := sqlite.Exec(ctx,
		`INSERT INTO meta_workspace_roots (wp_id, mount_path, host_path, mount_mode)
		 VALUES (?, ?, ?, ?)`,
		"w1", "proj/fs_1", "/host/proj", "live",
	); err != nil {
		t.Fatalf("seed root: %v", err)
	}

	sb := b.(*storeBackend)
	roots, err := sb.ListRoots(ctx, gateway.ListRootsParams{WPID: "w1"})
	if err != nil {
		t.Fatalf("ListRoots: %v", err)
	}
	if len(roots.Roots) != 1 {
		t.Fatalf("roots = %+v, want one meta root", roots.Roots)
	}
	got := roots.Roots[0]
	if got.MountPath != "proj/fs_1" || got.HostPath != "/host/proj" || !got.Live || got.IsPrivate != 1 {
		t.Fatalf("meta root = %+v, want live private mount", got)
	}
}
