package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	SessionEntryKindActive     = "active"
	SessionEntryKindCompacted  = "compacted"
	SessionEntryKindForked     = "forked"
	SessionEntryKindReferenced = "referenced"
	SessionEntryKindArchived   = "archived"
)

var ErrSessionArchived = errors.New("store: session archived")

var ErrSessionEntryConflict = errors.New("store: session entry conflict")

var ErrSessionEntryInvalid = errors.New("store: invalid session entry")

type SessionEntryRow struct {
	SessionID   string
	SessionSeq  int64
	ContextID   string
	FromSeq     *int64
	ToSeq       *int64
	Kind        string
	Label       *string
	CreatedAtMs int64
	Provenance  string
}

type SessionEntryInput struct {
	SessionID   string
	ContextID   string
	FromSeq     *int64
	ToSeq       *int64
	Kind        string
	Label       *string
	CreatedAtMs int64
	Provenance  string
}

type SessionEntryFilter struct {
	SessionID string
	FromSeq   int64
	AfterSeq  int64
	Limit     int
}

func validSessionEntryKind(kind string) bool {
	switch kind {
	case SessionEntryKindActive, SessionEntryKindCompacted, SessionEntryKindForked, SessionEntryKindReferenced, SessionEntryKindArchived:
		return true
	}
	return false
}

func validateSessionEntryInput(in SessionEntryInput) error {
	if in.SessionID == "" {
		return fmt.Errorf("%w: session_id is required", ErrSessionEntryInvalid)
	}
	if !validSessionEntryKind(in.Kind) {
		return fmt.Errorf("%w: kind %q", ErrSessionEntryInvalid, in.Kind)
	}
	if in.Kind != SessionEntryKindArchived && in.ContextID == "" {
		return fmt.Errorf("%w: context_id is required for kind=%s", ErrSessionEntryInvalid, in.Kind)
	}
	if in.ContextID == "" && (in.FromSeq != nil || in.ToSeq != nil) {
		return fmt.Errorf("%w: range requires context_id", ErrSessionEntryInvalid)
	}
	if in.FromSeq != nil && *in.FromSeq < 1 {
		return fmt.Errorf("%w: from_seq must be >= 1", ErrSessionEntryInvalid)
	}
	if in.ToSeq != nil && *in.ToSeq < 1 {
		return fmt.Errorf("%w: to_seq must be >= 1", ErrSessionEntryInvalid)
	}
	if in.FromSeq != nil && in.ToSeq != nil && *in.FromSeq > *in.ToSeq {
		return fmt.Errorf("%w: from_seq > to_seq", ErrSessionEntryInvalid)
	}
	if in.CreatedAtMs < 0 {
		return fmt.Errorf("%w: created_at_ms must be >= 0", ErrSessionEntryInvalid)
	}
	prov := in.Provenance
	if prov == "" {
		prov = "{}"
	}
	if !json.Valid([]byte(prov)) {
		return fmt.Errorf("%w: provenance_json is not valid JSON", ErrSessionEntryInvalid)
	}
	return nil
}

func sessionProvenance(in SessionEntryInput) string {
	if in.Provenance == "" {
		return "{}"
	}
	return in.Provenance
}

func AppendSessionEntry(ctx context.Context, eng Engine, in SessionEntryInput) (SessionEntryRow, error) {
	if err := validateSessionEntryInput(in); err != nil {
		return SessionEntryRow{}, err
	}
	if in.CreatedAtMs == 0 {
		in.CreatedAtMs = time.Now().UnixMilli()
	}
	tx, err := eng.BeginTx(ctx)
	if err != nil {
		return SessionEntryRow{}, err
	}
	defer func() { _ = tx.Rollback() }()
	out, err := AppendSessionEntryTx(ctx, tx, in)
	if err != nil {
		return SessionEntryRow{}, err
	}
	if err := tx.Commit(); err != nil {
		return SessionEntryRow{}, err
	}
	return out, nil
}

func AppendSessionEntryTx(ctx context.Context, tx Tx, in SessionEntryInput) (SessionEntryRow, error) {
	if err := validateSessionEntryInput(in); err != nil {
		return SessionEntryRow{}, err
	}
	if in.CreatedAtMs == 0 {
		in.CreatedAtMs = time.Now().UnixMilli()
	}

	var one int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM sessions WHERE session_id = ?`, in.SessionID).Scan(&one); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SessionEntryRow{}, fmt.Errorf("%w: %q", ErrSessionNotFound, in.SessionID)
		}
		return SessionEntryRow{}, fmt.Errorf("%w: session check: %w", ErrSessionLoad, err)
	}

	var archivedCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM session_entries WHERE session_id = ? AND kind = ?`, in.SessionID, SessionEntryKindArchived).Scan(&archivedCount); err != nil {
		return SessionEntryRow{}, fmt.Errorf("%w: archived check: %w", ErrSessionLoad, err)
	}
	if archivedCount != 0 {
		return SessionEntryRow{}, fmt.Errorf("%w: %q", ErrSessionArchived, in.SessionID)
	}

	if in.ContextID != "" {
		var ctxOne int
		if err := tx.QueryRow(ctx, `SELECT 1 FROM context_streams WHERE context_id = ?`, in.ContextID).Scan(&ctxOne); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return SessionEntryRow{}, fmt.Errorf("%w: %q", ErrContextNotFound, in.ContextID)
			}
			return SessionEntryRow{}, fmt.Errorf("%w: context check: %w", ErrSessionLoad, err)
		}
	}

	var sessionSeq int64
	if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(session_seq), 0) + 1 FROM session_entries WHERE session_id = ?`, in.SessionID).Scan(&sessionSeq); err != nil {
		return SessionEntryRow{}, fmt.Errorf("%w: session_seq: %w", ErrSessionLoad, err)
	}
	if sessionSeq < 1 {
		return SessionEntryRow{}, fmt.Errorf("%w: session_seq allocation", ErrSessionEntryConflict)
	}

	var contextArg any
	if in.ContextID != "" {
		contextArg = in.ContextID
	}
	var labelArg any
	if in.Label != nil {
		labelArg = *in.Label
	}
	var fromArg any
	if in.FromSeq != nil {
		fromArg = *in.FromSeq
	}
	var toArg any
	if in.ToSeq != nil {
		toArg = *in.ToSeq
	}

	_, err := tx.Exec(ctx, `
INSERT INTO session_entries (
  session_id, session_seq, context_id, from_seq, to_seq, kind, label, created_at_ms, provenance_json
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		in.SessionID, sessionSeq, contextArg, fromArg, toArg, in.Kind, labelArg, in.CreatedAtMs, sessionProvenance(in),
	)
	if err != nil {
		if isUniquenessConflict(err) {
			return SessionEntryRow{}, fmt.Errorf("%w: %w", ErrSessionEntryConflict, err)
		}
		return SessionEntryRow{}, fmt.Errorf("%w: insert session_entry: %w", ErrSessionLoad, err)
	}

	if in.Kind == SessionEntryKindActive {
		res, err := tx.Exec(ctx, `UPDATE sessions SET active_context_id = ? WHERE session_id = ?`, in.ContextID, in.SessionID)
		if err != nil {
			return SessionEntryRow{}, fmt.Errorf("%w: update active context: %w", ErrSessionLoad, err)
		}
		n, err := res.RowsAffected()
		if err != nil {
			return SessionEntryRow{}, err
		}
		if n != 1 {
			return SessionEntryRow{}, fmt.Errorf("%w: active context update", ErrSessionEntryConflict)
		}
	}

	return SessionEntryRow{
		SessionID:   in.SessionID,
		SessionSeq:  sessionSeq,
		ContextID:   in.ContextID,
		FromSeq:     cloneInt64Ptr(in.FromSeq),
		ToSeq:       cloneInt64Ptr(in.ToSeq),
		Kind:        in.Kind,
		Label:       cloneStringPtr(in.Label),
		CreatedAtMs: in.CreatedAtMs,
		Provenance:  sessionProvenance(in),
	}, nil
}

func cloneInt64Ptr(v *int64) *int64 {
	if v == nil {
		return nil
	}
	out := *v
	return &out
}

func cloneStringPtr(v *string) *string {
	if v == nil {
		return nil
	}
	out := *v
	return &out
}

func isUniquenessConflict(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE") || strings.Contains(msg, "unique") || strings.Contains(msg, "PRIMARY KEY") || strings.Contains(msg, "constraint")
}

func ListSessionEntries(ctx context.Context, q Querier, f SessionEntryFilter) ([]SessionEntryRow, error) {
	if f.SessionID == "" {
		return nil, fmt.Errorf("%w: session_id is required", ErrSessionEntryInvalid)
	}
	query := `
SELECT session_id, session_seq, context_id, from_seq, to_seq, kind, label, created_at_ms, provenance_json
FROM session_entries
WHERE session_id = ?`
	var args []any
	args = append(args, f.SessionID)
	if f.FromSeq > 0 {
		query += ` AND session_seq >= ?`
		args = append(args, f.FromSeq)
	}
	if f.AfterSeq > 0 {
		query += ` AND session_seq > ?`
		args = append(args, f.AfterSeq)
	}
	query += ` ORDER BY session_seq ASC`
	if f.Limit > 0 {
		query += ` LIMIT ?`
		args = append(args, f.Limit+1)
	}

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: query session_entries: %w", ErrSessionLoad, err)
	}
	defer rows.Close()
	var out []SessionEntryRow
	for rows.Next() {
		r, err := scanSessionEntry(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate session_entries: %w", ErrSessionLoad, err)
	}
	if out == nil {
		return []SessionEntryRow{}, nil
	}
	return out, nil
}

func ListAllSessionEntries(ctx context.Context, q Querier, sessionID string) ([]SessionEntryRow, error) {
	return ListSessionEntries(ctx, q, SessionEntryFilter{SessionID: sessionID})
}

func scanSessionEntry(rows Rows) (SessionEntryRow, error) {
	var r SessionEntryRow
	var contextID, label sql.NullString
	var fromSeq, toSeq sql.NullInt64
	if err := rows.Scan(
		&r.SessionID, &r.SessionSeq, &contextID, &fromSeq, &toSeq, &r.Kind, &label, &r.CreatedAtMs, &r.Provenance,
	); err != nil {
		return SessionEntryRow{}, fmt.Errorf("%w: scan session_entry: %w", ErrSessionLoad, err)
	}
	if contextID.Valid {
		r.ContextID = contextID.String
	}
	if fromSeq.Valid {
		v := fromSeq.Int64
		r.FromSeq = &v
	}
	if toSeq.Valid {
		v := toSeq.Int64
		r.ToSeq = &v
	}
	if label.Valid {
		v := label.String
		r.Label = &v
	}
	return r, nil
}

func ArchiveSession(ctx context.Context, eng Engine, sessionID string, provenance string) (SessionEntryRow, error) {
	if sessionID == "" {
		return SessionEntryRow{}, fmt.Errorf("%w: session_id is required", ErrSessionEntryInvalid)
	}
	if provenance == "" {
		provenance = "{}"
	}
	return AppendSessionEntry(ctx, eng, SessionEntryInput{
		SessionID:   sessionID,
		Kind:        SessionEntryKindArchived,
		CreatedAtMs: time.Now().UnixMilli(),
		Provenance:  provenance,
	})
}
