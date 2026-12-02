package main

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

const errSeqBlocked = "ErrSeqBlocked"
const errProviderNotConfigured = "ErrProviderNotConfigured"

// Read implements context.read.
func (b *storeBackend) Read(ctx context.Context, p gateway.ReadParams) (gateway.ReadResult, error) {
	page, pageErr := gateway.ParsePage(p.Limit, p.Cursor)
	if pageErr != nil {
		return gateway.ReadResult{}, pageErr
	}
	meta, err := store.GetContextStream(ctx, b.sql, p.ContextID)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.ReadResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
		}
		b.log.Warn("context.read meta failed", "context_id", p.ContextID, "err", err)
		return gateway.ReadResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if meta.Archived != 0 {
		return gateway.ReadResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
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

// Grep implements context.grep (RE2 via Go regexp).
func (b *storeBackend) Grep(ctx context.Context, p gateway.GrepParams) (gateway.GrepResult, error) {
	meta, err := store.GetContextStream(ctx, b.sql, p.ContextID)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.GrepResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
		}
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if meta.Archived != 0 {
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
	}
	re, err := regexp.Compile(p.Pattern)
	if err != nil {
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "pattern", "reason": "invalid RE2"})
	}
	rows, err := store.ListContextEvents(ctx, b.sql, store.ContextReadFilter{
		ContextID: p.ContextID,
		Limit:     gateway.MaxPageSize,
	})
	if err != nil {
		return gateway.GrepResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	var matches []gateway.GrepMatch
	for _, ev := range rows {
		blocks, _ := parseCanonicalBlocks(ev.CanonicalBlocksJSON)
		for bi, blk := range blocks {
			if blk.Kind != "text" || blk.Text == "" {
				continue
			}
			locs := re.FindAllStringIndex(blk.Text, -1)
			for _, loc := range locs {
				matches = append(matches, gateway.GrepMatch{
					Seq: ev.Seq, BlockIndex: bi, Start: loc[0], End: loc[1],
				})
			}
		}
	}
	if matches == nil {
		matches = []gateway.GrepMatch{}
	}
	return gateway.GrepResult{Matches: matches}, nil
}

// Append implements context.append (minimal SQLite append).
func (b *storeBackend) Append(ctx context.Context, p gateway.AppendParams) (gateway.AppendResult, error) {
	if p.ContextID == "" || p.Text == "" {
		return gateway.AppendResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	role := p.Role
	if role == "" {
		role = "user"
	}
	principal := p.PrincipalToken
	if principal == "" {
		principal = "agent"
	}
	seq, err := store.AppendContextUserText(ctx, b.sql, p.ContextID, role, p.Text, principal)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) || errors.Is(err, store.ErrContextArchived) {
			return gateway.AppendResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
		}
		if strings.Contains(err.Error(), "reservation") {
			return gateway.AppendResult{}, gateway.NewError(errSeqBlocked, map[string]any{"context_id": p.ContextID})
		}
		b.log.Warn("context.append failed", "context_id", p.ContextID, "err", err)
		return gateway.AppendResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	b.publishContextAppended(p.ContextID, seq, "")
	return gateway.AppendResult{Seq: seq}, nil
}

// Send stubs provider dispatch; append path remains real. Returns a clear error
// when no LLM adapter is wired (api_contract.md §1.3 does not name this code yet).
func (b *storeBackend) Send(ctx context.Context, p gateway.SendParams) (gateway.SendResult, error) {
	meta, err := store.GetContextStream(ctx, b.sql, p.ContextID)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.SendResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
		}
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if meta.Archived != 0 {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
	}
	blocked, status, err := store.HasBlockingReservation(ctx, b.sql, p.ContextID)
	if err != nil {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if blocked {
		return gateway.SendResult{}, gateway.NewError(errSeqBlocked, map[string]any{
			"context_id": p.ContextID, "blocking_status": status,
		})
	}
	return gateway.SendResult{}, gateway.NewError(errProviderNotConfigured, map[string]any{
		"context_id": p.ContextID,
		"reason":     "no provider adapter wired for context.send",
	})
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
		// Tolerate {kind,text} objects as single-element arrays.
		var one gateway.ContentBlock
		if err2 := json.Unmarshal([]byte(raw), &one); err2 == nil {
			return []gateway.ContentBlock{one}, nil
		}
		return nil, err
	}
	return wire, nil
}
