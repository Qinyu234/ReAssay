package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type BranchRow struct {
	BranchID       string
	ParentBranchID string
	HeadSnapID     string
	ForkSnapID     string
	VersionSeq     int64
}

var ErrBranchLoad = errors.New("store: load branches")

func LoadBranches(ctx context.Context, q Querier, wpID string) ([]BranchRow, error) {
	if wpID == "" {
		return nil, fmt.Errorf("%w: wp_id is required", ErrBranchLoad)
	}
	const querySQL = `
SELECT branch_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq
FROM branches
WHERE wp_id = ?
ORDER BY branch_id ASC`

	rows, err := q.Query(ctx, querySQL, wpID)
	if err != nil {
		return nil, fmt.Errorf("%w: query: %w", ErrBranchLoad, err)
	}
	defer rows.Close()
	var out []BranchRow
	for rows.Next() {
		var (
			r      BranchRow
			parent sql.NullString
		)
		if err := rows.Scan(&r.BranchID, &parent, &r.ForkSnapID, &r.HeadSnapID, &r.VersionSeq); err != nil {
			return nil, fmt.Errorf("%w: scan: %w", ErrBranchLoad, err)
		}
		if parent.Valid {
			r.ParentBranchID = parent.String
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: iterate: %w", ErrBranchLoad, err)
	}
	if out == nil {
		return []BranchRow{}, nil
	}
	return out, nil
}
