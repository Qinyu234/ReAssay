package history

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	MaxPageSize = 200

	DefaultPageSize = 100

	cursorSeparator = "."

	cursorChecksumBytes = 8

	cursorParts = 2
)

var (
	ErrBadCursor = errors.New("history: malformed cursor")

	ErrCursorChecksum = errors.New("history: cursor checksum mismatch")

	ErrPageSize = errors.New("history: page size out of range")

	ErrBadTimeRange = errors.New("history: invalid time range")
)

type Hlc struct {
	WallMs  int64
	Counter uint32
}

func (h Hlc) Compare(o Hlc) int {
	switch {
	case h.WallMs < o.WallMs:
		return -1
	case h.WallMs > o.WallMs:
		return 1
	case h.Counter < o.Counter:
		return -1
	case h.Counter > o.Counter:
		return 1
	}
	return 0
}

func (h Hlc) Before(o Hlc) bool { return h.Compare(o) < 0 }

type Key struct {
	Hlc   Hlc
	TxSeq int64
}

func (k Key) Compare(o Key) int {
	if c := k.Hlc.Compare(o.Hlc); c != 0 {
		return c
	}
	switch {
	case k.TxSeq < o.TxSeq:
		return -1
	case k.TxSeq > o.TxSeq:
		return 1
	}
	return 0
}

func (k Key) Before(o Key) bool { return k.Compare(o) < 0 }

type cursorPayload struct {
	WallMs  int64  `json:"w"`
	Counter uint32 `json:"c"`
	TxSeq   int64  `json:"s"`
}

func EncodeCursor(k Key) string {
	body, err := json.Marshal(cursorPayload{WallMs: k.Hlc.WallMs, Counter: k.Hlc.Counter, TxSeq: k.TxSeq})
	if err != nil {

		panic("history: encode cursor: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(body) +
		cursorSeparator +
		base64.RawURLEncoding.EncodeToString(cursorChecksum(body))
}

func DecodeCursor(s string) (Key, error) {
	parts := strings.Split(s, cursorSeparator)
	if len(parts) != cursorParts {
		return Key{}, fmt.Errorf("%w: expected %d fields, got %d", ErrBadCursor, cursorParts, len(parts))
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Key{}, fmt.Errorf("%w: payload is not base64url: %w", ErrBadCursor, err)
	}
	sum, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Key{}, fmt.Errorf("%w: checksum is not base64url: %w", ErrBadCursor, err)
	}
	if len(sum) != cursorChecksumBytes {
		return Key{}, fmt.Errorf("%w: checksum length %d, want %d", ErrBadCursor, len(sum), cursorChecksumBytes)
	}
	if !equalBytes(sum, cursorChecksum(body)) {
		return Key{}, fmt.Errorf("%w: payload does not match its checksum", ErrCursorChecksum)
	}

	var p cursorPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Key{}, fmt.Errorf("%w: payload is not valid JSON: %w", ErrBadCursor, err)
	}

	canonical, err := json.Marshal(p)
	if err != nil {
		return Key{}, fmt.Errorf("%w: payload re-encode: %w", ErrBadCursor, err)
	}
	if !equalBytes(canonical, body) {
		return Key{}, fmt.Errorf("%w: payload is not canonical JSON", ErrBadCursor)
	}
	if base64.RawURLEncoding.EncodeToString(body) != parts[0] {
		return Key{}, fmt.Errorf("%w: payload base64 is not canonical", ErrBadCursor)
	}
	if base64.RawURLEncoding.EncodeToString(sum) != parts[1] {
		return Key{}, fmt.Errorf("%w: checksum base64 is not canonical", ErrBadCursor)
	}
	if p.WallMs < 0 {
		return Key{}, fmt.Errorf("%w: negative wall clock %d", ErrBadCursor, p.WallMs)
	}
	return Key{Hlc: Hlc{WallMs: p.WallMs, Counter: p.Counter}, TxSeq: p.TxSeq}, nil
}

func cursorChecksum(body []byte) []byte {
	sum := sha256.Sum256(body)
	return sum[:cursorChecksumBytes]
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func NormalizePageSize(limit int) (int, error) {
	switch {
	case limit < 0:
		return 0, fmt.Errorf("%w: %d", ErrPageSize, limit)
	case limit == 0:
		return DefaultPageSize, nil
	case limit > MaxPageSize:
		return 0, fmt.Errorf("%w: %d exceeds %d", ErrPageSize, limit, MaxPageSize)
	}
	return limit, nil
}
