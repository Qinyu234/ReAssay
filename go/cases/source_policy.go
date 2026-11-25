package cases

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"
)

var sourceExtensions = map[string]bool{
	".go": true, ".rs": true, ".ts": true, ".mts": true,
	".js": true, ".mjs": true, ".py": true, ".java": true,
}

func CheckSources(root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && excludedDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symbolic link is not allowed: %s", path)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > 2<<20 {
			return fmt.Errorf("invalid fixture file: %s", path)
		}
		return checkSourceFile(path, entry.Name())
	})
}

func checkSourceFile(path, name string) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if !utf8.Valid(raw) {
		return fmt.Errorf("%s: file is not valid UTF-8", path)
	}
	if hasHan(string(raw)) {
		return fmt.Errorf("%s: Chinese characters are not allowed", path)
	}
	if !sourceExtensions[filepath.Ext(name)] {
		return nil
	}
	commented, err := hasSourceComment(path, raw)
	if err != nil {
		return err
	}
	if commented {
		return fmt.Errorf("%s: source comments are not allowed", path)
	}
	return nil
}
