package main

import (
	"context"
	"errors"
	"time"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

// RecordIrreversible appends an `is_reversible = 0` marker for an external
// effect. It records history; it does not create external undo, a new snapshot,
// or a branch advance.
func (b *storeBackend) RecordIrreversible(ctx context.Context, p gateway.RecordIrreversibleParams) (gateway.RecordIrreversibleResult, error) {
	if p.WPID == "" || p.BranchID == "" || p.BaseSnapID == "" || p.Descriptor == "" {
		return gateway.RecordIrreversibleResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	ok, err := store.WorkspaceExists(ctx, b.sql, p.WPID)
	if err != nil || !ok {
		return gateway.RecordIrreversibleResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
	}

	if _, err := store.LoadSnapshot(ctx, b.sql, p.WPID, p.BaseSnapID); err != nil {
		return gateway.RecordIrreversibleResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": p.BaseSnapID})
	}

	invocationIDs := p.InvocationIDs
	if invocationIDs == nil {
		invocationIDs = []string{}
	}

	now := time.Now().UnixMilli()
	hlc := gateway.Hlc{WallMs: now}

	tx, err := b.sql.BeginTx(ctx)
	if err != nil {
		return gateway.RecordIrreversibleResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	defer func() { _ = tx.Rollback() }()

	txSeq, err := store.RecordIrreversible(ctx, tx, store.IrreversibleRecord{
		WpID:            p.WPID,
		BranchID:        p.BranchID,
		BaseSnapID:      p.BaseSnapID,
		WriterPrincipal: "record_irreversible",
		InvocationIDs:   invocationIDs,
		Descriptor:      map[string]any{"kind": "external_effect", "note": p.Descriptor},
		HlcWallMs:       now,
	})
	if err != nil {
		if errors.Is(err, store.ErrStaleBranchHead) {
			return gateway.RecordIrreversibleResult{}, gateway.NewError(gateway.ErrStaleBranch, map[string]any{"reason": err.Error()})
		}
		b.log.Warn("history.record_irreversible commit", "err", err)
		return gateway.RecordIrreversibleResult{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": err.Error()})
	}
	if err := tx.Commit(); err != nil {
		return gateway.RecordIrreversibleResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}

	return gateway.RecordIrreversibleResult{
		NewSnapID: p.BaseSnapID,
		TxSeq:     txSeq,
		Hlc:       hlc,
	}, nil
}
