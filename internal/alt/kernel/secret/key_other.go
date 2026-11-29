package secret

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"
	"strings"

	"reassay/internal/alt/kernel/journal"
)

func loadKeyOther(path string) ([]byte, error) {
	if name := strings.TrimSpace(os.Getenv("REASSAY_VAULT_KEY")); name != "" {
		key, err := hex.DecodeString(name)
		if err != nil || len(key) != 32 {
			return nil, errors.New("invalid vault key")
		}
		return key, nil
	}
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		key = make([]byte, 32)
		if _, err := rand.Read(key); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, key, 0o600); err != nil {
			return nil, err
		}
		if err := journal.SecurePath(path, false); err != nil {
			return nil, err
		}
		return key, nil
	}
	if err != nil || len(key) != 32 {
		return nil, errors.New("invalid vault key")
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("invalid vault key file")
	}
	if err := journal.SecurePath(path, false); err != nil {
		return nil, err
	}
	return key, nil
}
