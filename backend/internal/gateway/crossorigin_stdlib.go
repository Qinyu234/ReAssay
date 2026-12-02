//go:build go1.25

package gateway

import (
	"net/http"
)

// This file is the stdlib-backed cross-origin gate. Go 1.25 added
// http.CrossOriginProtection (verified with `go doc net/http.CrossOriginProtection`
// on the pinned go1.27.4 toolchain), which rejects cross-site browser requests
// using Sec-Fetch-Site and Origin without needing a token or cookie.
//
// invariant: the gate is additive. origin.go already requires an exact Origin
// match for every unsafe method, so this layer can only ever reject more, never
// less; a missing header here is caught there.

// crossOriginGate adapts http.CrossOriginProtection to the gate interface this
// package uses, so the fallback build can substitute an equivalent.
//
// failClosed records that the trusted origin could not be registered. The gate
// then rejects every request instead of crashing the process: a daemon that
// refuses traffic is recoverable, a daemon that panics at boot is not, and either
// way the origin is never silently trusted.
type crossOriginGate struct {
	prot       *http.CrossOriginProtection
	failClosed bool
}

// newCrossOriginGate builds the gate with the loopback origin trusted. trustedOrigin
// must be a full origin (`scheme://host:port`); AddTrustedOrigin rejects a bare
// authority, which is why the caller passes the scheme.
func newCrossOriginGate(trustedOrigin string) crossOriginGate {
	prot := http.NewCrossOriginProtection()
	if err := prot.AddTrustedOrigin(trustedOrigin); err != nil {
		// Unreachable when the caller passes a well-formed origin built from the
		// bound port; failing closed keeps a programming error from opening the gate.
		return crossOriginGate{prot: prot, failClosed: true}
	}
	return crossOriginGate{prot: prot}
}

// allows reports whether the stdlib cross-origin protection accepts the request.
func (g crossOriginGate) allows(r *http.Request) bool {
	if g.prot == nil || g.failClosed {
		return false
	}
	return g.prot.Check(r) == nil
}
