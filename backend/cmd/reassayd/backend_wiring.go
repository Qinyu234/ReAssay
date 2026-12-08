package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/reassay/reassay/internal/cas"
	"github.com/reassay/reassay/internal/gateway"
	historypkg "github.com/reassay/reassay/internal/history"
	"github.com/reassay/reassay/internal/store"
)

type storeBackend struct {
	gateway.NullBackend
	sql     *store.SQLite
	log     *slog.Logger
	dataDir string
	blobs   *cas.BlobStore
	hub     *gateway.Hub
}

func (b *storeBackend) SetHub(h *gateway.Hub) { b.hub = h }

func openStoreBackend(ctx context.Context, dataDir string, seed devSeedConfig, log *slog.Logger) (gateway.Backend, func() error, error) {
	const dataDirPerm = 0o700
	if err := os.MkdirAll(dataDir, dataDirPerm); err != nil {
		return nil, nil, fmt.Errorf("reassayd: data-dir: %w", err)
	}
	dbPath := filepath.Join(dataDir, "reassay.db")
	sqlite, err := store.OpenSQLiteFile(dbPath)
	if err != nil {
		return nil, nil, err
	}
	closeFn := func() error { return sqlite.Close() }

	schemaPath, err := store.ResolveSchemaDoc("")
	if err != nil {
		_ = closeFn()
		return nil, nil, err
	}
	if err := store.Bootstrap(ctx, sqlite, schemaPath); err != nil {
		_ = closeFn()
		return nil, nil, fmt.Errorf("reassayd: store bootstrap: %w", err)
	}
	if seed.Enabled {
		if seed.HostPath == "" {
			seed.HostPath = dataDir
		}
		if err := ensureDevWorkspace(ctx, sqlite, seed); err != nil {
			_ = closeFn()
			return nil, nil, err
		}
		log.Info("dev workspace ready", "wp_id", coalesceWpID(seed.WpID))
	}
	blobs, err := store.OpenCASBlobStore(dataDir)
	if err != nil {
		_ = closeFn()
		return nil, nil, fmt.Errorf("reassayd: blob store: %w", err)
	}
	log.Info("store ready", "data_dir", dataDir, "schema", schemaPath)
	return &storeBackend{sql: sqlite, log: log, dataDir: dataDir, blobs: blobs}, closeFn, nil
}

func (b *storeBackend) ListRoots(ctx context.Context, p gateway.ListRootsParams) (gateway.ListRootsResult, error) {
	ok, err := store.WorkspaceExists(ctx, b.sql, p.WPID)
	if err != nil {
		return gateway.ListRootsResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if !ok {
		return gateway.ListRootsResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
	}
	rows, err := store.LoadWorkspaceRoots(ctx, b.sql, p.WPID)
	if err != nil {
		b.log.Warn("workspace.list_roots failed", "wp_id", p.WPID, "err", err)
		return gateway.ListRootsResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	roots := make([]gateway.Root, 0, len(rows))
	for _, r := range rows {
		root := gateway.Root{
			MountPath: r.MountPath,
			HostPath:  r.HostPath,
			IsPrivate: r.IsPrivate,
			Live:      r.Live,
		}
		if r.CopyOfSnapID != "" {
			root.CopyOfSnapID = r.CopyOfSnapID
		}
		roots = append(roots, root)
	}
	return gateway.ListRootsResult{Roots: roots}, nil
}

func (b *storeBackend) ListBranches(ctx context.Context, p gateway.ListBranchesParams) (gateway.ListBranchesResult, error) {
	ok, err := store.WorkspaceExists(ctx, b.sql, p.WPID)
	if err != nil {
		return gateway.ListBranchesResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if !ok {
		return gateway.ListBranchesResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
	}
	rows, err := store.LoadBranches(ctx, b.sql, p.WPID)
	if err != nil {
		b.log.Warn("branch.list failed", "wp_id", p.WPID, "err", err)
		return gateway.ListBranchesResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	branches := make([]gateway.Branch, 0, len(rows))
	for _, r := range rows {
		br := gateway.Branch{
			BranchID:   r.BranchID,
			HeadSnapID: r.HeadSnapID,
			VersionSeq: r.VersionSeq,
		}
		if r.ParentBranchID != "" {
			br.ParentBranchID = r.ParentBranchID
		}
		if r.ForkSnapID != "" {
			br.ForkSnapID = r.ForkSnapID
		}
		branches = append(branches, br)
	}
	return gateway.ListBranchesResult{Branches: branches}, nil
}

func (b *storeBackend) Query(ctx context.Context, p gateway.QueryParams) (gateway.QueryResult, error) {
	ok, err := store.WorkspaceExists(ctx, b.sql, p.WPID)
	if err != nil {
		return gateway.QueryResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if !ok {
		return gateway.QueryResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
	}
	history, err := store.LoadTxLogRows(ctx, b.sql, store.TxLogFilter{
		WpID:     p.WPID,
		BranchID: p.BranchID,
	})
	if err != nil {
		b.log.Warn("history.query load failed", "wp_id", p.WPID, "err", err)
		return gateway.QueryResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	wire, err := historypkg.QueryWire(history, gatewayToWireQuery(p))
	if err != nil {
		if code, ok := mapHistoryQueryErr(err); ok {
			return gateway.QueryResult{}, gateway.NewError(code, nil)
		}
		b.log.Warn("history.query page failed", "wp_id", p.WPID, "err", err)
		return gateway.QueryResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return wireToGatewayQuery(wire), nil
}

func gatewayToWireQuery(p gateway.QueryParams) historypkg.WireQueryParams {
	out := historypkg.WireQueryParams{
		WPID:     p.WPID,
		BranchID: p.BranchID,
		Scope:    p.Scope,
		Cursor:   p.Cursor,
		Limit:    p.Limit,
	}
	if p.TimeRange != nil {
		out.TimeRange = &historypkg.WireTimeRange{}
		if p.TimeRange.FromHlc != nil {
			out.TimeRange.FromHlc = &historypkg.WireHlc{
				WallMs:  p.TimeRange.FromHlc.WallMs,
				Counter: p.TimeRange.FromHlc.Counter,
			}
		}
		if p.TimeRange.ToHlc != nil {
			out.TimeRange.ToHlc = &historypkg.WireHlc{
				WallMs:  p.TimeRange.ToHlc.WallMs,
				Counter: p.TimeRange.ToHlc.Counter,
			}
		}
	}
	if p.Filter != nil {
		out.Filter = &historypkg.WireHistoryFilter{
			IsReversible:    p.Filter.IsReversible,
			WriterPrincipal: p.Filter.WriterPrincipal,
		}
	}
	return out
}

func wireToGatewayQuery(w historypkg.WireQueryResult) gateway.QueryResult {
	items := make([]gateway.TxLogRow, 0, len(w.Items))
	for _, r := range w.Items {
		ids := r.InvocationIDs
		if ids == nil {
			ids = []string{}
		}
		items = append(items, gateway.TxLogRow{
			TxSeq:            r.TxSeq,
			BranchID:         r.BranchID,
			HlcWallMs:        r.HlcWallMs,
			HlcCounter:       r.HlcCounter,
			BaseSnapID:       r.BaseSnapID,
			NewSnapID:        r.NewSnapID,
			WriterPrincipal:  r.WriterPrincipal,
			IsReversible:     r.IsReversible,
			ChangedPathCount: r.ChangedPathCount,
			InvocationIDs:    ids,
		})
	}
	return gateway.QueryResult{
		Items:      items,
		NextCursor: w.NextCursor,
		HasMore:    w.HasMore,
	}
}

func mapHistoryQueryErr(err error) (string, bool) {
	switch {
	case errors.Is(err, historypkg.ErrWireInvalidCursor):
		return gateway.ErrInvalidCursor, true
	case errors.Is(err, historypkg.ErrBadCursor):
		return gateway.ErrInvalidCursor, true
	case errors.Is(err, historypkg.ErrPageSize):
		return gateway.ErrPageLimitExceeded, true
	case errors.Is(err, historypkg.ErrBadTimeRange):
		return gateway.ErrInvalidParams, true
	default:
		return "", false
	}
}
