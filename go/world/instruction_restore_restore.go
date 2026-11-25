package world

func restoreOfRestore(w *World, o Op) (Op, error) {
	prior, err := w.ReadBytes(o.Path)
	if err != nil {
		return Op{}, err
	}
	doc, err := ParseDoc(prior)
	if err != nil {
		return Op{}, err
	}
	at, err := locateBlock(doc, o.Post, o.Anchor, o.Hint)
	if err != nil {
		return Op{}, err
	}
	hint := uint64(at) + 1
	switch {
	case len(o.Post) == 0:
		return Op{Kind: KindSedRestore, Path: o.Path, Post: o.Pre, Hint: hint}, nil
	case len(o.Pre) == 0:
		op := Op{Kind: KindSedRestore, Path: o.Path, Pre: o.Post, Hint: hint}
		if at > 0 {
			op.Anchor = EncodeAnchor(doc.Lines[at-1], true)
		}
		return op, nil
	default:
		return Op{Kind: KindSedRestore, Path: o.Path, Pre: o.Post, Post: o.Pre, Hint: hint}, nil
	}
}
