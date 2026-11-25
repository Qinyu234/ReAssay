package world

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
)

var emptyDigest = func() string {
	sum := sha256.Sum256(nil)
	return hex.EncodeToString(sum[:])
}()

func (f StateFingerprint) Changed(before StateFingerprint) []string {
	seen := make(map[string]bool)
	for path, digest := range f.Paths {
		if before.Paths[path] != digest {
			seen[path] = true
		}
	}
	for path := range before.Paths {
		if _, ok := f.Paths[path]; !ok {
			seen[path] = true
		}
	}
	changed := make([]string, 0, len(seen))
	for path := range seen {
		changed = append(changed, path)
	}
	sort.Strings(changed)
	return changed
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
