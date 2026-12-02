package cas

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"sort"
)

// Hash is a 32-byte SHA-256 digest and the only object identity type in the
// CAS layer.
//
// Both file_blobs.blob_sha256 and file_trees.tree_sha256 are 32-byte blobs in
// the schema. Research verdict storage_history.md item 1 finding 4 resolves the
// SHA-1/SHA-256 conflict by keeping SHA-256 as the CAS identity and treating
// Git object ids as a re-derived export artifact.
type Hash [32]byte

// ZeroHash is the all-zero digest. It never names an object; every constructor
// rejects it (fsck_tree does the same).
var ZeroHash Hash

// hashHexLen is the length of a canonical text digest.
const hashHexLen = 64

// CAS-layer sentinel errors.
var (
	// ErrNonCanonical reports data that is well-formed but is not THE one
	// canonical encoding of its logical value.
	ErrNonCanonical = errors.New("cas: non-canonical encoding")
	// ErrInvalidEntry reports an entry that cannot exist in a workspace tree.
	ErrInvalidEntry = errors.New("cas: invalid tree entry")
)

// HashOf returns the SHA-256 digest of b.
func HashOf(b []byte) Hash { return sha256.Sum256(b) }

// newHasher returns the digest constructor used for object ids. Indirected so
// the digest algorithm is named in exactly one place.
func newHasher() hash.Hash { return sha256.New() }

// String renders the lowercase hex form used on the wire and in entries_json.
func (h Hash) String() string { return hex.EncodeToString(h[:]) }

// IsZero reports whether h is the zero digest.
func (h Hash) IsZero() bool { return h == ZeroHash }

// ParseHash parses 64 lowercase hex characters.
//
// Uppercase is rejected: the canonical text form is lowercase, and accepting
// both would give one object two valid text encodings — the same hash-ambiguity
// that canonical tree bytes exist to prevent. The zero digest is rejected too,
// because ZeroHash never names an object (fsck_tree applies the same rule).
func ParseHash(s string) (Hash, error) {
	var h Hash
	if len(s) != hashHexLen {
		return h, canonicalErr("hash %q has length %d, want %d", s, len(s), hashHexLen)
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return h, canonicalErr("hash %q contains non-canonical character %q", s, c)
		}
	}
	if _, err := hex.Decode(h[:], []byte(s)); err != nil {
		return h, fmt.Errorf("%w: %v", ErrNonCanonical, err)
	}
	if h.IsZero() {
		return h, canonicalErr("hash %q is the zero digest, which names no object", s)
	}
	return h, nil
}

// sortSlice is sort.Slice under a name that says "ordering is part of the
// contract here", so call sites read as canonicalisation rather than as an
// incidental sort.
func sortSlice[T any](s []T, less func(a, b T) bool) {
	sort.Slice(s, func(i, j int) bool { return less(s[i], s[j]) })
}
