package api

import (
	"errors"
	"net/http"

	"reassay/internal/kernel/configuration"
	"reassay/internal/user/project"
	"reassay/internal/kernel/tape"
	"reassay/internal/user/workspace"
)

const (
	codeInvalidInput   = "invalid_input"
	codeInvalidCommand = "invalid_command"
	codePathUnsafe     = "path_unsafe"
	codeTooLarge       = "too_large"
	codeUnauthorized   = "unauthorized"
	codeForbidden      = "forbidden"
	codeNotFound       = "not_found"
	codeConflict       = "conflict"
	codeStale          = "stale"
	codeArchived       = "archived"
	codeSendActive     = "send_active"
	codeInternal       = "internal"
)

type apiFailure struct {
	status  int
	code    string
	message string
}

var (
	failureInvalidInput   = apiFailure{http.StatusBadRequest, codeInvalidInput, "the request could not be validated"}
	failureInvalidCommand = apiFailure{http.StatusBadRequest, codeInvalidCommand, "the command is not valid"}
	failurePathUnsafe     = apiFailure{http.StatusBadRequest, codePathUnsafe, "the path is not safe for this workspace"}
	failureTooLarge       = apiFailure{http.StatusRequestEntityTooLarge, codeTooLarge, "the request exceeds the size limit"}
	failureUnauthorized   = apiFailure{http.StatusUnauthorized, codeUnauthorized, "a valid local token is required"}
	failureForbidden      = apiFailure{http.StatusForbidden, codeForbidden, "the caller is not permitted to perform this operation"}
	failureNotFound       = apiFailure{http.StatusNotFound, codeNotFound, "the requested resource was not found"}
	failureConflict       = apiFailure{http.StatusConflict, codeConflict, "the request conflicts with the current state"}
	failureStale          = apiFailure{http.StatusConflict, codeStale, "the expected sequence is stale"}
	failureArchived       = apiFailure{http.StatusConflict, codeArchived, "the session is archived"}
	failureSendActive     = apiFailure{http.StatusConflict, codeSendActive, "a send is already active"}
	failureInternal       = apiFailure{http.StatusInternalServerError, codeInternal, "the request could not be completed"}
)

func failureForError(err error) apiFailure {
	switch {
	case err == nil:
		return failureInternal
	case errors.Is(err, errRequestTooLarge), errors.Is(err, workspace.ErrTooLarge):
		return failureTooLarge
	case errors.Is(err, errInvalidJSON),
		errors.Is(err, workspace.ErrInvalidRoot),
		errors.Is(err, workspace.ErrUnsupported),
		errors.Is(err, project.ErrInvalidInput),
		errors.Is(err, configuration.ErrInvalidInput),
		errors.Is(err, tape.ErrInvalidInput):
		return failureInvalidInput
	case errors.Is(err, workspace.ErrInvalidCommand):
		return failureInvalidCommand
	case errors.Is(err, workspace.ErrPathUnsafe):
		return failurePathUnsafe
	case errors.Is(err, workspace.ErrForbidden),
		errors.Is(err, project.ErrForbidden),
		errors.Is(err, configuration.ErrForbidden),
		errors.Is(err, tape.ErrForbidden):
		return failureForbidden
	case errors.Is(err, workspace.ErrNotFound),
		errors.Is(err, project.ErrNotFound),
		errors.Is(err, configuration.ErrNotFound),
		errors.Is(err, tape.ErrNotFound):
		return failureNotFound
	case errors.Is(err, tape.ErrStale):
		return failureStale
	case errors.Is(err, tape.ErrArchived):
		return failureArchived
	case errors.Is(err, tape.ErrSendActive):
		return failureSendActive
	case errors.Is(err, workspace.ErrConflict),
		errors.Is(err, workspace.ErrUnresolved),
		errors.Is(err, project.ErrConflict),
		errors.Is(err, tape.ErrConflict):
		return failureConflict
	default:
		return failureInternal
	}
}

func writeFailure(w http.ResponseWriter, err error) {
	writeAPIError(w, failureForError(err))
}

func writeAPIError(w http.ResponseWriter, failure apiFailure) {
	writeError(w, failure.status, failure.code, failure.message)
}
