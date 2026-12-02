package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

var ErrWorkspaceMeta = errors.New("store: workspace meta")

var ErrWorkspaceExists = errors.New("store: workspace already exists")

var ErrWorkspaceRootNotFound = errors.New("store: workspace root not found")

type WorkspaceRow struct {
	WpID              string
	Name              string
	BoxfileTOML       string
	WorkspaceKind     string
	IsPrivate         int
	CreatedHlcWallMs  int64
	CreatedHlcCounter int64
}

type CreateWorkspaceParams struct {
	WpID string
	Name string

	BoxfileTOML string

	CreatedHlcWallMs  int64
	CreatedHlcCounter int64

	IsPrivate *int
}

func ListWorkspaces(ctx context.Context, eng Engine) ([]WorkspaceRow, error) {
	const listQ = `SELECT wp_id, name, boxfile_toml, workspace_kind, is_private,
		created_hlc_wall_ms, created_hlc_counter
		FROM meta_workspaces
		ORDER BY wp_id ASC`
	rows, err := eng.Query(ctx, listQ)
	if err != nil {
		return nil, fmt.Errorf("%w: list workspaces: %w", ErrWorkspaceMeta, err)
	}
	defer rows.Close()
	var out []WorkspaceRow
	for rows.Next() {
		var r WorkspaceRow
		if err := rows.Scan(
			&r.WpID, &r.Name, &r.BoxfileTOML, &r.WorkspaceKind, &r.IsPrivate,
			&r.CreatedHlcWallMs, &r.CreatedHlcCounter,
		); err != nil {
			return nil, fmt.Errorf("%w: list scan: %w", ErrWorkspaceMeta, err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: list iterate: %w", ErrWorkspaceMeta, err)
	}
	if out == nil {
		return []WorkspaceRow{}, nil
	}
	return out, nil
}

type AddWorkspaceRootParams struct {
	WpID      string
	MountPath string
	HostPath  string

	MountMode string
}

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
		return fmt.Errorf("%w: insert workspace: %w", ErrWorkspaceMeta, err)
	}
	return nil
}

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
			return fmt.Errorf("%w: duplicate mount %q: %w", ErrWorkspaceMeta, p.MountPath, err)
		}
		return fmt.Errorf("%w: insert root: %w", ErrWorkspaceMeta, err)
	}
	return nil
}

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
		return fmt.Errorf("%w: delete root: %w", ErrWorkspaceMeta, err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%w: rows affected: %w", ErrWorkspaceMeta, err)
	}
	if n == 0 {
		return fmt.Errorf("%w: mount %q", ErrWorkspaceRootNotFound, mountPath)
	}
	return nil
}
