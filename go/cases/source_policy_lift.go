package cases

import (
	"fmt"
	"io/fs"

	"path/filepath"
)

type reassayLitf6b41395Capture struct {
	v0 string
	v1 string
	v2 fs.DirEntry
	v3 error
}

func (c *reassayLitf6b41395Capture) reassayLitf6b41395(path string, entry fs.DirEntry, walkErr error) error {
	if c.v3 != nil {
		return c.v3
	}
	if c.v2.IsDir() {
		if c.v1 != c.v0 && excludedDirectory(c.v2.Name()) {
			return filepath.SkipDir
		}
		return nil
	}
	if c.v2.Type()&fs.ModeSymlink != 0 {
		return fmt.Errorf("symbolic link is not allowed: %s", c.v1)
	}
	info, err := c.v2.Info()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 2<<20 {
		return fmt.Errorf("invalid fixture file: %s", c.v1)
	}
	return checkSourceFile(c.v1, c.v2.Name())
}
