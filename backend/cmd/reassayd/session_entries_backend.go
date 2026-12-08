package main

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

func sessionEntryToGateway(r store.SessionEntryRow) gateway.SessionEntry {
	out := gateway.SessionEntry{
		SessionID:   r.SessionID,
		SessionSeq:  r.SessionSeq,
		ContextID:   r.ContextID,
		FromSeq:     r.FromSeq,
		ToSeq:       r.ToSeq,
		Kind:        r.Kind,
		Label:       r.Label,
		CreatedAtMs: r.CreatedAtMs,
		Provenance:  json.RawMessage(r.Provenance),
	}
	if len(out.Provenance) == 0 {
		out.Provenance = json.RawMessage("{}")
	}
	return out
}

func sessionEntryList(in []gateway.SessionEntry) []gateway.SessionEntry {
	if in == nil {
		return []gateway.SessionEntry{}
	}
	return in
}

func (b *storeBackend) AppendSession(ctx context.Context, p gateway.SessionAppendParams) (gateway.SessionAppendResult, error) {
	if p.SessionID == "" {
		return gateway.SessionAppendResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "session_id"})
	}
	if p.Kind == "" {
		return gateway.SessionAppendResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "kind"})
	}
	prov := "{}"
	if len(p.Provenance) != 0 {
		prov = string(p.Provenance)
		if !json.Valid(p.Provenance) {
			return gateway.SessionAppendResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "provenance_json"})
		}
	}

	out, err := store.AppendSessionEntry(ctx, b.sql, store.SessionEntryInput{
		SessionID:  p.SessionID,
		ContextID:  p.ContextID,
		FromSeq:    p.FromSeq,
		ToSeq:      p.ToSeq,
		Kind:       p.Kind,
		Label:      p.Label,
		Provenance: prov,
	})
	if err != nil {
		return gateway.SessionAppendResult{}, sessionEntryError(err)
	}
	return gateway.SessionAppendResult{SessionSeq: out.SessionSeq}, nil
}

func (b *storeBackend) ReadSession(ctx context.Context, p gateway.SessionReadParams) (gateway.SessionReadResult, error) {
	if p.SessionID == "" {
		return gateway.SessionReadResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "session_id"})
	}
	if p.From < 0 {
		return gateway.SessionReadResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "from"})
	}
	page, pageErr := gateway.ParsePage(p.Limit, p.Cursor)
	if pageErr != nil {
		return gateway.SessionReadResult{}, pageErr
	}
	if _, err := store.GetSession(ctx, b.sql, p.SessionID); err != nil {
		return gateway.SessionReadResult{}, sessionEntryError(err)
	}
	afterSeq := int64(0)
	if page.Cursor != "" {
		var curErr *gateway.Error
		afterSeq, curErr = parseSeqCursor(page.Cursor)
		if curErr != nil {
			return gateway.SessionReadResult{}, curErr
		}
	}
	rows, err := store.ListSessionEntries(ctx, b.sql, store.SessionEntryFilter{
		SessionID: p.SessionID,
		FromSeq:   p.From,
		AfterSeq:  afterSeq,
		Limit:     page.Limit,
	})
	if err != nil {
		b.log.Warn("session.read failed", "session_id", p.SessionID, "err", err)
		return gateway.SessionReadResult{}, sessionEntryError(err)
	}
	hasMore := len(rows) > page.Limit
	if hasMore {
		rows = rows[:page.Limit]
	}
	items := make([]gateway.SessionEntry, 0, len(rows))
	for _, r := range rows {
		items = append(items, sessionEntryToGateway(r))
	}
	var next string
	if hasMore && len(rows) > 0 {
		next = gateway.NextCursor(true, rows[len(rows)-1].SessionSeq)
	}
	return gateway.SessionReadResult{Items: items, NextCursor: next, HasMore: hasMore}, nil
}

func (b *storeBackend) GrepSession(ctx context.Context, p gateway.SessionGrepParams) (gateway.SessionGrepResult, error) {
	matches, page, err := b.sessionMatchingEntries(ctx, p.SessionID, p.Pattern, p.Cursor, p.Limit, true)
	if err != nil {
		return gateway.SessionGrepResult{}, err
	}
	hasMore := len(matches) > page.Limit
	if hasMore {
		matches = matches[:page.Limit]
	}
	var next string
	if hasMore && len(matches) > 0 {
		next = gateway.NextCursor(true, matches[len(matches)-1].SessionSeq)
	}
	return gateway.SessionGrepResult{Items: sessionEntryList(matches), NextCursor: next, HasMore: hasMore}, nil
}

func (b *storeBackend) GlobSession(ctx context.Context, p gateway.SessionGlobParams) (gateway.SessionGlobResult, error) {
	matches, page, err := b.sessionMatchingEntries(ctx, p.SessionID, p.Pattern, p.Cursor, p.Limit, false)
	if err != nil {
		return gateway.SessionGlobResult{}, err
	}
	hasMore := len(matches) > page.Limit
	if hasMore {
		matches = matches[:page.Limit]
	}
	var next string
	if hasMore && len(matches) > 0 {
		next = gateway.NextCursor(true, matches[len(matches)-1].SessionSeq)
	}
	return gateway.SessionGlobResult{Items: sessionEntryList(matches), NextCursor: next, HasMore: hasMore}, nil
}

func (b *storeBackend) sessionMatchingEntries(ctx context.Context, sessionID, pattern string, cursor *string, limit *int, grep bool) ([]gateway.SessionEntry, gateway.Page, error) {
	if sessionID == "" {
		return nil, gateway.Page{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "session_id"})
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, gateway.Page{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "pattern", "reason": "invalid RE2"})
	}
	page, pageErr := gateway.ParsePage(limit, cursor)
	if pageErr != nil {
		return nil, gateway.Page{}, pageErr
	}
	afterSeq := int64(0)
	if page.Cursor != "" {
		var curErr *gateway.Error
		afterSeq, curErr = parseSeqCursor(page.Cursor)
		if curErr != nil {
			return nil, gateway.Page{}, curErr
		}
	}
	if _, err := store.GetSession(ctx, b.sql, sessionID); err != nil {
		return nil, gateway.Page{}, sessionEntryError(err)
	}
	rows, err := store.ListAllSessionEntries(ctx, b.sql, sessionID)
	if err != nil {
		return nil, gateway.Page{}, sessionEntryError(err)
	}
	var matches []gateway.SessionEntry
	for _, r := range rows {
		ev := sessionEntryToGateway(r)
		if ev.SessionSeq <= afterSeq {
			continue
		}
		if grep {
			if re.MatchString(sessionEntrySearchable(ev)) {
				matches = append(matches, ev)
			}
		} else if ev.Label != nil && re.MatchString(*ev.Label) {
			matches = append(matches, ev)
		}
	}
	if matches == nil {
		matches = []gateway.SessionEntry{}
	}
	sort.Slice(matches, func(i, j int) bool { return matches[i].SessionSeq < matches[j].SessionSeq })
	if len(matches) > page.Limit+1 {
		matches = matches[:page.Limit+1]
	}
	return matches, page, nil
}

func sessionEntrySearchable(ev gateway.SessionEntry) string {
	label := ""
	if ev.Label != nil {
		label = *ev.Label
	}
	fromSeq := ""
	if ev.FromSeq != nil {
		fromSeq = strconv.FormatInt(*ev.FromSeq, 10)
	}
	toSeq := ""
	if ev.ToSeq != nil {
		toSeq = strconv.FormatInt(*ev.ToSeq, 10)
	}
	fields := []string{
		ev.SessionID,
		strconv.FormatInt(ev.SessionSeq, 10),
		ev.ContextID,
		fromSeq,
		toSeq,
		ev.Kind,
		label,
		strconv.FormatInt(ev.CreatedAtMs, 10),
		string(ev.Provenance),
	}
	return strings.Join(fields, "\n")
}

func (b *storeBackend) ArchiveSession(ctx context.Context, p gateway.SessionArchiveParams) (gateway.SessionArchiveResult, error) {
	if p.SessionID == "" {
		return gateway.SessionArchiveResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "session_id"})
	}
	out, err := store.ArchiveSession(ctx, b.sql, p.SessionID, `{"source":"session.archive"}`)
	if err != nil {
		return gateway.SessionArchiveResult{}, sessionEntryError(err)
	}
	return gateway.SessionArchiveResult{SessionSeq: out.SessionSeq}, nil
}
