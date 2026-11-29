package journal

import "errors"

func secureWindows(path string, directory bool) error {
	return errors.New("Windows permissions are unavailable")
}
