package world

import (
	"os"
	"path/filepath"
)

func (w *World) resolveExisting(current, part string, last bool, info os.FileInfo) (string, bool, error) {
	names, err := w.directoryNames(current)
	if err != nil {
		return "", false, err
	}
	exact, folded := names.lookup(part)
	if !exact {
		return "", false, caseCollision(part, folded)
	}
	if isLinkInfo(info) {
		return "", false, linkError(part)
	}
	if last {
		if info.IsDir() || info.Mode().IsRegular() {
			return filepath.Join(current, part), true, nil
		}
		return "", false, ErrNotRegular
	}
	if !info.IsDir() {
		return "", false, ErrInvalidPath
	}
	return filepath.Join(current, part), false, nil
}
