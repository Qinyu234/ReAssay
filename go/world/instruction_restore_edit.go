package world

func restoreAfterEdit(w *World, path string, from, to uint64, content []byte) (Op, error) {
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	doc, err := ParseDoc(prior)
	if err != nil {
		return Op{}, err
	}
	old, err := doc.Range(from, to)
	if err != nil {
		return Op{}, err
	}
	oldLines, err := TextLines(old)
	if err != nil {
		return Op{}, err
	}
	newLines, err := TextLines(content)
	if err != nil {
		return Op{}, err
	}
	return Op{
		Kind: KindSedRestore,
		Path: path,
		Pre:  EncodeBlock(oldLines),
		Post: EncodeBlock(newLines),
		Hint: from,
	}, nil
}

func restoreAfterInsert(w *World, path string, after uint64, content []byte) (Op, error) {
	prior, err := w.ReadBytes(path)
	if err != nil {
		return Op{}, err
	}
	if _, err := ParseDoc(prior); err != nil {
		return Op{}, err
	}
	lines, err := TextLines(content)
	if err != nil {
		return Op{}, err
	}
	return Op{
		Kind: KindSedRestore,
		Path: path,
		Post: EncodeBlock(lines),
		Hint: after + 1,
	}, nil
}
