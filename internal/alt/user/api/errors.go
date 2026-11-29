package api

import (
	"errors"
	"net/http"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/filesystem"
	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/kernel/secret"
	"reassay/internal/alt/kernel/tape"
	"reassay/internal/alt/user/project"
	"reassay/internal/alt/user/workspace"
)

func mapFailure(err error) (int, string, string) {
	if err == nil {
		return http.StatusInternalServerError, "internal", "The request could not be completed."
	}
	var failure *apiFailure
	if errors.As(err, &failure) {
		return failure.status, failure.code, failure.message
	}
	var parseFailure *filesystem.ParseError
	if errors.As(err, &parseFailure) {
		return http.StatusBadRequest, "invalid_command", "The command is not registered."
	}
	switch {
	case errors.Is(err, workspace.ErrTooLarge), errors.Is(err, filesystem.ErrTooLarge):
		return http.StatusRequestEntityTooLarge, "too_large", "The requested file exceeds the allowed size."
	case errors.Is(err, workspace.ErrPathUnsafe), errors.Is(err, filesystem.ErrPathUnsafe):
		return http.StatusBadRequest, "path_unsafe", "The requested path is not safe."
	case errors.Is(err, workspace.ErrInvalidCommand), errors.Is(err, filesystem.ErrInvalidCommand):
		return http.StatusBadRequest, "invalid_command", "The command is not registered."
	case errors.Is(err, tape.ErrStale):
		return http.StatusConflict, "stale", "The session sequence is stale."
	case errors.Is(err, tape.ErrArchived):
		return http.StatusConflict, "archived", "The session is archived."
	case errors.Is(err, tape.ErrSendActive):
		return http.StatusConflict, "send_active", "The session already has an active send."
	case errors.Is(err, tape.ErrConflict), errors.Is(err, workspace.ErrConflict), errors.Is(err, filesystem.ErrConflict), errors.Is(err, filesystem.ErrExpired), errors.Is(err, project.ErrConflict):
		return http.StatusConflict, "conflict", "The request conflicts with authoritative state."
	case errors.Is(err, workspace.ErrNotFound), errors.Is(err, filesystem.ErrNotFound), errors.Is(err, project.ErrNotFound), errors.Is(err, configuration.ErrNotFound), errors.Is(err, tape.ErrNotFound), errors.Is(err, secret.ErrNotFound):
		return http.StatusNotFound, "not_found", "The requested resource was not found."
	case errors.Is(err, workspace.ErrForbidden), errors.Is(err, filesystem.ErrForbidden), errors.Is(err, project.ErrForbidden), errors.Is(err, configuration.ErrForbidden), errors.Is(err, tape.ErrForbidden), errors.Is(err, access.ErrForbidden), errors.Is(err, access.ErrEscalationRequired), errors.Is(err, access.ErrInvalidPledge), errors.Is(err, secret.ErrForbidden), errors.Is(err, secret.ErrHostMismatch):
		return http.StatusForbidden, "forbidden", "The request is not authorized."
	case errors.Is(err, workspace.ErrInvalidRoot), errors.Is(err, workspace.ErrInvalidInput), errors.Is(err, project.ErrInvalidInput), errors.Is(err, configuration.ErrInvalidInput), errors.Is(err, tape.ErrInvalidInput), errors.Is(err, secret.ErrInvalidInput):
		return http.StatusBadRequest, "invalid_input", "The request is invalid."
	case errors.Is(err, workspace.ErrUnresolved), errors.Is(err, filesystem.ErrUnresolved):
		return http.StatusConflict, "conflict", "The operation outcome is unresolved."
	case errors.Is(err, journal.ErrFailed), errors.Is(err, journal.ErrCorrupt), errors.Is(err, journal.ErrSequenceGap), errors.Is(err, journal.ErrInUse), errors.Is(err, journal.ErrClosed):
		return http.StatusInternalServerError, "internal", "The authoritative store is unavailable."
	default:
		return http.StatusInternalServerError, "internal", "The request could not be completed."
	}
}
