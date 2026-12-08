package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
)

// SAFETY: a request that fails this gate is answered 403 before any backend call,

const headerAuthorization = "Authorization"

const headerOrigin = "Origin"

const bearerPrefix = "Bearer "

const maxPrincipalTokenLen = 512

func (s *Server) authorize(route Route, params json.RawMessage, r *http.Request) *Error {
	switch route.Plane {
	case PlaneHuman:
		return s.authorizeHuman(params, r)
	case PlaneAgent:
		return s.authorizeAgent(params, r)
	default:

		panic("gateway: invariant violated: route has no plane for " + route.Method)
	}
}

func (s *Server) authorizeHuman(params json.RawMessage, r *http.Request) *Error {
	if _, hasPrincipal := extractPrincipalToken(params); hasPrincipal {
		return errorf(ErrPlaneViolation, "reason", "principal_token cannot authorize a human-plane method")
	}
	presented, ok := bearerToken(r.Header.Get(headerAuthorization))
	if !ok {
		return errorf(ErrUnauthenticated, "reason", "admin token required")
	}
	if !s.admin.Equal(presented) {
		return errorf(ErrUnauthenticated, "reason", "admin token rejected")
	}
	return nil
}

func (s *Server) authorizeAgent(params json.RawMessage, r *http.Request) *Error {
	token, ok := extractPrincipalToken(params)
	if ok && token != "" {
		if len(token) > maxPrincipalTokenLen {
			return errorf(ErrUnauthenticated, "reason", "principal_token too large")
		}
		return nil
	}

	if presented, ok := bearerToken(r.Header.Get(headerAuthorization)); ok && s.admin.Equal(presented) {
		return errorf(ErrPlaneViolation, "reason", "admin token cannot authorize an agent-plane method")
	}
	return errorf(ErrUnauthenticated, "reason", "principal_token required")
}

func bearerToken(header string) (string, bool) {
	if !strings.HasPrefix(header, bearerPrefix) {
		return "", false
	}
	token := header[len(bearerPrefix):]
	if token == "" || strings.ContainsAny(token, " \t") {
		return "", false
	}
	return token, true
}

func extractPrincipalToken(params json.RawMessage) (string, bool) {
	var envelope struct {
		PrincipalToken *string `json:"principal_token"`
	}
	if err := json.Unmarshal(params, &envelope); err != nil {
		return "", false
	}
	if envelope.PrincipalToken == nil {
		return "", false
	}
	return *envelope.PrincipalToken, true
}

func bearerHeader(params json.RawMessage) (string, bool) {
	var envelope struct {
		Authorization *string `json:"authorization"`
	}
	if err := json.Unmarshal(params, &envelope); err != nil {
		return "", false
	}
	if envelope.Authorization == nil {
		return "", false
	}
	return *envelope.Authorization, true
}
