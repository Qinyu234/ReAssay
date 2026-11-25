package world

import (
	"fmt"
	"os"
)

type StateFingerprint struct {
	Digest string
	Paths  map[string]string
}

func (w *World) Fingerprint() (string, error) {
	fingerprint, err := w.ScanFingerprint()
	if err != nil {
		return "", err
	}
	return fingerprint.Digest, nil
}

func (w *World) ScanFingerprint() (StateFingerprint, error) {
	info, err := os.Lstat(w.state)
	if err != nil {
		return StateFingerprint{}, fmt.Errorf("state directory %s: %w", StateDir, err)
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return StateFingerprint{}, fmt.Errorf("state directory %s is not a real directory (%s): it may have been replaced by a link or file", StateDir, info.Mode())
	}
	paths, err := scanFingerprintPaths(w.state)
	if err != nil {
		return StateFingerprint{}, fmt.Errorf("scan state directory %s: %w", StateDir, err)
	}
	return StateFingerprint{Digest: foldFingerprint(paths), Paths: paths}, nil
}
