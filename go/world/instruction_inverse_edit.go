package world

func (o Op) inverseLineEdit(w *World) (Op, error) {
	switch o.Kind {
	case KindSedSubst:
		return restoreAfterEdit(w, o.Path, o.From, o.To, o.Content)
	case KindSedInsert:
		return restoreAfterInsert(w, o.Path, o.After, o.Content)
	case KindSedDelete:
		return restoreAfterDelete(w, o.Path, o.From, o.To)
	case KindSedRestore:
		return restoreOfRestore(w, o)
	default:
		return Op{}, nil
	}
}

func (o Op) inverseSpliceEdit(w *World) (Op, error) {
	prior, err := w.ReadBytes(o.Path)
	if err != nil {
		return Op{}, err
	}
	if o.Kind == KindSplice {
		return o.inverseSplice(prior)
	}
	return o.inverseSpliceRestore(prior)
}
