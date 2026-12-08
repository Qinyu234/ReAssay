package main

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/reassay/reassay/internal/cas"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

func TestTimeTravelRealCASSnapshots(t *testing.T) {
	sb := openTestBackend(t)
	ctx := context.Background()
	if err := seedSessionWorld(ctx, sb); err != nil {
		t.Fatal(err)
	}

	empty := cas.NewTree()
	rootEmpty := empty.Hash()
	entriesEmpty, _ := empty.EntriesJSON()
	if _, err := sb.sql.Exec(ctx, `INSERT OR IGNORE INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`, rootEmpty[:], string(entriesEmpty)); err != nil {
		t.Fatal(err)
	}
	if _, err := sb.sql.Exec(ctx, `UPDATE snapshots SET root_tree_sha256 = ? WHERE snap_id = 'snap-s'`, rootEmpty[:]); err != nil {
		t.Fatal(err)
	}

	helloHash, err := sb.blobs.Put([]byte("hello\n"))
	if err != nil {
		t.Fatal(err)
	}
	worldHash, err := sb.blobs.Put([]byte("hello world\n"))
	if err != nil {
		t.Fatal(err)
	}
	helloTree := cas.NewTree(cas.Entry{Name: "hello.txt", Kind: cas.KindFile, Hash: helloHash})
	worldTree := cas.NewTree(cas.Entry{Name: "hello.txt", Kind: cas.KindFile, Hash: worldHash})
	rootHello, rootWorld := helloTree.Hash(), worldTree.Hash()
	entriesHello, _ := helloTree.EntriesJSON()
	entriesWorld, _ := worldTree.EntriesJSON()
	if _, err := sb.sql.Exec(ctx, `INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`, rootHello[:], string(entriesHello)); err != nil {
		t.Fatal(err)
	}
	if _, err := sb.sql.Exec(ctx, `INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`, rootWorld[:], string(entriesWorld)); err != nil {
		t.Fatal(err)
	}
	commitSnapshot(t, sb, ctx, "snap-s", "snap-2", "main", rootHello, 2)
	commitSnapshot(t, sb, ctx, "snap-2", "snap-3", "main", rootWorld, 3)

	wp := "wp-s"

	query, err := sb.Query(ctx, gateway.QueryParams{WPID: wp, Limit: intPtr(10)})
	if err != nil {
		t.Fatalf("history.query: %v", err)
	}
	if len(query.Items) != 2 {
		t.Fatalf("history.query items=%d", len(query.Items))
	}

	diff, err := sb.Diff(ctx, gateway.DiffParams{Object: gateway.DiffObject{Kind: "workspace", Ref: wp}, A: gateway.SnapRef{SnapID: "snap-2"}, B: gateway.SnapRef{SnapID: "snap-3"}})
	if err != nil {
		t.Fatalf("history.diff: %v", err)
	}
	if len(diff.ChangedPaths) != 1 || diff.ChangedPaths[0].Path != "hello.txt" {
		t.Fatalf("history.diff=%+v", diff)
	}

	reconstructed, err := sb.Reconstruct(ctx, gateway.ReconstructParams{SnapID: "snap-2", Path: "hello.txt"})
	if err != nil {
		t.Fatalf("history.reconstruct: %v", err)
	}
	if reconstructed.File == nil {
		t.Fatal("no reconstructed file")
	}
	content, err := base64.StdEncoding.DecodeString(reconstructed.File.ContentBase64)
	if err != nil || string(content) != "hello\n" {
		t.Fatalf("content=%q err=%v", content, err)
	}

	replayed, err := sb.Replay(ctx, gateway.ReplayParams{Scope: gateway.DiffObject{Kind: "workspace", Ref: wp}, TA: gateway.SnapRef{SnapID: "snap-2"}, TB: gateway.SnapRef{SnapID: "snap-3"}, Mode: "state_scrub"})
	if err != nil {
		t.Fatalf("history.replay: %v detail=%+v", err, gateway.AsError(err).Detail)
	}
	if replayed.FromSnapID != "snap-2" || replayed.ToSnapID != "snap-3" || len(replayed.ChangedPaths) != 1 {
		t.Fatalf("replay=%+v", replayed)
	}

	var targetSeq int64
	if err := sb.sql.QueryRow(ctx, `SELECT tx_seq FROM tx_log WHERE new_snap_id = 'snap-2'`).Scan(&targetSeq); err != nil {
		t.Fatal(err)
	}
	historyBefore := len(query.Items)

	rolled, err := sb.RollbackTo(ctx, gateway.RollbackParams{Object: gateway.DiffObject{Kind: "workspace", Ref: wp}, Target: gateway.RollbackTarget{TxSeq: &targetSeq}, PrincipalToken: "test-token"})
	if err != nil {
		t.Fatalf("history.rollback_to: %v detail=%+v", err, gateway.AsError(err).Detail)
	}
	if rolled.NewSnapID == "" || len(rolled.CrossedIrreversible) != 0 {
		t.Fatalf("rollback=%+v", rolled)
	}

	forked, err := sb.Fork(ctx, gateway.ForkParams{SnapID: "snap-2", TargetMountPath: wp + "/@fork-hello", PrincipalToken: "test-token"})
	if err != nil {
		t.Fatalf("history.fork: %v", err)
	}
	if forked.BranchID == "" || forked.CopyMountID == "" || forked.NewSnapID != "snap-2" {
		t.Fatalf("fork=%+v", forked)
	}

	restored, err := sb.Reconstruct(ctx, gateway.ReconstructParams{SnapID: rolled.NewSnapID, Path: "hello.txt"})
	if err != nil {
		t.Fatal(err)
	}
	content, _ = base64.StdEncoding.DecodeString(restored.File.ContentBase64)
	if string(content) != "hello\n" {
		t.Fatalf("restored=%q", content)
	}
	after, err := sb.Query(ctx, gateway.QueryParams{WPID: wp, Limit: intPtr(10)})
	if err != nil {
		t.Fatal(err)
	}
	if len(after.Items) != historyBefore+1 {
		t.Fatalf("append-only history before=%d after=%d", historyBefore, len(after.Items))
	}
	if after.Items[len(after.Items)-1].NewSnapID != rolled.NewSnapID {
		t.Fatalf("rollback not forward=%+v", after.Items[len(after.Items)-1])
	}
}

func commitSnapshot(t *testing.T, sb *storeBackend, ctx context.Context, base, newSnap, branch string, root cas.Hash, hlc int64) {
	t.Helper()
	tx, err := sb.sql.BeginTx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	_, err = store.CommitTxLog(ctx, tx, store.TxCommit{WpID: "wp-s", BranchID: branch, BaseSnapID: base, NewSnapID: newSnap, WriterPrincipal: "test", HlcWallMs: hlc, HlcCounter: 0, RootTreeSHA256: root[:], IsReversible: 1})
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}
