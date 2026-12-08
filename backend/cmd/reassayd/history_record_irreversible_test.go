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

func TestRecordIrreversibleAppendsZeroReversibilityMarker(t *testing.T) {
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

	// Both backend connections share the same SQLite file; use sb.sql for checks.
	res, err := sb.RecordIrreversible(ctx, gateway.RecordIrreversibleParams{
		WPID:          "wp-test",
		BranchID:      "main",
		BaseSnapID:    "snap-b",
		Descriptor:    "email sent",
		InvocationIDs: []string{"inv-1"},
	})
	if err != nil {
		t.Fatalf("RecordIrreversible: %v detail=%+v", err, gateway.AsError(err).Detail)
	}
	if res.NewSnapID == "" || res.TxSeq == 0 {
		t.Fatalf("result = %+v, want new snap and tx_seq", res)
	}

	history, err := store.LoadTxLogRows(ctx, sb.sql, store.TxLogFilter{WpID: "wp-test", BranchID: "main"})
	if err != nil {
		t.Fatal(err)
	}
	var last = history[len(history)-1]
	if last.IsReversible {
		t.Fatalf("marker is_reversible = true, want false")
	}
	if last.NewSnapID != res.NewSnapID || len(last.InvocationIDs) != 1 || last.InvocationIDs[0] != "inv-1" {
		t.Fatalf("last tx = %+v, want marker %+v", last, res)
	}

	// A marker on a stale base must fail closed, not overwrite.
	if _, err := sb.RecordIrreversible(ctx, gateway.RecordIrreversibleParams{
		WPID: "wp-test", BranchID: "main", BaseSnapID: "snap-a", Descriptor: "second",
	}); err == nil {
		t.Fatal("stale base did not fail closed")
	}
}
