package store

import (
	"context"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

var ErrTicketLoad = errors.New("store: load ticket")

var ErrTicketNotFound = errors.New("store: ticket not found")

type TicketRow struct {
	TicketID       string
	SessionID      string
	Op             string
	ArgsSha256     []byte
	ExpiresAtMs    int64
	Consumed       int
	TaintedPrivate int
	WpScopesJSON   string
}

type TicketListFilter struct {
	Status  string
	AfterID string
	Limit   int
	NowMs   int64
}

func ListExecTickets(ctx context.Context, q Querier, f TicketListFilter) ([]TicketRow, error) {
	if f.NowMs == 0 {
		f.NowMs = time.Now().UnixMilli()
	}
	const base = `
SELECT t.ticket_id, tt.session_id, t.op, t.args_sha256, t.expires_at_ms, t.consumed,
       s.tainted_private, sg.wp_scopes_json
FROM exec_tickets t
JOIN turn_tokens tt
  ON tt.token_sha256 = t.token_sha256
 AND tt.grant_id = t.grant_id
 AND tt.turn_id = t.turn_id
JOIN sessions s ON s.session_id = tt.session_id
JOIN session_grants sg ON sg.grant_id = t.grant_id
WHERE 1=1`
	var (
		query string
		args  []any
	)
	query = base
	switch f.Status {
	case "pending":
		query += ` AND t.consumed = 0 AND t.expires_at_ms > ?`
		args = append(args, f.NowMs)
	case "decided":
		query += ` AND (t.consumed = 1 OR t.expires_at_ms <= ?)`
		args = append(args, f.NowMs)
	}
	if f.AfterID != "" {
		query += ` AND t.ticket_id > ?`
		args = append(args, f.AfterID)
	}
	query += ` ORDER BY t.ticket_id ASC LIMIT ?`
	args = append(args, f.Limit+1)

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %w", ErrTicketLoad, err)
	}
	defer rows.Close()
	var out []TicketRow
	for rows.Next() {
		var r TicketRow
		if err := rows.Scan(
			&r.TicketID, &r.SessionID, &r.Op, &r.ArgsSha256,
			&r.ExpiresAtMs, &r.Consumed, &r.TaintedPrivate, &r.WpScopesJSON,
		); err != nil {
			return nil, fmt.Errorf("%w: scan: %w", ErrTicketLoad, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %w", ErrTicketLoad, err)
	}
	if out == nil {
		return []TicketRow{}, nil
	}
	return out, nil
}

type TicketDecisionRow struct {
	TicketID       string
	SessionID      string
	Op             string
	ExpiresAtMs    int64
	Consumed       int
	TaintedPrivate int
}

func LoadTicketDecision(ctx context.Context, q Querier, ticketID string) (TicketDecisionRow, error) {
	const query = `
SELECT t.ticket_id, tt.session_id, t.op, t.expires_at_ms, t.consumed, s.tainted_private
FROM exec_tickets t
JOIN turn_tokens tt
  ON tt.token_sha256 = t.token_sha256
 AND tt.grant_id = t.grant_id
 AND tt.turn_id = t.turn_id
JOIN sessions s ON s.session_id = tt.session_id
WHERE t.ticket_id = ?`
	var r TicketDecisionRow
	err := q.QueryRow(ctx, query, ticketID).Scan(
		&r.TicketID, &r.SessionID, &r.Op, &r.ExpiresAtMs, &r.Consumed, &r.TaintedPrivate,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TicketDecisionRow{}, fmt.Errorf("%w: %q", ErrTicketNotFound, ticketID)
		}
		return TicketDecisionRow{}, fmt.Errorf("%w: query: %w", ErrTicketLoad, err)
	}
	return r, nil
}

func MarkTicketConsumed(ctx context.Context, eng Engine, ticketID string) error {
	res, err := eng.Exec(ctx, `UPDATE exec_tickets SET consumed = 1 WHERE ticket_id = ? AND consumed = 0`, ticketID)
	if err != nil {
		return fmt.Errorf("%w: update: %w", ErrTicketLoad, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return fmt.Errorf("%w: ticket already consumed", ErrTicketLoad)
	}
	return nil
}

func OpTier(op string) int {
	op = strings.TrimSpace(op)
	switch {
	case op == "git.push" || strings.HasPrefix(op, "git.push"):
		return 3
	case strings.HasPrefix(op, "boxfile."), strings.HasPrefix(op, "pkg_registry"):
		return 2
	case strings.HasPrefix(op, "fs_"), strings.HasPrefix(op, "curl"):
		if strings.Contains(op, "rm") || strings.Contains(op, "purge") {
			return 3
		}
		return 1
	case strings.HasPrefix(op, "context."):
		return 2
	default:

		if strings.HasSuffix(op, "_r") || strings.Contains(op, "cat") || strings.Contains(op, "grep") {
			return 0
		}
		return 1
	}
}

func ArgsSha256Hex(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return hex.EncodeToString(b)
}

func GrantClass(allowedOpsJSON string) int {
	ops, err := JSONStringSlice(allowedOpsJSON)
	if err != nil || len(ops) == 0 {
		return 1
	}
	max := 0
	for _, op := range ops {
		if t := OpTier(op); t > max {
			max = t
		}
	}
	return max
}
