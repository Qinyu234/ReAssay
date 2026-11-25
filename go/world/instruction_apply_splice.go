package world

import "fmt"

func (o Op) applySplice(w *World) error {
	prior, err := w.ReadBytes(o.Path)
	if err != nil {
		return err
	}
	var next []byte
	switch o.Kind {
	case KindSplice:
		next, err = spliceBytes(prior, o.Off, o.Drop, o.Content)
		if err != nil {
			return fmt.Errorf("splice %s: %w", o.Path, err)
		}
	case KindSpliceRestore:
		next, err = restoreSplice(prior, o.Pre, o.Post, o.Off, o.Hint)
		if err != nil {
			return fmt.Errorf("splice_restore %s: %w", o.Path, err)
		}
	}
	return w.WriteBytes(o.Path, next)
}
