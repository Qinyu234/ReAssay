package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// ErrFork reports a fork persist failure.
var ErrFork = errors.New("store: fork")

// ForkPersist is the DDL insert set for eh.fork (branches + workspace_copy_mounts).
type ForkPersist struct {
	WpID                string
	BranchID            string
	ParentBranchID      string // optional
	CopyID              string
	SourceSnapID        string
	TargetMountPath     string
	CreatedBySessionID  string // optional
	CreatedHlcWallMs    int64
	CreatedHlcCounter   int64
}

// MountPathTaken reports whether wp already has mount_path (admin root or copy).
func MountPathTaken(ctx context.Context, q Querier, wpID, mountPath string) (bool, error) {
	var n int
	err := q.QueryRow(ctx,
		`SELECT 1 FROM meta_workspace_roots WHERE wp_id = ? AND mount_path = ?
		 UNION ALL
		 SELECT 1 FROM workspace_copy_mounts WHERE wp_id = ? AND mount_path = ?
		 LIMIT 1`,
		wpID, mountPath, wpID, mountPath,
	).Scan(&n)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("%w: mount check: %v", ErrFork, err)
	}
	return true, nil
}

// FindBranchForSnap returns a branch_id on wp that references snap as head or fork point.
func FindBranchForSnap(ctx context.Context, q Querier, wpID, snapID string) (string, error) {
	var id string
	err := q.QueryRow(ctx,
		`SELECT branch_id FROM branches
		 WHERE wp_id = ? AND (head_snap_id = ? OR fork_snap_id = ?)
		 ORDER BY CASE WHEN head_snap_id = ? THEN 0 ELSE 1 END, branch_id
		 LIMIT 1`,
		wpID, snapID, snapID, snapID,
	).Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("%w: find branch: %v", ErrFork, err)
	}
	return id, nil
}

// InsertForkBranchAndMount inserts the fork branch (head = source snap) and copy mount.
func InsertForkBranchAndMount(ctx context.Context, tx Tx, f ForkPersist) error {
	switch {
	case f.WpID == "", f.BranchID == "", f.CopyID == "", f.SourceSnapID == "", f.TargetMountPath == "":
		return fmt.Errorf("%w: incomplete fork persist", ErrFork)
	}
	taken, err := MountPathTaken(ctx, tx, f.WpID, f.TargetMountPath)
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("%w: %s", ErrFork, "mount path collision")
	}
	var parent any
	if f.ParentBranchID != "" {
		parent = f.ParentBranchID
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO branches (branch_id, wp_id, parent_branch_id, fork_snap_id, head_snap_id, version_seq)
		 VALUES (?, ?, ?, ?, ?, 0)`,
		f.BranchID, f.WpID, parent, f.SourceSnapID, f.SourceSnapID,
	); err != nil {
		return fmt.Errorf("%w: branches: %v", ErrFork, err)
	}
	var session any
	if f.CreatedBySessionID != "" {
		session = f.CreatedBySessionID
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO workspace_copy_mounts (
			copy_id, wp_id, mount_path, branch_id, source_snap_id,
			created_by_session_id, created_hlc_wall_ms, created_hlc_counter)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		f.CopyID, f.WpID, f.TargetMountPath, f.BranchID, f.SourceSnapID,
		session, f.CreatedHlcWallMs, f.CreatedHlcCounter,
	); err != nil {
		return fmt.Errorf("%w: workspace_copy_mounts: %v", ErrFork, err)
	}
	return nil
}
