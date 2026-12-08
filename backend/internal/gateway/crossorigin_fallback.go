//go:build !go1.25

package gateway

import "net/http"

type crossOriginGate struct {
	trustedAuthority string
}

func newCrossOriginGate(trustedAuthority string) crossOriginGate {
	return crossOriginGate{trustedAuthority: trustedAuthority}
}

func (g crossOriginGate) allows(r *http.Request) bool {
	switch r.Header.Get("Sec-Fetch-Site") {
	case "same-origin", "none", "":

	default:
		return false
	}
	origin := r.Header.Get(headerOrigin)
	if origin == "" {
		return true
	}
	return origin == "http://"+g.trustedAuthority
}
