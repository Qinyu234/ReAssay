package configuration

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func (s *Store) Reload() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		s.configurations = make(map[string]*configurationRecord)
		return nil
	}
	if err != nil {
		return fmt.Errorf("configuration: read store: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		s.configurations = make(map[string]*configurationRecord)
		return nil
	}
	configurations, err := parseStore(raw)
	if err != nil {
		return err
	}
	s.configurations = configurations
	return nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nil
}
