package gateway

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// This file is the single place where Go errors become api_contract.md §3 wire
// envelopes. Backends return *Error; this file renders it.
//
// The pinned envelope is:
//
//	{"jsonrpc":"2.0","id":42,
//	 "error":{"code":-32000,"message":"ErrSeqBlocked",
//	          "data":{"err":"ErrSeqBlocked","detail":{...}}}}
//
// code is ALWAYS -32000 for domain refusals. The machine-readable contract is
// data.err; clients treat an unknown data.err as a fatal bug, so the set of codes
// this package emits is closed and enumerated below. The -32700/-32600/-32601 band
// appears only for structurally invalid envelopes, which never reach a backend.
//
// invariant: every envelope this package emits has message == data.err and a
// non-empty data.err. FuzzParseRequest asserts that shape for ALL inputs.

// version2 is the only JSON-RPC version this surface speaks.
const version2 = "2.0"

// CodeServerError is the only JSON-RPC code ReAssay emits for domain refusals.
const CodeServerError = -32000

// JSON-RPC 2.0 codes reserved for structurally invalid requests.
const (
	CodeParseError     = -32700
	CodeInvalidRequest = -32600
	CodeMethodNotFound = -32601
)

// Gateway machine codes (data.err). These are NOT in api_contract.md — the port
// pins only the per-method error sets — so they are a documented extension (see
// README "Wire extensions"). Each names a distinct failure so logs, tests and
// metrics can distinguish them; collapsing them would make the security boundary
// unobservable.
const (
	// ErrParse: the body is not valid JSON.
	ErrParse = "ErrParse"
	// ErrBadEnvelope: valid JSON that is not a JSON-RPC 2.0 request object.
	ErrBadEnvelope = "ErrBadEnvelope"
	// ErrBatchUnsupported: a JSON array arrived; ReAssay serves single calls only.
	ErrBatchUnsupported = "ErrBatchUnsupported"
	// ErrUnknownMethod: the method is not in the routing table derived from the
	// manifest, so no plane owns it.
	ErrUnknownMethod = "ErrUnknownMethod"
	// ErrUnauthenticated: no credential was presented for the method's plane.
	ErrUnauthenticated = "ErrUnauthenticated"
	// ErrPlaneViolation: a credential of the WRONG plane was presented. This is
	// the routing kill-zone and is asserted in both directions.
	ErrPlaneViolation = "ErrPlaneViolation"
	// ErrForbiddenOrigin: Host or Origin outside the allowlist. Rendered with
	// HTTP 403 before any credential is examined.
	ErrForbiddenOrigin = "ErrForbiddenOrigin"
	// ErrInvalidParams: params failed schema validation, including an unknown
	// field (the manifest's additionalProperties:false).
	ErrInvalidParams = "ErrInvalidParams"
	// ErrPageLimitExceeded: limit > MaxPageSize. The contract says the server MUST
	// reject larger, so this is a rejection and never a clamp.
	ErrPageLimitExceeded = "ErrPageLimitExceeded"
	// ErrInvalidCursor: the opaque cursor was not a decodable keyset tuple.
	ErrInvalidCursor = "ErrInvalidCursor"
	// ErrCursorExpired: a reconnect cursor predates the retained notification
	// window; the client must re-query rather than replay.
	ErrCursorExpired = "ErrCursorExpired"
	// ErrInternal: a backend fault that maps to no contract code. The client must
	// treat it as fatal; detail never carries internals.
	ErrInternal = "ErrInternal"
)

// Exec-ticket machine codes. ErrTicketExpired and ErrTicketConsumed are pinned by
// api_contract.md §1.4; the rest name the schema §3 predicates that have no
// contract name yet (README "Wire extensions").
const (
	ErrTicketExpired   = "ErrTicketExpired"
	ErrTicketConsumed  = "ErrTicketConsumed"
	ErrTicketNotFound  = "ErrTicketNotFound"
	ErrTurnRevoked     = "ErrTurnRevoked"
	ErrSessionNotReady = "ErrSessionNotReady"
)

// Contract codes re-declared so NullBackend and callers share one spelling.
const (
	ErrUnknownWorkspace      = "ErrUnknownWorkspace"
	ErrUnknownSnapshot       = "ErrUnknownSnapshot"
	ErrUnknownSession        = "ErrUnknownSession" // extension: §1.3 names no session code
	ErrStaleBaseSnap         = "ErrStaleBaseSnap"
	ErrArchivedContext       = "ErrArchivedContext"
	ErrMountPathCollision    = "ErrMountPathCollision"
	ErrPathRejected          = "ErrPathRejected"
	ErrStaleBranch           = "ErrStaleBranch"
	ErrCrossesIrreversible   = "ErrCrossesIrreversible" // confirmation signal; may appear in detail
	ErrAmbiguousHlc          = "ErrAmbiguousHlc"
	ErrProviderNotConfigured = "ErrProviderNotConfigured" // extension: context.send without adapter
)

// gatewayCodes is the closed set of codes this package itself may emit. Any code
// outside it must come from the method's contract error set.
var gatewayCodes = map[string]bool{
	ErrParse:                 true,
	ErrBadEnvelope:           true,
	ErrBatchUnsupported:      true,
	ErrUnknownMethod:         true,
	ErrUnauthenticated:       true,
	ErrPlaneViolation:        true,
	ErrForbiddenOrigin:       true,
	ErrInvalidParams:         true,
	ErrPageLimitExceeded:     true,
	ErrInvalidCursor:         true,
	ErrCursorExpired:         true,
	ErrInternal:              true,
	ErrTicketExpired:         true,
	ErrTicketConsumed:        true,
	ErrTicketNotFound:        true,
	ErrTurnRevoked:           true,
	ErrSessionNotReady:       true,
	ErrUnknownWorkspace:      true,
	ErrUnknownSnapshot:       true,
	ErrUnknownSession:        true,
	ErrStaleBaseSnap:         true,
	ErrArchivedContext:       true,
	ErrMountPathCollision:    true,
	ErrPathRejected:          true,
	ErrStaleBranch:           true,
	ErrCrossesIrreversible:   true,
	ErrAmbiguousHlc:          true,
	ErrProviderNotConfigured: true,
}

// IsGatewayCode reports whether code is one this package emits.
func IsGatewayCode(code string) bool { return gatewayCodes[code] }

// Error is a machine-readable contract error. Backends return it (or wrap it) and
// the transport renders it verbatim as data.err + data.detail.
type Error struct {
	Code   string         `json:"err"`
	Detail map[string]any `json:"detail,omitempty"`
	// rpcCode overrides the envelope code for the structural failures that use the
	// -32700/-32600/-32601 band. Zero means CodeServerError.
	rpcCode int
}

// Error implements error so backends can return *Error directly.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}
	return e.Code
}

// EnvelopeCode returns the JSON-RPC code to emit: CodeServerError for domain
// refusals, the structural band for malformed requests.
func (e *Error) EnvelopeCode() int {
	if e == nil || e.rpcCode == 0 {
		return CodeServerError
	}
	return e.rpcCode
}

// NewError builds an *Error carrying detail (may be nil).
func NewError(code string, detail map[string]any) *Error {
	return &Error{Code: code, Detail: detail}
}

// NewStructuralError builds an *Error in the -32600 band.
func NewStructuralError(rpcCode int, code string, detail map[string]any) *Error {
	return &Error{Code: code, Detail: detail, rpcCode: rpcCode}
}

// newError builds an *Error with no detail.
func newError(code string) *Error { return &Error{Code: code} }

// errorf builds an *Error carrying detail keys; odd trailing arguments are
// ignored rather than panicking at a security boundary.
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

// asError extracts an *Error from err, if any layer of the chain carries one.
func asError(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// ErrCodeOf returns the machine code carried by err, or "" for a non-gateway
// error. Backends should return errors built by NewError so the code survives.
func ErrCodeOf(err error) string {
	if e, ok := asError(err); ok && e != nil {
		return e.Code
	}
	return ""
}

// AsError converts any error into a contract error. Unknown backend errors become
// ErrInternal with no detail: the gateway never leaks internals.
func AsError(err error) *Error {
	if err == nil {
		return nil
	}
	if e, ok := asError(err); ok && e != nil {
		return e
	}
	return NewError(ErrInternal, nil)
}

// ------------------------------------------------------------------ rendering --

// wireError is the JSON shape of the "error" member.
type wireError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    *Error `json:"data"`
}

// Response is a JSON-RPC 2.0 response: exactly one of Result/Error is set.
type Response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *wireError      `json:"error,omitempty"`
}

// ErrorResponse builds an error envelope. Message repeats data.err so logs and
// clients agree, and ID defaults to null so even a malformed request gets a
// well-formed response.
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

// ResultResponse builds a success envelope. A nil result still serialises as JSON
// null, which the spec requires the member to be present for.
func ResultResponse(id json.RawMessage, result any) Response {
	if result == nil {
		return Response{JSONRPC: version2, ID: normalizeID(id), Result: json.RawMessage("null")}
	}
	raw, err := json.Marshal(result)
	if err != nil {
		// A result that cannot be marshalled is a backend bug; refusing is safer
		// than emitting a half-written body.
		return ErrorResponse(id, NewError(ErrInternal, map[string]any{"reason": "unmarshallable result"}))
	}
	return Response{JSONRPC: version2, ID: normalizeID(id), Result: raw}
}

// normalizeID returns the id to echo, defaulting to JSON null when the request
// carried none.
func normalizeID(id json.RawMessage) json.RawMessage {
	if len(id) == 0 {
		return json.RawMessage("null")
	}
	return id
}

// writeJSON renders a response with the given status code.
func writeJSON(w http.ResponseWriter, status int, body any) {
	raw, err := json.Marshal(body)
	if err != nil {
		// Rendering the fallback cannot fail: the value is a constant.
		raw = []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32000,"message":"ErrInternal","data":{"err":"ErrInternal"}}}`)
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", contentTypeJSON)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

// writeError renders an error envelope.
//
// Status policy: HTTP 200 means "the RPC ran and the method-level contract error
// is in the body". 403 is reserved for Host/Origin rejection, which happens before
// any method is dispatched, so it is visible to the browser's CORS layer rather
// than hidden in a 200.
func writeError(w http.ResponseWriter, status int, id json.RawMessage, e *Error) {
	writeJSON(w, status, ErrorResponse(id, e))
}

// rejectRequest renders the 403 used by the Host/Origin gate. Detail deliberately
// omits the offending value: it is attacker-controlled and would otherwise be
// reflected into logs and into the response body.
func rejectRequest(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, nil, NewError(ErrForbiddenOrigin, nil))
}

// mustJSON marshals a constant; failure means a programming error in a literal.
func mustJSON(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(fmt.Sprintf("gateway: invariant violated: constant is not marshalable: %v", err))
	}
	return raw
}

// paramsFor decodes params into dst, returning a contract error on mismatch. It is
// the single schema-enforcement point (manifest additionalProperties:false), so
// every method path goes through DecodeStrict rather than encoding/json directly.
func paramsFor(params json.RawMessage, dst any) *Error {
	if err := DecodeStrict(params, dst); err != nil {
		if e, ok := asError(err); ok {
			return e
		}
		return newError(ErrInvalidParams)
	}
	return nil
}
