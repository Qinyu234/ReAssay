package linelint

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
)

var excludedDirs = map[string]bool{
	".git":         true,
	".tmp":         true,
	".tools":       true,
	".scratch":     true,
	".reassay":     true,
	"node_modules": true,
	"dist":         true,
	"vendor":       true,
	"archive":      true,
}

func textPaths(root string) ([]string, error) {
	paths := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		return collectPath(path, entry, root, &paths)
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", root, err)
	}
	sort.Strings(paths)
	return paths, nil
}

func collectPath(path string, entry fs.DirEntry, root string, paths *[]string) error {
	if entry.IsDir() {
		return collectDir(path, entry, root)
	}
	if skipTextPath(path, entry, root) {
		return nil
	}
	*paths = append(*paths, path)
	return nil
}

func skipTextPath(path string, entry fs.DirEntry, root string) bool {
	if skipTextFile(entry) {
		return true
	}
	return path == filepath.Join(root, "LICENSE")
}

func collectDir(path string, entry fs.DirEntry, root string) error {
	if path == root {
		return nil
	}
	if excludedDirs[entry.Name()] {
		return filepath.SkipDir
	}
	return nil
}

func skipTextFile(entry fs.DirEntry) bool {
	if !entry.Type().IsRegular() {
		return true
	}
	return excludedFileName(entry.Name())
}

func excludedFileName(name string) bool {
	if name == ".git" {
		return true
	}
	return name == "go.sum"
}
