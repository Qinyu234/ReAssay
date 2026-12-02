package gateway

import (
	"context"
	"encoding/json"
)

// SAFETY: callers MUST authorise the plane first. Invoke performs no credential

func (s *Server) Invoke(ctx context.Context, method string, params json.RawMessage) (any, error) {
	result, err := s.invoke(ctx, method, params)
	if err != nil {
		return nil, mapError(err)
	}
	return result, nil
}
