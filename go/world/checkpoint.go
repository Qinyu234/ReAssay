package world

import (
	"errors"
	"fmt"
)

var ErrUnrecoverablePair = errors.New("record contains an unrecoverable inverse pair; refusing to write")

func Checkpoint(pairs []Pair) error {
	for index, pair := range pairs {
		if err := checkpointPair(pair); err != nil {
			return fmt.Errorf("%w: pair %d: %v", ErrUnrecoverablePair, index+1, err)
		}
	}
	return nil
}

func checkpointPair(pair Pair) error {
	forward, inverse := pair.Forward, pair.Inverse
	if forward.Kind == "" || inverse.Kind == "" {
		return fmt.Errorf("forward=%s inverse=%s: kind must not be empty", forward.Kind, inverse.Kind)
	}
	switch forward.Kind {
	case KindExtEffect, KindExtEffectUndo:
		return nil
	case KindRedirect:
		return checkpointRestore(forward.Path, pair)
	case KindRedirectAppend:
		if inverse.Kind != KindRedirect {
			return unrecoverablePair(pair, forward.Path)
		}
		return checkpointSamePath(forward.Path, pair)
	case KindCp:
		return checkpointRestore(forward.Dst, pair)
	case KindUnlink:
		if inverse.Kind != KindRedirect || inverse.Content == nil {
			return unrecoverablePair(pair, forward.Path)
		}
		return checkpointSamePath(forward.Path, pair)
	case KindSedSubst, KindSedInsert, KindSedDelete, KindSedRestore:
		return checkpointEdit(pair)
	case KindSplice, KindSpliceRestore:
		return checkpointSplice(pair)
	case KindRm, KindRmUndo:
		return checkpointRemove(pair)
	case KindMv:
		return checkpointMove(pair)
	case KindMkdir, KindRmdir:
		return checkpointDirectory(pair)
	default:
		return unrecoverablePair(pair, forward.Path)
	}
}
