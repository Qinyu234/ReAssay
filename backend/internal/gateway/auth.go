package gateway

import (
	"encoding/json"
	"net/http"
	"strings"
)

// This file is the dual-plane credential gate. It is one of the two security
// kill-zones in this package (the other is exec-ticket consumption), so every
// branch is short, total, and asserted in BOTH directions by auth_test.go.
//
// The two credentials never substitute for each other:
//   - PlaneHuman: the per-boot admin token, presented as `Authorization: Bearer
//     <token>`. It never appears in the JSON body, so it cannot be smuggled into a
//     log or a context trace by a params marshal.
//   - PlaneAgent: the `principal_token` member of params, passed through verbatim
//     to the backend for exec-ticket consumption. The gateway performs no crypto
//     on it — it only checks presence and size.
//
// SAFETY: a request that fails this gate is answered 403 before any backend call,
// so a credential mistake can never produce a partial side effect.

// headerAuthorization is the admin-token carrier.
const headerAuthorization = "Authorization"

// headerOrigin is the origin gate's input.
const headerOrigin = "Origin"

// bearerPrefix is the only accepted Authorization scheme for the admin token.
const bearerPrefix = "Bearer "

// maxPrincipalTokenLen bounds the pass-through token before it reaches a SQL
// parameter. It is an opaque 32-byte-derived secret; 512 accepts every legitimate
// encoding (hex, base64, base64url, prefixed) with room to spare.
const maxPrincipalTokenLen = 512

// authorize validates the credential for the route's plane.
//
// Order is deliberate: plane is decided by the routing table first, so an unknown
// method never reaches credential comparison (it cannot, Lookup already failed),
// and a human method never even looks at the body's principal_token.
func (s *Server) authorize(route Route, params json.RawMessage, r *http.Request) *Error {
	switch route.Plane {
	case PlaneHuman:
		return s.authorizeHuman(params, r)
	case PlaneAgent:
		return s.authorizeAgent(params, r)
	default:
		// route() only produces the two planes; anything else is impossible.
		panic("gateway: invariant violated: route has no plane for " + route.Method)
	}
}

// authorizeHuman requires the admin token, and refuses any request that carries a
// principal_token at all.
//
// The asymmetry with authorizeAgent is deliberate and pinned by auth_test.go:
//
//   - A human-plane method's contract signature has no principal_token, so its
//     presence means the caller believes it is on the agent plane. That is a plane
//     confusion and is named ErrPlaneViolation even when a valid admin token is
//     also present, because silently accepting it would let a confused client keep
//     sending an agent credential to a human endpoint forever.
//   - An agent-plane method MAY be called by a local operator who holds both
//     credentials (see authorizeAgent), because principal_token is what authorises
//     and the admin token only adds human-plane rights.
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

// authorizeAgent requires a non-empty, bounded principal_token in params.
//
// A request carrying BOTH credentials is legitimate (a local operator debugging a
// session): the principal_token authorises, and the admin token simply also unlocks
// the human plane. The wrong-plane fault is therefore only raised when the admin
// token is the ONLY credential present — that is the case where the UI tried, and
// failed, to act as an agent.
//
// The token is NOT validated here beyond presence and length: its authority lives
// in turn_tokens and is consumed atomically against exec_tickets by the backend.
// Duplicating that check here would create two sources of truth for revocation.
func (s *Server) authorizeAgent(params json.RawMessage, r *http.Request) *Error {
	token, ok := extractPrincipalToken(params)
	if ok && token != "" {
		if len(token) > maxPrincipalTokenLen {
			return errorf(ErrUnauthenticated, "reason", "principal_token too large")
		}
		return nil
	}
	// No agent credential. If the caller presented the admin token, name the plane
	// confusion instead of a bare "unauthenticated": the two faults must stay
	// distinguishable in the audit trail.
	if presented, ok := bearerToken(r.Header.Get(headerAuthorization)); ok && s.admin.Equal(presented) {
		return errorf(ErrPlaneViolation, "reason", "admin token cannot authorize an agent-plane method")
	}
	return errorf(ErrUnauthenticated, "reason", "principal_token required")
}

// bearerToken parses `Bearer <token>` exactly. The scheme is case-sensitive per
// ReAssay's own contract even though RFC 7235 allows otherwise: accepting variants
// only widens what a confused client can get away with.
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

// extractPrincipalToken pulls principal_token out of params without decoding the
// rest, so a parameter the method's DTO does not know about cannot block the
// plane decision (that is ErrInvalidParams, decided later, by the DTO).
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

// bearerHeader reports whether params carries a credential-shaped member. The
// admin token itself never travels in the body; this only detects the wrong-plane
// shape so it can be named as ErrPlaneViolation rather than a silent ignore.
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
