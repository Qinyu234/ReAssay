package world

func minimalSplice(prior, content []byte) (off, drop uint64, insert []byte, ok bool) {
	prefix := 0
	for prefix < len(prior) && prefix < len(content) && prior[prefix] == content[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(prior)-prefix && suffix < len(content)-prefix &&
		prior[len(prior)-1-suffix] == content[len(content)-1-suffix] {
		suffix++
	}
	drop = uint64(len(prior) - prefix - suffix)
	insert = content[prefix : len(content)-suffix]
	if len(insert) > 0 {
		return uint64(prefix), drop, insert, true
	}
	if prefix > 0 {
		return uint64(prefix - 1), drop + 1, prior[prefix-1 : prefix], true
	}
	if len(prior) > int(drop) {
		return 0, drop + 1, content[:1], true
	}
	return 0, 0, nil, false
}

func SpliceOp(path string, prior, content []byte) (Op, bool) {
	off, drop, insert, ok := minimalSplice(prior, content)
	if !ok {
		return Op{}, false
	}
	return Op{Kind: KindSplice, Path: path, Off: off, Drop: drop, Content: insert}, true
}

func applyOpPair(w *World, op Op) (Pair, error) {
	inverse, err := op.Inverse(w)
	if err != nil {
		return Pair{}, err
	}
	if err := op.Apply(w); err != nil {
		return Pair{}, err
	}
	return Pair{Forward: op, Inverse: inverse}, nil
}
