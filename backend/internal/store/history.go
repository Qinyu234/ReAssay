package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	historypkg "github.com/reassay/reassay/internal/history"
)

type TxLogFilter struct {
	WpID string

	BranchID string
}

var ErrTxLogLoad = errors.New("store: load tx_log")

func LoadTxLogRows(ctx context.Context, q Querier, f TxLogFilter) ([]historypkg.TxLogRow, error) {
	if f.WpID == "" {
		return nil, fmt.Errorf("%w: wp_id is required", ErrTxLogLoad)
	}
	const base = `
SELECT tx_seq, branch_id, hlc_wall_ms, hlc_counter, base_snap_id, new_snap_id,
       writer_principal, is_reversible, invocation_ids_json, write_set_json
FROM tx_log
WHERE wp_id = ?`
	var (
		query string
		args  []any
	)
	if f.BranchID != "" {
		query = base + `
  AND branch_id = ?
ORDER BY hlc_wall_ms ASC, hlc_counter ASC, tx_seq ASC`
		args = []any{f.WpID, f.BranchID}
	} else {
		query = base + `
ORDER BY hlc_wall_ms ASC, hlc_counter ASC, tx_seq ASC`
		args = []any{f.WpID}
	}

	rows, err := q.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %w", ErrTxLogLoad, err)
	}
	defer rows.Close()
	var out []historypkg.TxLogRow
	for rows.Next() {
		var (
			r              historypkg.TxLogRow
			isRev          int
			invocationJSON string
			writeSetJSON   string
		)
		if err := rows.Scan(
			&r.TxSeq, &r.BranchID, &r.HlcWallMs, &r.HlcCounter,
			&r.BaseSnapID, &r.NewSnapID, &r.WriterPrincipal,
			&isRev, &invocationJSON, &writeSetJSON,
		); err != nil {
			return nil, fmt.Errorf("%w: scan: %w", ErrTxLogLoad, err)
		}
		r.IsReversible = isRev != 0
		if err := json.Unmarshal([]byte(invocationJSON), &r.InvocationIDs); err != nil {
			return nil, fmt.Errorf("%w: invocation_ids_json tx_seq %d: %w", ErrTxLogLoad, r.TxSeq, err)
		}
		if r.InvocationIDs == nil {
			r.InvocationIDs = []string{}
		}
		n, err := countWriteSetEntries(writeSetJSON)
		if err != nil {
			return nil, fmt.Errorf("%w: write_set_json tx_seq %d: %w", ErrTxLogLoad, r.TxSeq, err)
		}
		r.ChangedPathCount = n
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %w", ErrTxLogLoad, err)
	}
	if out == nil {
		return []historypkg.TxLogRow{}, nil
	}
	return out, nil
}

func countWriteSetEntries(raw string) (int, error) {
	if raw == "" {
		return 0, nil
	}
	var ops []json.RawMessage
	if err := json.Unmarshal([]byte(raw), &ops); err != nil {
		return 0, err
	}
	return len(ops), nil
}
