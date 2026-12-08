package main

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

func TestStoreBackendHistoryReconstructAndDiff(t *testing.T) {
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })

	ctx := context.Background()
	sb := b.(*storeBackend)
	sqlite, err := store.OpenSQLiteFile(filepath.Join(dir, "reassay.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlite.Close() })
	if err := store.SeedHistoryFixture(ctx, sqlite, dir); err != nil {
		t.Fatal(err)
	}

	rec, err := sb.Reconstruct(ctx, gateway.ReconstructParams{SnapID: "snap-a", Path: "proj/a.txt"})
	if err != nil {
		t.Fatalf("Reconstruct file: %v", err)
	}
	if rec.File == nil || rec.File.Truncated {
		t.Fatalf("file = %+v", rec.File)
	}

	diff, err := sb.Diff(ctx, gateway.DiffParams{
		Object: gateway.DiffObject{Kind: "workspace", Ref: "wp-test"},
		A:      gateway.SnapRef{SnapID: "snap-a"},
		B:      gateway.SnapRef{SnapID: "snap-b"},
	})
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if len(diff.ChangedPaths) != 1 || diff.ChangedPaths[0].Path != "proj/a.txt" {
		t.Fatalf("changed = %+v", diff.ChangedPaths)
	}
}

func TestStoreBackendFSCatAndSedR(t *testing.T) {
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	b, closeFn, err := openStoreBackend(context.Background(), dir, devSeedConfig{}, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })

	ctx := context.Background()
	sb := b.(*storeBackend)
	sqlite, err := store.OpenSQLiteFile(filepath.Join(dir, "reassay.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sqlite.Close() })
	if err := store.SeedHistoryFixture(ctx, sqlite, dir); err != nil {
		t.Fatal(err)
	}

	cat, err := sb.Cat(ctx, gateway.CatParams{
		Path:       "mount/fs_1/proj/a.txt",
		BaseSnapID: "snap-a",
	})
	if err != nil {
		t.Fatalf("Cat: %v", err)
	}
	if cat.Truncated {
		t.Fatalf("cat truncated")
	}

	sed, err := sb.SedRange(ctx, gateway.SedRangeParams{
		Path:       "mount/fs_1/proj/a.txt",
		BaseSnapID: "snap-a",
		StartLine:  2,
		EndLine:    2,
	})
	if err != nil {
		t.Fatalf("SedRange: %v", err)
	}
	if len(sed.Lines) != 1 || sed.Lines[0] != "line2" || sed.TotalLines != 2 {
		t.Fatalf("sed = %+v", sed)
	}
	_, _ = json.Marshal(cat)
}
