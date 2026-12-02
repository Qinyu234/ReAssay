package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/reassay/reassay/internal/eh"
)

// SnapshotRow is one snapshots DDL row needed for eh reconstruction.
type SnapshotRow struct {
	SnapID       string
	WpID         string
	ParentSnapID string
	RootTree     eh.Hash
	HlcWallMs    int64
	HlcCounter   int64
}

// ErrSnapshotLoad reports a snapshot read failure.
var ErrSnapshotLoad = errors.New("store: load snapshot")

// LoadSnapshot reads snapshots by wp_id + snap_id.
func LoadSnapshot(ctx context.Context, q Querier, wpID, snapID string) (SnapshotRow, error) {
	if snapID == "" {
		return SnapshotRow{}, fmt.Errorf("%w: snap_id is required", ErrSnapshotLoad)
	}
	var (
		row        SnapshotRow
		parent     sql.NullString
		root       []byte
		hlcCounter int64
	)
	err := q.QueryRow(ctx,
		`SELECT snap_id, wp_id, parent_snap_id, root_tree_sha256, hlc_wall_ms, hlc_counter
		 FROM snapshots
		 WHERE snap_id = ? AND (? = '' OR wp_id = ?)`,
		snapID, wpID, wpID,
	).Scan(&row.SnapID, &row.WpID, &parent, &root, &row.HlcWallMs, &hlcCounter)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SnapshotRow{}, fmt.Errorf("%w: snapshot %q", ErrSnapshotLoad, snapID)
		}
		return SnapshotRow{}, fmt.Errorf("%w: query: %v", ErrSnapshotLoad, err)
	}
	if len(root) != len(row.RootTree) {
		return SnapshotRow{}, fmt.Errorf("%w: root_tree_sha256 length", ErrSnapshotLoad)
	}
	copy(row.RootTree[:], root)
	row.HlcCounter = hlcCounter
	if parent.Valid {
		row.ParentSnapID = parent.String
	}
	return row, nil
}
