package world

import (
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (w *World) Blob(digest []byte) ([]byte, bool, error) {
	return w.objects.get(hex.EncodeToString(digest))
}

func (w *World) resolveUnderExistingParent(relative string) (string, error) {
	return w.resolve(relative, false)
}

func (w *World) Unhide(relative string) error {
	defer w.invalidateNames()
	target, err := w.resolveUnderExistingParent(relative)
	if err != nil {
		return err
	}
	marker := filepath.Join(w.hidden, filepath.FromSlash(relative))
	if err := os.Rename(marker, target); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err := copyFile(marker, target); err != nil {
			return err
		}
		return os.Remove(marker)
	}
	return nil
}

func (w *World) clearHiddenMarker(relative string) error {
	err := os.Remove(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
