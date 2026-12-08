package fsops

import (
	"errors"
	"fmt"
)

type Code string

const (
	CodePathRejected      Code = "ErrPathRejected"
	CodeUnauthorizedScope Code = "ErrUnauthorizedScope"
	CodeStaleBaseSnap     Code = "ErrStaleBaseSnap"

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

type Error struct {
	Code    Code
	Message string
	Detail  map[string]any

	cause error
}

func (e *Error) Error() string {
	if e.Message == "" {
		return string(e.Code)
	}
	return string(e.Code) + ": " + e.Message
}

func (e *Error) Unwrap() error { return e.cause }

func newError(code Code, msg string) *Error { return &Error{Code: code, Message: msg} }

func newErrorf(code Code, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...)}
}

func wrapErrorf(code Code, cause error, format string, args ...any) *Error {
	return &Error{Code: code, Message: fmt.Sprintf(format, args...), cause: cause}
}

func (e *Error) withDetail(key string, value any) *Error {
	out := *e
	out.Detail = make(map[string]any, len(e.Detail)+1)
	for k, v := range e.Detail {
		out.Detail[k] = v
	}
	out.Detail[key] = value
	return &out
}

func IsCode(err error, c Code) bool {
	var e *Error
	if !errors.As(err, &e) {
		return false
	}
	return e.Code == c
}

func AsError(err error) (*Error, bool) {
	var e *Error
	if !errors.As(err, &e) {
		return nil, false
	}
	return e, true
}

func gateError(op, path string, err error) error {
	if err == nil {
		return nil
	}
	if e, ok := AsError(err); ok {
		return e
	}
	return wrapErrorf(CodeUnauthorizedScope, err, "%s refused for %q", op, path)
}

func ioError(op, path string, err error) error {
	if e, ok := AsError(err); ok {
		return e
	}
	return wrapErrorf(CodeIOFailure, err, "%s %q", op, path).withDetail("path", path)
}
