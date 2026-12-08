package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	historypkg "github.com/reassay/reassay/internal/history"
)

type WritesSinceFilter struct {
	WpID       string
	BranchID   string
	BaseSnapID string
}

var ErrWritesSince = errors.New("store: writes since")

const sqlWritesSince = `
SELECT tx_seq, write_set_json
FROM tx_log
WHERE wp_id = ? AND branch_id = ?
  AND tx_seq > COALESCE(
    (SELECT MIN(tx_seq) FROM tx_log
     WHERE wp_id = ? AND branch_id = ? AND new_snap_id = ? AND base_snap_id <> new_snap_id),
    (SELECT MIN(tx_seq) FROM tx_log
     WHERE wp_id = ? AND branch_id = ? AND new_snap_id = ?),
    0)
ORDER BY tx_seq ASC`

func LoadWritesSince(ctx context.Context, q Querier, f WritesSinceFilter) ([]historypkg.TxnSet, error) {
	if f.WpID == "" || f.BranchID == "" || f.BaseSnapID == "" {
		return nil, fmt.Errorf("%w: wp_id, branch_id and base_snap_id are required", ErrWritesSince)
	}
	rows, err := q.Query(ctx, sqlWritesSince,
		f.WpID, f.BranchID,
		f.WpID, f.BranchID, f.BaseSnapID,
		f.WpID, f.BranchID, f.BaseSnapID,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %w", ErrWritesSince, err)
	}
	defer rows.Close()
	var out []historypkg.TxnSet
	for rows.Next() {
		var (
			txSeq      int64
			writeSetJS string
		)
		if err := rows.Scan(&txSeq, &writeSetJS); err != nil {
			return nil, fmt.Errorf("%w: scan: %w", ErrWritesSince, err)
		}
		writes, err := decodeWriteSet(writeSetJS)
		if err != nil {
			return nil, fmt.Errorf("%w: tx_seq %d: %w", ErrWritesSince, txSeq, err)
		}
		set := historypkg.TxnSet{ID: strconv.FormatInt(txSeq, 10)}
		for _, w := range writes {
			set = set.AddWriteConflictRange(w)
		}
		out = append(out, set)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %w", ErrWritesSince, err)
	}
	if out == nil {
		return []historypkg.TxnSet{}, nil
	}
	return out, nil
}

func decodeWriteSet(raw string) ([]historypkg.WriteOp, error) {
	if raw == "" {
		return nil, nil
	}
	var ops []historypkg.WriteOp
	if err := json.Unmarshal([]byte(raw), &ops); err != nil {
		return nil, fmt.Errorf("write_set_json: %w", err)
	}
	for i := range ops {
		if err := historypkg.ValidateWriteOp(ops[i]); err != nil {
			return nil, fmt.Errorf("write_set[%d]: %w", i, err)
		}
	}
	return ops, nil
}
