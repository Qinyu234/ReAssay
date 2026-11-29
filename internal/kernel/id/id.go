package id

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

const randomBytes = 16

func New(prefix string) (string, error) {
	if !validPrefix(prefix) {
		return "", fmt.Errorf("id: invalid prefix %q", prefix)
	}

	var random [randomBytes]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("id: generate random value: %w", err)
	}
	return prefix + "_" + hex.EncodeToString(random[:]), nil
}

func IsValid(value, prefix string) bool {
	if !validPrefix(prefix) || len(value) != len(prefix)+1+2*randomBytes {
		return false
	}
	if value[:len(prefix)] != prefix || value[len(prefix)] != '_' {
		return false
	}
	for i := len(prefix) + 1; i < len(value); i++ {
		c := value[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

func validPrefix(prefix string) bool {
	if len(prefix) == 0 || len(prefix) > 16 {
		return false
	}
	if prefix[0] < 'a' || prefix[0] > 'z' {
		return false
	}
	for i := 1; i < len(prefix); i++ {
		c := prefix[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
