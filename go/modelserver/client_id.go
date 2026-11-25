package modelserver

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

func randomBytes(size int) ([]byte, error) {
	raw := make([]byte, size)
	_, err := rand.Read(raw)
	return raw, err
}

func encodeID(raw []byte) string { return hex.EncodeToString(raw) }

func formatID(timestamp, seconds int64) string {
	return fmt.Sprintf("%016x%08x", timestamp, seconds)
}
