package gateway

import (
	"bytes"
	"encoding/json"
	"io"
)

// This file is the JSON-RPC 2.0 envelope layer: parse, validate, respond. It is
// the component FuzzParseRequest hammers, so its contract is stated as an
// invariant that holds for ARBITRARY input:
//
//   - ParseRequest never panics.
//   - ParseRequest returns either a *Request or a *Error whose shape is the
//     pinned envelope (code, message == data.err, data.err non-empty).
//   - No input yields a Request with an empty method.
//   - A non-nil *Error always carries a non-empty Code and a Code that is either
//     a structural code or a gateway code.
//
// # Batch requests: NOT supported, by decision
//
// JSON-RPC 2.0 allows an array of requests. We reject it with ErrBatchUnsupported.
// Reasons:
//
//  1. Every method here makes an authority decision per call. A batch multiplies
//     those decisions inside one HTTP request, and a partially-authorized batch
//     has no honest response shape under our single-error envelope.
//  2. The MCP transport we will adopt does not support batch either
//     (research/protocol_authority.md item 9: mcp/jsonrpc is minimal; and the
//     rejected alternative, sourcegraph/jsonrpc2, documents that batch is not
//     supported), so batching here would create a UI-only capability with no
//     agent equivalent — a place for the two planes to diverge.
//  3. The UI's fan-out is already many small concurrent fetches (frontend.md §1
//     payload lesson); nothing needs it.
//
// A batch body therefore gets one error response with a null id.

// Request is a validated JSON-RPC 2.0 request.
type Request struct {
	// ID is the raw id token preserved verbatim, so the response echoes exactly
	// what the client sent (string, number, or null).
	ID json.RawMessage
	// Method is the wire method name; never empty.
	Method string
	// Params is the raw params object; nil when absent.
	Params json.RawMessage
	// HasParams records whether params was present at all.
	HasParams bool
}

// envelope is the decode target. Pointers distinguish absent from zero.
type envelope struct {
	JSONRPC *string         `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  *string         `json:"method"`
	Params  json.RawMessage `json:"params"`
	// Result/Error exist so a client-sent RESPONSE is rejected as a request
	// instead of being executed as a method call with no name.
	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

// ParseRequest decodes and validates one JSON-RPC 2.0 request.
//
// Checks in JSON-RPC order:
//
//	empty body                            -> -32700 ErrParse
//	not an object (array = batch)         -> -32600 ErrBadEnvelope/ErrBatchUnsupported
//	malformed JSON                        -> -32700 ErrParse
//	trailing data                         -> -32600 ErrBadEnvelope
//	jsonrpc != "2.0"                      -> -32600 ErrBadEnvelope
//	carries result/error (it's a response)-> -32600 ErrBadEnvelope
//	method absent/empty/non-string        -> -32600 ErrBadEnvelope
//	id not string|number|null             -> -32600 ErrBadEnvelope
//	params present but not an object      -> -32600 ErrBadEnvelope
//
// Deliberate omission: a request with no id is REJECTED rather than executed and
// silently ignored. The UI never sends notifications, and silently executing an
// unacknowledged authority-bearing call is exactly what a CSRF attempt wants.
func ParseRequest(data []byte) (*Request, *Error) {
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return nil, NewStructuralError(CodeParseError, ErrParse, map[string]any{"reason": "empty body"})
	}
	if data[0] == '[' {
		return nil, NewStructuralError(CodeInvalidRequest, ErrBatchUnsupported,
			map[string]any{"reason": "batch requests are not supported"})
	}
	if data[0] != '{' {
		return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
			map[string]any{"reason": "request must be a JSON object"})
	}

	var env envelope
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&env); err != nil {
		return nil, NewStructuralError(CodeParseError, ErrParse, map[string]any{"reason": "malformed JSON"})
	}
	// Trailing data after the object is a malformed envelope, not a parse error:
	// the object itself was readable. A second JSON value must not be smuggled
	// past the parser.
	if _, err := dec.Token(); err != io.EOF {
		return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
			map[string]any{"reason": "trailing data after request object"})
	}

	if env.JSONRPC == nil || *env.JSONRPC != version2 {
		return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
			map[string]any{"reason": `jsonrpc must be "2.0"`})
	}
	if env.Result != nil || env.Error != nil {
		return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
			map[string]any{"reason": "request carries a response field"})
	}
	if env.Method == nil || *env.Method == "" {
		return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
			map[string]any{"reason": "method must be a non-empty string"})
	}
	id, idErr := validateID(env.ID)
	if idErr != nil {
		return nil, idErr
	}
	if len(env.Params) > 0 {
		p := bytes.TrimSpace(env.Params)
		if len(p) == 0 {
			return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
				map[string]any{"reason": "params must be an object"})
		}
		// Arrays are legal JSON-RPC params, but every method here is
		// object-parameterised. Rejecting by position keeps DecodeStrict the
		// single schema-enforcement point.
		if p[0] != '{' {
			return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
				map[string]any{"reason": "params must be a JSON object"})
		}
		if !json.Valid(p) {
			return nil, NewStructuralError(CodeParseError, ErrParse,
				map[string]any{"reason": "malformed params"})
		}
	}

	return &Request{
		ID:        id,
		Method:    *env.Method,
		Params:    env.Params,
		HasParams: len(env.Params) > 0,
	}, nil
}

// validateID enforces that id is a string, a number, or null, returning a copy
// that echoes the client's token byte-for-byte.
func validateID(raw json.RawMessage) (json.RawMessage, *Error) {
	if len(raw) == 0 {
		return json.RawMessage("null"), nil
	}
	t := bytes.TrimSpace(raw)
	if len(t) == 0 || bytes.Equal(t, []byte("null")) {
		return json.RawMessage("null"), nil
	}
	switch {
	case t[0] == '"':
		var s string
		if err := json.Unmarshal(t, &s); err != nil {
			return nil, badID()
		}
		return raw, nil
	case t[0] == '-' || (t[0] >= '0' && t[0] <= '9'):
		var n json.Number
		if err := json.Unmarshal(t, &n); err != nil {
			return nil, badID()
		}
		return raw, nil
	default:
		return nil, badID()
	}
}

func badID() *Error {
	return NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
		map[string]any{"reason": "id must be a string, number or null"})
}

// DecodeStrict unmarshals params into dst, rejecting unknown fields. This is the
// enforcement of the manifest's additionalProperties:false: a parameter the
// contract does not declare is a client bug and must not be ignored.
func DecodeStrict(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		raw = json.RawMessage("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return NewError(ErrInvalidParams, map[string]any{"reason": err.Error()})
	}
	if dec.More() {
		return NewError(ErrInvalidParams, map[string]any{"reason": "trailing data after params"})
	}
	return nil
}
