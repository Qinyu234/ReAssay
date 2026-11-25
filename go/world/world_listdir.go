package world

import (
	"errors"
	"io/fs"
	"os"
	"sort"
	"strings"
)

func (w *World) ListDir(relative string) ([]string, error) {
	w.invalidateNames()
	dir := w.root
	if relative != "" {
		path, err := w.resolve(relative, false)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil, nil
			}
			return nil, err
		}
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return nil, nil
		}
		dir = path
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if isLinkMode(entry.Type()) {
			continue
		}
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}
