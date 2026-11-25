package world

import "fmt"

func (o Op) Inverse(w *World) (Op, error) {
	switch o.Kind {
	case KindRedirect, KindCp:
		path := o.Path
		if o.Kind == KindCp {
			path = o.Dst
		}
		return priorOrDelete(w, path)
	case KindRedirectAppend:
		prior, err := w.ReadBytes(o.Path)
		if err != nil {
			return Op{}, err
		}
		return Op{Kind: KindRedirect, Path: o.Path, Content: prior}, nil
	case KindSedSubst, KindSedInsert, KindSedDelete, KindSedRestore:
		return o.inverseLineEdit(w)
	case KindSplice, KindSpliceRestore:
		return o.inverseSpliceEdit(w)
	case KindRm, KindRmUndo:
		return o.inverseRemove(w)
	case KindUnlink:
		return priorOrDelete(w, o.Path)
	case KindMv:
		return Op{Kind: KindMv, Src: o.Dst, Dst: o.Src}, nil
	case KindMkdir:
		return Op{Kind: KindRmdir, Path: o.Path}, nil
	case KindRmdir:
		return Op{Kind: KindMkdir, Path: o.Path}, nil
	case KindExtEffect:
		return Op{Kind: KindExtEffectUndo, Path: o.Path, Note: o.Note}, nil
	case KindExtEffectUndo:
		return Op{Kind: KindExtEffect, Path: o.Path, Note: o.Note}, nil
	default:
		return Op{}, fmt.Errorf("unregistered command kind: %s", o.Kind)
	}
}
