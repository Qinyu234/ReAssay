package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

const version2 = "2.0"

const CodeServerError = -32000

const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
)

const (
	ErrParse = "ErrParse"

	ErrBadEnvelope = "ErrBadEnvelope"

	ErrBatchUnsupported = "ErrBatchUnsupported"

	ErrUnknownMethod = "ErrUnknownMethod"

	ErrUnauthenticated = "ErrUnauthenticated"

	ErrPlaneViolation = "ErrPlaneViolation"

	ErrForbiddenOrigin = "ErrForbiddenOrigin"

	ErrInvalidParams = "ErrInvalidParams"

	ErrPageLimitExceeded = "ErrPageLimitExceeded"

	ErrInvalidCursor = "ErrInvalidCursor"

	ErrCursorExpired = "ErrCursorExpired"

	ErrInternal = "ErrInternal"
)

const (
	ErrTicketExpired   = "ErrTicketExpired"
	ErrTicketConsumed  = "ErrTicketConsumed"
	ErrTicketNotFound  = "ErrTicketNotFound"
	ErrTurnRevoked     = "ErrTurnRevoked"
	ErrSessionNotReady = "ErrSessionNotReady"
)

const (
	ErrUnknownWorkspace           = "ErrUnknownWorkspace"
	ErrUnknownSnapshot            = "ErrUnknownSnapshot"
	ErrUnknownSession             = "ErrUnknownSession"
	ErrSessionArchived            = "ErrSessionArchived"
	ErrContextNotFound            = "ErrContextNotFound"
	ErrStaleBaseSnap              = "ErrStaleBaseSnap"
	ErrArchivedContext            = "ErrArchivedContext"
	ErrUnauthorizedScope          = "ErrUnauthorizedScope"
	ErrTaintedEgress              = "ErrTaintedEgress"
	ErrSeqBlocked                 = "ErrSeqBlocked"
	ErrIdempotencyPayloadMismatch = "ErrIdempotencyPayloadMismatch"
	ErrCompactNotReady            = "ErrCompactNotReady"
	ErrEditAnchorMismatch         = "ErrEditAnchorMismatch"
	ErrConfirmationMismatch       = "ErrConfirmationMismatch"
	ErrMountPathCollision         = "ErrMountPathCollision"
	ErrPathRejected               = "ErrPathRejected"
	ErrStaleBranch                = "ErrStaleBranch"
	ErrCrossesIrreversible        = "ErrCrossesIrreversible"
	ErrAmbiguousHlc               = "ErrAmbiguousHlc"
)

var gatewayCodes = map[string]bool{
	ErrParse:                      true,
	ErrBadEnvelope:                true,
	ErrBatchUnsupported:           true,
	ErrUnknownMethod:              true,
	ErrUnauthenticated:            true,
	ErrPlaneViolation:             true,
	ErrForbiddenOrigin:            true,
	ErrInvalidParams:              true,
	ErrPageLimitExceeded:          true,
	ErrInvalidCursor:              true,
	ErrCursorExpired:              true,
	ErrInternal:                   true,
	ErrTicketExpired:              true,
	ErrTicketConsumed:             true,
	ErrTicketNotFound:             true,
	ErrTurnRevoked:                true,
	ErrSessionNotReady:            true,
	ErrUnknownWorkspace:           true,
	ErrUnknownSnapshot:            true,
	ErrUnknownSession:             true,
	ErrSessionArchived:            true,
	ErrContextNotFound:            true,
	ErrStaleBaseSnap:              true,
	ErrArchivedContext:            true,
	ErrUnauthorizedScope:          true,
	ErrTaintedEgress:              true,
	ErrSeqBlocked:                 true,
	ErrIdempotencyPayloadMismatch: true,
	ErrCompactNotReady:            true,
	ErrEditAnchorMismatch:         true,
	ErrConfirmationMismatch:       true,
	ErrMountPathCollision:         true,
	ErrPathRejected:               true,
	ErrStaleBranch:                true,
	ErrCrossesIrreversible:        true,
	ErrAmbiguousHlc:               true,
}

func IsGatewayCode(code string) bool { return gatewayCodes[code] }

type Error struct {
	Code   string         `json:"err"`
	Detail map[string]any `json:"detail,omitempty"`

	rpcCode int
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	return e.Code
}

func (e *Error) EnvelopeCode() int {
	if e == nil || e.rpcCode == 0 {
		return CodeServerError
	}
	return e.rpcCode
}

func NewError(code string, detail map[string]any) *Error {
	return &Error{Code: code, Detail: detail}
}

func NewStructuralError(rpcCode int, code string, detail map[string]any) *Error {
	return &Error{Code: code, Detail: detail, rpcCode: rpcCode}
}

func newError(code string) *Error { return &Error{Code: code} }

func errorf(code string, kv ...any) *Error {
	e := &Error{Code: code}
	if len(kv) < 2 {
		return e
	}
	e.Detail = make(map[string]any, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			continue
		}
		e.Detail[k] = kv[i+1]
	}
	return e
}

func asError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

func ErrCodeOf(err error) string {
	if e, ok := asError(err); ok && e != nil {
		return e.Code
	}
	return ""
}

func AsError(err error) *Error {
	if err == nil {
		return nil
	}
	if e, ok := asError(err); ok && e != nil {
		return e
	}
	return NewError(ErrInternal, nil)
}

type wireError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *Error `json:"data"`
}

type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *wireError      `json:"error,omitempty"`
}

func ErrorResponse(id json.RawMessage, e *Error) Response {
	if e == nil {
		e = newError(ErrInternal)
	}
	return Response{
		JSONRPC: version2,
		ID:      normalizeID(id),
		Error: &wireError{
			Code:    e.EnvelopeCode(),
			Message: e.Code,
			Data:    e,
		},
	}
}

func ResultResponse(id json.RawMessage, result any) Response {
	if result == nil {
		return Response{JSONRPC: version2, ID: normalizeID(id), Result: json.RawMessage("null")}
	}
	raw, err := json.Marshal(result)
	if err != nil {

		return ErrorResponse(id, NewError(ErrInternal, map[string]any{"reason": "unmarshallable result"}))
	}
	return Response{JSONRPC: version2, ID: normalizeID(id), Result: raw}
}

func normalizeID(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return id
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	raw, err := json.Marshal(body)
	if err != nil {

		raw = []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32000,"message":"ErrInternal","data":{"err":"ErrInternal"}}}`)
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", contentTypeJSON)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func writeError(w http.ResponseWriter, status int, id json.RawMessage, e *Error) {
	writeJSON(w, status, ErrorResponse(id, e))
}

func rejectRequest(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, nil, NewError(ErrForbiddenOrigin, nil))
}

func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("gateway: invariant violated: constant is not marshalable: %v", err))
	}
	return raw
}

func paramsFor(params json.RawMessage, dst any) *Error {
	if err := DecodeStrict(params, dst); err != nil {
		if e, ok := asError(err); ok {
			return e
		}
		return newError(ErrInvalidParams)
	}
	return nil
}
