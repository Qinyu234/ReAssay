package hlc

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func Open(stateDir string) (*Clock, error) {
	node, err := NodeID(stateDir)
	if err != nil {
		return nil, err
	}
	return New(node, filepath.Join(stateDir, "hlc.json"))
}

func NodeID(stateDir string) (string, error) {
	path := filepath.Join(stateDir, "node")
	data, err := os.ReadFile(path)
	if err == nil {
		if id := strings.TrimSpace(string(data)); id != "" {
			return id, nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return "", err
	}
	id, err := randomID()
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(id+"\n"), 0o600); err != nil {
		return "", err
	}
	return id, nil
}

func randomID() (string, error) {
	var raw [6]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("hlc: generate node id: %w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}
