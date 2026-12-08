package main

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/reassay/reassay/internal/gateway"
)

func TestDevSeedEnsuresWorkspaceAndRoot(t *testing.T) {
	dir := t.TempDir()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	seed := devSeedConfig{Enabled: true, WpID: "dev", HostPath: dir}
	b, closeFn, err := openStoreBackend(context.Background(), dir, seed, log)
	if err != nil {
		t.Fatalf("openStoreBackend: %v", err)
	}
	t.Cleanup(func() { _ = closeFn() })

	sb := b.(*storeBackend)
	roots, err := sb.ListRoots(context.Background(), gateway.ListRootsParams{WPID: "dev"})
	if err != nil {
		t.Fatalf("ListRoots: %v", err)
	}
	if len(roots.Roots) != 1 || roots.Roots[0].MountPath != defaultDevMount {
		t.Fatalf("roots = %+v", roots.Roots)
	}

	ctx := context.Background()
	if err := ensureDevWorkspace(ctx, sb.sql, seed); err != nil {
		t.Fatalf("ensureDevWorkspace again: %v", err)
	}
	roots2, err := sb.ListRoots(ctx, gateway.ListRootsParams{WPID: "dev"})
	if err != nil || len(roots2.Roots) != 1 {
		t.Fatalf("idempotent roots = %+v err=%v", roots2.Roots, err)
	}
}
