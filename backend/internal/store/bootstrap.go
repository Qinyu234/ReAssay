package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// SchemaDocName is the schema document basename under the repo root.
const SchemaDocName = "schema_and_contracts.md"

// SchemaDocRelPath is the path from the repository root to the schema law file.
const SchemaDocRelPath = "docs/" + SchemaDocName

// Bootstrap loads the schema document, applies it, and verifies the live catalog.
//
// This is the boot sequence cmd/reassayd runs once per database before it accepts
// traffic (backend.md build order step 1 + engine.go VerifySchema). On catalog
// drift the error satisfies errors.Is(..., ErrCatalogMismatch) so the gateway can
// refuse to serve instead of running on a partial schema.
func Bootstrap(ctx context.Context, eng Engine, schemaPath string) error {
	blocks, err := Script(schemaPath)
	if err != nil {
		return fmt.Errorf("store: bootstrap: %w", err)
	}
	if err := Apply(ctx, eng, blocks); err != nil {
		return err
	}
	return VerifySchema(ctx, eng, blocks)
}

// ResolveSchemaDoc walks upward from startDir looking for SchemaDocRelPath.
//
// startDir is typically the process working directory or the directory holding the
// binary. An empty startDir uses the current working directory. The returned path
// is absolute.
func ResolveSchemaDoc(startDir string) (string, error) {
	if startDir == "" {
		var err error
		startDir, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("store: resolve schema: %w", err)
		}
	}
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return "", fmt.Errorf("store: resolve schema: %w", err)
	}
	dir := abs
	for {
		candidate := filepath.Join(dir, filepath.FromSlash(SchemaDocRelPath))
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("store: %q not found under %q or any ancestor", SchemaDocRelPath, abs)
}
