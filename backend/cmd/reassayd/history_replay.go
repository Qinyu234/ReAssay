package main

import (
	"context"

	"github.com/reassay/reassay/internal/gateway"
	historypkg "github.com/reassay/reassay/internal/history"
	"github.com/reassay/reassay/internal/store"
)

func (b *storeBackend) Replay(ctx context.Context, p gateway.ReplayParams) (gateway.ReplayResult, error) {
	if p.Scope.Kind == "" || p.Scope.Ref == "" {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	if p.Mode != "state_scrub" {

		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": "only mode state_scrub is implemented", "mode": p.Mode})
	}
	wpID := ""
	if p.Scope.Kind == "workspace" {
		wpID = p.Scope.Ref
	}
	if wpID == "" && p.TA.SnapID != "" {
		row, err := store.LoadSnapshot(ctx, b.sql, "", p.TA.SnapID)
		if err == nil {
			wpID = row.WpID
		}
	}
	if wpID == "" && p.TB.SnapID != "" {
		row, err := store.LoadSnapshot(ctx, b.sql, "", p.TB.SnapID)
		if err == nil {
			wpID = row.WpID
		}
	}
	if wpID == "" {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, nil)
	}
	history, err := store.LoadTxLogRows(ctx, b.sql, store.TxLogFilter{WpID: wpID})
	if err != nil {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": err.Error()})
	}
	snapA, err := resolveGatewaySnapRef(p.TA, history)
	if err != nil {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, nil)
	}
	snapB, err := resolveGatewaySnapRef(p.TB, history)
	if err != nil {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, nil)
	}
	rowA, err := store.LoadSnapshot(ctx, b.sql, wpID, snapA)
	if err != nil {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, nil)
	}
	rowB, err := store.LoadSnapshot(ctx, b.sql, wpID, snapB)
	if err != nil {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, nil)
	}

	if p.Scope.Kind == "workspace" && p.Scope.Ref != wpID {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, nil)
	}
	limit := historypkg.MaxPageSize
	from := historypkg.WireHlc{WallMs: rowA.HlcWallMs, Counter: rowA.HlcCounter}
	to := historypkg.WireHlc{WallMs: rowB.HlcWallMs, Counter: rowB.HlcCounter}
	transactions, err := historypkg.QueryWire(history, historypkg.WireQueryParams{WPID: wpID, Scope: p.Scope.Kind, TimeRange: &historypkg.WireTimeRange{FromHlc: &from, ToHlc: &to}, Limit: &limit})
	if err != nil {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": err.Error()})
	}

	loader := b.casLoader()
	diff, err := historypkg.Diff(loader, loader, rowA.RootTree, rowB.RootTree, historypkg.DiffOptions{})
	if err != nil {
		return gateway.ReplayResult{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": err.Error()})
	}
	changed := diff.ChangedPaths
	if p.Scope.Kind == "path" {
		changed = filterChangedPrefix(changed, pathScope(p.Scope.Ref))
	}
	result := gateway.ReplayResult{
		Mode:         "state_scrub",
		Scope:        p.Scope,
		FromSnapID:   snapA,
		ToSnapID:     snapB,
		Transactions: transactions.Items,
		HasMore:      transactions.HasMore,
		ChangedPaths: historyChangedToGateway(changed),
	}
	if transactions.NextCursor != "" {
		result.NextCursor = transactions.NextCursor
	}
	return result, nil
}
