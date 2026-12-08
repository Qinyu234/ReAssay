package securepath

import (
	"errors"
	"fmt"
)

type ErrKind uint8

const (
	KindEmpty ErrKind = iota + 1

	KindSeparator

	KindAbsolute

	KindDot

	KindColon

	KindTrailingDotSpace

	KindReservedName

	KindShortName

	KindBlockedName

	KindInvalidRune

	KindTooLong

	KindCaseCollision

	KindDuplicateName
)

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

const unknownKindName = "unknown"

func (k ErrKind) String() string {
	if int(k) >= len(kindNames) || k < 1 {
		return unknownKindName
	}
	return kindNames[k]
}

type Error struct {
	Kind   ErrKind
	Path   string
	Detail string
}

func (e *Error) Error() string {
	if e.Detail == "" {
		return fmt.Sprintf("securepath: %s rejected: %q", e.Kind, e.Path)
	}
	return fmt.Sprintf("securepath: %s rejected: %q (%s)", e.Kind, e.Path, e.Detail)
}

func newError(kind ErrKind, path, detail string) *Error {
	return &Error{Kind: kind, Path: path, Detail: detail}
}

func asError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

func IsKind(err error, kind ErrKind) bool {
	if e, ok := asError(err); ok {
		return e.Kind == kind
	}
	return false
}
