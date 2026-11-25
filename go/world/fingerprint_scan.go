package world

import (
	"io/fs"
	"path/filepath"
)

func scanFingerprintPaths(state string) (map[string]string, error) {
	paths := make(map[string]string)
	err := filepath.WalkDir(state, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if path == state {
			return nil
		}
		relative, err := filepath.Rel(state, path)
		if err != nil {
			return err
		}
		return fingerprintEntry(paths, path, filepath.ToSlash(relative), entry)
	})
	return paths, err
}
