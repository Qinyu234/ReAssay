package world

import (
	"errors"
	"io/fs"
	"os"
)

func (w *World) IsDir(relative string) (bool, error) {
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}

func (w *World) ExistsFile(relative string) (bool, error) {
	if w.IsHidden(relative) {
		return false, nil
	}
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	_, err = os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := checkRegular(path); err != nil {
		return false, err
	}
	return true, nil
}
