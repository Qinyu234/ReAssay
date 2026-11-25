package world

import "crypto/sha256"

func checkpointRemove(pair Pair) error {
	forward, inverse := pair.Forward, pair.Inverse
	switch forward.Kind {
	case KindRm:
		if inverse.Kind != KindRmUndo || inverse.Path != forward.Path || len(inverse.Pre) != sha256.Size {
			return unrecoverablePair(pair, forward.Path)
		}
		return nil
	case KindRmUndo:
		if inverse.Kind != KindRm || inverse.Path != forward.Path {
			return unrecoverablePair(pair, forward.Path)
		}
		return nil
	default:
		return unrecoverablePair(pair, forward.Path)
	}
}
