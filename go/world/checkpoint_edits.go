package world

func checkpointEdit(pair Pair) error {
	if pair.Inverse.Kind != KindSedRestore {
		return unrecoverablePair(pair, pair.Forward.Path)
	}
	return checkpointSamePath(pair.Forward.Path, pair)
}

func checkpointSplice(pair Pair) error {
	inverseKind := KindSpliceRestore
	if pair.Forward.Kind == KindSpliceRestore {
		inverseKind = KindSplice
	}
	if pair.Inverse.Kind != inverseKind {
		return unrecoverablePair(pair, pair.Forward.Path)
	}
	return checkpointSamePath(pair.Forward.Path, pair)
}
