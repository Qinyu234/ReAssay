package world

import (
	"errors"
	"io/fs"
	"os"
)

func (w *World) Remove(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	if err := checkRegular(path); err != nil {
		return err
	}
	return os.Remove(path)
}

func (w *World) Rename(src, dst string) error {
	defer w.invalidateNames()
	from, err := w.resolve(src, false)
	if err != nil {
		return err
	}
	if err := checkRegular(from); err != nil {
		return err
	}
	to, err := w.resolveRenameTarget(dst)
	if err != nil {
		return err
	}
	sameEntry := false
	if toInfo, lstatErr := os.Lstat(to); lstatErr == nil {
		fromInfo, statErr := os.Lstat(from)
		if statErr != nil {
			return statErr
		}
		if !os.SameFile(fromInfo, toInfo) {
			return ErrRenameTargetExists
		}
		sameEntry = true
	} else if !errors.Is(lstatErr, fs.ErrNotExist) {
		return lstatErr
	}
	if !sameEntry {
		if err := w.clearHiddenMarker(dst); err != nil {
			return err
		}
	}
	return os.Rename(from, to)
}
