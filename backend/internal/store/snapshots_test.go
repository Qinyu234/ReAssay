package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestLoadSnapshot(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "snap.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatal(err)
	}
	if err := seedMinimalHistory(ctx, s.DB()); err != nil {
		t.Fatal(err)
	}
	row, err := LoadSnapshot(ctx, s, "wp-test", "snap-1")
	if err != nil {
		t.Fatalf("LoadSnapshot: %v", err)
	}
	if row.WpID != "wp-test" || row.SnapID != "snap-1" || row.ParentSnapID != "snap-0" {
		t.Fatalf("row = %+v", row)
	}
	_, err = LoadSnapshot(ctx, s, "wp-test", "missing")
	if err == nil {
		t.Fatal("expected missing snapshot error")
	}
}
