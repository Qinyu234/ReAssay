package gateway

import (
	"context"
	"encoding/json"
)

// This file holds the MCP adapter seam, kept apart from server.go so the seam stays
// visible on its own. The bounded body read lives in bodyread.go.

// Invoke dispatches one already-authorised method call.
//
// It is the stable seam the deferred MCP agent plane uses
// (research/protocol_authority.md item 9): when the SDK is adopted,
// mcp.AddReceivingCustomMethod(server, method, handler) is registered for every name
// in Routes.All(), and its handler calls Invoke with the same (method, params) the
// HTTP path does. No method logic lives in the HTTP layer, so the two transports
// cannot diverge.
//
// SAFETY: callers MUST authorise the plane first. Invoke performs no credential
// check on purpose — duplicating the gate would create a second source of truth for
// revocation — so a new transport must call the same auth path, not this directly.
func (s *Server) Invoke(ctx context.Context, method string, params json.RawMessage) (any, error) {
	result, err := s.invoke(ctx, method, params)
	if err != nil {
		return nil, mapError(err)
	}
	return result, nil
}
