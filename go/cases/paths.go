package cases

import (
	"path/filepath"
	"strings"
)

func isAbsPath(value string) bool {
	return _raAny(func() bool {
		return filepath.IsAbs(value)
	}, func() bool {
		return strings.HasPrefix(value, "/")
	}, func() bool {
		return strings.HasPrefix(value, `\`)
	})
}

func cleanPath(path string) string {
	return filepath.Clean(path)
}

func hasParentPrefix(path string) bool {
	return strings.HasPrefix(path, ".."+string(filepath.Separator))
}
