package world

import (
	"io/fs"
	"path/filepath"
)

func scanFingerprintPaths(state string) (map[string]string, error) {
	paths := make(map[string]string)
	err := filepath.WalkDir(state, func(path string, entry fs.DirEntry, walkErr error) error {
		return (&reassayLit1f9ac75eCapture{v0: state, v1: paths}).reassayLit1f9ac75e(path, entry, walkErr)
	},
	)
	return paths, err
}
