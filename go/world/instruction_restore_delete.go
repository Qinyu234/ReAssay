package world

func restoreAfterDelete(w *World, path string, from, to uint64) (Op, error) {
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	doc, err := ParseDoc(prior)
	if err != nil {
		return Op{}, err
	}
	removed, err := doc.Range(from, to)
	if err != nil {
		return Op{}, err
	}
	lines, err := TextLines(removed)
	if err != nil {
		return Op{}, err
	}
	if from <= 1 {
		return Op{Kind: KindSedRestore, Path: path, Pre: EncodeBlock(lines), Hint: from}, nil
	}
	return Op{
		Kind:   KindSedRestore,
		Path:   path,
		Pre:    EncodeBlock(lines),
		Anchor: EncodeAnchor(doc.Lines[from-2], true),
		Hint:   from,
	}, nil
}
