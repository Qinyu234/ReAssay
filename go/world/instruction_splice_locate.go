package world

import (
	"bytes"
	"errors"
	"fmt"
)

func locateSplice(prior, post []byte, off, hint uint64) (int, error) {
	if len(post) == 0 {
		return 0, errors.New("this restore has no locatable bytes")
	}
	if off <= uint64(len(prior)) && len(post) <= len(prior)-int(off) &&
		bytes.Equal(prior[int(off):int(off)+len(post)], post) {
		return int(off), nil
	}
	var starts []int
	for start := 0; start+len(post) <= len(prior); start++ {
		if bytes.Equal(prior[start:start+len(post)], post) {
			starts = append(starts, start)
		}
	}
	switch len(starts) {
	case 0:
		return 0, errors.New("these bytes are no longer in the file")
	case 1:
		return starts[0], nil
	default:
		for _, at := range starts {
			if uint64(at) == hint {
				return at, nil
			}
		}
		for _, at := range starts {
			if uint64(at) == off {
				return at, nil
			}
		}
		return 0, fmt.Errorf("these bytes occur %d times in the file and hint=%d does not match; refusing to guess", len(starts), hint)
	}
}
