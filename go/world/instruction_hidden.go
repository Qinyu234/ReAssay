package world

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func verifyPreImage(content []byte, o Op) error {
	sum := sha256.Sum256(content)
	if !bytes.Equal(sum[:], o.Pre) {
		return fmt.Errorf("%w: %s", ErrHiddenDigestMismatch, o.Path)
	}
	return nil
}

func readHiddenBytes(w *World, relative string) ([]byte, error) {
	parts := strings.FieldsFunc(relative, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return nil, ErrInvalidPath
	}
	for _, part := range parts {
		if !validSegment(part) {
			return nil, ErrInvalidPath
		}
	}
	path := filepath.Join(w.State(), "hidden")
	for _, part := range parts {
		path = filepath.Join(path, part)
	}
	if err := checkRegular(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}
