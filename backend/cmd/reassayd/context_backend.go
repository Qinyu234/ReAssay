package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

const errSeqBlocked = gateway.ErrSeqBlocked

func (b *storeBackend) CreateContext(ctx context.Context, p gateway.ContextCreateParams) (gateway.ContextCreateResult, error) {
	if p.PresetID == "" {
		return gateway.ContextCreateResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "preset_id"})
	}
	var one int
	if err := b.sql.QueryRow(ctx, `SELECT 1 FROM meta_presets WHERE preset_id = ?`, p.PresetID).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return gateway.ContextCreateResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "preset_id"})
		}
		return gateway.ContextCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	suffix, err := randomID()
	if err != nil {
		return gateway.ContextCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	contextID := "ctx_" + suffix
	if err := store.CreateContextStream(ctx, b.sql, contextID, p.PresetID, 0); err != nil {
		b.log.Warn("context.create failed", "err", err)
		return gateway.ContextCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return gateway.ContextCreateResult{ContextID: contextID}, nil
}

func (b *storeBackend) Read(ctx context.Context, p gateway.ReadParams) (gateway.ReadResult, error) {
	page, pageErr := gateway.ParsePage(p.Limit, p.Cursor)
	if pageErr != nil {
		return gateway.ReadResult{}, pageErr
	}
	meta, err := store.GetContextStream(ctx, b.sql, p.ContextID)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.ReadResult{}, gateway.NewError(gateway.ErrContextNotFound, map[string]any{"context_id": p.ContextID})
		}
		b.log.Warn("context.read meta failed", "context_id", p.ContextID, "err", err)
		return gateway.ReadResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	afterSeq := int64(0)
	if page.Cursor != "" {
		var seqErr *gateway.Error
		afterSeq, seqErr = parseSeqCursor(page.Cursor)
		if seqErr != nil {
			return gateway.ReadResult{}, seqErr
		}
	}
	rows, err := store.ListContextEvents(ctx, b.sql, store.ContextReadFilter{
		ContextID: p.ContextID,
		FromSeq:   p.FromSeq,
		ToSeq:     p.ToSeq,
		AfterSeq:  afterSeq,
		Limit:     page.Limit,
	})
	if err != nil {
		b.log.Warn("context.read failed", "context_id", p.ContextID, "err", err)
		return gateway.ReadResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	hasMore := len(rows) > page.Limit
	if hasMore {
		rows = rows[:page.Limit]
	}
	items := make([]gateway.ContextEvent, 0, len(rows))
	for _, r := range rows {
		items = append(items, contextEventToGateway(r))
	}
	var next string
	if hasMore && len(rows) > 0 {
		next = gateway.NextCursor(true, rows[len(rows)-1].Seq)
	}
	return gateway.ReadResult{
		Items: items, NextCursor: next, HasMore: hasMore,
		BoundarySeq: meta.CurrentSeq,
	}, nil
}

func (b *storeBackend) Grep(ctx context.Context, p gateway.GrepParams) (gateway.GrepResult, error) {
	if p.ContextID == "" {
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "context_id"})
	}
	if _, err := store.GetContextStream(ctx, b.sql, p.ContextID); err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.GrepResult{}, gateway.NewError(gateway.ErrContextNotFound, map[string]any{"context_id": p.ContextID})
		}
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	re, err := regexp.Compile(p.Pattern)
	if err != nil {
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "pattern", "reason": "invalid RE2"})
	}
	page, pageErr := gateway.ParsePage(p.Limit, p.Cursor)
	if pageErr != nil {
		return gateway.GrepResult{}, pageErr
	}
	var after grepMatchKey
	if page.Cursor != "" {
		var curErr *gateway.Error
		after, curErr = parseGrepMatchCursor(page.Cursor)
		if curErr != nil {
			return gateway.GrepResult{}, curErr
		}
	}

	rows, err := store.ListAllContextEvents(ctx, b.sql, p.ContextID, nil, nil)
	if err != nil {
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	var allMatches []gateway.GrepMatch
	for _, ev := range rows {
		blocks, _ := parseCanonicalBlocks(ev.CanonicalBlocksJSON)
		for bi, blk := range blocks {
			if blk.Kind != "text" || blk.Text == "" {
				continue
			}
			locs := re.FindAllStringIndex(blk.Text, -1)
			for _, loc := range locs {
				m := gateway.GrepMatch{Seq: ev.Seq, BlockIndex: bi, Start: loc[0], End: loc[1]}
				allMatches = append(allMatches, m)
			}
		}
	}
	if allMatches == nil {
		allMatches = []gateway.GrepMatch{}
	}

	var matches []gateway.GrepMatch
	for _, m := range allMatches {
		if matchKeyOf(m).after(after) {
			matches = append(matches, m)
		}
	}
	hasMore := len(matches) > page.Limit
	if hasMore {
		matches = matches[:page.Limit]
	}
	if matches == nil {
		matches = []gateway.GrepMatch{}
	}
	var next string
	if hasMore && len(matches) > 0 {
		m := matches[len(matches)-1]
		next = gateway.NextCursor(true, m.Seq, m.BlockIndex, m.Start, m.End)
	}
	return gateway.GrepResult{Matches: matches, NextCursor: next, HasMore: hasMore}, nil
}

type grepMatchKey struct {
	Seq        int64
	BlockIndex int
	Start      int
	End        int
}

func matchKeyOf(m gateway.GrepMatch) grepMatchKey {
	return grepMatchKey{Seq: m.Seq, BlockIndex: m.BlockIndex, Start: m.Start, End: m.End}
}

func (k grepMatchKey) after(other grepMatchKey) bool {
	if other == (grepMatchKey{}) {
		return true
	}
	if k.Seq != other.Seq {
		return k.Seq > other.Seq
	}
	if k.BlockIndex != other.BlockIndex {
		return k.BlockIndex > other.BlockIndex
	}
	if k.Start != other.Start {
		return k.Start > other.Start
	}
	if k.End != other.End {
		return k.End > other.End
	}
	return false
}

func parseGrepMatchCursor(cursor string) (grepMatchKey, *gateway.Error) {
	tuple, curErr := gateway.DecodeCursor(cursor)
	if curErr != nil {
		return grepMatchKey{}, curErr
	}
	if len(tuple) != 4 {
		return grepMatchKey{}, gateway.NewError(gateway.ErrInvalidCursor, nil)
	}
	var vals [4]int64
	for i, raw := range tuple {
		var num json.Number
		if err := json.Unmarshal(raw, &num); err != nil {
			return grepMatchKey{}, gateway.NewError(gateway.ErrInvalidCursor, nil)
		}
		n, err := num.Int64()
		if err != nil || n < 0 {
			return grepMatchKey{}, gateway.NewError(gateway.ErrInvalidCursor, nil)
		}
		vals[i] = n
	}
	if vals[0] < 1 || vals[1] > int64(^uint(0)>>1) || vals[2] > int64(^uint(0)>>1) || vals[3] > int64(^uint(0)>>1) {
		return grepMatchKey{}, gateway.NewError(gateway.ErrInvalidCursor, nil)
	}
	return grepMatchKey{
		Seq:        int64(vals[0]),
		BlockIndex: int(vals[1]),
		Start:      int(vals[2]),
		End:        int(vals[3]),
	}, nil
}

func (b *storeBackend) Append(ctx context.Context, p gateway.AppendParams) (gateway.AppendResult, error) {
	if p.ContextID == "" || p.Text == "" {
		return gateway.AppendResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	role := p.Role
	if role == "" {
		role = "user"
	}

	principal := "agent"
	seq, err := store.AppendContextUserTextWithExpected(ctx, b.sql, p.ContextID, role, p.Text, principal, p.ExpectedSeq)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.AppendResult{}, gateway.NewError(gateway.ErrContextNotFound, map[string]any{"context_id": p.ContextID})
		}
		if errors.Is(err, store.ErrContextArchived) {
			return gateway.AppendResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
		}
		if errors.Is(err, store.ErrContextSeqBlocked) || strings.Contains(err.Error(), "reservation") {
			return gateway.AppendResult{}, gateway.NewError(errSeqBlocked, map[string]any{"context_id": p.ContextID})
		}
		b.log.Warn("context.append failed", "context_id", p.ContextID, "err", err)
		return gateway.AppendResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	b.publishContextAppended(p.ContextID, seq, "")
	return gateway.AppendResult{Seq: seq}, nil
}

func (b *storeBackend) Send(ctx context.Context, p gateway.SendParams) (gateway.SendResult, error) {
	return b.sendOllama(ctx, p)
}

func (b *storeBackend) ArchiveContext(ctx context.Context, p gateway.ContextArchiveParams) (gateway.ContextArchiveResult, error) {
	if p.ContextID == "" {
		return gateway.ContextArchiveResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "context_id"})
	}
	// Context append-only events are sealed, not rewritten. Writer identity attribution remains a C3 gap:
	// gateway principal tokens are not yet mapped to an authenticated principal id.
	principal := "agent"
	seq, err := store.ArchiveContext(ctx, b.sql, p.ContextID, principal)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.ContextArchiveResult{}, gateway.NewError(gateway.ErrContextNotFound, map[string]any{"context_id": p.ContextID})
		}
		if errors.Is(err, store.ErrContextArchived) {
			return gateway.ContextArchiveResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
		}
		if errors.Is(err, store.ErrContextSeqBlocked) {
			return gateway.ContextArchiveResult{}, gateway.NewError(gateway.ErrSeqBlocked, map[string]any{"context_id": p.ContextID})
		}
		b.log.Warn("context.archive failed", "context_id", p.ContextID, "err", err)
		return gateway.ContextArchiveResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return gateway.ContextArchiveResult{Seq: seq}, nil
}

func contextEventToGateway(r store.ContextEventRow) gateway.ContextEvent {
	ev := gateway.ContextEvent{
		Seq: r.Seq, Role: r.Role, TurnID: r.TurnID,
	}
	if r.InputSnapID != "" {
		ev.InputSnapID = r.InputSnapID
	}
	if r.OutputSnapID != "" {
		ev.OutputSnapID = r.OutputSnapID
	}
	blocks, err := parseCanonicalBlocks(r.CanonicalBlocksJSON)
	if err != nil || blocks == nil {
		ev.Blocks = []gateway.ContentBlock{}
	} else {
		ev.Blocks = blocks
	}
	return ev
}

func parseCanonicalBlocks(raw string) ([]gateway.ContentBlock, error) {
	var wire []gateway.ContentBlock
	if err := json.Unmarshal([]byte(raw), &wire); err != nil {

		var one gateway.ContentBlock
		if err2 := json.Unmarshal([]byte(raw), &one); err2 == nil {
			return []gateway.ContentBlock{one}, nil
		}
		return nil, err
	}
	return wire, nil
}
