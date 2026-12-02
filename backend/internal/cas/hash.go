package cas

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"sort"
)

type Hash [32]byte

var ZeroHash Hash

const hashHexLen = 64

var (
	ErrNonCanonical = errors.New("cas: non-canonical encoding")

	ErrInvalidEntry = errors.New("cas: invalid tree entry")
)

func HashOf(b []byte) Hash { return sha256.Sum256(b) }

func newHasher() hash.Hash { return sha256.New() }

func (h Hash) String() string { return hex.EncodeToString(h[:]) }

func (h Hash) IsZero() bool { return h == ZeroHash }

func ParseHash(s string) (Hash, error) {
	var h Hash
	if len(s) != hashHexLen {
		return h, canonicalErr("hash %q has length %d, want %d", s, len(s), hashHexLen)
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return h, canonicalErr("hash %q contains non-canonical character %q", s, c)
		}
	}
	if _, err := hex.Decode(h[:], []byte(s)); err != nil {
		return h, fmt.Errorf("%w: %w", ErrNonCanonical, err)
	}
	if h.IsZero() {
		return h, canonicalErr("hash %q is the zero digest, which names no object", s)
	}
	return h, nil
}

func sortSlice[T any](s []T, less func(a, b T) bool) {
	sort.Slice(s, func(i, j int) bool { return less(s[i], s[j]) })
}
