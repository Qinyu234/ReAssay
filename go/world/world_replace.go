package world

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"time"
)

func replaceFile(source, target string) error {
	err := os.Rename(source, target)
	if err == nil || runtime.GOOS != "windows" || !errors.Is(err, fs.ErrPermission) {
		return err
	}
	if info, statErr := os.Stat(target); statErr == nil && info.Mode().Perm()&0o200 == 0 {
		return err
	}
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		time.Sleep(2 * time.Millisecond)
		if err = os.Rename(source, target); err == nil {
			return nil
		}
		if !errors.Is(err, fs.ErrPermission) {
			return err
		}
	}
	return err
}
