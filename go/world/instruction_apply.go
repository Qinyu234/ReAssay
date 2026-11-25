package world

import "fmt"

func (o Op) Apply(w *World) error {
	switch o.Kind {
	case KindRedirect:
		return w.WriteBytes(o.Path, o.Content)
	case KindRedirectAppend, KindSedSubst, KindSedInsert, KindSedDelete, KindSedRestore:
		return o.applyLineEdit(w)
	case KindSplice, KindSpliceRestore:
		return o.applySplice(w)
	case KindRm:
		return w.Hide(o.Path)
	case KindUnlink:
		return w.Remove(o.Path)
	case KindRmUndo:
		return o.applyRmUndo(w)
	case KindCp:
		bytes, err := w.ReadBytes(o.Src)
		if err != nil {
			return err
		}
		return w.WriteBytes(o.Dst, bytes)
	case KindMv:
		return w.Rename(o.Src, o.Dst)
	case KindMkdir:
		return w.CreateDir(o.Path)
	case KindRmdir:
		return w.RemoveDir(o.Path)
	case KindExtEffect:
		return nil
	case KindExtEffectUndo:
		effect, err := ParseEffect(o)
		if err != nil {
			return fmt.Errorf("ext.effect_undo has no readable Note; refusing to guess a compensation: %w", err)
		}
		return irreversibleError(effect)
	default:
		return fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
}
