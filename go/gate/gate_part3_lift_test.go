package gate

import "io/fs"

type reassayLit2aba0b90Capture struct {
	v0 string
	v1 func(path string)
	v2 string
	v3 fs.DirEntry
	v4 error
}

func (c *reassayLit2aba0b90Capture) reassayLit2aba0b90(path string, d fs.DirEntry, err error) error {
	if c.v4 != nil {
		return c.v4
	}
	if c.v3.IsDir() {
		if c.v2 != c.v0 && skipDirs[c.v3.Name()] {
			return fs.SkipDir
		}
		return nil
	}
	c.v1(c.v2)
	return nil
}
