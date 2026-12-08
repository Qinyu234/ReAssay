package gateway

import (
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"io"
)

const AdminTokenBytes = 32

const adminTokenHexLen = AdminTokenBytes * 2

type AdminToken struct {
	hex string
}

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

func NewAdminTokenFromBytes(raw []byte) (AdminToken, error) {
	if len(raw) != AdminTokenBytes {
		return AdminToken{}, fmt.Errorf("admin token: want %d bytes, got %d", AdminTokenBytes, len(raw))
	}
	return AdminToken{hex: hex.EncodeToString(raw)}, nil
}

func MintForTest(fill byte) AdminToken {
	buf := make([]byte, AdminTokenBytes)
	for i := range buf {
		buf[i] = fill
	}
	return AdminToken{hex: hex.EncodeToString(buf)}
}

func (t AdminToken) String() string { return t.hex }

func (t AdminToken) IsZero() bool { return t.hex == "" }

func (t AdminToken) Valid() bool { return len(t.hex) == adminTokenHexLen && !t.IsZero() }

func (t AdminToken) Equal(candidate string) bool {
	if !t.Valid() || len(candidate) != adminTokenHexLen {
		return false
	}
	// SAFETY: constant-time compare guards the only credential on the human plane.
	return subtle.ConstantTimeCompare([]byte(t.hex), []byte(candidate)) == 1
}

func (t AdminToken) GoString() string { return "gateway.AdminToken(redacted)" }
