package linelint

import (
	"fmt"
	"os"
	"path/filepath"
)

func prepare(root string) (string, []string, []moduleInfo, error) {
	absRoot, paths, err := preparePaths(root)
	if err != nil {
		return "", nil, nil, err
	}
	modules, err := loadModules(absRoot, paths)
	if err != nil {
		return "", nil, nil, err
	}
	return absRoot, paths, modules, nil
}

func preparePaths(root string) (string, []string, error) {
	absRoot, err := resolveRoot(root)
	if err != nil {
		return "", nil, err
	}
	paths, err := textPaths(absRoot)
	if err != nil {
		return "", nil, err
	}
	return absRoot, paths, nil
}

func resolveRoot(root string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve root %q: %w", root, err)
	}
	absRoot, err = filepath.EvalSymlinks(absRoot)
	if err != nil {
		return "", fmt.Errorf("resolve root links %q: %w", root, err)
	}
	return validateRoot(absRoot)
}

func validateRoot(root string) (string, error) {
	info, err := os.Stat(root)
	if err != nil {
		return "", fmt.Errorf("stat root %q: %w", root, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("root is not a directory: %s", root)
	}
	return root, nil
}
