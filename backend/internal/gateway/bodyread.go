package gateway

import "io"

// This file holds the bounded body read and re-exports the MCP adapter seam
// documentation. Kept separate from server.go so the seam stays visible.

// maxRequestBytes bounds a single RPC envelope. The largest legitimate payload is a
// context.append with a long user turn; 8 MiB leaves room for that while making a
// memory-exhaustion POST cheap to refuse.
const maxRequestBytes = 8 << 20

// readBounded reads at most maxRequestBytes and refuses anything larger, so a
// hostile client cannot stream unbounded bytes into memory.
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
