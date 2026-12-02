package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/reassay/reassay/internal/store"
)

// devSeedConfig pins the optional boot-time meta fixture for the daily dev loop.
type devSeedConfig struct {
	Enabled   bool
	WpID      string
	MountPath string
	HostPath  string
}

// defaultDevWpID is the workspace id created when --dev-seed is on.
const defaultDevWpID = "dev"

// defaultDevMount is the single live root mount_path for the dev fixture.
const defaultDevMount = "dev/fs_1"

// ensureDevWorkspace registers a dev workspace and live root when the wp is missing.
// Idempotent: an existing wp_id is left unchanged.
func ensureDevWorkspace(ctx context.Context, eng store.Engine, seed devSeedConfig) error {
	if !seed.Enabled {
		return nil
	}
	wpID := seed.WpID
	if wpID == "" {
		wpID = defaultDevWpID
	}
	ok, err := store.WorkspaceExists(ctx, eng, wpID)
	if err != nil {
		return fmt.Errorf("reassayd: dev-seed: %w", err)
	}
	if ok {
		return nil
	}
	mount := seed.MountPath
	if mount == "" {
		mount = defaultDevMount
	}
	host := seed.HostPath
	if host == "" {
		return fmt.Errorf("reassayd: dev-seed: host path is required")
	}
	hostAbs, err := filepath.Abs(host)
	if err != nil {
		return fmt.Errorf("reassayd: dev-seed: host path: %w", err)
	}
	if err := os.MkdirAll(hostAbs, 0o755); err != nil {
		return fmt.Errorf("reassayd: dev-seed: mkdir host: %w", err)
	}
	if err := store.CreateWorkspace(ctx, eng, store.CreateWorkspaceParams{
		WpID:              wpID,
		Name:              wpID,
		BoxfileTOML:       "{}",
		CreatedHlcWallMs:  1,
		CreatedHlcCounter: 0,
	}); err != nil {
		return fmt.Errorf("reassayd: dev-seed: %w", err)
	}
	if err := store.AddWorkspaceRoot(ctx, eng, store.AddWorkspaceRootParams{
		WpID:      wpID,
		MountPath: mount,
		HostPath:  hostAbs,
		MountMode: "live",
	}); err != nil {
		return fmt.Errorf("reassayd: dev-seed: %w", err)
	}
	return nil
}

func coalesceWpID(wpID string) string {
	if wpID == "" {
		return defaultDevWpID
	}
	return wpID
}
