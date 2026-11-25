package world

import (
	"path/filepath"
	"strings"
)

func (w *World) resolveRenameTarget(relative string) (string, error) {
	if relative == "" || filepath.IsAbs(relative) || hasVolume(relative) ||
		strings.HasPrefix(relative, "/") || strings.HasPrefix(relative, `\`) {
		return "", ErrInvalidPath
	}
	parent, name := "", relative
	if at := strings.LastIndex(relative, "/"); at >= 0 {
		parent, name = relative[:at], relative[at+1:]
	}
	if !validSegment(name) {
		return "", ErrInvalidPath
	}
	dir := w.root
	if parent != "" {
		resolved, err := w.resolve(parent, false)
		if err != nil {
			return "", err
		}
		dir = resolved
	}
	return filepath.Join(dir, name), nil
}
