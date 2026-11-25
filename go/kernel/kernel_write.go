package kernel

import (
	"bytes"

	"reassay/world"
)

func (k *K) WriteFile(m Meta, path string, text []byte, base string) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	var out Receipt
	err := k.withLock(func() error {
		prior, exists, err := k.readMaybe(path)
		if err != nil {
			return err
		}
		if err := checkBase(path, prior, exists, base); err != nil {
			return err
		}
		if exists && bytes.Equal(prior, text) {
			return nil
		}
		op := world.Op{Kind: world.KindRedirect, Path: path, Content: text}
		if exists {
			if splice, ok := world.SpliceOp(path, prior, text); ok {
				op = splice
			}
		}
		if m.Cmd == "" {
			m.Cmd = "save " + path
		}
		var err2 error
		out, err2 = k.applyLocked(m, []world.Op{op})
		return err2
	})
	return out, err
}
