package gateway

import (
	"fmt"
	"net"
	"net/http"
	"strings"
)

// SAFETY: this middleware runs first in the chain, before any credential is read.

const maxHostHeaderLen = 260

const localhostName = "localhost"

type HostAllow struct {
	authorities map[string]bool
	names       map[string]bool
}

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

func (a *HostAllow) allows(authority string) bool {
	if authority == "" || len(authority) > maxHostHeaderLen {
		return false
	}
	return a.authorities[strings.ToLower(authority)]
}

type OriginPolicy struct {
	allow *HostAllow
}

func NewOriginPolicy(allow *HostAllow) OriginPolicy { return OriginPolicy{allow: allow} }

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

func (s *Server) hardened(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.host.allows(r.Host) {
			// SAFETY: rebinding gate. Detail deliberately omits the offending value:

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

func originOptional(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	return r.Header.Get(headerOrigin) == ""
}

func remoteIsLoopback(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
