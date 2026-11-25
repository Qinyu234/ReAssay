package cases

import (
	"path/filepath"
	"strings"
)

func isAbsPath(value string) bool {
	return filepath.IsAbs(value) || strings.HasPrefix(value, "/") || strings.HasPrefix(value, `\`)
}

func cleanPath(path string) string {
	return filepath.Clean(path)
}

func hasParentPrefix(path string) bool {
	return strings.HasPrefix(path, ".."+string(filepath.Separator))
}
