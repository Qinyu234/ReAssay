package world

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func requireRealDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if isLinkInfo(info) || !info.IsDir() {
		return fmt.Errorf("%w: %s must be a real directory, not a link", ErrEscapes, path)
	}
	return nil
}

func (w *World) IsHidden(relative string) bool {
	_, err := os.Lstat(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	return err == nil
}

func (w *World) Hide(relative string) error {
	defer w.invalidateNames()
	source, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	marker := filepath.Join(w.hidden, filepath.FromSlash(relative))
	if err := checkRegular(source); err != nil {
		if errors.Is(err, fs.ErrNotExist) && w.IsHidden(relative) {
			return nil
		}
		return err
	}
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if _, err := w.objects.put(content); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
		return err
	}
	if err := os.Rename(source, marker); err != nil {
		if err := copyFile(source, marker); err != nil {
			return err
		}
		return os.Remove(source)
	}
	return nil
}
