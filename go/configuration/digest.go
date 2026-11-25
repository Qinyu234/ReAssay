package configuration

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
)

func Digest(content Revision) (string, error) {
	normalizeRevision(&content)
	var b bytes.Buffer
	writeDigestString(&b, "reassay.configuration.digest")
	writeDigestInt64(&b, digestVersion)
	writeDigestString(&b, content.Provider)
	writeDigestString(&b, content.Model)
	writeDigestString(&b, content.Persona)
	writeDigestInt64(&b, int64(len(content.Instructions)))
	for _, instruction := range content.Instructions {
		writeDigestString(&b, instruction)
	}
	writeDigestInt64(&b, int64(len(content.Components)))
	for _, component := range content.Components {
		writeDigestString(&b, component.Kind)
		writeDigestString(&b, component.ID)
		writeDigestString(&b, component.Version)
	}
	writeDigestInt64(&b, content.Budget.ContextTokens)
	writeDigestInt64(&b, content.Budget.MaxSteps)
	writeDigestInt64(&b, content.Budget.Concurrency)
	writeDigestFloat64(&b, content.Params.Temperature)
	writeDigestInt64(&b, content.Params.MaxOutput)
	writeDigestString(&b, content.Params.Thinking)
	sum := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(sum[:]), nil
}

func writeDigestBytes(b *bytes.Buffer, value []byte) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(value)))
	b.Write(size[:])
	b.Write(value)
}

func writeDigestString(b *bytes.Buffer, value string) {
	writeDigestBytes(b, []byte(value))
}

func writeDigestInt64(b *bytes.Buffer, value int64) {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], uint64(value))
	b.Write(raw[:])
}

func writeDigestFloat64(b *bytes.Buffer, value float64) {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], math.Float64bits(value))
	b.Write(raw[:])
}
