package securepath

import (
	"errors"
	"fmt"
)

// ErrKind classifies why a path was refused. Callers map kinds onto the error
// taxonomy in docs/api_contract.md; the kind is stable, the message is not.
type ErrKind uint8

const (
	// KindEmpty is an empty component (e.g. "a//b" or "").
	KindEmpty ErrKind = iota + 1
	// KindSeparator is a path separator inside a single component.
	KindSeparator
	// KindAbsolute is a leading separator, a Windows drive, or a UNC prefix.
	KindAbsolute
	// KindDot is "." or "..".
	KindDot
	// KindColon is an Alternate Data Stream (or drive) colon.
	KindColon
	// KindTrailingDotSpace is a trailing '.' or ' '.
	KindTrailingDotSpace
	// KindReservedName is a Windows reserved device name, including the
	// "CON.txt"-style base-name rule.
	KindReservedName
	// KindShortName is an 8.3 short-name alias shape (VERYLO~1.TXT).
	KindShortName
	// KindBlockedName is a deny-listed element such as .git or .env.
	KindBlockedName
	// KindInvalidRune is a control character or an unassigned/surrogate rune.
	KindInvalidRune
	// KindTooLong exceeds the per-component or whole-path length limit.
	KindTooLong
	// KindCaseCollision is a sibling that differs only by case.
	KindCaseCollision
	// KindDuplicateName is the same name appearing twice in one listing.
	KindDuplicateName
)

// kindNames is indexed by ErrKind itself (not by ErrKind-1). It is a table rather
// than a switch so the mapping cannot silently drift from the constant block
// above: TestErrorKindString walks every kind and fails on a duplicate or a
// blank. Index 0 is unused because ErrKind starts at 1.
var kindNames = [...]string{
	KindEmpty:            "empty",
	KindSeparator:        "separator",
	KindAbsolute:         "absolute",
	KindDot:              "dot",
	KindColon:            "colon",
	KindTrailingDotSpace: "trailing_dot_space",
	KindReservedName:     "reserved_name",
	KindShortName:        "short_name",
	KindBlockedName:      "blocked_name",
	KindInvalidRune:      "invalid_rune",
	KindTooLong:          "too_long",
	KindCaseCollision:    "case_collision",
	KindDuplicateName:    "duplicate_name",
}

// unknownKindName renders any out-of-range value.
const unknownKindName = "unknown"

// String renders the kind for logs and error messages.
func (k ErrKind) String() string {
	if int(k) >= len(kindNames) || k < 1 {
		return unknownKindName
	}
	return kindNames[k]
}

// Error is the error type returned by every validator in this package.
type Error struct {
	Kind   ErrKind
	Path   string // the offending component or full relative path
	Detail string // human-readable specifics (offending rune, colliding name, ...)
}

// Error implements error.
func (e *Error) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("securepath: %s rejected: %q", e.Kind, e.Path)
	}
	return fmt.Sprintf("securepath: %s rejected: %q (%s)", e.Kind, e.Path, e.Detail)
}

// newError builds an *Error.
func newError(kind ErrKind, path, detail string) *Error {
	return &Error{Kind: kind, Path: path, Detail: detail}
}

// asError reports whether err is an *Error and, if so, returns it.
//
// This is the non-allocating way to inspect a verdict, which the fuzz targets
// rely on to assert that a refusal is always well-formed.
func asError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// IsKind reports whether err is a validation *Error of the given kind.
func IsKind(err error, kind ErrKind) bool {
	if e, ok := asError(err); ok {
		return e.Kind == kind
	}
	return false
}
