package main

import (
	"context"

	"github.com/reassay/reassay/internal/eh"
	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

// ReadTime returns the latest committed point at or before at (or the latest
// recorded point when at is nil), scanning the canonical append-only tx log.
func (b *storeBackend) ReadTime(ctx context.Context, p gateway.ReadTimeParams) (*gateway.ReadTimeResult, error) {
	if p.WPID == "" || p.BranchID == "" {
		return nil, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	ok, err := store.WorkspaceExists(ctx, b.sql, p.WPID)
	if err != nil || !ok {
		return nil, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
	}
	history, err := store.LoadTxLogRows(ctx, b.sql, store.TxLogFilter{WpID: p.WPID, BranchID: p.BranchID})
	if err != nil {
		b.log.Warn("history.read_time", "err", err)
		return nil, gateway.NewError(gateway.ErrInternal, nil)
	}
	var at *eh.Hlc
	if p.At != nil {
		at = &eh.Hlc{WallMs: p.At.WallMs, Counter: uint32(p.At.Counter)}
	}
	var found *eh.TxLogRow
	for i := range history {
		r := history[i]
		if at != nil {
			h := eh.Hlc{WallMs: r.HlcWallMs, Counter: r.HlcCounter}
			if h.Compare(*at) > 0 {
				continue
			}
		}
		if found == nil {
			found = &r
		} else {
			cur := eh.Hlc{WallMs: found.HlcWallMs, Counter: found.HlcCounter}
			nxt := eh.Hlc{WallMs: r.HlcWallMs, Counter: r.HlcCounter}
			if nxt.Compare(cur) > 0 {
				found = &r
			}
		}
	}
	if found == nil {
		return nil, nil
	}
	return &gateway.ReadTimeResult{
		BranchID: found.BranchID,
		SnapID:   found.NewSnapID,
		TxSeq:    found.TxSeq,
		Hlc:      gateway.Hlc{WallMs: found.HlcWallMs, Counter: int64(found.HlcCounter)},
	}, nil
}
