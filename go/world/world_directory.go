package world

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func (w *World) CreateDir(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, ErrCaseCollision) {
			return err
		}
		if errors.Is(err, fs.ErrNotExist) {
			return mkdirParentError(relative)
		}
		return err
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return mkdirParentError(relative)
		}
		return err
	}
	return nil
}

func (w *World) RemoveDir(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("rmdir %s: Not a directory", relative)
	}
	return os.Remove(path)
}
