package persona

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash"
)

func digestResolved(resolved Resolved) string {
	hasher := sha256.New()
	writeString(hasher, "reassay.persona.v1")
	writeString(hasher, resolved.PersonaID)
	writeInt64(hasher, resolved.PersonaRevision)
	writeString(hasher, resolved.Prompt)
	writeInt64(hasher, int64(len(resolved.Skills)))
	for _, skill := range resolved.Skills {
		writeString(hasher, skill.ID)
		writeInt64(hasher, skill.Revision)
		writeString(hasher, skill.Instructions)
		writeInt64(hasher, int64(len(skill.Tools)))
		for _, tool := range skill.Tools {
			writeString(hasher, tool)
		}
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func writeString(hasher hash.Hash, value string) {
	writeInt64(hasher, int64(len(value)))
	hasher.Write([]byte(value))
}

func writeInt64(hasher hash.Hash, value int64) {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], uint64(value))
	hasher.Write(raw[:])
}
