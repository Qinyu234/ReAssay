package id

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
)

const randomBytes = 16

func New(prefix string) (string, error) {
	if !validPrefix(prefix) {
		return "", errors.New("id: invalid prefix")
	}
	var value [randomBytes]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", errors.New("id: random source unavailable")
	}
	return prefix + "_" + hex.EncodeToString(value[:]), nil
}

func IsValid(value, prefix string) bool {
	if !validPrefix(prefix) || len(value) != len(prefix)+1+randomBytes*2 {
		return false
	}
	if value[:len(prefix)] != prefix || value[len(prefix)] != '_' {
		return false
	}
	for index := len(prefix) + 1; index < len(value); index++ {
		character := value[index]
		if !(character >= '0' && character <= '9' || character >= 'a' && character <= 'f') {
			return false
		}
	}
	return true
}

func validPrefix(prefix string) bool {
	if len(prefix) == 0 || len(prefix) > 16 || prefix[0] < 'a' || prefix[0] > 'z' {
		return false
	}
	for index := 1; index < len(prefix); index++ {
		character := prefix[index]
		if !(character >= 'a' && character <= 'z' || character >= '0' && character <= '9') {
			return false
		}
	}
	return true
}
