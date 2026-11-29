package journal

import (
	"os"
	"runtime"
)

func SecurePath(path string, directory bool) error {
	if runtime.GOOS == "windows" {
		return secureWindows(path, directory)
	}
	return securePOSIX(path, directory)
}

func securePOSIX(path string, directory bool) error {
	mode := os.FileMode(0o600)
	if directory {
		mode = 0o700
	}
	return os.Chmod(path, mode)
}
