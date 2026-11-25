package modelserver

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	errInvalid   = errors.New("invalid request")
	errNotFound  = errors.New("not found")
	errConflict  = errors.New("conflict")
	errTooLarge  = errors.New("request too large")
	errUpstream  = errors.New("upstream failure")
	errTimeout   = errors.New("upstream timeout")
	errInternal  = errors.New("internal failure")
	deliveryRisk = "vendor/session delivery is at-least-once; a retry may call the vendor again"
)

type serviceError struct {
	kind    error
	message string
	cause   error
}

func (e *serviceError) Error() string { return e.message }

func (e *serviceError) Unwrap() error { return e.cause }

func (e *serviceError) Is(target error) bool {
	return target == e.kind || errors.Is(e.cause, target)
}

func fail(kind error, format string, args ...any) error {
	return &serviceError{kind: kind, message: fmt.Sprintf(format, args...)}
}

func wrapFail(kind error, cause error, message string) error {
	return &serviceError{kind: kind, message: message, cause: cause}
}

func writeServiceError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	for kind, candidate := range errorStatuses {
		if errors.Is(err, kind) {
			status = candidate
			break
		}
	}
	writeError(w, status, err.Error())
}

var errorStatuses = map[error]int{
	errInvalid:  http.StatusBadRequest,
	errNotFound: http.StatusNotFound,
	errConflict: http.StatusConflict,
	errTooLarge: http.StatusRequestEntityTooLarge,
	errUpstream: http.StatusBadGateway,
	errTimeout:  http.StatusGatewayTimeout,
}
