package agent

import (
	"os"
	"path/filepath"
)

func spillFile(content string) (string, error) {
	dir := spillDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "out-*.log")
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		return "", err
	}
	return f.Name(), nil
}

func spillDir() string {
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "reassay", "spill")
	}
	return filepath.Join(os.TempDir(), "reassay-spill")
}
