package world

func checkpointMove(pair Pair) error {
	forward, inverse := pair.Forward, pair.Inverse
	if inverse.Kind != KindMv || forward.Src == "" || forward.Dst == "" || inverse.Src != forward.Dst || inverse.Dst != forward.Src {
		return unrecoverablePair(pair, forward.Src+" -> "+forward.Dst)
	}
	return nil
}

func checkpointDirectory(pair Pair) error {
	inverseKind := KindRmdir
	if pair.Forward.Kind == KindRmdir {
		inverseKind = KindMkdir
	}
	if pair.Inverse.Kind != inverseKind {
		return unrecoverablePair(pair, pair.Forward.Path)
	}
	return checkpointSamePath(pair.Forward.Path, pair)
}
