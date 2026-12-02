package fsops

import (
	"errors"
	"fmt"
)

// Code is the machine-readable discriminant the gateway copies into data.err
// (api_contract.md §3). Codes are mapped to wire values ONLY at the gateway
// boundary (style.md §5.1); inside this package an *Error carries its Code and
// callers compare with IsCode.
type Code string

const (
	// Codes pinned by api_contract.md §1.5.
	CodePathRejected      Code = "ErrPathRejected"
	CodeUnauthorizedScope Code = "ErrUnauthorizedScope"
	CodeStaleBaseSnap     Code = "ErrStaleBaseSnap"

	// Codes this layer owns. Each is reachable and unit-tested.
	CodeNotFound         Code = "ErrPathNotFound"
	CodeExists           Code = "ErrPathExists"
	CodeIsDir            Code = "ErrIsADirectory"
	CodeNotDir           Code = "ErrNotADirectory"
	CodeNotEmpty         Code = "ErrDirectoryNotEmpty"
	CodeWindowTooLarge   Code = "ErrWindowTooLarge"
	CodeLineTooLong      Code = "ErrLineTooLong"
	CodeInvalidProgram   Code = "ErrInvalidProgram"
	CodeInvalidArg       Code = "ErrInvalidArgument"
	CodeSameFile         Code = "ErrSameFile"
	CodeDirIntoSubdir    Code = "ErrDirIntoSubdir"
	CodeCrossDevice      Code = "ErrCrossDevice"
	CodeTrailingSlash    Code = "ErrTrailingSlash"
	CodeTierGated        Code = "ErrTierGated"
	CodeOutputTooLarge   Code = "ErrOutputTooLarge"
	CodeCanceled         Code = "ErrCanceled"
	CodeTaintUnavailable Code = "ErrTaintUnavailable"
	CodeIOFailure        Code = "ErrIO"
	CodeInternal         Code = "ErrInternal"
)

// Error is the only error type an operator returns for a condition it
// classifies. Detail carries the diagnostic fields the UI renders; it is never
// used for control flow.
type Error struct {
	Code    Code
	Message string
	Detail  map[string]any
	// cause is the wrapped underlying error, exposed through Unwrap so errors.Is
	// works on it without the caller reaching into Detail.
	cause error
}

// Error implements the error interface without the wrapped cause: the code and
// message are the contract, and the cause is for errors.Is/As only.
func (e *Error) Error() string {
	if e.Message == "" {
		return string(e.Code)
	}
	return string(e.Code) + ": " + e.Message
}

// Unwrap exposes the wrapped cause (style.md §5.1: errors are wrapped, not
// flattened).
func (e *Error) Unwrap() error { return e.cause }

// newError builds an *Error with no detail.
func newError(code Code, msg string) *Error { return &Error{Code: code, Message: msg} }

// newErrorf builds an *Error with a formatted message.
func newErrorf(code Code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

// wrapErrorf builds an *Error that wraps cause with context, so errors.Is reaches
// the original while the caller still gets a stable Code.
func wrapErrorf(code Code, cause error, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...), cause: cause}
}

// withDetail returns a copy of e carrying one more detail field. It copies rather
// than mutating so a shared *Error can never be polluted by a later call site
// (style.md §5.3).
func (e *Error) withDetail(key string, value any) *Error {
	out := *e
	out.Detail = make(map[string]any, len(e.Detail)+1)
	for k, v := range e.Detail {
		out.Detail[k] = v
	}
	out.Detail[key] = value
	return &out
}

// IsCode reports whether err is, or wraps, an *Error with code c.
func IsCode(err error, c Code) bool {
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Code == c
}

// AsError exposes the *Error in err, or false when err came from outside this
// package's classification.
func AsError(err error) (*Error, bool) {
	var e *Error
	if !errors.As(err, &e) {
		return nil, false
	}
	return e, true
}

// gateError normalises a Gate failure. An unclassifiable refusal is a scope
// denial, not an I/O fault: a gate that wants a distinct code returns an *Error
// itself.
func gateError(op, path string, err error) error {
	if err == nil {
		return nil
	}
	if e, ok := AsError(err); ok {
		return e
	}
	return wrapErrorf(CodeUnauthorizedScope, err, "%s refused for %q", op, path)
}

// ioError wraps a Root or filesystem failure that this layer does not itself
// classify.
func ioError(op, path string, err error) error {
	if e, ok := AsError(err); ok {
		return e
	}
	return wrapErrorf(CodeIOFailure, err, "%s %q", op, path).withDetail("path", path)
}
