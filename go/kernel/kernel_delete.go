package kernel

import (
	"fmt"
	"io/fs"
	"strings"

	"reassay/world"
)

func (k *K) DeleteFile(m Meta, path string) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	var out Receipt
	err := k.withLock(func() error {
		exists, err := k.world.ExistsFile(path)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w: %s", fs.ErrNotExist, path)
		}
		if m.Cmd == "" {
			m.Cmd = "delete " + path
		}
		var err2 error
		out, err2 = k.applyLocked(m, []world.Op{{Kind: world.KindRm, Path: path}})
		return err2
	})
	return out, err
}

func parentOf(path string) string {
	at := strings.LastIndex(path, "/")
	if at <= 0 {
		return ""
	}
	return path[:at]
}
