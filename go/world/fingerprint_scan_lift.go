package world

import (
	"io/fs"
	"path/filepath"
)

type reassayLit1f9ac75eCapture struct {
	v0 string
	v1 map[string]string
}

func (__liftctx *reassayLit1f9ac75eCapture) reassayLit1f9ac75e(path string, entry fs.DirEntry, walkErr error) error {
	if walkErr != nil {
		return walkErr
	}
	if path == __liftctx.v0 {
		return nil
	}
	relative, err := filepath.Rel(__liftctx.v0, path)
	if err != nil {
		return err
	}
	return fingerprintEntry(__liftctx.v1, path, filepath.ToSlash(relative), entry)
}
