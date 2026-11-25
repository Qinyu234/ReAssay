package persona

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func (c *Catalog) Reload() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	raw, err := os.ReadFile(c.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("persona: failed to read catalog file: %w", err)
	}
	fresh := &Catalog{
		path: c.path, skills: make(map[string][]Skill), personas: make(map[string][]Persona),
	}
	if errors.Is(err, os.ErrNotExist) || len(bytes.TrimSpace(raw)) == 0 {
		c.skills = fresh.skills
		c.personas = fresh.personas
		return nil
	}
	var stored storedCatalog
	if err := json.Unmarshal(raw, &stored); err != nil {
		return fmt.Errorf("persona: catalog file is not valid JSON: %w", err)
	}
	if stored.Version > storageVersion {
		return fmt.Errorf("%w: unknown catalog version %d", ErrInvalid, stored.Version)
	}
	if err := fresh.load(stored); err != nil {
		return err
	}
	c.skills = fresh.skills
	c.personas = fresh.personas
	return nil
}
