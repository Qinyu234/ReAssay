package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// SpanFilter selects trace_span_starts rows for trace.query.
type SpanFilter struct {
	SessionID string
	BranchID  string
	FromWall  *int64
	FromCtr   *int64
	ToWall    *int64
	ToCtr     *int64
	AfterNs   *int64
	AfterID   string
	Limit     int
}

// SpanStartRow is one joined start(+optional end) projection.
type SpanStartRow struct {
	TraceID        string
	SpanID         string
	ParentSpanID   string
	Name           string
	Kind           string
	StartTimeNs    int64
	HlcWallMs      int64
	HlcCounter     int64
	SessionID      string
	BranchID       string
	ContextID      string
	ContextSeq     sql.NullInt64
	TxSeq          sql.NullInt64
	InputSnapID    string
	TaintedPrivate int
	StatusCode     string
	EndTimeNs      sql.NullInt64
	OutputSnapID   string
	AttributesJSON string
}

// SpanEventStoreRow is one trace_span_events row.
type SpanEventStoreRow struct {
	EventID        int64
	SpanID         string
	Name           string
	TimeNs         int64
	HlcWallMs      int64
	HlcCounter     int64
	AttributesJSON string
}

// ErrTraceLoad reports a trace query failure.
var ErrTraceLoad = errors.New("store: load trace")

// LoadSpanStarts returns spans ordered by (start_time_ns, span_id).
func LoadSpanStarts(ctx context.Context, q Querier, f SpanFilter) ([]SpanStartRow, error) {
	if f.Limit <= 0 {
		f.Limit = 200
	}
	var (
		args  []any
		where []string
	)
	if f.SessionID != "" {
		where = append(where, "s.session_id = ?")
		args = append(args, f.SessionID)
	}
	if f.BranchID != "" {
		where = append(where, "s.branch_id = ?")
		args = append(args, f.BranchID)
	}
	if f.FromWall != nil {
		where = append(where, "(s.hlc_wall_ms > ? OR (s.hlc_wall_ms = ? AND s.hlc_counter >= ?))")
		ctr := int64(0)
		if f.FromCtr != nil {
			ctr = *f.FromCtr
		}
		args = append(args, *f.FromWall, *f.FromWall, ctr)
	}
	if f.ToWall != nil {
		where = append(where, "(s.hlc_wall_ms < ? OR (s.hlc_wall_ms = ? AND s.hlc_counter < ?))")
		ctr := int64(0)
		if f.ToCtr != nil {
			ctr = *f.ToCtr
		}
		args = append(args, *f.ToWall, *f.ToWall, ctr)
	}
	if f.AfterNs != nil {
		where = append(where, "(s.start_time_ns > ? OR (s.start_time_ns = ? AND s.span_id > ?))")
		args = append(args, *f.AfterNs, *f.AfterNs, f.AfterID)
	}
	clause := ""
	if len(where) > 0 {
		clause = "WHERE " + strings.Join(where, " AND ")
	}
	args = append(args, f.Limit)
	query := fmt.Sprintf(`
SELECT s.trace_id, s.span_id, s.parent_span_id, s.name, s.kind, s.start_time_ns,
       s.hlc_wall_ms, s.hlc_counter, s.session_id, s.branch_id, s.context_id,
       s.context_seq, s.tx_seq, s.input_snap_id, s.tainted_private, s.attributes_json,
       e.end_time_ns, e.output_snap_id, e.status_code
FROM trace_span_starts s
LEFT JOIN trace_span_ends e ON e.span_id = s.span_id
%s
ORDER BY s.start_time_ns ASC, s.span_id ASC
LIMIT ?`, clause)

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %v", ErrTraceLoad, err)
	}
	defer rows.Close()

	var out []SpanStartRow
	for rows.Next() {
		var (
			r       SpanStartRow
			parent  sql.NullString
			sess    sql.NullString
			branch  sql.NullString
			ctxID   sql.NullString
			inSnap  sql.NullString
			outSnap sql.NullString
			status  sql.NullString
			attrs   string
		)
		if err := rows.Scan(
			&r.TraceID, &r.SpanID, &parent, &r.Name, &r.Kind, &r.StartTimeNs,
			&r.HlcWallMs, &r.HlcCounter, &sess, &branch, &ctxID,
			&r.ContextSeq, &r.TxSeq, &inSnap, &r.TaintedPrivate, &attrs,
			&r.EndTimeNs, &outSnap, &status,
		); err != nil {
			return nil, fmt.Errorf("%w: scan: %v", ErrTraceLoad, err)
		}
		if parent.Valid {
			r.ParentSpanID = parent.String
		}
		if sess.Valid {
			r.SessionID = sess.String
		}
		if branch.Valid {
			r.BranchID = branch.String
		}
		if ctxID.Valid {
			r.ContextID = ctxID.String
		}
		if inSnap.Valid {
			r.InputSnapID = inSnap.String
		}
		if outSnap.Valid {
			r.OutputSnapID = outSnap.String
		}
		r.StatusCode = "UNSET"
		if status.Valid && status.String != "" {
			r.StatusCode = status.String
		}
		r.AttributesJSON = attrs
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %v", ErrTraceLoad, err)
	}
	if out == nil {
		return []SpanStartRow{}, nil
	}
	return out, nil
}

// LoadSpanEventsFor returns events for the given span ids.
func LoadSpanEventsFor(ctx context.Context, q Querier, spanIDs []string) ([]SpanEventStoreRow, error) {
	if len(spanIDs) == 0 {
		return []SpanEventStoreRow{}, nil
	}
	placeholders := make([]string, len(spanIDs))
	args := make([]any, len(spanIDs))
	for i, id := range spanIDs {
		placeholders[i] = "?"
		args[i] = id
	}
	query := fmt.Sprintf(`
SELECT event_id, span_id, name, time_ns, hlc_wall_ms, hlc_counter, attributes_json
FROM trace_span_events
WHERE span_id IN (%s)
ORDER BY event_id ASC`, strings.Join(placeholders, ","))
	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: events: %v", ErrTraceLoad, err)
	}
	defer rows.Close()
	var out []SpanEventStoreRow
	for rows.Next() {
		var r SpanEventStoreRow
		if err := rows.Scan(&r.EventID, &r.SpanID, &r.Name, &r.TimeNs, &r.HlcWallMs, &r.HlcCounter, &r.AttributesJSON); err != nil {
			return nil, fmt.Errorf("%w: event scan: %v", ErrTraceLoad, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: event iterate: %v", ErrTraceLoad, err)
	}
	if out == nil {
		return []SpanEventStoreRow{}, nil
	}
	return out, nil
}
