package world

import "fmt"

func (o Op) applyLineEdit(w *World) error {
	prior, err := w.ReadBytes(o.Path)
	if err != nil {
		return err
	}
	var next []byte
	switch o.Kind {
	case KindRedirectAppend:
		next = append(prior, o.Content...)
	case KindSedSubst:
		next, err = SpliceLines(prior, o.From, o.To, o.Content)
	case KindSedInsert:
		next, err = InsertLines(prior, o.After, o.Content)
	case KindSedDelete:
		doc, parseErr := ParseDoc(prior)
		if parseErr != nil {
			return parseErr
		}
		spliced, spliceErr := doc.Splice(o.From, o.To, nil)
		if spliceErr != nil {
			return spliceErr
		}
		next = spliced.Render()
	case KindSedRestore:
		next, err = RestoreBytes(prior, o.Pre, o.Post, o.Anchor, o.Hint)
	default:
		return fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
	if err != nil {
		return err
	}
	return w.WriteBytes(o.Path, next)
}
