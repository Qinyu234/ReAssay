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

func TestReadTimeFindsLatestCommittedPointAtOrBefore(t *testing.T) {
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

	at := func(ms int64) *gateway.Hlc { return &gateway.Hlc{WallMs: ms} }

	before, err := sb.ReadTime(ctx, gateway.ReadTimeParams{WPID: "wp-test", BranchID: "main", At: at(19)})
	if err != nil {
		t.Fatalf("ReadTime before any committed tx: %v", err)
	}
	if before != nil {
		t.Fatalf("ReadTime at 19 = %+v, want nil (nothing committed at or before)", before)
	}

	exact, err := sb.ReadTime(ctx, gateway.ReadTimeParams{WPID: "wp-test", BranchID: "main", At: at(20)})
	if err != nil {
		t.Fatalf("ReadTime at 20: %v", err)
	}
	if exact == nil || exact.SnapID != "snap-b" || exact.TxSeq != 1 || exact.Hlc.WallMs != 20 {
		t.Fatalf("ReadTime at 20 = %+v, want snap-b tx_seq=1 hlc=20", exact)
	}

	latest, err := sb.ReadTime(ctx, gateway.ReadTimeParams{WPID: "wp-test", BranchID: "main"})
	if err != nil {
		t.Fatalf("ReadTime latest: %v", err)
	}
	if latest == nil || latest.SnapID != "snap-b" {
		t.Fatalf("ReadTime latest = %+v, want snap-b", latest)
	}

	if _, err := sb.ReadTime(ctx, gateway.ReadTimeParams{WPID: "nope", BranchID: "main"}); err == nil {
		t.Fatal("ReadTime on unknown workspace did not fail")
	}
}
