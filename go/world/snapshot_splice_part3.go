package world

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
