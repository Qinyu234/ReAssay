package main

import (
	"context"

	"github.com/reassay/reassay/internal/gateway"
	historypkg "github.com/reassay/reassay/internal/history"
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
	var at *historypkg.Hlc
	if p.At != nil {
		at = &historypkg.Hlc{WallMs: p.At.WallMs, Counter: uint32(p.At.Counter)}
	}
	var found *historypkg.TxLogRow
	for i := range history {
		r := history[i]
		if at != nil {
			h := historypkg.Hlc{WallMs: r.HlcWallMs, Counter: r.HlcCounter}
			if h.Compare(*at) > 0 {
				continue
			}
		}
		if found == nil {
			found = &r
		} else {
			cur := historypkg.Hlc{WallMs: found.HlcWallMs, Counter: found.HlcCounter}
			nxt := historypkg.Hlc{WallMs: r.HlcWallMs, Counter: r.HlcCounter}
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
