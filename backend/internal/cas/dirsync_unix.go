//go:build !windows

package cas

import (
	"fmt"
	"os"
)

// SAFETY: POSIX rename needs parent-dir fsync or a crash can drop the blob name.
func syncDir(dir string) error {
	f, err := os.Open(dir)
	if err != nil {
		return fmt.Errorf("cas: open dir for sync: %w", err)
	}
	defer f.Close()
	if err := f.Sync(); err != nil {
		return fmt.Errorf("cas: sync dir: %w", err)
	}
	return nil
}
