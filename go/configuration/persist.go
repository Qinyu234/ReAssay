package configuration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func (s *Store) persistLocked() error {
	records := make([]configurationRecord, 0, len(s.configurations))
	for _, record := range s.configurations {
		cloned := configurationRecord{
			Configuration: record.Configuration,
			Revisions:     make([]Revision, len(record.Revisions)),
		}
		for i, revision := range record.Revisions {
			cloned.Revisions[i] = cloneRevision(revision)
		}
		records = append(records, cloned)
	}
	sort.Slice(records, func(i, j int) bool {
		if records[i].CreatedAt != records[j].CreatedAt {
			return records[i].CreatedAt < records[j].CreatedAt
		}
		return records[i].ID < records[j].ID
	})
	data, err := json.MarshalIndent(storeFile{Configurations: records}, "", "  ")
	if err != nil {
		return fmt.Errorf("configuration: encode store: %w", err)
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".configurations-*.tmp")
	if err != nil {
		return fmt.Errorf("configuration: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("configuration: set temp file mode: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("configuration: write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("configuration: sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("configuration: close temp file: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("configuration: replace store: %w", err)
	}
	return nil
}
