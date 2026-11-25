package cases

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
)

func sourceFileCount(root string) (int, error) {
	count := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && excludedDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if sourceExtensions[filepath.Ext(entry.Name())] {
			count++
		}
		return nil
	})
	return count, err
}

func ensureNoGoComments(root string) error {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && excludedDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(entry.Name()) == ".go" {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for _, path := range files {
		if err := checkGoComments(path); err != nil {
			return err
		}
	}
	return nil
}

func checkGoComments(path string) error {
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(file.Comments) != 0 {
		return fmt.Errorf("%s: Go comments are not allowed", path)
	}
	return nil
}
