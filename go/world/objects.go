package world

import (
	"os"
	"path/filepath"
)

const maxBlobRawBytes = 1 << 30

type objectStore struct {
	root string
}

func openObjects(stateRoot string) *objectStore {
	return &objectStore{root: filepath.Join(stateRoot, "objects")}
}

func (s *objectStore) put(raw []byte) (string, error) {
	digest := digestOf(raw)
	path := s.blobPath(digest)
	if _, err := os.Stat(path); err == nil {
		return digest, nil
	}

	stored := raw
	enc, err := blobEncoder()
	if err != nil {
		return "", err
	}
	compressed := enc.EncodeAll(raw, nil)
	if len(compressed) < len(raw) || hasZstdMagic(raw) {
		stored = compressed
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "blob-*")
	if err != nil {
		return "", err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(stored); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmpName, path); err != nil {
		if _, statErr := os.Stat(path); statErr == nil {
			return digest, nil
		}
		return "", err
	}
	return digest, nil
}
