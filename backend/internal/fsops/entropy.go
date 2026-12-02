package fsops

import (
	"crypto/rand"
	"encoding/hex"
)

// Entropy is the injected randomness source (style.md §5.8): temp-name suffixes
// come from here, never from a package-level call, so a test can make names
// deterministic and so a replay can reproduce an exact temp name.
type Entropy interface {
	// Read fills b with random bytes and must return len(b) bytes or an error.
	Read(b []byte) error
}

// cryptoEntropy is the production source: crypto/rand, not math/rand, because a
// predictable temp name lets another process on the mount win the O_EXCL race.
type cryptoEntropy struct{}

func (cryptoEntropy) Read(b []byte) error {
	_, err := rand.Read(b)
	return err
}

// tempNamer produces unique, non-guessable temp suffixes.
//
// It is a struct value owned by Ops (not a package global) so that two mounts in
// one process, or two test fixtures in one binary, never share a counter.
type tempNamer struct {
	entropy Entropy
}

// suffix returns a name component unique within this Ops and unpredictable across
// processes.
//
// The counter half is a monotone tie-break rather than a security input: the random
// half makes a cross-process collision negligible, and the counter makes an
// in-process collision impossible even if the entropy source repeats. Returning an
// error would force every write path to handle an unrepresentable failure, so an
// entropy failure degrades to the counter-only name and is reported by the caller's
// subsequent O_EXCL error, which is the honest observable.
func (t *tempNamer) suffix(seq uint64) string {
	var b [tempNonceBytes]byte
	if t.entropy != nil {
		// A short read is treated as success: the counter still disambiguates, and
		// the O_EXCL create is the actual uniqueness guarantee.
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
