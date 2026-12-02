package main

import (
	"context"
	"errors"
	"time"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

const errConfirmationMismatch = "ErrConfirmationMismatch"

// ListTickets implements approval.list.
func (b *storeBackend) ListTickets(ctx context.Context, p gateway.ListTicketsParams) (gateway.ListTicketsResult, error) {
	page, pageErr := gateway.ParsePage(p.Limit, p.Cursor)
	if pageErr != nil {
		return gateway.ListTicketsResult{}, pageErr
	}
	afterID := ""
	if page.Cursor != "" {
		var curErr *gateway.Error
		afterID, curErr = parseTicketCursor(page.Cursor)
		if curErr != nil {
			return gateway.ListTicketsResult{}, curErr
		}
	}
	now := time.Now().UnixMilli()
	rows, err := store.ListExecTickets(ctx, b.sql, store.TicketListFilter{
		Status: p.Status, AfterID: afterID, Limit: page.Limit, NowMs: now,
	})
	if err != nil {
		b.log.Warn("approval.list failed", "err", err)
		return gateway.ListTicketsResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	hasMore := len(rows) > page.Limit
	if hasMore {
		rows = rows[:page.Limit]
	}
	items := make([]gateway.Ticket, 0, len(rows))
	for _, r := range rows {
		items = append(items, ticketToGateway(r))
	}
	var next string
	if hasMore && len(rows) > 0 {
		next = gateway.NextCursor(true, rows[len(rows)-1].TicketID)
	}
	if len(items) == 0 {
		return gateway.ListTicketsResult{Items: []gateway.Ticket{}, HasMore: false}, nil
	}
	return gateway.ListTicketsResult{Items: items, NextCursor: next, HasMore: hasMore}, nil
}

// Decide implements approval.decide (human plane).
func (b *storeBackend) Decide(ctx context.Context, p gateway.DecideParams) (gateway.DecideResult, error) {
	if p.TicketID == "" {
		return gateway.DecideResult{}, gateway.NewError(gateway.ErrTicketNotFound, map[string]any{"ticket_id": p.TicketID})
	}
	switch p.Decision {
	case "allow_once", "allow_for_turn", "deny":
	default:
		return gateway.DecideResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "decision"})
	}
	now := time.Now().UnixMilli()
	row, err := store.LoadTicketDecision(ctx, b.sql, p.TicketID)
	if err != nil {
		if errors.Is(err, store.ErrTicketNotFound) {
			return gateway.DecideResult{}, gateway.NewError(gateway.ErrTicketNotFound, map[string]any{"ticket_id": p.TicketID})
		}
		return gateway.DecideResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if row.Consumed != 0 {
		return gateway.DecideResult{}, gateway.NewError(gateway.ErrTicketConsumed, map[string]any{"ticket_id": p.TicketID})
	}
	if row.ExpiresAtMs <= now {
		return gateway.DecideResult{}, gateway.NewError(gateway.ErrTicketExpired, map[string]any{"ticket_id": p.TicketID})
	}
	tier := store.OpTier(row.Op)
	needsConfirm := tier >= 3 || row.TaintedPrivate != 0
	if needsConfirm && p.Decision != "deny" {
		conf := trimConfirmation(p.TypedConfirmation)
		if conf == "" || conf != p.TicketID {
			return gateway.DecideResult{}, gateway.NewError(errConfirmationMismatch, map[string]any{"ticket_id": p.TicketID})
		}
	}
	status := "denied"
	if p.Decision != "deny" {
		status = "approved"
	}
	if err := store.MarkTicketConsumed(ctx, b.sql, p.TicketID); err != nil {
		return gateway.DecideResult{}, gateway.NewError(gateway.ErrTicketConsumed, map[string]any{"ticket_id": p.TicketID})
	}
	if row.SessionID != "" {
		b.publishSessionChanged(row.SessionID)
	}
	return gateway.DecideResult{TicketID: p.TicketID, Status: status}, nil
}

func ticketToGateway(r store.TicketRow) gateway.Ticket {
	tier := store.OpTier(r.Op)
	isRev := 1
	if tier >= 3 {
		isRev = 0
	}
	wpScopes, _ := store.WpScopeKeys(r.WpScopesJSON)
	return gateway.Ticket{
		TicketID:       r.TicketID,
		SessionID:      r.SessionID,
		Op:             r.Op,
		ArgsHuman:      r.Op,
		ArgsSha256:     store.ArgsSha256Hex(r.ArgsSha256),
		Tier:           tier,
		IsReversible:   isRev,
		TaintedPrivate: r.TaintedPrivate,
		WpScopes:       wpScopes,
		ExpiresAtMs:    r.ExpiresAtMs,
	}
}
