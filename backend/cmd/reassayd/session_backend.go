package main

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

func (b *storeBackend) CreateSession(ctx context.Context, p gateway.SessionCreateParams) (gateway.SessionCreateResult, error) {
	return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
}

func (b *storeBackend) ListSessions(ctx context.Context, p gateway.ListSessionsParams) (gateway.ListSessionsResult, error) {
	page, pageErr := gateway.ParsePage(p.Limit, p.Cursor)
	if pageErr != nil {
		return gateway.ListSessionsResult{}, pageErr
	}
	if p.WPID != "" {
		ok, err := store.WorkspaceExists(ctx, b.sql, p.WPID)
		if err != nil {
			return gateway.ListSessionsResult{}, gateway.NewError(gateway.ErrInternal, nil)
		}
		if !ok {
			return gateway.ListSessionsResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
		}
	}
	afterID := ""
	if page.Cursor != "" {
		tuple, curErr := gateway.DecodeCursor(page.Cursor)
		if curErr != nil {
			return gateway.ListSessionsResult{}, curErr
		}
		if len(tuple) != 1 {
			return gateway.ListSessionsResult{}, gateway.NewError(gateway.ErrInvalidCursor, nil)
		}
		var sid string
		if err := json.Unmarshal(tuple[0], &sid); err != nil {
			return gateway.ListSessionsResult{}, gateway.NewError(gateway.ErrInvalidCursor, nil)
		}
		afterID = sid
	}
	rows, loadErr := store.ListSessions(ctx, b.sql, store.SessionListFilter{
		WPID: p.WPID, WaitState: p.WaitState, AfterID: afterID, Limit: page.Limit,
	})
	if loadErr != nil {
		b.log.Warn("session.list failed", "err", loadErr)
		return gateway.ListSessionsResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	hasMore := len(rows) > page.Limit
	if hasMore {
		rows = rows[:page.Limit]
	}
	items := make([]gateway.SessionRow, 0, len(rows))
	for _, r := range rows {
		items = append(items, sessionRowToGateway(r))
	}
	var next string
	if hasMore && len(rows) > 0 {
		next = gateway.NextCursor(true, rows[len(rows)-1].SessionID)
	}
	return gateway.ListSessionsResult{Items: items, NextCursor: next, HasMore: hasMore}, nil
}

func (b *storeBackend) GetSession(ctx context.Context, p gateway.GetSessionParams) (gateway.SessionResult, error) {
	r, err := store.GetSession(ctx, b.sql, p.SessionID)
	if err != nil {
		if errors.Is(err, store.ErrSessionNotFound) {
			return gateway.SessionResult{}, gateway.NewError(gateway.ErrUnknownSession, map[string]any{"session_id": p.SessionID})
		}
		b.log.Warn("session.get failed", "session_id", p.SessionID, "err", err)
		return gateway.SessionResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return sessionRowToResult(sessionRowToGateway(r)), nil
}

func (b *storeBackend) ResumeSession(ctx context.Context, p gateway.SessionResumeParams) (gateway.SessionResumeResult, error) {
	return gateway.SessionResumeResult{}, gateway.NewError(gateway.ErrInternal, nil)
}

func (b *storeBackend) CompactSession(ctx context.Context, p gateway.SessionCompactParams) (gateway.SessionCompactResult, error) {
	return gateway.SessionCompactResult{}, gateway.NewError(gateway.ErrInternal, nil)
}

func (b *storeBackend) GetGrants(ctx context.Context, p gateway.GetGrantsParams) (gateway.GrantsResult, error) {
	chain, err := store.GrantChain(ctx, b.sql, p.SessionID)
	if err != nil {
		if errors.Is(err, store.ErrSessionNotFound) {
			return gateway.GrantsResult{}, gateway.NewError(gateway.ErrUnknownSession, map[string]any{"session_id": p.SessionID})
		}
		b.log.Warn("session.grant.get failed", "session_id", p.SessionID, "err", err)
		return gateway.GrantsResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	grants := make([]gateway.Grant, 0, len(chain))
	for _, g := range chain {
		wpScopes, _ := store.WpScopeKeys(g.WpScopesJSON)
		net, _ := store.JSONStringSlice(g.NetDomainsJSON)
		eps, _ := store.JSONStringSlice(g.AllowedEndpointsJSON)
		apps, _ := store.AppIDsFromJSON(g.AllowedAppsJSON)
		grants = append(grants, gateway.Grant{
			GrantID:          g.GrantID,
			Class:            store.GrantClass(g.AllowedOpsJSON),
			WpScopes:         wpScopes,
			NetDomains:       net,
			AllowedEndpoints: eps,
			AllowedApps:      apps,
		})
	}
	return gateway.GrantsResult{Grants: grants}, nil
}

func sessionRowToGateway(r store.SessionRow) gateway.SessionRow {
	out := gateway.SessionRow{
		SessionID:       r.SessionID,
		WPID:            r.WPID,
		BranchID:        r.BranchID,
		ActiveContextID: r.ActiveContextID,
		WaitState:       r.WaitState,
		TaintedPrivate:  r.TaintedPrivate,
		ModelSpec:       json.RawMessage(r.ModelSpecJSON),
	}
	if r.ParentSessionID != "" {
		out.ParentSessionID = r.ParentSessionID
	}
	if r.WaitReasonJSON != "" && r.WaitReasonJSON != "null" {
		out.WaitReasonJSON = json.RawMessage(r.WaitReasonJSON)
	}
	return out
}

func sessionRowToResult(s gateway.SessionRow) gateway.SessionResult {
	return gateway.SessionResult(s)
}

func parseSeqCursor(cursor string) (int64, *gateway.Error) {
	tuple, curErr := gateway.DecodeCursor(cursor)
	if curErr != nil {
		return 0, curErr
	}
	if len(tuple) != 1 {
		return 0, gateway.NewError(gateway.ErrInvalidCursor, nil)
	}
	var num json.Number
	if err := json.Unmarshal(tuple[0], &num); err != nil {
		return 0, gateway.NewError(gateway.ErrInvalidCursor, nil)
	}
	n, err := strconv.ParseInt(num.String(), 10, 64)
	if err != nil {
		return 0, gateway.NewError(gateway.ErrInvalidCursor, nil)
	}
	return n, nil
}

func parseTicketCursor(cursor string) (string, *gateway.Error) {
	tuple, curErr := gateway.DecodeCursor(cursor)
	if curErr != nil {
		return "", curErr
	}
	if len(tuple) != 1 {
		return "", gateway.NewError(gateway.ErrInvalidCursor, nil)
	}
	var id string
	if err := json.Unmarshal(tuple[0], &id); err != nil {
		return "", gateway.NewError(gateway.ErrInvalidCursor, nil)
	}
	return id, nil
}

func trimConfirmation(s string) string {
	return strings.TrimSpace(s)
}
