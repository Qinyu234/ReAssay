package cases

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

type reassayLitdc0f635bCapture struct {
	v0 string
	v1 string
	v2 string
	v3 fs.DirEntry
	v4 error
}

func (c *reassayLitdc0f635bCapture) reassayLitdc0f635b(path string, entry fs.DirEntry, walkErr error) error {
	if c.v4 != nil {
		return c.v4
	}
	if _raAll(func() bool {
		return c.v2 != c.v0
	}, func() bool {
		return c.v3.IsDir()
	}, func() bool {
		return excludedDirectory(c.v3.Name())
	}) {
		return filepath.SkipDir
	}
	if c.v3.Type()&fs.ModeSymlink != 0 {
		return fmt.Errorf("symbolic links are not allowed: %s", c.v2)
	}
	rel, err := filepath.Rel(c.v0, c.v2)
	if err != nil {
		return err
	}
	target := filepath.Join(c.v1, rel)
	if c.v3.IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	return copyRegularFile(c.v2, target, c.v3)
}
