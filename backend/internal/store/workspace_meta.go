package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ErrWorkspaceMeta reports meta plane write failures.
var ErrWorkspaceMeta = errors.New("store: workspace meta")

// ErrWorkspaceExists reports a duplicate wp_id on CreateWorkspace.
var ErrWorkspaceExists = errors.New("store: workspace already exists")

// ErrWorkspaceRootNotFound reports a missing meta_workspace_roots row on remove.
var ErrWorkspaceRootNotFound = errors.New("store: workspace root not found")

// WorkspaceRow is one meta_workspaces row for meta.workspaces.list.
type WorkspaceRow struct {
	WpID              string
	Name              string
	BoxfileTOML       string
	WorkspaceKind     string
	IsPrivate         int
	CreatedHlcWallMs  int64
	CreatedHlcCounter int64
}

// CreateWorkspaceParams registers a new meta_workspaces row.
type CreateWorkspaceParams struct {
	WpID string
	Name string
	// BoxfileTOML defaults to "{}" when empty.
	BoxfileTOML string
	// CreatedHlcWallMs/Counter are required (>0 wall for real HLC; tests may use 1,0).
	CreatedHlcWallMs  int64
	CreatedHlcCounter int64
	// IsPrivate defaults to 1 when nil.
	IsPrivate *int
}

// ListWorkspaces returns every meta_workspaces row ordered by wp_id.
func ListWorkspaces(ctx context.Context, eng Engine) ([]WorkspaceRow, error) {
	const listQ = `SELECT wp_id, name, boxfile_toml, workspace_kind, is_private,
		created_hlc_wall_ms, created_hlc_counter
		FROM meta_workspaces
		ORDER BY wp_id ASC`
	rows, err := eng.Query(ctx, listQ)
	if err != nil {
		return nil, fmt.Errorf("%w: list workspaces: %v", ErrWorkspaceMeta, err)
	}
	defer rows.Close()
	var out []WorkspaceRow
	for rows.Next() {
		var r WorkspaceRow
		if err := rows.Scan(
			&r.WpID, &r.Name, &r.BoxfileTOML, &r.WorkspaceKind, &r.IsPrivate,
			&r.CreatedHlcWallMs, &r.CreatedHlcCounter,
		); err != nil {
			return nil, fmt.Errorf("%w: list scan: %v", ErrWorkspaceMeta, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: list iterate: %v", ErrWorkspaceMeta, err)
	}
	if out == nil {
		return []WorkspaceRow{}, nil
	}
	return out, nil
}

// AddWorkspaceRootParams adds one live meta_workspace_roots mount.
type AddWorkspaceRootParams struct {
	WpID      string
	MountPath string
	HostPath  string // canonical OS path; must already exist on disk for production
	// MountMode defaults to "live".
	MountMode string
}

// CreateWorkspace inserts meta_workspaces. Idempotency is the caller's job;
// an existing wp_id returns ErrWorkspaceExists.
//
// reassayd dev-seed:
//
//	if ok, _ := store.WorkspaceExists(ctx, eng, wpID); ok { return nil }
//	store.CreateWorkspace(ctx, eng, store.CreateWorkspaceParams{WpID: wpID, Name: wpID, ...})
func CreateWorkspace(ctx context.Context, eng Engine, p CreateWorkspaceParams) error {
	if p.WpID == "" {
		return fmt.Errorf("%w: wp_id is required", ErrWorkspaceMeta)
	}
	name := p.Name
	if name == "" {
		name = p.WpID
	}
	boxfile := p.BoxfileTOML
	if boxfile == "" {
		boxfile = "{}"
	}
	priv := 1
	if p.IsPrivate != nil {
		priv = *p.IsPrivate
	}
	if p.CreatedHlcWallMs == 0 && p.CreatedHlcCounter == 0 {
		return fmt.Errorf("%w: created HLC is required", ErrWorkspaceMeta)
	}
	ok, err := WorkspaceExists(ctx, eng, p.WpID)
	if err != nil {
		return err
	}
	if ok {
		return fmt.Errorf("%w: %q", ErrWorkspaceExists, p.WpID)
	}
	const q = `INSERT INTO meta_workspaces (wp_id, name, boxfile_toml, created_hlc_wall_ms, created_hlc_counter, is_private)
		VALUES (?, ?, ?, ?, ?, ?)`
	if _, err := eng.Exec(ctx, q, p.WpID, name, boxfile, p.CreatedHlcWallMs, p.CreatedHlcCounter, priv); err != nil {
		return fmt.Errorf("%w: insert workspace: %v", ErrWorkspaceMeta, err)
	}
	return nil
}

// AddWorkspaceRoot inserts one meta_workspace_roots row.
func AddWorkspaceRoot(ctx context.Context, eng Engine, p AddWorkspaceRootParams) error {
	if p.WpID == "" || p.MountPath == "" || p.HostPath == "" {
		return fmt.Errorf("%w: wp_id, mount_path and host_path are required", ErrWorkspaceMeta)
	}
	mode := p.MountMode
	if mode == "" {
		mode = "live"
	}
	if mode != "live" && mode != "copy" {
		return fmt.Errorf("%w: mount_mode %q", ErrWorkspaceMeta, mode)
	}
	ok, err := WorkspaceExists(ctx, eng, p.WpID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: workspace %q does not exist", ErrWorkspaceMeta, p.WpID)
	}
	const q = `INSERT INTO meta_workspace_roots (wp_id, mount_path, host_path, mount_mode)
		VALUES (?, ?, ?, ?)`
	if _, err := eng.Exec(ctx, q, p.WpID, p.MountPath, p.HostPath, mode); err != nil {
		if strings.Contains(err.Error(), "UNIQUE") || strings.Contains(err.Error(), "constraint") {
			return fmt.Errorf("%w: duplicate mount %q: %v", ErrWorkspaceMeta, p.MountPath, err)
		}
		return fmt.Errorf("%w: insert root: %v", ErrWorkspaceMeta, err)
	}
	return nil
}

// RemoveWorkspaceRoot deletes one meta_workspace_roots mount.
func RemoveWorkspaceRoot(ctx context.Context, eng Engine, wpID, mountPath string) error {
	if wpID == "" || mountPath == "" {
		return fmt.Errorf("%w: wp_id and mount_path are required", ErrWorkspaceMeta)
	}
	ok, err := WorkspaceExists(ctx, eng, wpID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("%w: workspace %q does not exist", ErrWorkspaceMeta, wpID)
	}
	res, err := eng.Exec(ctx,
		`DELETE FROM meta_workspace_roots WHERE wp_id = ? AND mount_path = ?`,
		wpID, mountPath,
	)
	if err != nil {
		return fmt.Errorf("%w: delete root: %v", ErrWorkspaceMeta, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: rows affected: %v", ErrWorkspaceMeta, err)
	}
	if n == 0 {
		return fmt.Errorf("%w: mount %q", ErrWorkspaceRootNotFound, mountPath)
	}
	return nil
}
