package kernel

import (
	"errors"
	"fmt"
	"io/fs"

	"reassay/world"
)

func (k *K) RenameFile(m Meta, from, to string) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	var out Receipt
	err := k.withLock(func() error {
		exists, err := k.world.ExistsFile(from)
		if err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("%w: %s", fs.ErrNotExist, from)
		}
		parent := parentOf(to)
		if parent != "" {
			dir, err := k.world.IsDir(parent)
			if err != nil {
				return fmt.Errorf("%w: %s", ErrNoParent, parent)
			}
			if !dir {
				return fmt.Errorf("%w: %s", ErrNoParent, parent)
			}
		}
		if m.Cmd == "" {
			m.Cmd = "rename " + from + " -> " + to
		}
		var err2 error
		out, err2 = k.applyLocked(m, []world.Op{{
			Kind: world.KindMv, Src: from, Dst: to,
		}})
		if errors.Is(err2, world.ErrRenameTargetExists) {
			return fmt.Errorf("%w: %s", ErrTargetExists, to)
		}
		return err2
	})
	return out, err
}
