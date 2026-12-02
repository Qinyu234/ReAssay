package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/reassay/reassay/internal/eh"
)

// ErrStagedReadMissing reports a missing or expired staged_reads row
// (concurrency.md §3 fail-closed).
var ErrStagedReadMissing = errors.New("store: staged read missing or expired")

// ErrStagedReadLoad reports a staged_reads load or decode failure.
var ErrStagedReadLoad = errors.New("store: staged read load")

const sqlStagedByTxID = `
SELECT wp_id, branch_id, base_snap_id, predicates_json, expires_at_ms
FROM staged_reads
WHERE tx_id = ?
LIMIT 1`

// StagedTurn is one Phase-1 read probe plus the commit correlation columns a
// Phase-2 transaction needs beside it.
type StagedTurn struct {
	// Txn carries staged_reads.predicates_json as eh.TxnSet.Reads; Writes are
	// added by the committer before Validate.
	Txn eh.TxnSet
	// WpID, BranchID, BaseSnapID are the staged turn's anchored snapshot.
	WpID, BranchID, BaseSnapID string
}

// LoadStagedTurn returns the reader TxnSet for Phase-2 OCC validation.
//
// nowMs is the wall clock used to enforce expires_at_ms; pass 0 to skip the
// expiry check (tests only).
//
// reassayd wiring inside BEGIN IMMEDIATE:
//
//	turn, err := store.LoadStagedTurn(ctx, tx, txID, time.Now().UnixMilli())
//	since, err := store.LoadWritesSince(ctx, tx, store.WritesSinceFilter{
//	    WpID: turn.WpID, BranchID: turn.BranchID, BaseSnapID: turn.BaseSnapID,
//	})
//	reader := turn.Txn.AddWriteConflictRange(...) // pending batch writes
//	if err := eh.Validate(reader, since); err != nil { ... }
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
		return StagedTurn{}, fmt.Errorf("%w: query: %v", ErrStagedReadLoad, err)
	}
	if nowMs > 0 && expires <= nowMs {
		return StagedTurn{}, fmt.Errorf("%w: tx_id %q expired at %d", ErrStagedReadMissing, txID, expires)
	}
	reads, err := decodePredicates(predicates)
	if err != nil {
		return StagedTurn{}, fmt.Errorf("%w: tx_id %q: %v", ErrStagedReadLoad, txID, err)
	}
	set := eh.TxnSet{ID: txID}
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

func decodePredicates(raw string) ([]eh.Predicate, error) {
	if raw == "" {
		return nil, fmt.Errorf("predicates_json is empty")
	}
	var preds []eh.Predicate
	if err := json.Unmarshal([]byte(raw), &preds); err != nil {
		return nil, fmt.Errorf("predicates_json: %w", err)
	}
	if len(preds) == 0 {
		return nil, fmt.Errorf("predicates_json has no entries")
	}
	for i, p := range preds {
		switch p.Kind {
		case eh.PredContentRead, eh.PredDirListing, eh.PredGlobMatch:
		default:
			return nil, fmt.Errorf("predicates[%d]: unknown kind %q", i, p.Kind)
		}
		if p.Path == "" {
			return nil, fmt.Errorf("predicates[%d]: empty os_path", i)
		}
		if p.Kind == eh.PredGlobMatch && p.Pattern == "" {
			return nil, fmt.Errorf("predicates[%d]: GlobMatch requires pattern", i)
		}
	}
	return preds, nil
}
