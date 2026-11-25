package persona

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func (c *Catalog) saveLocked() error {
	stored := storedCatalog{Version: storageVersion}
	for id, revisions := range c.skills {
		stored.Skills = append(stored.Skills, skillRecord{ID: id, Revisions: cloneSkills(revisions)})
	}
	for id, revisions := range c.personas {
		stored.Personas = append(stored.Personas, personaRecord{ID: id, Revisions: clonePersonas(revisions)})
	}
	sort.Slice(stored.Skills, func(i, j int) bool { return stored.Skills[i].ID < stored.Skills[j].ID })
	sort.Slice(stored.Personas, func(i, j int) bool { return stored.Personas[i].ID < stored.Personas[j].ID })
	raw, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return fmt.Errorf("persona: failed to serialize catalog: %w", err)
	}
	return writeAtomic(c.path, raw)
}

func writeAtomic(path string, raw []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".personas-*.tmp")
	if err != nil {
		return fmt.Errorf("persona: failed to create temporary file: %w", err)
	}
	name := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(name)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return fmt.Errorf("persona: failed to set temporary file permissions: %w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		cleanup()
		return fmt.Errorf("persona: failed to write temporary file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("persona: failed to sync temporary file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return fmt.Errorf("persona: failed to close temporary file: %w", err)
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return fmt.Errorf("persona: failed to replace catalog file: %w", err)
	}
	return nil
}
