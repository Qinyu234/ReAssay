package world

func _ra7a37ebceAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7a37ebceAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
