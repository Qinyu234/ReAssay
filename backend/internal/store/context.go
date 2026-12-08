package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrContextLoad = errors.New("store: load context")

var ErrContextNotFound = errors.New("store: context not found")

var ErrContextArchived = errors.New("store: context archived")

var ErrContextSeqBlocked = errors.New("store: context sequence blocked")

const ContextArchiveMarkerText = "archive_marker"

const ContextArchiveRole = "system_summary"

const ContextArchiveBlockKind = "text"

func CreateContextStream(ctx context.Context, q Querier, contextID, presetID string, taintedPrivate int) error {
	if contextID == "" || presetID == "" {
		return fmt.Errorf("%w: context_id and preset_id are required", ErrContextLoad)
	}
	if taintedPrivate != 0 {
		taintedPrivate = 1
	}
	const ins = `
INSERT INTO context_streams (
  context_id, preset_id, archived, tainted_private, current_seq, lease_epoch
) VALUES (?, ?, 0, ?, 0, 0)`
	if _, err := q.Exec(ctx, ins, contextID, presetID, taintedPrivate); err != nil {
		return fmt.Errorf("%w: insert context_stream: %w", ErrContextLoad, err)
	}
	return nil
}

func ArchiveContext(ctx context.Context, eng Engine, contextID string, writerPrincipal string) (int64, error) {
	if contextID == "" {
		return 0, fmt.Errorf("%w: context_id is required", ErrContextLoad)
	}
	if writerPrincipal == "" {
		writerPrincipal = "agent"
	}
	tx, err := eng.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var currentSeq int64
	var archived int
	err = tx.QueryRow(ctx, `SELECT current_seq, archived FROM context_streams WHERE context_id = ?`, contextID).Scan(&currentSeq, &archived)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("%w: %q", ErrContextNotFound, contextID)
		}
		return 0, fmt.Errorf("%w: query context_stream: %w", ErrContextLoad, err)
	}
	if archived != 0 {
		return 0, ErrContextArchived
	}

	newSeq := currentSeq + 1
	blocksJSON, err := json.Marshal([]map[string]string{{"kind": ContextArchiveBlockKind, "text": ContextArchiveMarkerText}})
	if err != nil {
		return 0, err
	}
	now := time.Now().UnixMilli()
	const ins = `
INSERT INTO context_events (
  context_id, seq, writer_principal, role, canonical_blocks_json,
  hlc_wall_ms, hlc_counter
) VALUES (?, ?, ?, ?, ?, ?, 0)`
	if _, err := tx.Exec(ctx, ins, contextID, newSeq, writerPrincipal, ContextArchiveRole, string(blocksJSON), now); err != nil {
		return 0, fmt.Errorf("%w: insert archive marker: %w", ErrContextLoad, err)
	}

	const bump = `
UPDATE context_streams
   SET current_seq = current_seq + 1,
       archived = 1
 WHERE context_id = ?
   AND archived = 0
   AND current_seq = ?`
	res, err := tx.Exec(ctx, bump, contextID, currentSeq)
	if err != nil {
		return 0, fmt.Errorf("%w: seal context: %w", ErrContextLoad, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n != 1 {
		return 0, fmt.Errorf("%w: concurrent context archive", ErrContextSeqBlocked)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return newSeq, nil
}

type ContextStreamMeta struct {
	ContextID  string
	Archived   int
	CurrentSeq int64
	Tainted    int
	PresetID   string
}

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
		return ContextStreamMeta{}, fmt.Errorf("%w: query: %w", ErrContextLoad, err)
	}
	return m, nil
}

type ContextEventRow struct {
	Seq                 int64
	Role                string
	CanonicalBlocksJSON string
	InputSnapID         string
	OutputSnapID        string
	TurnID              string
}

type ContextReadFilter struct {
	ContextID string
	FromSeq   *int64
	ToSeq     *int64
	AfterSeq  int64
	Limit     int
}

func ListContextEvents(ctx context.Context, q Querier, f ContextReadFilter) ([]ContextEventRow, error) {
	const base = `
SELECT e.seq, e.role, e.canonical_blocks_json,
       COALESCE(e.input_snap_id, ''), COALESCE(e.output_snap_id, ''),
       COALESCE((SELECT s.active_turn_id FROM sessions s WHERE s.active_context_id = e.context_id ORDER BY s.session_id LIMIT 1), '')
FROM context_events e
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
		return nil, fmt.Errorf("%w: query: %w", ErrContextLoad, err)
	}
	defer rows.Close()
	var out []ContextEventRow
	for rows.Next() {
		var r ContextEventRow
		if err := rows.Scan(
			&r.Seq, &r.Role, &r.CanonicalBlocksJSON,
			&r.InputSnapID, &r.OutputSnapID, &r.TurnID,
		); err != nil {
			return nil, fmt.Errorf("%w: scan: %w", ErrContextLoad, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %w", ErrContextLoad, err)
	}
	if out == nil {
		return []ContextEventRow{}, nil
	}
	return out, nil
}

func ListAllContextEvents(ctx context.Context, q Querier, contextID string, fromSeq, toSeq *int64) ([]ContextEventRow, error) {
	query := `
SELECT e.seq, e.role, e.canonical_blocks_json,
       COALESCE(e.input_snap_id, ''), COALESCE(e.output_snap_id, ''),
       COALESCE((SELECT s.active_turn_id FROM sessions s WHERE s.active_context_id = e.context_id ORDER BY s.session_id LIMIT 1), '')
FROM context_events e
WHERE e.context_id = ?`
	var args []any
	args = append(args, contextID)
	if fromSeq != nil {
		query += ` AND e.seq >= ?`
		args = append(args, *fromSeq)
	}
	if toSeq != nil {
		query += ` AND e.seq <= ?`
		args = append(args, *toSeq)
	}
	query += ` ORDER BY e.seq ASC`
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: query all: %w", ErrContextLoad, err)
	}
	defer rows.Close()
	var out []ContextEventRow
	for rows.Next() {
		var r ContextEventRow
		if err := rows.Scan(
			&r.Seq, &r.Role, &r.CanonicalBlocksJSON,
			&r.InputSnapID, &r.OutputSnapID, &r.TurnID,
		); err != nil {
			return nil, fmt.Errorf("%w: scan all: %w", ErrContextLoad, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate all: %w", ErrContextLoad, err)
	}
	if out == nil {
		return []ContextEventRow{}, nil
	}
	return out, nil
}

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
		return false, "", fmt.Errorf("%w: reservation: %w", ErrContextLoad, err)
	}
	return true, status, nil
}

func AppendContextUserText(ctx context.Context, eng Engine, contextID, role, text, writerPrincipal string) (int64, error) {
	return AppendContextUserTextWithExpected(ctx, eng, contextID, role, text, writerPrincipal, nil)
}

func AppendContextUserTextWithExpected(ctx context.Context, eng Engine, contextID, role, text, writerPrincipal string, expectedSeq *int64) (int64, error) {
	if contextID == "" || text == "" {
		return 0, fmt.Errorf("%w: context_id and text are required", ErrContextLoad)
	}
	if role == "" {
		role = "user"
	}
	if writerPrincipal == "" {
		writerPrincipal = "agent"
	}

	tx, err := eng.BeginTx(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var currentSeq int64
	var archived int
	err = tx.QueryRow(ctx, `SELECT current_seq, archived FROM context_streams WHERE context_id = ?`, contextID).Scan(&currentSeq, &archived)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("%w: %q", ErrContextNotFound, contextID)
		}
		return 0, fmt.Errorf("%w: query context_stream: %w", ErrContextLoad, err)
	}
	if archived != 0 {
		return 0, ErrContextArchived
	}
	if expectedSeq != nil && *expectedSeq != currentSeq {
		return 0, fmt.Errorf("%w: expected_seq %d, current_seq %d", ErrContextSeqBlocked, *expectedSeq, currentSeq)
	}

	blocked, status, err := HasBlockingReservation(ctx, tx, contextID)
	if err != nil {
		return 0, err
	}
	if blocked {
		return 0, fmt.Errorf("%w: blocked by reservation status %s", ErrContextSeqBlocked, status)
	}

	blocksJSON, err := json.Marshal([]map[string]string{{"kind": "text", "text": text}})
	if err != nil {
		return 0, err
	}
	now := time.Now().UnixMilli()
	newSeq := currentSeq + 1

	const bump = `
UPDATE context_streams
   SET current_seq = current_seq + 1
 WHERE context_id = ?
   AND archived = 0
   AND current_seq = ?`
	res, err := tx.Exec(ctx, bump, contextID, currentSeq)
	if err != nil {
		return 0, fmt.Errorf("%w: bump seq: %w", ErrContextLoad, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n != 1 {
		return 0, fmt.Errorf("%w: concurrent context append", ErrContextSeqBlocked)
	}

	const ins = `
INSERT INTO context_events (
  context_id, seq, writer_principal, role, canonical_blocks_json,
  hlc_wall_ms, hlc_counter
) VALUES (?, ?, ?, ?, ?, ?, 0)`
	if _, err := tx.Exec(ctx, ins, contextID, newSeq, writerPrincipal, role, string(blocksJSON), now); err != nil {
		return 0, fmt.Errorf("%w: insert event: %w", ErrContextLoad, err)
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return newSeq, nil
}
