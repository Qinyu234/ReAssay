package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	historypkg "github.com/reassay/reassay/internal/history"
)

var ErrStagedReadMissing = errors.New("store: staged read missing or expired")

var ErrStagedReadLoad = errors.New("store: staged read load")

const sqlStagedByTxID = `
SELECT wp_id, branch_id, base_snap_id, predicates_json, expires_at_ms
FROM staged_reads
WHERE tx_id = ?
LIMIT 1`

type StagedTurn struct {
	Txn historypkg.TxnSet

	WpID, BranchID, BaseSnapID string
}

func LoadStagedTurn(ctx context.Context, q Querier, txID string, nowMs int64) (StagedTurn, error) {
	if txID == "" {
		return StagedTurn{}, fmt.Errorf("%w: tx_id is required", ErrStagedReadLoad)
	}
	var (
		wpID, branchID, baseSnap, predicates string
		expires                              int64
	)
	err := q.QueryRow(ctx, sqlStagedByTxID, txID).Scan(
		&wpID, &branchID, &baseSnap, &predicates, &expires,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return StagedTurn{}, fmt.Errorf("%w: tx_id %q", ErrStagedReadMissing, txID)
		}
		return StagedTurn{}, fmt.Errorf("%w: query: %w", ErrStagedReadLoad, err)
	}
	if nowMs > 0 && expires <= nowMs {
		return StagedTurn{}, fmt.Errorf("%w: tx_id %q expired at %d", ErrStagedReadMissing, txID, expires)
	}
	reads, err := decodePredicates(predicates)
	if err != nil {
		return StagedTurn{}, fmt.Errorf("%w: tx_id %q: %w", ErrStagedReadLoad, txID, err)
	}
	set := historypkg.TxnSet{ID: txID}
	for _, p := range reads {
		set = set.AddReadConflictRange(p)
	}
	return StagedTurn{
		Txn:        set,
		WpID:       wpID,
		BranchID:   branchID,
		BaseSnapID: baseSnap,
	}, nil
}

func decodePredicates(raw string) ([]historypkg.Predicate, error) {
	if raw == "" {
		return nil, fmt.Errorf("predicates_json is empty")
	}
	var preds []historypkg.Predicate
	if err := json.Unmarshal([]byte(raw), &preds); err != nil {
		return nil, fmt.Errorf("predicates_json: %w", err)
	}
	if len(preds) == 0 {
		return nil, fmt.Errorf("predicates_json has no entries")
	}
	for i, p := range preds {
		switch p.Kind {
		case historypkg.PredContentRead, historypkg.PredDirListing, historypkg.PredGlobMatch:
		default:
			return nil, fmt.Errorf("predicates[%d]: unknown kind %q", i, p.Kind)
		}
		if p.Path == "" {
			return nil, fmt.Errorf("predicates[%d]: empty os_path", i)
		}
		if p.Kind == historypkg.PredGlobMatch && p.Pattern == "" {
			return nil, fmt.Errorf("predicates[%d]: GlobMatch requires pattern", i)
		}
	}
	return preds, nil
}
