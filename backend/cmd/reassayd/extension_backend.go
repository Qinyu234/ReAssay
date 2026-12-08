package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"path"
	"regexp"
	"strings"

	"github.com/reassay/reassay/internal/gateway"
	historypkg "github.com/reassay/reassay/internal/history"
	"github.com/reassay/reassay/internal/store"
)

func (b *storeBackend) BranchHead(ctx context.Context, p gateway.BranchHeadParams) (gateway.BranchHeadResult, error) {
	row, err := store.LoadBranchHead(ctx, b.sql, p.BranchID)
	if err != nil {
		return gateway.BranchHeadResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"branch_id": p.BranchID})
	}
	return gateway.BranchHeadResult{
		BranchID:   row.BranchID,
		HeadSnapID: row.HeadSnapID,
		VersionSeq: row.VersionSeq,
		Hlc:        gateway.Hlc{WallMs: row.HlcWallMs, Counter: row.HlcCounter},
	}, nil
}

func (b *storeBackend) SnapshotGet(ctx context.Context, p gateway.SnapshotGetParams) (gateway.SnapshotGetResult, error) {
	row, err := store.LoadSnapshot(ctx, b.sql, "", p.SnapID)
	if err != nil {
		return gateway.SnapshotGetResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": p.SnapID})
	}
	out := gateway.SnapshotGetResult{
		SnapID:         row.SnapID,
		WPID:           row.WpID,
		ParentSnapID:   row.ParentSnapID,
		RootTreeSHA256: hex.EncodeToString(row.RootTree[:]),
		Hlc:            gateway.Hlc{WallMs: row.HlcWallMs, Counter: row.HlcCounter},
	}
	return out, nil
}

func (b *storeBackend) TreeList(ctx context.Context, p gateway.TreeListParams) (gateway.TreeListResult, error) {
	ok, err := store.WorkspaceExists(ctx, b.sql, p.WPID)
	if err != nil {
		return gateway.TreeListResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if !ok {
		return gateway.TreeListResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
	}
	snap, err := store.LoadSnapshot(ctx, b.sql, p.WPID, p.BaseSnapID)
	if err != nil {
		return gateway.TreeListResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": p.BaseSnapID})
	}
	dir := strings.TrimPrefix(p.DirPath, "/")
	entries, err := historypkg.ReconstructTree(b.casLoader(), snap.RootTree, dir)
	if err != nil {
		if code, ok := mapHistoryErr(err); ok {
			return gateway.TreeListResult{}, gateway.NewError(code, map[string]any{"dir_path": p.DirPath})
		}
		return gateway.TreeListResult{}, gateway.NewError(gateway.ErrPathRejected, map[string]any{"dir_path": p.DirPath})
	}
	page, perr := gateway.ParsePage(p.Limit, p.Cursor)
	if perr != nil {
		return gateway.TreeListResult{}, perr
	}
	items := make([]gateway.TreeEntry, 0, len(entries))
	for _, e := range entries {
		itemPath := e.Name
		if dir != "" {
			itemPath = path.Join(dir, e.Name)
		}
		item := gateway.TreeEntry{Path: itemPath, Name: e.Name}
		exec := e.Exec
		item.Exec = &exec
		hashHex := hex.EncodeToString(e.Hash[:])
		if e.Kind == historypkg.KindDir {
			item.Kind = "dir"
			item.TreeSHA256 = hashHex
		} else {
			item.Kind = "file"
			item.BlobSHA256 = hashHex
		}
		items = append(items, item)
	}
	start := 0
	if page.Cursor != "" {
		for i, it := range items {
			if it.Path == page.Cursor {
				start = i + 1
				break
			}
		}
	}
	end := start + page.Limit
	hasMore := end < len(items)
	if end > len(items) {
		end = len(items)
	}
	out := items[start:end]
	next := ""
	if hasMore && len(out) > 0 {
		next = out[len(out)-1].Path
	}
	return gateway.TreeListResult{Items: out, NextCursor: next, HasMore: hasMore}, nil
}

func (b *storeBackend) TraceQuery(ctx context.Context, p gateway.TraceQueryParams) (gateway.TraceQueryResult, error) {
	page, perr := gateway.ParsePage(p.Limit, p.Cursor)
	if perr != nil {
		return gateway.TraceQueryResult{}, perr
	}
	filter := store.SpanFilter{SessionID: p.SessionID, BranchID: p.BranchID, Limit: page.Limit + 1}
	if p.TimeRange != nil {
		if p.TimeRange.FromHlc != nil {
			w, c := p.TimeRange.FromHlc.WallMs, p.TimeRange.FromHlc.Counter
			filter.FromWall, filter.FromCtr = &w, &c
		}
		if p.TimeRange.ToHlc != nil {
			w, c := p.TimeRange.ToHlc.WallMs, p.TimeRange.ToHlc.Counter
			filter.ToWall, filter.ToCtr = &w, &c
		}
	}
	if page.Cursor != "" {
		var ns int64
		var id string
		if _, err := fmtSscanfCursor(page.Cursor, &ns, &id); err != nil {
			return gateway.TraceQueryResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"cursor": page.Cursor})
		}
		filter.AfterNs = &ns
		filter.AfterID = id
	}
	rows, err := store.LoadSpanStarts(ctx, b.sql, filter)
	if err != nil {
		b.log.Warn("trace.query", "err", err)
		return gateway.TraceQueryResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	hasMore := len(rows) > page.Limit
	if hasMore {
		rows = rows[:page.Limit]
	}
	items := make([]gateway.SpanRow, 0, len(rows))
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		item := gateway.SpanRow{
			TraceID:        r.TraceID,
			SpanID:         r.SpanID,
			ParentSpanID:   r.ParentSpanID,
			Name:           r.Name,
			Kind:           r.Kind,
			StartTimeNs:    r.StartTimeNs,
			HlcWallMs:      r.HlcWallMs,
			HlcCounter:     r.HlcCounter,
			SessionID:      r.SessionID,
			BranchID:       r.BranchID,
			ContextID:      r.ContextID,
			InputSnapID:    r.InputSnapID,
			TaintedPrivate: r.TaintedPrivate,
			StatusCode:     r.StatusCode,
			OutputSnapID:   r.OutputSnapID,
		}
		if r.ContextSeq.Valid {
			v := r.ContextSeq.Int64
			item.ContextSeq = &v
		}
		if r.TxSeq.Valid {
			v := r.TxSeq.Int64
			item.TxSeq = &v
		}
		if r.EndTimeNs.Valid {
			v := r.EndTimeNs.Int64
			item.EndTimeNs = &v
		}
		if r.AttributesJSON != "" && r.AttributesJSON != "{}" {
			item.Attributes = json.RawMessage(r.AttributesJSON)
		}
		items = append(items, item)
		ids = append(ids, r.SpanID)
	}
	evRows, err := store.LoadSpanEventsFor(ctx, b.sql, ids)
	if err != nil {
		return gateway.TraceQueryResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	events := make([]gateway.SpanEventRow, 0, len(evRows))
	for _, e := range evRows {
		ev := gateway.SpanEventRow{
			EventID: e.EventID, SpanID: e.SpanID, Name: e.Name,
			TimeNs: e.TimeNs, HlcWallMs: e.HlcWallMs, HlcCounter: e.HlcCounter,
		}
		if e.AttributesJSON != "" && e.AttributesJSON != "{}" {
			ev.Attributes = json.RawMessage(e.AttributesJSON)
		}
		events = append(events, ev)
	}
	next := ""
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		next = formatTraceCursor(last.StartTimeNs, last.SpanID)
	}
	return gateway.TraceQueryResult{Items: items, Events: events, NextCursor: next, HasMore: hasMore}, nil
}

func (b *storeBackend) FsGrep(ctx context.Context, p gateway.FsGrepParams) (gateway.FsGrepResult, error) {
	re, err := regexp.Compile(p.Pattern)
	if err != nil {
		return gateway.FsGrepResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"pattern": p.Pattern})
	}
	snap, err := store.LoadSnapshot(ctx, b.sql, p.WPID, p.BaseSnapID)
	if err != nil {
		return gateway.FsGrepResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"snap_id": p.BaseSnapID})
	}
	page, perr := gateway.ParsePage(p.Limit, p.Cursor)
	if perr != nil {
		return gateway.FsGrepResult{}, perr
	}
	prefix := strings.TrimPrefix(p.PathPrefix, "/")
	hits, err := grepTree(b.casLoader(), snap.RootTree, "", prefix, re, page.Limit+1)
	if err != nil {
		b.log.Warn("fs.grep", "err", err)
		return gateway.FsGrepResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	start := 0
	if page.Cursor != "" {
		for i, h := range hits {
			if fmtGrepCursor(h) == page.Cursor {
				start = i + 1
				break
			}
		}
	}
	slice := hits[start:]
	hasMore := len(slice) > page.Limit
	if hasMore {
		slice = slice[:page.Limit]
	}
	next := ""
	if hasMore && len(slice) > 0 {
		next = fmtGrepCursor(slice[len(slice)-1])
	}
	return gateway.FsGrepResult{Items: slice, NextCursor: next, HasMore: hasMore}, nil
}

func grepTree(loader *store.CASLoader, root historypkg.Hash, dir, prefix string, re *regexp.Regexp, limit int) ([]gateway.FsGrepHit, error) {
	entries, err := historypkg.ReconstructTree(loader, root, dir)
	if err != nil {
		return nil, err
	}
	var hits []gateway.FsGrepHit
	for _, e := range entries {
		rel := e.Name
		if dir != "" {
			rel = path.Join(dir, e.Name)
		}
		if prefix != "" && rel != prefix && !strings.HasPrefix(rel, prefix+"/") {
			if e.Kind == historypkg.KindDir && !strings.HasPrefix(prefix, rel+"/") && rel != prefix {
				continue
			}
			if e.Kind != historypkg.KindDir {
				continue
			}
		}
		if e.Kind == historypkg.KindDir {
			more, err := grepTree(loader, root, rel, prefix, re, limit-len(hits))
			if err != nil {
				return nil, err
			}
			hits = append(hits, more...)
			if len(hits) >= limit {
				return hits[:limit], nil
			}
			continue
		}
		content, _, err := historypkg.ReconstructFile(loader, loader, root, rel)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(content), "\n") {
			if !re.MatchString(line) {
				continue
			}
			hits = append(hits, gateway.FsGrepHit{Path: rel, Line: i + 1, Text: line})
			if len(hits) >= limit {
				return hits, nil
			}
		}
	}
	return hits, nil
}

func formatTraceCursor(ns int64, spanID string) string {
	return strings.Join([]string{itoa64(ns), spanID}, "|")
}

func fmtSscanfCursor(cursor string, ns *int64, id *string) (int, error) {
	parts := strings.SplitN(cursor, "|", 2)
	if len(parts) != 2 {
		return 0, errBadCursor
	}
	n, err := parseInt64(parts[0])
	if err != nil {
		return 0, err
	}
	*ns = n
	*id = parts[1]
	return 2, nil
}

func fmtGrepCursor(h gateway.FsGrepHit) string {
	return strings.Join([]string{h.Path, itoa64(int64(h.Line))}, "|")
}

var errBadCursor = errString("bad cursor")

type errString string

func (e errString) Error() string { return string(e) }

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	var neg bool
	if n < 0 {
		neg = true
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func parseInt64(s string) (int64, error) {
	if s == "" {
		return 0, errBadCursor
	}
	var n int64
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, errBadCursor
		}
		n = n*10 + int64(c-'0')
	}
	return n, nil
}
