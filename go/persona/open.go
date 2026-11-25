package persona

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Open(path string) (*Catalog, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultPath
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("persona: failed to resolve path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o700); err != nil {
		return nil, fmt.Errorf("persona: failed to create directory: %w", err)
	}
	catalog := &Catalog{
		path: absolute, skills: make(map[string][]Skill), personas: make(map[string][]Persona),
	}
	raw, err := os.ReadFile(absolute)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("persona: failed to read catalog file: %w", err)
	}
	if errors.Is(err, os.ErrNotExist) || len(bytes.TrimSpace(raw)) == 0 {
		catalog.seed()
		if err := catalog.saveLocked(); err != nil {
			return nil, err
		}
		return catalog, nil
	}
	if err := os.Chmod(absolute, 0o600); err != nil {
		return nil, fmt.Errorf("persona: failed to set catalog file permissions: %w", err)
	}
	var stored storedCatalog
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, fmt.Errorf("persona: catalog file is not valid JSON: %w", err)
	}
	if stored.Version > storageVersion {
		return nil, fmt.Errorf("%w: unknown catalog version %d", ErrInvalid, stored.Version)
	}
	if err := catalog.load(stored); err != nil {
		return nil, err
	}
	return catalog, nil
}
