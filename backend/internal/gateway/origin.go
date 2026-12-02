package gateway

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

// This file is the DNS-rebinding / CSRF gate. Loopback binding alone is not a
// defence: a page on any origin can POST to 127.0.0.1, and a hostile DNS name
// can resolve to 127.0.0.1 (rebinding). Both are closed here, before routing.
//
// invariant (exact match only): the Host header must be exactly one of the
// allowlist entries, byte for byte, after lowercasing and nothing else. There is
// no suffix matching, no wildcard, no IDN folding, and no "strip the port and
// retry" fallback — the only normalisation is ASCII lowercasing, because Host is
// case-insensitive by RFC 7230 but "127.0.0.1.evil.com" is a different name.
//
// SAFETY: this middleware runs first in the chain, before any credential is read.

// maxHostHeaderLen bounds the Host header so a hostile client cannot make the
// comparison walk a megabyte. DNS names are capped at 253 octets; 253 + ":" + 5
// digits covers any legal authority.
const maxHostHeaderLen = 260

// localhostName is the only host name (besides the bare IP literal) accepted.
const localhostName = "localhost"

// HostAllow is the exact-match allowlist. Both the bare IP and `localhost` are
// accepted on the bound port; nothing else is, in any case variant.
type HostAllow struct {
	authorities map[string]bool // lowercased "host:port"
	names       map[string]bool // lowercased bare host, for a wildcard-port match
}

// NewHostAllow builds an allowlist for the port the listener actually bound, per
// protocol_authority.md item 9 ("a strict Host check against the actually bound
// addr"). port must be the real ephemeral port, never 0 — a wildcard port would
// let any local dev server pass the gate.
func NewHostAllow(port int) (*HostAllow, error) {
	if port <= 0 || port > 65535 {
		return nil, fmt.Errorf("host allowlist: port %d is not a bound port: %w", port, ErrBootConfig)
	}
	hosts := []string{"127.0.0.1", "[::1]", localhostName}
	a := &HostAllow{authorities: make(map[string]bool, len(hosts)), names: make(map[string]bool, len(hosts))}
	for _, h := range hosts {
		a.authorities[fmt.Sprintf("%s:%d", h, port)] = true
		a.names[h] = true
	}
	return a, nil
}

// Port returns the port the allowlist was built for (0 for the zero value).
func (a *HostAllow) Port() int {
	for authority := range a.authorities {
		if i := strings.LastIndexByte(authority, ':'); i > 0 {
			var p int
			if _, err := fmt.Sscanf(authority[i+1:], "%d", &p); err == nil {
				return p
			}
		}
	}
	return 0
}

// allows reports whether an authority is exactly allowlisted.
//
// The comparison is: lowercase, then exact map hit. A trailing dot
// ("localhost.") is a different name in the map and is refused; a port trick
// ("127.0.0.1.evil.com") cannot be expressed as a map hit; an IDN lookalike is a
// different byte sequence. This is the whole policy, and it is intentionally
// dumb — cleverness here is how rebinding bugs ship.
func (a *HostAllow) allows(authority string) bool {
	if authority == "" || len(authority) > maxHostHeaderLen {
		return false
	}
	return a.authorities[strings.ToLower(authority)]
}

// OriginPolicy validates Origin against the same allowlist.
//
// A same-origin browser request may omit Origin for GET/HEAD; for the RPC POST we
// require it to be present and allowlisted, because a missing Origin is exactly
// what a non-browser attacker sends and we do not need to support that shape from
// a browser. Non-browser clients (the agent plane over stdio) never reach this
// HTTP surface.
type OriginPolicy struct {
	allow *HostAllow
}

// NewOriginPolicy builds the origin gate for the same bound port.
func NewOriginPolicy(allow *HostAllow) OriginPolicy { return OriginPolicy{allow: allow} }

// check validates an Origin header value. The accepted form is exactly
// "http://<allowlisted-authority>" with no path, no trailing slash, no userinfo.
//
// An empty Origin is rejected HERE. Whether an absent header is tolerable is a
// per-method decision made by hardened(), not by this predicate: the SSE GET may
// omit it (a same-origin fetch/EventSource GET is not required to send one), while
// every unsafe method must present it. Keeping the two decisions separate means the
// fuzz target can assert this predicate's exact-match invariant on its own.
func (o OriginPolicy) check(origin string) bool {
	if origin == "" {
		return false
	}
	const scheme = "http://"
	if !strings.HasPrefix(origin, scheme) {
		return false
	}
	rest := origin[len(scheme):]
	if rest == "" || strings.ContainsAny(rest, "/?#@") {
		return false
	}
	return o.allow.allows(rest)
}

// hardened is the middleware chain applied to every RPC route: Host allowlist,
// then Origin allowlist, then the stdlib cross-origin gate.
//
// Order matters: Host is checked first so a rebinding request never reaches the
// Origin logic, and all three run before auth so a rejected request never causes a
// credential comparison.
func (s *Server) hardened(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.host.allows(r.Host) {
			// SAFETY: rebinding gate. Detail deliberately omits the offending value:
			// it is attacker-controlled and would be reflected into logs.
			rejectRequest(w)
			return
		}
		if !s.origin.check(r.Header.Get(headerOrigin)) && !originOptional(r) {
			rejectRequest(w)
			return
		}
		if !s.cross.allows(r) {
			rejectRequest(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// originOptional reports whether a request may legitimately omit Origin.
//
// Only the SSE/health GET may: a same-origin EventSource or fetch GET is not
// required to send the header, and refusing it would break the notification channel
// for real clients. Every unsafe method must present an allowlisted Origin, which is
// the CSRF gate proper — a hostile page always sends one and is rejected by check().
func originOptional(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	return r.Header.Get(headerOrigin) == ""
}

// remoteIsLoopback reports whether the TCP peer is the loopback interface. This is
// belt-and-braces: the listener already binds 127.0.0.1, but a misconfigured bind
// must not silently become a network service.
func remoteIsLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
