package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/reassay/reassay/internal/gateway"
	historypkg "github.com/reassay/reassay/internal/history"
	"github.com/reassay/reassay/internal/store"
)

func (b *storeBackend) Diff(ctx context.Context, p gateway.DiffParams) (gateway.DiffResult, error) {
	wpID, err := b.diffWorkspace(ctx, p.Object)
	if err != nil {
		return gateway.DiffResult{}, err
	}
	rows, err := store.LoadTxLogRows(ctx, b.sql, store.TxLogFilter{WpID: wpID})
	if err != nil {
		b.log.Warn("history.diff load history", "wp_id", wpID, "err", err)
		return gateway.DiffResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	snapA, err := resolveGatewaySnapRef(p.A, rows)
	if err != nil {
		if code, ok := mapHistoryErr(err); ok {
			return gateway.DiffResult{}, gateway.NewError(code, nil)
		}
		return gateway.DiffResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	snapB, err := resolveGatewaySnapRef(p.B, rows)
	if err != nil {
		if code, ok := mapHistoryErr(err); ok {
			return gateway.DiffResult{}, gateway.NewError(code, nil)
		}
		return gateway.DiffResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	rowA, err := store.LoadSnapshot(ctx, b.sql, wpID, snapA)
	if err != nil {
		return gateway.DiffResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": snapA})
	}
	rowB, err := store.LoadSnapshot(ctx, b.sql, wpID, snapB)
	if err != nil {
		return gateway.DiffResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": snapB})
	}
	if rowA.WpID != wpID || rowB.WpID != wpID {
		return gateway.DiffResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, nil)
	}
	loader := b.casLoader()
	res, err := historypkg.Diff(loader, loader, rowA.RootTree, rowB.RootTree, historypkg.DiffOptions{})
	if err != nil {
		if code, ok := mapHistoryErr(err); ok {
			return gateway.DiffResult{}, gateway.NewError(code, nil)
		}
		b.log.Warn("history.diff compute", "wp_id", wpID, "err", err)
		return gateway.DiffResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	changed := res.ChangedPaths
	if p.Object.Kind == "path" {
		changed = filterChangedPrefix(changed, pathScope(p.Object.Ref))
	}
	return gateway.DiffResult{ChangedPaths: historyChangedToGateway(changed)}, nil
}

func (b *storeBackend) Reconstruct(ctx context.Context, p gateway.ReconstructParams) (gateway.ReconstructResult, error) {
	if p.SnapID == "" {
		return gateway.ReconstructResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": ""})
	}
	row, err := store.LoadSnapshot(ctx, b.sql, "", p.SnapID)
	if err != nil {
		return gateway.ReconstructResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": p.SnapID})
	}
	loader := b.casLoader()
	out := gateway.ReconstructResult{SnapID: p.SnapID}
	path := strings.TrimPrefix(p.Path, "/")
	if path == "" {
		entries, err := historypkg.ReconstructTree(loader, row.RootTree, "")
		if err != nil {
			if code, ok := mapHistoryErr(err); ok {
				return gateway.ReconstructResult{}, gateway.NewError(code, nil)
			}
			b.log.Warn("history.reconstruct tree", "snap_id", p.SnapID, "err", err)
			return gateway.ReconstructResult{}, gateway.NewError(gateway.ErrInternal, nil)
		}
		raw, err := json.Marshal(buildTreeWire(row.SnapID, "", entries))
		if err != nil {
			return gateway.ReconstructResult{}, gateway.NewError(gateway.ErrInternal, nil)
		}
		out.Tree = raw
		return out, nil
	}

	entries, err := historypkg.ReconstructTree(loader, row.RootTree, path)
	if err == nil {
		raw, err := json.Marshal(buildTreeWire(row.SnapID, path, entries))
		if err != nil {
			return gateway.ReconstructResult{}, gateway.NewError(gateway.ErrInternal, nil)
		}
		out.Tree = raw
		return out, nil
	}
	if !errors.Is(err, historypkg.ErrNotADirectory) {
		if code, ok := mapHistoryErr(err); ok {
			return gateway.ReconstructResult{}, gateway.NewError(code, nil)
		}
		b.log.Warn("history.reconstruct", "snap_id", p.SnapID, "path", path, "err", err)
		return gateway.ReconstructResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	content, truncated, err := historypkg.ReconstructFile(loader, loader, row.RootTree, path)
	if err != nil {
		if code, ok := mapHistoryErr(err); ok {
			return gateway.ReconstructResult{}, gateway.NewError(code, nil)
		}
		b.log.Warn("history.reconstruct file", "snap_id", p.SnapID, "path", path, "err", err)
		return gateway.ReconstructResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	out.File = &gateway.ReconstructedFile{
		ContentBase64: base64.StdEncoding.EncodeToString(content),
		Truncated:     truncated,
	}
	return out, nil
}

func (b *storeBackend) casLoader() *store.CASLoader {
	return &store.CASLoader{Q: b.sql, Blobs: b.blobs}
}

func (b *storeBackend) diffWorkspace(ctx context.Context, obj gateway.DiffObject) (string, error) {
	switch obj.Kind {
	case "workspace":
		if obj.Ref == "" {
			return "", gateway.NewError(gateway.ErrInvalidParams, map[string]any{"object.ref": "required"})
		}
		ok, err := store.WorkspaceExists(ctx, b.sql, obj.Ref)
		if err != nil {
			b.log.Warn("history.diff workspace", "wp_id", obj.Ref, "err", err)
			return "", gateway.NewError(gateway.ErrInternal, nil)
		}
		if !ok {
			return "", gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": obj.Ref})
		}
		return obj.Ref, nil
	case "snapshot":
		if obj.Ref == "" {
			return "", gateway.NewError(gateway.ErrInvalidParams, nil)
		}
		row, err := store.LoadSnapshot(ctx, b.sql, "", obj.Ref)
		if err != nil {
			return "", gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": obj.Ref})
		}
		return row.WpID, nil
	case "path":

		wpID, prefix, ok := strings.Cut(obj.Ref, ":")
		if !ok || wpID == "" {
			// TODO: infer wp_id from session grant when Authorizer ships.
			return "", gateway.NewError(gateway.ErrInvalidParams, map[string]any{
				"reason": "path diff requires object.ref as wp_id:mount-relative-prefix until mount pin is session-scoped",
			})
		}
		if ok, err := store.WorkspaceExists(ctx, b.sql, wpID); err != nil {
			return "", gateway.NewError(gateway.ErrInternal, nil)
		} else if !ok {
			return "", gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": wpID})
		}
		_ = prefix
		return wpID, nil
	default:
		return "", gateway.NewError(gateway.ErrInvalidParams, map[string]any{"object.kind": obj.Kind})
	}
}

func resolveGatewaySnapRef(ref gateway.SnapRef, rows []historypkg.TxLogRow) (string, error) {
	in := historypkg.SnapRef{SnapID: ref.SnapID}
	if ref.Hlc != nil {
		in.Hlc = historypkg.Hlc{WallMs: ref.Hlc.WallMs, Counter: uint32(ref.Hlc.Counter)}
	}
	return historypkg.ResolveSnapRef(in, rows)
}

func mapHistoryErr(err error) (string, bool) {
	switch {
	case errors.Is(err, historypkg.ErrMissingHistory):
		return gateway.ErrUnknownSnapshot, true
	case errors.Is(err, historypkg.ErrAmbiguousHlc):
		return gateway.ErrAmbiguousHlc, true
	case errors.Is(err, historypkg.ErrStaleBranch):
		return gateway.ErrStaleBranch, true
	case errors.Is(err, historypkg.ErrPathNotFound):
		return "ErrPathNotFound", true
	case errors.Is(err, historypkg.ErrNotADirectory):
		return "ErrNotADirectory", true
	default:
		return "", false
	}
}

func historyChangedToGateway(in []historypkg.ChangedPath) []gateway.ChangedPath {
	out := make([]gateway.ChangedPath, 0, len(in))
	for _, c := range in {
		gc := gateway.ChangedPath{Path: c.Path, Kind: c.Kind}
		if len(c.Hunks) > 0 {
			gc.Hunks = make([]gateway.Hunk, len(c.Hunks))
			for i, h := range c.Hunks {
				gc.Hunks[i] = gateway.Hunk{
					OldStart: h.OldStart,
					OldLines: h.OldLines,
					NewStart: h.NewStart,
					NewLines: h.NewLines,
					Lines:    append([]string(nil), h.Lines...),
				}
			}
		}
		out = append(out, gc)
	}
	return out
}

func filterChangedPrefix(in []historypkg.ChangedPath, prefix string) []historypkg.ChangedPath {
	prefix = strings.Trim(prefix, "/")
	if prefix == "" {
		return in
	}
	want := prefix + "/"
	out := make([]historypkg.ChangedPath, 0, len(in))
	for _, c := range in {
		if c.Path == prefix || strings.HasPrefix(c.Path, want) {
			out = append(out, c)
		}
	}
	return out
}

func pathScope(ref string) string {
	if i := strings.Index(ref, ":"); i >= 0 {
		return strings.Trim(ref[i+1:], "/")
	}
	return strings.Trim(ref, "/")
}

type treeWire struct {
	SnapID  string          `json:"snap_id"`
	DirPath string          `json:"dir_path"`
	Items   []treeEntryWire `json:"items"`
	HasMore bool            `json:"has_more"`
}

type treeEntryWire struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Exec       bool   `json:"exec,omitempty"`
	BlobSHA256 string `json:"blob_sha256,omitempty"`
	TreeSHA256 string `json:"tree_sha256,omitempty"`
}

func buildTreeWire(snapID, dir string, entries []historypkg.Entry) treeWire {
	items := make([]treeEntryWire, 0, len(entries))
	for _, e := range entries {
		item := treeEntryWire{Name: e.Name, Kind: e.Kind}
		if e.Kind == historypkg.KindFile {
			item.Exec = e.Exec
			item.BlobSHA256 = fmt.Sprintf("%x", e.Hash)
		} else {
			item.TreeSHA256 = fmt.Sprintf("%x", e.Hash)
		}
		items = append(items, item)
	}
	return treeWire{SnapID: snapID, DirPath: dir, Items: items, HasMore: false}
}
