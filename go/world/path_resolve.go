package world

import (
	"path/filepath"
	"strings"
)

func (w *World) resolve(relative string, createParents bool) (string, error) {
	if relative == "" || filepath.IsAbs(relative) || hasVolume(relative) ||
		strings.HasPrefix(relative, "/") || strings.HasPrefix(relative, `\`) {
		return "", ErrInvalidPath
	}
	parts := strings.Split(relative, "/")
	for _, part := range parts {
		if !validSegment(part) {
			return "", ErrInvalidPath
		}
	}
	current := w.root
	for index, part := range parts {
		last := index == len(parts)-1
		next, final, err := w.resolvePart(current, part, last, createParents)
		if err != nil {
			return "", err
		}
		if final {
			return next, nil
		}
		current = next
	}
	return current, nil
}
