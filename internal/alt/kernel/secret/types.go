package secret

import (
	"errors"
	"strings"

	"reassay/internal/alt/kernel/clock"
)

var (
	ErrNotFound     = errors.New("secret: not found")
	ErrForbidden    = errors.New("secret: forbidden")
	ErrInvalidInput = errors.New("secret: invalid input")
	ErrHostMismatch = errors.New("secret: host is not allowed")
)

type SecretRef struct {
	Name string `json:"name"`
	Key  string `json:"key"`
}

type SecretMeta struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	ProviderType string          `json:"provider_type"`
	Keys         []string        `json:"keys"`
	AllowedHosts []string        `json:"allowed_hosts"`
	UpdatedAt    clock.Timestamp `json:"updated_at"`
	Fingerprint  string          `json:"fingerprint"`
}

type storedSecret struct {
	Meta   SecretMeta        `json:"meta"`
	Values map[string]string `json:"values"`
}

type vaultFile struct {
	Version int            `json:"version"`
	Secrets []storedSecret `json:"secrets"`
}

func (r SecretRef) Validate() error {
	if !validName(r.Name) || !validKey(r.Key) {
		return ErrInvalidInput
	}
	return nil
}

func validName(value string) bool {
	return len(value) > 0 && len(value) <= 128 && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "/\\\x00\r\n")
}

func validKey(value string) bool {
	return len(value) > 0 && len(value) <= 128 && strings.TrimSpace(value) == value && !strings.ContainsAny(value, "/\\\x00\r\n")
}
