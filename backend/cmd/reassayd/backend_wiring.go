package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/reassay/reassay/internal/cas"
	"github.com/reassay/reassay/internal/eh"
	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

// storeBackend is the Phase-1 composite over SQLite+CAS. It embeds NullBackend only
// as a compile-time Backend completeness guard; every dispatch method is overridden
// in this package (eh.*, session.*, context.*, approval.*, fs_*, meta.*). context.send
// still returns ErrProviderNotConfigured until a model adapter is wired.
type storeBackend struct {
	gateway.NullBackend
	sql     *store.SQLite
	log     *slog.Logger
	dataDir string
	blobs   *cas.BlobStore
	hub     *gateway.Hub
}

// SetHub attaches the SSE fan-out for mutation publishers (api_contract.md §2).
func (b *storeBackend) SetHub(h *gateway.Hub) { b.hub = h }

// openStoreBackend opens dataDir, bootstraps the schema, and returns a Backend.
func openStoreBackend(ctx context.Context, dataDir string, seed devSeedConfig, log *slog.Logger) (gateway.Backend, func() error, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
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

// ListRoots implements workspace.list_roots from meta_workspace_roots and
// workspace_copy_mounts.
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

// ListBranches implements branch.list from the branches table.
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

// Query implements eh.query using tx_log rows and eh.QueryWire for paging.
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
		b.log.Warn("eh.query load failed", "wp_id", p.WPID, "err", err)
		return gateway.QueryResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	wire, err := eh.QueryWire(history, gatewayToWireQuery(p))
	if err != nil {
		if code, ok := mapEHQueryErr(err); ok {
			return gateway.QueryResult{}, gateway.NewError(code, nil)
		}
		b.log.Warn("eh.query page failed", "wp_id", p.WPID, "err", err)
		return gateway.QueryResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return wireToGatewayQuery(wire), nil
}

func gatewayToWireQuery(p gateway.QueryParams) eh.WireQueryParams {
	out := eh.WireQueryParams{
		WPID:     p.WPID,
		BranchID: p.BranchID,
		Scope:    p.Scope,
		Cursor:   p.Cursor,
		Limit:    p.Limit,
	}
	if p.TimeRange != nil {
		out.TimeRange = &eh.WireTimeRange{}
		if p.TimeRange.FromHlc != nil {
			out.TimeRange.FromHlc = &eh.WireHlc{
				WallMs:  p.TimeRange.FromHlc.WallMs,
				Counter: p.TimeRange.FromHlc.Counter,
			}
		}
		if p.TimeRange.ToHlc != nil {
			out.TimeRange.ToHlc = &eh.WireHlc{
				WallMs:  p.TimeRange.ToHlc.WallMs,
				Counter: p.TimeRange.ToHlc.Counter,
			}
		}
	}
	if p.Filter != nil {
		out.Filter = &eh.WireHistoryFilter{
			IsReversible:    p.Filter.IsReversible,
			WriterPrincipal: p.Filter.WriterPrincipal,
		}
	}
	return out
}

func wireToGatewayQuery(w eh.WireQueryResult) gateway.QueryResult {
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

func mapEHQueryErr(err error) (string, bool) {
	switch {
	case errors.Is(err, eh.ErrWireInvalidCursor):
		return gateway.ErrInvalidCursor, true
	case errors.Is(err, eh.ErrBadCursor):
		return gateway.ErrInvalidCursor, true
	case errors.Is(err, eh.ErrPageSize):
		return gateway.ErrPageLimitExceeded, true
	case errors.Is(err, eh.ErrBadTimeRange):
		return gateway.ErrInvalidParams, true
	default:
		return "", false
	}
}
