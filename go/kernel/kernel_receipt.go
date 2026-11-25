package kernel

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"

	"reassay/world"
)

func Digest(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func (k *K) readMaybe(path string) ([]byte, bool, error) {
	content, err := k.world.ReadBytes(path)
	if err == nil {
		return content, true, nil
	}
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, world.ErrNotVisible) {
		return nil, false, nil
	}
	return nil, false, fmt.Errorf("read %s: %w", path, err)
}

func checkBase(path string, prior []byte, exists bool, base string) error {
	if base == "" {
		if exists {
			return fmt.Errorf("%w: %s already exists", ErrConflict, path)
		}
		return nil
	}
	if !exists {
		return fmt.Errorf("%w: %s is gone", ErrConflict, path)
	}
	if Digest(prior) != base {
		return fmt.Errorf("%w: %s has been modified", ErrConflict, path)
	}
	return nil
}
