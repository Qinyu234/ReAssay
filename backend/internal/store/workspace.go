package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
)

const (
	sqlMetaRootsForWP = `SELECT r.mount_path, r.host_path, w.is_private, r.mount_mode
	                     FROM meta_workspace_roots r
	                     JOIN meta_workspaces w ON w.wp_id = r.wp_id
	                     WHERE r.wp_id = ?
	                     ORDER BY r.mount_path`
	sqlCopyMountsForWP = `SELECT mount_path, source_snap_id
	                      FROM workspace_copy_mounts
	                      WHERE wp_id = ?
	                      ORDER BY mount_path`
	sqlWorkspaceExists  = `SELECT 1 FROM meta_workspaces WHERE wp_id = ? LIMIT 1`
	sqlWorkspacePrivate = `SELECT is_private FROM meta_workspaces WHERE wp_id = ? LIMIT 1`
)

type WorkspaceRootRow struct {
	MountPath    string
	HostPath     string
	IsPrivate    int
	Live         bool
	CopyOfSnapID string
}

var ErrWorkspaceLoad = errors.New("store: workspace read")

var ErrWorkspaceNotFound = errors.New("store: workspace not found")

func WorkspaceExists(ctx context.Context, q Querier, wpID string) (bool, error) {
	if wpID == "" {
		return false, fmt.Errorf("%w: wp_id is required", ErrWorkspaceLoad)
	}
	var one int
	err := q.QueryRow(ctx, sqlWorkspaceExists, wpID).Scan(&one)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("%w: lookup: %w", ErrWorkspaceLoad, err)
	}
	return true, nil
}

func LoadWorkspaceRoots(ctx context.Context, q Querier, wpID string) ([]WorkspaceRootRow, error) {
	if wpID == "" {
		return nil, fmt.Errorf("%w: wp_id is required", ErrWorkspaceLoad)
	}
	metaRows, err := q.Query(ctx, sqlMetaRootsForWP, wpID)
	if err != nil {
		return nil, fmt.Errorf("%w: meta_workspace_roots: %w", ErrWorkspaceLoad, err)
	}
	defer metaRows.Close()
	roots := make([]WorkspaceRootRow, 0, 4)
	for metaRows.Next() {
		var (
			mountPath string
			hostPath  string
			privacy   int
			mode      string
		)
		if err := metaRows.Scan(&mountPath, &hostPath, &privacy, &mode); err != nil {
			return nil, fmt.Errorf("%w: meta_workspace_roots scan: %w", ErrWorkspaceLoad, err)
		}
		roots = append(roots, WorkspaceRootRow{
			MountPath: mountPath,
			HostPath:  hostPath,
			IsPrivate: privacy,
			Live:      mode == "live",
		})
	}
	if err := metaRows.Err(); err != nil {
		return nil, fmt.Errorf("%w: meta_workspace_roots iterate: %w", ErrWorkspaceLoad, err)
	}

	copyRows, err := q.Query(ctx, sqlCopyMountsForWP, wpID)
	if err != nil {
		return nil, fmt.Errorf("%w: workspace_copy_mounts: %w", ErrWorkspaceLoad, err)
	}
	defer copyRows.Close()
	var copies []struct {
		mount, snap string
	}
	for copyRows.Next() {
		var mount, snap string
		if err := copyRows.Scan(&mount, &snap); err != nil {
			return nil, fmt.Errorf("%w: workspace_copy_mounts scan: %w", ErrWorkspaceLoad, err)
		}
		copies = append(copies, struct{ mount, snap string }{mount, snap})
	}
	if err := copyRows.Err(); err != nil {
		return nil, fmt.Errorf("%w: workspace_copy_mounts iterate: %w", ErrWorkspaceLoad, err)
	}
	if len(copies) > 0 {
		privacy, err := workspacePrivacy(ctx, q, wpID)
		if err != nil {
			return nil, err
		}
		for _, cm := range copies {
			roots = append(roots, WorkspaceRootRow{
				MountPath:    cm.mount,
				HostPath:     "",
				IsPrivate:    privacy,
				Live:         false,
				CopyOfSnapID: cm.snap,
			})
		}
	}

	sort.Slice(roots, func(i, j int) bool { return roots[i].MountPath < roots[j].MountPath })
	if roots == nil {
		return []WorkspaceRootRow{}, nil
	}
	return roots, nil
}

func workspacePrivacy(ctx context.Context, q Querier, wpID string) (int, error) {
	var privacy int
	err := q.QueryRow(ctx, sqlWorkspacePrivate, wpID).Scan(&privacy)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, fmt.Errorf("%w", ErrWorkspaceNotFound)
		}
		return 0, fmt.Errorf("%w: privacy: %w", ErrWorkspaceLoad, err)
	}
	return privacy, nil
}
