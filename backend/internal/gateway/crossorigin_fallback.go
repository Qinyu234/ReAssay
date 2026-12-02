//go:build !go1.25

package gateway

import "net/http"

// This file is the fallback cross-origin gate for toolchains without
// http.CrossOriginProtection (Go < 1.25). It implements the same policy the
// stdlib version documents — reject cross-site browser requests by
// Sec-Fetch-Site, else compare the Origin host with the Host header — so the
// package builds and behaves identically on either toolchain.
//
// The pinned CI toolchain is go1.27.4, so this exists for portability only.

// crossOriginGate is the pre-1.25 equivalent of http.CrossOriginProtection.
type crossOriginGate struct {
	trustedAuthority string
}

// newCrossOriginGate builds the gate for one exact trusted authority (host:port).
func newCrossOriginGate(trustedAuthority string) crossOriginGate {
	return crossOriginGate{trustedAuthority: trustedAuthority}
}

// allows reports whether the request is same-origin by Sec-Fetch-Site metadata,
// falling back to comparing the Origin authority to the trusted one.
func (g crossOriginGate) allows(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none", "":
		// Empty Sec-Fetch-Site means a non-browser client; origin.go still
		// requires an exact Origin header on unsafe methods.
	default:
		return false
	}
	origin := r.Header.Get(headerOrigin)
	if origin == "" {
		return true
	}
	return origin == "http://"+g.trustedAuthority
}
