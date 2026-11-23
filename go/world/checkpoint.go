package world

import (
	"crypto/sha256"
	"errors"
	"fmt"
)

var ErrUnrecoverablePair = errors.New("记录里有无法恢复的逆元对，拒绝写入")

func Checkpoint(pairs []Pair) error {
	for index, pair := range pairs {
		if err := checkpointPair(pair); err != nil {
			return fmt.Errorf("%w: 第 %d 对：%v", ErrUnrecoverablePair, index+1, err)
		}
	}
	return nil
}

func checkpointPair(pair Pair) error {
	forward, inverse := pair.Forward, pair.Inverse
	if forward.Kind == "" || inverse.Kind == "" {
		return fmt.Errorf("forward=%s inverse=%s：kind 不能为空", forward.Kind, inverse.Kind)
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
		if inverse.Kind != KindSedRestore {
			return unrecoverablePair(pair, forward.Path)
		}
		return checkpointSamePath(forward.Path, pair)
	case KindSplice:
		if inverse.Kind != KindSpliceRestore {
			return unrecoverablePair(pair, forward.Path)
		}
		return checkpointSamePath(forward.Path, pair)
	case KindSpliceRestore:
		if inverse.Kind != KindSplice {
			return unrecoverablePair(pair, forward.Path)
		}
		return checkpointSamePath(forward.Path, pair)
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
	case KindMv:
		if inverse.Kind != KindMv || forward.Src == "" || forward.Dst == "" || inverse.Src != forward.Dst || inverse.Dst != forward.Src {
			return unrecoverablePair(pair, forward.Src+" -> "+forward.Dst)
		}
		return nil
	case KindMkdir:
		if inverse.Kind != KindRmdir {
			return unrecoverablePair(pair, forward.Path)
		}
		return checkpointSamePath(forward.Path, pair)
	case KindRmdir:
		if inverse.Kind != KindMkdir {
			return unrecoverablePair(pair, forward.Path)
		}
		return checkpointSamePath(forward.Path, pair)
	default:
		return unrecoverablePair(pair, forward.Path)
	}
}

func checkpointRestore(path string, pair Pair) error {
	if pair.Inverse.Kind != KindRedirect && pair.Inverse.Kind != KindUnlink {
		return unrecoverablePair(pair, path)
	}
	return checkpointSamePath(path, pair)
}

func checkpointSamePath(path string, pair Pair) error {
	if pair.Inverse.Path != path {
		return unrecoverablePair(pair, path)
	}
	return nil
}

func unrecoverablePair(pair Pair, path string) error {
	return fmt.Errorf("forward=%s inverse=%s path=%s", pair.Forward.Kind, pair.Inverse.Kind, path)
}
