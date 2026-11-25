package agent

import (
	"os"
	"path/filepath"
)

func spillFile(content string) (string, error) {
	var lastErr error
	for _, dir := range spillDirs() {
		path, err := writeSpill(dir, content)
		if err == nil {
			return path, nil
		}
		lastErr = err
	}
	return "", lastErr
}

func writeSpill(dir, content string) (string, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(dir, "out-*.log")
	if err != nil {
		return "", err
	}
	defer file.Close()
	if _, err := file.WriteString(content); err != nil {
		return "", err
	}
	return file.Name(), nil
}

func spillDirs() []string {
	var dirs []string
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		dirs = append(dirs, filepath.Join(base, "reassay", "spill"))
	}
	dirs = append(dirs, filepath.Join(os.TempDir(), "reassay-spill"))
	if wd, err := os.Getwd(); err == nil {
		dirs = append(dirs, filepath.Join(wd, ".reassay", "spill"))
	}
	return dirs
}
