package gateway

import "io"

const maxRequestBytes = 8 << 20

func readBounded(body io.Reader) ([]byte, *Error) {
	if body == nil {
		return nil, NewStructuralError(CodeParseError, ErrParse, map[string]any{"reason": "empty body"})
	}
	raw, err := io.ReadAll(io.LimitReader(body, maxRequestBytes+1))
	if err != nil {
		return nil, NewStructuralError(CodeParseError, ErrParse, map[string]any{"reason": "unreadable body"})
	}
	if len(raw) > maxRequestBytes {
		return nil, NewStructuralError(CodeInvalidRequest, ErrBadEnvelope,
			map[string]any{"reason": "body exceeds the request size limit"})
	}
	return raw, nil
}
