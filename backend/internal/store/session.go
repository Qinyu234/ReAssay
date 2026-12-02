package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrSessionLoad reports session plane read failures.
var ErrSessionLoad = errors.New("store: load session")

// ErrSessionNotFound reports a missing sessions row.
var ErrSessionNotFound = errors.New("store: session not found")

// SessionRow is one sessions row for session.list / session.get.
type SessionRow struct {
	SessionID       string
	WPID            string
	BranchID        string
	ParentSessionID string
	ActiveContextID string
	WaitState       string
	WaitReasonJSON  string
	TaintedPrivate  int
	ModelSpecJSON   string
}

// SessionListFilter selects sessions for session.list.
type SessionListFilter struct {
	WPID      string
	WaitState string
	AfterID   string // keyset: session_id strictly greater
	Limit     int
}

// ListSessions returns sessions in session_id order (keyset-paginated).
func ListSessions(ctx context.Context, q Querier, f SessionListFilter) ([]SessionRow, error) {
	const base = `
SELECT session_id, wp_id, branch_id, parent_session_id, active_context_id,
       wait_state, COALESCE(wait_reason_json, 'null'), tainted_private, model_spec_json
FROM sessions
WHERE 1=1`
	var (
		query string
		args  []any
	)
	query = base
	if f.WPID != "" {
		query += ` AND wp_id = ?`
		args = append(args, f.WPID)
	}
	if f.WaitState != "" {
		query += ` AND wait_state = ?`
		args = append(args, f.WaitState)
	}
	if f.AfterID != "" {
		query += ` AND session_id > ?`
		args = append(args, f.AfterID)
	}
	query += ` ORDER BY session_id ASC LIMIT ?`
	args = append(args, f.Limit+1)

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %v", ErrSessionLoad, err)
	}
	defer rows.Close()
	var out []SessionRow
	for rows.Next() {
		var r SessionRow
		var parent sql.NullString
		if err := rows.Scan(
			&r.SessionID, &r.WPID, &r.BranchID, &parent, &r.ActiveContextID,
			&r.WaitState, &r.WaitReasonJSON, &r.TaintedPrivate, &r.ModelSpecJSON,
		); err != nil {
			return nil, fmt.Errorf("%w: scan: %v", ErrSessionLoad, err)
		}
		if parent.Valid {
			r.ParentSessionID = parent.String
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %v", ErrSessionLoad, err)
	}
	if out == nil {
		return []SessionRow{}, nil
	}
	return out, nil
}

// GetSession loads one sessions row by session_id.
func GetSession(ctx context.Context, q Querier, sessionID string) (SessionRow, error) {
	if sessionID == "" {
		return SessionRow{}, fmt.Errorf("%w: session_id is required", ErrSessionLoad)
	}
	const query = `
SELECT session_id, wp_id, branch_id, parent_session_id, active_context_id,
       wait_state, COALESCE(wait_reason_json, 'null'), tainted_private, model_spec_json
FROM sessions
WHERE session_id = ?`
	var (
		r      SessionRow
		parent sql.NullString
	)
	err := q.QueryRow(ctx, query, sessionID).Scan(
		&r.SessionID, &r.WPID, &r.BranchID, &parent, &r.ActiveContextID,
		&r.WaitState, &r.WaitReasonJSON, &r.TaintedPrivate, &r.ModelSpecJSON,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SessionRow{}, fmt.Errorf("%w: %q", ErrSessionNotFound, sessionID)
		}
		return SessionRow{}, fmt.Errorf("%w: query: %v", ErrSessionLoad, err)
	}
	if parent.Valid {
		r.ParentSessionID = parent.String
	}
	return r, nil
}

// GrantRow is one session_grants row for session.grant.get.
type GrantRow struct {
	GrantID              string
	ParentGrantID        string
	AllowedOpsJSON       string
	WpScopesJSON         string
	NetDomainsJSON       string
	AllowedEndpointsJSON string
	AllowedAppsJSON      string
	MaxDepth             int
}

// GrantChain returns grants for a session, oldest parent first, session grant last.
func GrantChain(ctx context.Context, q Querier, sessionID string) ([]GrantRow, error) {
	chain := make([]GrantRow, 0, 4)
	var grantID string
	const sessGrantQ = `SELECT grant_id FROM sessions WHERE session_id = ?`
	if err := q.QueryRow(ctx, sessGrantQ, sessionID).Scan(&grantID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%w: %q", ErrSessionNotFound, sessionID)
		}
		return nil, fmt.Errorf("%w: session grant_id: %v", ErrSessionLoad, err)
	}
	for grantID != "" {
		g, err := loadGrant(ctx, q, grantID)
		if err != nil {
			return nil, err
		}
		chain = append([]GrantRow{g}, chain...)
		grantID = g.ParentGrantID
	}
	if chain == nil {
		return []GrantRow{}, nil
	}
	return chain, nil
}

func loadGrant(ctx context.Context, q Querier, grantID string) (GrantRow, error) {
	const query = `
SELECT grant_id, parent_grant_id, allowed_ops_json, wp_scopes_json,
       net_domains_json, allowed_endpoints_json, allowed_apps_json, max_depth
FROM session_grants
WHERE grant_id = ?`
	var (
		g      GrantRow
		parent sql.NullString
	)
	err := q.QueryRow(ctx, query, grantID).Scan(
		&g.GrantID, &parent, &g.AllowedOpsJSON, &g.WpScopesJSON,
		&g.NetDomainsJSON, &g.AllowedEndpointsJSON, &g.AllowedAppsJSON, &g.MaxDepth,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return GrantRow{}, fmt.Errorf("%w: grant %q", ErrSessionLoad, grantID)
		}
		return GrantRow{}, fmt.Errorf("%w: grant query: %v", ErrSessionLoad, err)
	}
	if parent.Valid {
		g.ParentGrantID = parent.String
	}
	return g, nil
}

// WpScopeKeys parses wp_scopes_json object keys as workspace ids.
func WpScopeKeys(wpScopesJSON string) ([]string, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(wpScopesJSON), &m); err != nil {
		return nil, err
	}
	if len(m) == 0 {
		return []string{}, nil
	}
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out, nil
}

// AppIDsFromJSON extracts app_id values from allowed_apps_json.
func AppIDsFromJSON(raw string) ([]string, error) {
	if raw == "" || raw == "[]" {
		return []string{}, nil
	}
	var objs []map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &objs); err != nil {
		return JSONStringSlice(raw)
	}
	out := make([]string, 0, len(objs))
	for _, o := range objs {
		var id string
		if err := json.Unmarshal(o["app_id"], &id); err == nil && id != "" {
			out = append(out, id)
		}
	}
	return out, nil
}

// JSONStringSlice parses a JSON string array column.
func JSONStringSlice(raw string) ([]string, error) {
	var out []string
	if raw == "" || raw == "[]" {
		return []string{}, nil
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	if out == nil {
		return []string{}, nil
	}
	return out, nil
}
