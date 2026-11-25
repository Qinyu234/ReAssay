package configuration

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func (s *Store) newIDLocked() (string, error) {
	for {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", fmt.Errorf("configuration: generate id: %w", err)
		}
		id := "configuration_" + hex.EncodeToString(raw[:])
		if _, exists := s.configurations[id]; !exists {
			return id, nil
		}
	}
}
