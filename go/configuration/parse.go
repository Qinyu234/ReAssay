package configuration

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func parseStore(raw []byte) (map[string]*configurationRecord, error) {
	configurations := make(map[string]*configurationRecord)
	if trimmed := bytes.TrimSpace(raw); len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, fmt.Errorf("configuration: corrupt store: expected object")
	}
	var file storeFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("configuration: corrupt store: %w", err)
	}
	for _, loaded := range file.Configurations {
		if loaded.ID == "" {
			return nil, fmt.Errorf("configuration: corrupt store: empty configuration id")
		}
		if _, exists := configurations[loaded.ID]; exists {
			return nil, fmt.Errorf("configuration: corrupt store: duplicate configuration id %s", loaded.ID)
		}
		if err := validateName(loaded.Name); err != nil {
			return nil, fmt.Errorf("configuration: corrupt store: %w", err)
		}
		if loaded.LatestRevision <= 0 || int64(len(loaded.Revisions)) != loaded.LatestRevision {
			return nil, fmt.Errorf("configuration: corrupt store: revision count mismatch for %s", loaded.ID)
		}
		revisions := make([]Revision, len(loaded.Revisions))
		for i, revision := range loaded.Revisions {
			if revision.Revision != int64(i+1) {
				return nil, fmt.Errorf("configuration: corrupt store: invalid revision sequence for %s", loaded.ID)
			}
			normalizeRevision(&revision)
			if err := validateRevision(&revision); err != nil {
				return nil, fmt.Errorf("configuration: corrupt store: %w", err)
			}
			revisions[i] = revision
		}
		record := &configurationRecord{Configuration: loaded.Configuration, Revisions: revisions}
		configurations[loaded.ID] = record
	}
	return configurations, nil
}
