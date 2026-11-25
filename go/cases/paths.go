package cases

import (
	"path/filepath"
	"strings"
)

func isAbsPath(path string) bool {
	return filepath.IsAbs(path)
}

func cleanPath(path string) string {
	return filepath.Clean(path)
}

func hasParentPrefix(path string) bool {
	return strings.HasPrefix(path, ".."+string(filepath.Separator))
}
