package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (w *World) resolvePart(current, part string, last, createParents bool) (string, bool, error) {
	next := filepath.Join(current, part)
	info, err := os.Lstat(next)
	switch {
	case err == nil:
		return w.resolveExisting(current, part, last, info)
	case errors.Is(err, fs.ErrNotExist):
		return w.resolveMissing(current, next, part, last, createParents, err)
	default:
		return "", false, err
	}
}
