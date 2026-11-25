package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func snapshot(root string) ([]treeEntry, string) {
	entries := make([]treeEntry, 0, 128)
	warning := ""
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			warning = "some paths could not be read"
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if path == root {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		if entry.IsDir() {
			if ignoredDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			if len(entries) >= 1000 {
				warning = "tree limited to 1000 entries"
				return filepath.SkipDir
			}
			entries = append(entries, treeEntry{Path: filepath.ToSlash(relative), Type: "directory"})
			return nil
		}
		if len(entries) >= 1000 {
			warning = "tree limited to 1000 entries"
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return nil
		}
		entries = append(entries, treeEntry{Path: filepath.ToSlash(relative), Type: "file", Bytes: info.Size()})
		return nil
	})
	if err != nil && warning == "" {
		return nil, "workspace could not be read"
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	return entries, warning
}
