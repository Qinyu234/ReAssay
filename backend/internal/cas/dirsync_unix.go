//go:build !windows

package cas

import (
	"fmt"
	"os"
)

// syncDir fsyncs a directory so a rename inside it is durable across power
// loss.
//
// SAFETY: on POSIX the rename itself is atomic but not durable until the
// containing directory is flushed; skipping this would allow a committed
// snapshot to reference a blob whose name vanished in a crash.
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
