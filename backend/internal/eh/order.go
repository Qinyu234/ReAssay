// Package eh is the execution-history computation layer: snapshot
// reconstruction, diff, keyset-paginated history queries, fork, rollback-to,
// and the OCC validator.
//
// # Purity
//
// Everything here is a pure function over values. No filesystem, no database,
// no wall clock, no randomness: bytes are supplied through the TreeLoader and
// BlobReader interfaces, time comes from the caller, and ordering comes from
// the HLC the caller passes in. That is what makes the whole layer testable
// against in-memory fixtures and what makes replay exact
// (docs/execution_history.md §1).
//
// # tx_log is linear, the DAG is a projection
//
// research/storage_history.md item 11: tx_log stays a linear append-only tape,
// and the version graph is a read-time projection over tx_log +
// snapshots.parent_snap_id + workspace_copy_mounts. Nothing in this package
// writes graph columns, and Fork returns records to insert rather than
// inserting them.
package eh

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// Ordering and pagination constants. They are named because they are contract
// (api_contract.md §1 "Pagination convention"), not tuning.
const (
	// MaxPageSize is the hard page cap. The server MUST reject larger requests
	// rather than clamp them, so a caller never silently gets a truncated page
	// it believes is complete.
	MaxPageSize = 200

	// DefaultPageSize applies when the request omits a limit.
	DefaultPageSize = 100

	// cursorSeparator divides the payload from its checksum.
	cursorSeparator = "."

	// cursorChecksumBytes is how much of the digest guards the payload. Eight
	// bytes is far beyond accidental corruption while keeping cursors short;
	// a cursor is an opaque UI token, not a signature.
	cursorChecksumBytes = 8

	// cursorParts is the required number of separator-delimited fields.
	cursorParts = 2
)

// Errors returned by cursor decoding. They are typed because the gateway maps
// them to api_contract.md error codes and the UI distinguishes "your cursor is
// from another branch" from "your cursor is garbage".
var (
	// ErrBadCursor reports a cursor that is not a well-formed token.
	ErrBadCursor = errors.New("eh: malformed cursor")
	// ErrCursorChecksum reports a cursor whose payload was altered after it
	// was issued.
	ErrCursorChecksum = errors.New("eh: cursor checksum mismatch")
	// ErrPageSize reports a limit outside [1, MaxPageSize].
	ErrPageSize = errors.New("eh: page size out of range")
	// ErrBadTimeRange reports a half-open range whose bounds are inverted.
	ErrBadTimeRange = errors.New("eh: invalid time range")
)

// Hlc is the central 2-tuple commit clock (concurrency.md §1).
//
// It orders actual commits; SQL sequences order everything else. It is
// deliberately not the hlc package's type: eh consumes a value and never
// advances a clock, so importing the clock would only invite the layer to
// create time.
type Hlc struct {
	WallMs  int64
	Counter uint32
}

// Compare returns -1, 0 or +1 as h orders before, equal to, or after o.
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

// Before reports whether h orders strictly before o.
func (h Hlc) Before(o Hlc) bool { return h.Compare(o) < 0 }

// Key is the total sort key for history rows: (hlc_wall_ms, hlc_counter,
// tx_seq).
//
// tx_seq is part of the key even though tx_log declares
// UNIQUE(hlc_wall_ms, hlc_counter): the triple is what api_contract.md §1 pins
// for every history list, and including it means a fixture — or a future
// schema where the HLC uniqueness widens — still paginates without skips or
// duplicates. A two-element key would silently collapse rows that share an HLC.
type Key struct {
	Hlc   Hlc
	TxSeq int64
}

// Compare returns -1, 0 or +1 as k orders before, equal to, or after o.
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

// Before reports whether k orders strictly before o.
func (k Key) Before(o Key) bool { return k.Compare(o) < 0 }

// cursorPayload is the on-the-wire cursor shape. Field order here is the
// canonical order; encodeCursor verifies the round trip so the two cannot
// drift.
type cursorPayload struct {
	WallMs  int64  `json:"w"`
	Counter uint32 `json:"c"`
	TxSeq   int64  `json:"s"`
}

// EncodeCursor renders k as an opaque, tamper-evident token.
//
// The token is base64url(payload) "." base64url(checksum). The checksum is not
// a signature and is not meant to be one: it exists so a truncated or
// bit-flipped cursor is rejected with a typed error instead of being
// reinterpreted as a cursor for a different position — which would silently
// skip or duplicate history rows.
func EncodeCursor(k Key) string {
	body, err := json.Marshal(cursorPayload{WallMs: k.Hlc.WallMs, Counter: k.Hlc.Counter, TxSeq: k.TxSeq})
	if err != nil {
		// json.Marshal of three integers cannot fail; if it ever does, the
		// invariant that a cursor is total has been broken.
		panic("eh: encode cursor: " + err.Error())
	}
	return base64.RawURLEncoding.EncodeToString(body) +
		cursorSeparator +
		base64.RawURLEncoding.EncodeToString(cursorChecksum(body))
}

// DecodeCursor parses a token produced by EncodeCursor.
//
// Every failure mode is a typed error and none of them panic: the input is
// caller-supplied (a UI token, possibly stale or hand-edited), so this is a
// trust boundary.
func DecodeCursor(s string) (Key, error) {
	parts := strings.Split(s, cursorSeparator)
	if len(parts) != cursorParts {
		return Key{}, fmt.Errorf("%w: expected %d fields, got %d", ErrBadCursor, cursorParts, len(parts))
	}
	body, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Key{}, fmt.Errorf("%w: payload is not base64url: %v", ErrBadCursor, err)
	}
	sum, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Key{}, fmt.Errorf("%w: checksum is not base64url: %v", ErrBadCursor, err)
	}
	if len(sum) != cursorChecksumBytes {
		return Key{}, fmt.Errorf("%w: checksum length %d, want %d", ErrBadCursor, len(sum), cursorChecksumBytes)
	}
	if !equalBytes(sum, cursorChecksum(body)) {
		return Key{}, fmt.Errorf("%w: payload does not match its checksum", ErrCursorChecksum)
	}

	var p cursorPayload
	if err := json.Unmarshal(body, &p); err != nil {
		return Key{}, fmt.Errorf("%w: payload is not valid JSON: %v", ErrBadCursor, err)
	}
	// Re-encode and compare: this rejects alternate spellings (whitespace,
	// reordered or extra fields, 1e3 for 1000) so a tampered payload that
	// happens to checksum cannot introduce a second valid cursor encoding.
	canonical, err := json.Marshal(p)
	if err != nil {
		return Key{}, fmt.Errorf("%w: payload re-encode: %v", ErrBadCursor, err)
	}
	if !equalBytes(canonical, body) {
		return Key{}, fmt.Errorf("%w: payload is not canonical JSON", ErrBadCursor)
	}
	if p.WallMs < 0 {
		return Key{}, fmt.Errorf("%w: negative wall clock %d", ErrBadCursor, p.WallMs)
	}
	return Key{Hlc: Hlc{WallMs: p.WallMs, Counter: p.Counter}, TxSeq: p.TxSeq}, nil
}

// cursorChecksum returns the digest prefix guarding body.
func cursorChecksum(body []byte) []byte {
	sum := sha256.Sum256(body)
	return sum[:cursorChecksumBytes]
}

// equalBytes reports byte equality.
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

// NormalizePageSize resolves and validates a requested limit.
//
// Out-of-range values are an error rather than a clamp: api_contract.md says
// the server MUST reject larger pages, and silently shrinking a page makes a
// client's "did I get everything" logic wrong.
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
