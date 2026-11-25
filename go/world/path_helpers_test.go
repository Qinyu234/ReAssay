package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func legacyResolve(w *World, relative string) (string, error) {
	if relative == "" || filepath.IsAbs(relative) || hasVolume(relative) ||
		strings.HasPrefix(relative, "/") || strings.HasPrefix(relative, `\`) {
		return "", ErrInvalidPath
	}
	parts := strings.FieldsFunc(relative, func(r rune) bool { return r == '/' })
	if len(parts) == 0 {
		return "", ErrInvalidPath
	}
	for _, part := range parts {
		if !validSegment(part) {
			return "", ErrInvalidPath
		}
	}
	current := w.root
	for _, part := range parts[:len(parts)-1] {
		next := filepath.Join(current, part)
		info, err := os.Lstat(next)
		switch {
		case err == nil:
			if !info.IsDir() {
				return "", ErrInvalidPath
			}
		case errors.Is(err, fs.ErrNotExist):
			return "", err
		default:
			return "", err
		}
		current = next
	}
	resolved, err := filepath.EvalSymlinks(current)
	if err != nil {
		return "", err
	}
	if resolved != w.root && !strings.HasPrefix(resolved, w.root+string(filepath.Separator)) {
		return "", ErrEscapes
	}
	return filepath.Join(resolved, parts[len(parts)-1]), nil
}
