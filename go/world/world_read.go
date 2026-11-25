package world

import (
	"errors"
	"io/fs"
	"os"
)

func (w *World) Read(relative string) (string, error) {
	bytes, err := w.ReadBytes(relative)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (w *World) ReadBytes(relative string) ([]byte, error) {
	if w.IsHidden(relative) {
		return nil, ErrNotVisible
	}
	path, err := w.resolve(relative, false)
	if err != nil {
		return nil, err
	}
	if err := checkRegular(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (w *World) WriteBytes(relative string, content []byte) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, true)
	if err != nil {
		return err
	}
	if err := checkRegular(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := w.clearHiddenMarker(relative); err != nil {
		return err
	}
	return writeAtomically(path, content)
}
