package gateway

import (
	"bytes"
	"encoding/json"
	"io"
)

type Request struct {
	ID json.RawMessage

	Method string

	Params json.RawMessage

	HasParams bool
}

type envelope struct {
	JSONRPC *string         `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  *string         `json:"method"`
	Params  json.RawMessage `json:"params"`

	Result json.RawMessage `json:"result"`
	Error  json.RawMessage `json:"error"`
}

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
