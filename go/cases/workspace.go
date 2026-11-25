package cases

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path != src && entry.IsDir() && excludedDirectory(entry.Name()) {
			return filepath.SkipDir
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symbolic links are not allowed: %s", path)
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyRegularFile(path, target, entry)
	})
}

func copyRegularFile(path, target string, entry fs.DirEntry) error {
	info, err := entry.Info()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("non-regular file is not allowed: %s", path)
	}
	if info.Size() > 2<<20 {
		return fmt.Errorf("fixture file exceeds 2 MiB: %s", path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(target, raw, 0o644)
}

func excludedDirectory(name string) bool {
	switch name {
	case ".git", ".reassay-build", "target", "build", "__pycache__", "node_modules", ".pytest_cache":
		return true
	default:
		return false
	}
}
