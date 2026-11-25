package world

import (
	"errors"
	"fmt"
)

func (o Op) inverseSplice(prior []byte) (Op, error) {
	size := uint64(len(prior))
	if o.Off > size || o.Drop > size-o.Off {
		return Op{}, fmt.Errorf("slice [%d,%d) out of bounds: the pre-image is only %d bytes", o.Off, o.Off+o.Drop, size)
	}
	removed := append([]byte(nil), prior[o.Off:o.Off+o.Drop]...)
	if len(o.Content) == 0 {
		return Op{}, errors.New("insert segment is empty; cannot locate the inverse by content; the caller must include the neighbouring bytes in the slice")
	}
	return Op{
		Kind: KindSpliceRestore,
		Path: o.Path,
		Pre:  removed,
		Post: append([]byte(nil), o.Content...),
		Off:  o.Off,
		Hint: o.Off,
	}, nil
}

func (o Op) inverseSpliceRestore(prior []byte) (Op, error) {
	at, err := locateSplice(prior, o.Post, o.Off, o.Hint)
	if err != nil {
		return Op{}, err
	}
	return Op{
		Kind:    KindSplice,
		Path:    o.Path,
		Off:     uint64(at),
		Drop:    uint64(len(o.Post)),
		Content: append([]byte(nil), o.Pre...),
	}, nil
}
