package store

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

const SchemaDocName = "schema_and_contracts.md"

const SchemaDocRelPath = "docs/engineering/" + SchemaDocName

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
