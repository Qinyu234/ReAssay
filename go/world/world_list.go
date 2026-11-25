package world

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func (w *World) List() ([]string, error) {
	w.invalidateNames()
	var out []string
	err := w.collect(w.root, &out)
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func (w *World) collect(dir string, out *[]string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if isLinkInfo(info) {
			continue
		}
		relative, err := filepath.Rel(w.root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if info.IsDir() {
			if err := w.collect(path, out); err != nil {
				return err
			}
			continue
		}
		if !info.Mode().IsRegular() || w.IsHidden(relative) {
			continue
		}
		*out = append(*out, relative)
	}
	return nil
}
