package secret

import "runtime"

func loadKey(path string) ([]byte, error) {
	if runtime.GOOS == "windows" {
		return loadKeyWindows(path)
	}
	return loadKeyOther(path)
}
