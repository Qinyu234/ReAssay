package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrContextLoad reports context plane failures.
var ErrContextLoad = errors.New("store: load context")

// ErrContextNotFound reports a missing context_streams row.
var ErrContextNotFound = errors.New("store: context not found")

// ErrContextArchived reports archived = 1.
var ErrContextArchived = errors.New("store: context archived")

// ContextStreamMeta is header state for one context_streams row.
type ContextStreamMeta struct {
	ContextID   string
	Archived    int
	CurrentSeq  int64
	Tainted     int
	PresetID    string
}

// GetContextStream loads context_streams metadata.
func GetContextStream(ctx context.Context, q Querier, contextID string) (ContextStreamMeta, error) {
	if contextID == "" {
		return ContextStreamMeta{}, fmt.Errorf("%w: context_id is required", ErrContextLoad)
	}
	const query = `
SELECT context_id, archived, current_seq, tainted_private, preset_id
FROM context_streams
WHERE context_id = ?`
	var m ContextStreamMeta
	err := q.QueryRow(ctx, query, contextID).Scan(
		&m.ContextID, &m.Archived, &m.CurrentSeq, &m.Tainted, &m.PresetID,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ContextStreamMeta{}, fmt.Errorf("%w: %q", ErrContextNotFound, contextID)
		}
		return ContextStreamMeta{}, fmt.Errorf("%w: query: %v", ErrContextLoad, err)
	}
	return m, nil
}

// ContextEventRow is one context_events row for read/grep.
type ContextEventRow struct {
	Seq                 int64
	Role                string
	CanonicalBlocksJSON string
	InputSnapID         string
	OutputSnapID        string
	TurnID              string
}

// ContextReadFilter selects context_events for context.read.
type ContextReadFilter struct {
	ContextID string
	FromSeq   *int64
	ToSeq     *int64
	AfterSeq  int64 // keyset: seq strictly greater; 0 means from start
	Limit     int
}

// ListContextEvents returns events ordered by seq ASC.
func ListContextEvents(ctx context.Context, q Querier, f ContextReadFilter) ([]ContextEventRow, error) {
	const base = `
SELECT e.seq, e.role, e.canonical_blocks_json,
       COALESCE(e.input_snap_id, ''), COALESCE(e.output_snap_id, ''),
       COALESCE(s.active_turn_id, '')
FROM context_events e
LEFT JOIN sessions s ON s.active_context_id = e.context_id
WHERE e.context_id = ?`
	var (
		query string
		args  []any
	)
	query = base
	args = append(args, f.ContextID)
	if f.FromSeq != nil {
		query += ` AND e.seq >= ?`
		args = append(args, *f.FromSeq)
	}
	if f.ToSeq != nil {
		query += ` AND e.seq <= ?`
		args = append(args, *f.ToSeq)
	}
	if f.AfterSeq > 0 {
		query += ` AND e.seq > ?`
		args = append(args, f.AfterSeq)
	}
	query += ` ORDER BY e.seq ASC LIMIT ?`
	args = append(args, f.Limit+1)

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %v", ErrContextLoad, err)
	}
	defer rows.Close()
	var out []ContextEventRow
	for rows.Next() {
		var r ContextEventRow
		if err := rows.Scan(
			&r.Seq, &r.Role, &r.CanonicalBlocksJSON,
			&r.InputSnapID, &r.OutputSnapID, &r.TurnID,
		); err != nil {
			return nil, fmt.Errorf("%w: scan: %v", ErrContextLoad, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %v", ErrContextLoad, err)
	}
	if out == nil {
		return []ContextEventRow{}, nil
	}
	return out, nil
}

// HasBlockingReservation reports IN_FLIGHT or UNKNOWN_INTERRUPTED reservations.
func HasBlockingReservation(ctx context.Context, q Querier, contextID string) (bool, string, error) {
	const query = `
SELECT status FROM context_send_reservations
WHERE context_id = ?
  AND status IN ('IN_FLIGHT', 'UNKNOWN_INTERRUPTED')
LIMIT 1`
	var status string
	err := q.QueryRow(ctx, query, contextID).Scan(&status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, "", nil
		}
		return false, "", fmt.Errorf("%w: reservation: %v", ErrContextLoad, err)
	}
	return true, status, nil
}

// AppendContextUserText appends one user text event and bumps current_seq atomically.
func AppendContextUserText(ctx context.Context, eng Engine, contextID, role, text, writerPrincipal string) (int64, error) {
	if contextID == "" || text == "" {
		return 0, fmt.Errorf("%w: context_id and text are required", ErrContextLoad)
	}
	if role == "" {
		role = "user"
	}
	meta, err := GetContextStream(ctx, eng, contextID)
	if err != nil {
		return 0, err
	}
	if meta.Archived != 0 {
		return 0, ErrContextArchived
	}
	blocked, status, err := HasBlockingReservation(ctx, eng, contextID)
	if err != nil {
		return 0, err
	}
	if blocked {
		return 0, fmt.Errorf("%w: blocked by reservation status %s", ErrContextLoad, status)
	}
	blocksJSON, err := json.Marshal([]map[string]string{{"kind": "text", "text": text}})
	if err != nil {
		return 0, err
	}
	now := time.Now().UnixMilli()
	tx, err := eng.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	const bump = `
UPDATE context_streams
   SET current_seq = current_seq + 1
 WHERE context_id = ?
   AND archived = 0
   AND current_seq = ?`
	res, err := tx.Exec(ctx, bump, contextID, meta.CurrentSeq)
	if err != nil {
		return 0, fmt.Errorf("%w: bump seq: %v", ErrContextLoad, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n != 1 {
		return 0, fmt.Errorf("%w: concurrent context append", ErrContextLoad)
	}
	newSeq := meta.CurrentSeq + 1
	const ins = `
INSERT INTO context_events (
  context_id, seq, writer_principal, role, canonical_blocks_json,
  hlc_wall_ms, hlc_counter
) VALUES (?, ?, ?, ?, ?, ?, 0)`
	if _, err := tx.Exec(ctx, ins, contextID, newSeq, writerPrincipal, role, string(blocksJSON), now); err != nil {
		return 0, fmt.Errorf("%w: insert event: %v", ErrContextLoad, err)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return newSeq, nil
}