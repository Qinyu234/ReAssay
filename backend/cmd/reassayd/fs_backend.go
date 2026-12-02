package main

import (
	"context"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/reassay/reassay/internal/eh"
	"github.com/reassay/reassay/internal/fsops"
	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/securepath"
	"github.com/reassay/reassay/internal/store"
)

// nopGate is Phase-1 read authorization: mount resolution only; full Authorizer pending.
type nopGate struct{}

func (nopGate) CheckRead(context.Context, string) error  { return nil }
func (nopGate) CheckWrite(context.Context, string) error { return nil }

// Cat implements fs_cat via snapshot reconstruction at base_snap_id.
func (b *storeBackend) Cat(ctx context.Context, p gateway.CatParams) (gateway.CatResult, error) {
	if p.BaseSnapID == "" {
		return gateway.CatResult{}, gateway.NewError(gateway.ErrStaleBaseSnap, map[string]any{"base_snap_id": ""})
	}
	snap, rel, err := b.resolveSnapPath(ctx, p.BaseSnapID, p.Path)
	if err != nil {
		return gateway.CatResult{}, err
	}
	loader := b.casLoader()
	if err := (nopGate{}).CheckRead(ctx, rel); err != nil {
		return gateway.CatResult{}, err
	}
	content, truncated, err := eh.ReconstructFile(loader, loader, snap.RootTree, rel)
	if err != nil {
		if code, ok := mapEHErr(err); ok {
			return gateway.CatResult{}, gateway.NewError(code, map[string]any{"path": p.Path})
		}
		return gateway.CatResult{}, gateway.NewError(gateway.ErrStaleBaseSnap, map[string]any{"base_snap_id": p.BaseSnapID})
	}
	if int64(len(content)) > fsops.CatMaxBytes {
		content = content[:fsops.CatMaxBytes]
		truncated = true
	}
	return gateway.CatResult{
		ContentBase64: base64.StdEncoding.EncodeToString(content),
		Truncated:     truncated,
	}, nil
}

// SedRange implements fs_sed_r via snapshot reconstruction at base_snap_id.
func (b *storeBackend) SedRange(ctx context.Context, p gateway.SedRangeParams) (gateway.SedRangeResult, error) {
	if p.BaseSnapID == "" {
		return gateway.SedRangeResult{}, gateway.NewError(gateway.ErrStaleBaseSnap, map[string]any{"base_snap_id": ""})
	}
	snap, rel, err := b.resolveSnapPath(ctx, p.BaseSnapID, p.Path)
	if err != nil {
		return gateway.SedRangeResult{}, err
	}
	if err := (nopGate{}).CheckRead(ctx, rel); err != nil {
		return gateway.SedRangeResult{}, err
	}
	loader := b.casLoader()
	blobHash, err := eh.ResolvePath(loader, snap.RootTree, rel)
	if err != nil {
		if code, ok := mapEHErr(err); ok {
			return gateway.SedRangeResult{}, gateway.NewError(code, map[string]any{"path": p.Path})
		}
		return gateway.SedRangeResult{}, gateway.NewError(gateway.ErrStaleBaseSnap, map[string]any{"base_snap_id": p.BaseSnapID})
	}
	content, err := loader.ReadBlob(blobHash)
	if err != nil {
		if code, ok := mapEHErr(err); ok {
			return gateway.SedRangeResult{}, gateway.NewError(code, map[string]any{"path": p.Path})
		}
		return gateway.SedRangeResult{}, gateway.NewError(gateway.ErrStaleBaseSnap, map[string]any{"base_snap_id": p.BaseSnapID})
	}
	sedRes, err := fsops.SedRContent(content, p.StartLine, p.EndLine)
	if err != nil {
		if code := fsopsErrCode(err); code != "" {
			return gateway.SedRangeResult{}, gateway.NewError(code, nil)
		}
		return gateway.SedRangeResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return gateway.SedRangeResult{Lines: sedRes.Lines, TotalLines: sedRes.TotalLines}, nil
}

func (b *storeBackend) resolveSnapPath(ctx context.Context, baseSnapID, wirePath string) (store.SnapshotRow, string, error) {
	snap, err := store.LoadSnapshot(ctx, b.sql, "", baseSnapID)
	if err != nil {
		return store.SnapshotRow{}, "", gateway.NewError(gateway.ErrStaleBaseSnap, map[string]any{"base_snap_id": baseSnapID})
	}
	roots, err := store.LoadWorkspaceRoots(ctx, b.sql, snap.WpID)
	if err != nil {
		b.log.Warn("fs read load roots", "wp_id", snap.WpID, "err", err)
		return store.SnapshotRow{}, "", gateway.NewError(gateway.ErrInternal, nil)
	}
	mountRel, err := stripMountPrefix(wirePath, roots)
	if err != nil {
		return store.SnapshotRow{}, "", err
	}
	if err := securepath.ValidateRelative(mountRel); err != nil {
		return store.SnapshotRow{}, "", gateway.NewError(string(fsops.CodePathRejected), map[string]any{"path": wirePath})
	}
	return snap, mountRel, nil
}

func stripMountPrefix(wirePath string, roots []store.WorkspaceRootRow) (string, error) {
	path := strings.TrimPrefix(wirePath, "/")
	best := ""
	for _, r := range roots {
		mp := strings.Trim(r.MountPath, "/")
		if mp == "" {
			continue
		}
		if path == mp || strings.HasPrefix(path, mp+"/") {
			if len(mp) > len(best) {
				best = mp
			}
		}
	}
	if best == "" {
		// TODO: pin mount from session context when Authorizer ships; treat whole path as snap-relative.
		return strings.Trim(path, "/"), nil
	}
	rel := strings.TrimPrefix(path, best)
	rel = strings.TrimPrefix(rel, "/")
	return rel, nil
}

func fsopsErrCode(err error) string {
	var fe *fsops.Error
	if errors.As(err, &fe) && fe != nil {
		return string(fe.Code)
	}
	return ""
}
