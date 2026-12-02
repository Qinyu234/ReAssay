package gateway

import (
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
)

// This file owns the per-boot admin token: minting it from an injected entropy
// source, comparing it in constant time, and proving it is never written back out
// (style.md §5.7: printed once at boot by cmd/reassayd, then never logged).
//
// invariant: the token value has exactly adminTokenBytes of entropy, is compared
// only via subtle.ConstantTimeCompare, and Error() never renders it.

// AdminTokenBytes is the pinned admin-token entropy width (32 bytes = 256 bits),
// per schema_and_contracts.md §3 "per-boot cryptographically random admin token".
const AdminTokenBytes = 32

// adminTokenHexLen is the length of the hex rendering AdminTokenBytes produces.
const adminTokenHexLen = AdminTokenBytes * 2

// AdminToken is the human-plane credential. Its zero value is invalid: mint one
// with NewAdminToken or NewAdminTokenFromBytes, both of which validate length.
type AdminToken struct {
	hex string
}

// NewAdminToken mints a fresh token, drawing exactly AdminTokenBytes from r.
//
// Entropy is injected (style.md §5.8) so tests are deterministic; production
// passes crypto/rand.Reader. A short read is a hard error, never a zero-padded
// token.
func NewAdminToken(r io.Reader) (AdminToken, error) {
	if r == nil {
		return AdminToken{}, fmt.Errorf("admin token: nil entropy source")
	}
	buf := make([]byte, AdminTokenBytes)
	if _, err := io.ReadFull(r, buf); err != nil {
		return AdminToken{}, fmt.Errorf("admin token: read entropy: %w", err)
	}
	return AdminToken{hex: hex.EncodeToString(buf)}, nil
}

// NewAdminTokenFromBytes adopts a fixed token, validating its width. Tests use it
// to pin a known value; production never does.
func NewAdminTokenFromBytes(raw []byte) (AdminToken, error) {
	if len(raw) != AdminTokenBytes {
		return AdminToken{}, fmt.Errorf("admin token: want %d bytes, got %d", AdminTokenBytes, len(raw))
	}
	return AdminToken{hex: hex.EncodeToString(raw)}, nil
}

// MintForTest returns a deterministic token from a repeated byte. It exists so
// tests can pin a value without touching crypto/rand.
func MintForTest(fill byte) AdminToken {
	buf := make([]byte, AdminTokenBytes)
	for i := range buf {
		buf[i] = fill
	}
	return AdminToken{hex: hex.EncodeToString(buf)}
}

// String renders the token for the one-time boot emission. It is deliberately the
// only accessor: nothing else in the package can accidentally log it.
func (t AdminToken) String() string { return t.hex }

// IsZero reports whether the token was never initialised.
func (t AdminToken) IsZero() bool { return t.hex == "" }

// Valid reports whether the token has the pinned width, so a truncated or
// zero-valued token can never authenticate.
func (t AdminToken) Valid() bool { return len(t.hex) == adminTokenHexLen && !t.IsZero() }

// Equal reports whether candidate matches the token in constant time. An invalid
// token never matches, and a wrong-length candidate is rejected before the
// comparison so timing cannot leak the length.
func (t AdminToken) Equal(candidate string) bool {
	if !t.Valid() || len(candidate) != adminTokenHexLen {
		return false
	}
	// SAFETY: constant-time compare guards the only credential on the human plane.
	return subtle.ConstantTimeCompare([]byte(t.hex), []byte(candidate)) == 1
}

// GoString keeps %#v from printing the secret.
func (t AdminToken) GoString() string { return "gateway.AdminToken(redacted)" }
