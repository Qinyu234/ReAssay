package world

import (
	"fmt"
	"os"
)

func checkRegular(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || isLinkInfo(info) {
		return ErrNotRegular
	}
	links, err := linkCount(path, info)
	if err != nil {
		return err
	}
	if links > 1 {
		return ErrNotRegular
	}
	return nil
}

func mkdirParentError(relative string) error {
	return fmt.Errorf("mkdir: %s: parent directory missing (bash needs mkdir -p)", relative)
}
