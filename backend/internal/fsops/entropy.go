package fsops

import (
	"crypto/rand"
	"encoding/hex"
)

type Entropy interface {
	Read(b []byte) error
}

type cryptoEntropy struct{}

func (cryptoEntropy) Read(b []byte) error {
	_, err := rand.Read(b)
	return err
}

type tempNamer struct {
	entropy Entropy
}

func (t *tempNamer) suffix(seq uint64) string {
	var b [tempNonceBytes]byte
	if t.entropy != nil {

		if err := t.entropy.Read(b[:]); err != nil {
			return counterSuffix(seq)
		}
	}
	return hex.EncodeToString(b[:]) + "-" + counterSuffix(seq)
}

func counterSuffix(seq uint64) string {
	b := [8]byte{
		byte(seq >> 56), byte(seq >> 48), byte(seq >> 40), byte(seq >> 32),
		byte(seq >> 24), byte(seq >> 16), byte(seq >> 8), byte(seq),
	}
	return hex.EncodeToString(b[:])
}
