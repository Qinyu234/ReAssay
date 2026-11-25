package world

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"strings"
)

func digestOf(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func digestEqual(raw []byte, digest string) bool {
	return strings.EqualFold(digestOf(raw), digest)
}

func hasZstdMagic(data []byte) bool {
	return len(data) >= len(zstdMagic) && data[0] == zstdMagic[0] &&
		data[1] == zstdMagic[1] && data[2] == zstdMagic[2] && data[3] == zstdMagic[3]
}

func isDigest(text string) bool {
	if len(text) != 64 {
		return false
	}
	for _, ch := range text {
		if !strings.ContainsRune("0123456789abcdefABCDEF", ch) {
			return false
		}
	}
	return true
}

func (s *objectStore) blobPath(digest string) string {
	return filepath.Join(s.root, "blobs", digest[:2], digest[2:])
}
