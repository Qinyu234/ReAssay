package world

import (
	"os"
	"path/filepath"
)

func writeAtomically(path string, content []byte) (err error) {
	temp, err := os.CreateTemp(filepath.Dir(path), ".reassay-write-*")
	if err != nil {
		return err
	}
	name := temp.Name()
	defer func() {
		if err != nil {
			temp.Close()
			os.Remove(name)
		}
	}()
	if _, err = temp.Write(content); err != nil {
		return err
	}
	if err = temp.Sync(); err != nil {
		return err
	}
	if err = temp.Close(); err != nil {
		return err
	}
	if err = os.Chmod(name, 0o644); err != nil {
		return err
	}
	if err = replaceFile(name, path); err != nil {
		return err
	}
	if dir, dirErr := os.Open(filepath.Dir(path)); dirErr == nil {
		dir.Sync()
		dir.Close()
	}
	return nil
}
