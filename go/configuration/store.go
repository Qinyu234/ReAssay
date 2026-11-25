package configuration

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Store struct {
	path           string
	mu             sync.RWMutex
	configurations map[string]*configurationRecord
}

type configurationRecord struct {
	Configuration
	Revisions []Revision `json:"revisions"`
}

type storeFile struct {
	Configurations []configurationRecord `json:"configurations"`
}

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, &ValidationError{Field: "path", Reason: "must not be empty"}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("configuration: create directory: %w", err)
	}
	s := &Store{path: path, configurations: make(map[string]*configurationRecord)}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if err := s.persistLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("configuration: read store: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		if err := s.persistLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}
	configurations, err := parseStore(raw)
	if err != nil {
		return nil, err
	}
	s.configurations = configurations
	return s, nil
}
