package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	historypkg "github.com/reassay/reassay/internal/history"
)

func TestLoadWritesSinceIntegration(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "occ.db"))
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

	all, err := LoadWritesSince(ctx, s, WritesSinceFilter{
		WpID: "wp-test", BranchID: "main", BaseSnapID: "snap-0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 2 {
		t.Fatalf("since snap-0: %d txn sets, want 2", len(all))
	}
	if len(all[0].Writes) != 1 || all[0].Writes[0].Path != "/a" {
		t.Fatalf("tx1 writes = %+v", all[0].Writes)
	}

	sinceSnap1, err := LoadWritesSince(ctx, s, WritesSinceFilter{
		WpID: "wp-test", BranchID: "main", BaseSnapID: "snap-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(sinceSnap1) != 1 {
		t.Fatalf("since snap-1: %d txn sets, want 1", len(sinceSnap1))
	}
	if len(sinceSnap1[0].Writes) != 2 {
		t.Fatalf("sinceSnap1 writes = %d, want 2", len(sinceSnap1[0].Writes))
	}

	reader := historypkg.TxnSet{ID: "staged"}.
		AddReadConflictRange(historypkg.Predicate{Kind: historypkg.PredContentRead, Path: "/a"})
	if c := historypkg.ConflictsWith(reader, all); len(c) == 0 {
		t.Fatalf("ConflictsWith = 0, writers=%+v", all)
	}
	valErr := historypkg.Validate(reader, all)
	if valErr == nil {
		t.Fatal("expected conflict with tx1 modify /a")
	}
	var wcf *historypkg.ErrWriteConflict
	if !errors.As(valErr, &wcf) {
		t.Fatalf("err = %T %v, want ErrWriteConflict", valErr, valErr)
	}

	clean := historypkg.TxnSet{ID: "staged"}.
		AddReadConflictRange(historypkg.Predicate{Kind: historypkg.PredContentRead, Path: "/z"})
	if valErr := historypkg.Validate(clean, sinceSnap1); valErr != nil {
		t.Fatalf("no conflict expected: %v", valErr)
	}
}

func TestLoadWritesSinceRejectsIncompleteFilter(t *testing.T) {
	_, err := LoadWritesSince(context.Background(), &fakeEngine{}, WritesSinceFilter{})
	if err == nil || !errors.Is(err, ErrWritesSince) {
		t.Fatalf("err = %v", err)
	}
}
