package world

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

func _ra7e101d0bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func foldFingerprint(paths map[string]string) string {
	keys := make([]string, 0, len(paths))
	for path := range paths {
		keys = append(keys, path)
	}
	sort.Strings(keys)
	sum := sha256.New()
	for _, path := range keys {
		sum.Write([]byte(path))
		sum.Write([]byte{0})
		sum.Write([]byte(paths[path]))
		sum.Write([]byte{0})
	}
	return hex.EncodeToString(sum.Sum(nil))
}
