package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/reassay/reassay/internal/eh"
)

// WritesSinceFilter selects committed write sets for eh.Validate's Phase-2 check
// (concurrency.md §3): all tx_log batches on branch strictly after the commit
// that last advanced head to BaseSnapID.
type WritesSinceFilter struct {
	WpID       string
	BranchID   string
	BaseSnapID string
}

// ErrWritesSince reports a WritesSince load failure.
var ErrWritesSince = errors.New("store: writes since")

// The watermark is the first commit that advanced the branch to base_snap_id
// (base_snap_id <> new_snap_id). Irreversible rows that leave head unchanged
// (base = new) do not move the watermark, so later commits still count.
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

// LoadWritesSince returns one eh.TxnSet per committed batch on branch after
// base_snap_id, each carrying only writes (read predicates come from staged_reads,
// loaded separately). TxnSet.ID is the decimal tx_seq string.
//
// reassayd Phase-2 wiring:
//
//	writes, err := store.LoadWritesSince(ctx, tx, store.WritesSinceFilter{...})
//	if err := eh.Validate(readerTxn, writes); err != nil { /* scoped halt */ }
func LoadWritesSince(ctx context.Context, q Querier, f WritesSinceFilter) ([]eh.TxnSet, error) {
	if f.WpID == "" || f.BranchID == "" || f.BaseSnapID == "" {
		return nil, fmt.Errorf("%w: wp_id, branch_id and base_snap_id are required", ErrWritesSince)
	}
	rows, err := q.Query(ctx, sqlWritesSince,
		f.WpID, f.BranchID,
		f.WpID, f.BranchID, f.BaseSnapID,
		f.WpID, f.BranchID, f.BaseSnapID,
	)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %v", ErrWritesSince, err)
	}
	defer rows.Close()

	var out []eh.TxnSet
	for rows.Next() {
		var (
			txSeq      int64
			writeSetJS string
		)
		if err := rows.Scan(&txSeq, &writeSetJS); err != nil {
			return nil, fmt.Errorf("%w: scan: %v", ErrWritesSince, err)
		}
		writes, err := decodeWriteSet(writeSetJS)
		if err != nil {
			return nil, fmt.Errorf("%w: tx_seq %d: %v", ErrWritesSince, txSeq, err)
		}
		set := eh.TxnSet{ID: strconv.FormatInt(txSeq, 10)}
		for _, w := range writes {
			set = set.AddWriteConflictRange(w)
		}
		out = append(out, set)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %v", ErrWritesSince, err)
	}
	if out == nil {
		return []eh.TxnSet{}, nil
	}
	return out, nil
}

func decodeWriteSet(raw string) ([]eh.WriteOp, error) {
	if raw == "" {
		return nil, nil
	}
	var ops []eh.WriteOp
	if err := json.Unmarshal([]byte(raw), &ops); err != nil {
		return nil, fmt.Errorf("write_set_json: %w", err)
	}
	for i := range ops {
		if err := eh.ValidateWriteOp(ops[i]); err != nil {
			return nil, fmt.Errorf("write_set[%d]: %w", i, err)
		}
	}
	return ops, nil
}
