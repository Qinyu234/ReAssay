package perm

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
	"sort"
)

func (c Capability) Digest() string {
	w := sha256.New()
	writeDigestString(w, "reassay/perm/capability/v1")
	writeDigestString(w, "scope.workspace")
	writeDigestString(w, c.scope.WorkspaceID)
	writeDigestString(w, "scope.path")
	writeDigestString(w, c.scope.PathPrefix)
	writeDigestString(w, "scope.session")
	writeDigestString(w, c.scope.SessionID)
	writeDigestString(w, "scope.configuration")
	writeDigestString(w, c.scope.ConfigurationID)
	kinds := cloneKinds(c.kinds)
	sort.Slice(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })
	writeDigestString(w, "kinds")
	writeDigestInt(w, int64(len(kinds)))
	for _, kind := range kinds {
		writeDigestString(w, string(kind))
	}
	writeDigestString(w, "delegate")
	if c.delegate {
		writeDigestInt(w, 1)
	} else {
		writeDigestInt(w, 0)
	}
	writeDigestString(w, "auth.net")
	if c.opts.Net {
		writeDigestInt(w, 1)
	} else {
		writeDigestInt(w, 0)
	}
	writeDigestString(w, "auth.max_bytes")
	writeDigestInt(w, c.opts.MaxBytes)
	writeDigestString(w, "auth.max_atoms")
	writeDigestInt(w, int64(c.opts.MaxAtoms))
	for _, group := range []struct {
		label  string
		values []string
	}{
		{"auth.read", c.opts.Read}, {"auth.write", c.opts.Write}, {"auth.exec", c.opts.Exec},
	} {
		values := append([]string(nil), group.values...)
		sort.Strings(values)
		writeDigestString(w, group.label)
		writeDigestInt(w, int64(len(values)))
		for _, value := range values {
			writeDigestString(w, value)
		}
	}
	return hex.EncodeToString(w.Sum(nil))
}

func writeDigestString(w hash.Hash, value string) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	w.Write(size[:])
	w.Write([]byte(value))
}

func writeDigestInt(w hash.Hash, value int64) {
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(value))
	w.Write(buf[:])
}
