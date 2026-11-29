
package journal

import (
	"io/fs"
	"os"
)

func securePath(path string, isDir bool) error {
	mode := fs.FileMode(0o600)
	if isDir {
		mode = 0o700
	}
	return os.Chmod(path, mode)
}

func syncParentDir(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}
