package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// BranchHeadRow is branch.head projection plus head snapshot HLC.
type BranchHeadRow struct {
	BranchID   string
	HeadSnapID string
	VersionSeq int64
	HlcWallMs  int64
	HlcCounter int64
}

// LoadBranchHead loads one branch by id and the HLC of its head snapshot.
func LoadBranchHead(ctx context.Context, q Querier, branchID string) (BranchHeadRow, error) {
	if branchID == "" {
		return BranchHeadRow{}, fmt.Errorf("%w: branch_id is required", ErrBranchLoad)
	}
	var row BranchHeadRow
	err := q.QueryRow(ctx, `
SELECT b.branch_id, b.head_snap_id, b.version_seq, s.hlc_wall_ms, s.hlc_counter
FROM branches b
JOIN snapshots s ON s.wp_id = b.wp_id AND s.snap_id = b.head_snap_id
WHERE b.branch_id = ?
LIMIT 1`, branchID).Scan(
		&row.BranchID, &row.HeadSnapID, &row.VersionSeq, &row.HlcWallMs, &row.HlcCounter,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BranchHeadRow{}, fmt.Errorf("%w: branch %q", ErrBranchLoad, branchID)
		}
		return BranchHeadRow{}, fmt.Errorf("%w: query: %v", ErrBranchLoad, err)
	}
	return row, nil
}
