package api

import (
	"context"
	"crypto/subtle"
	"net"
	"net/http"
	"strconv"
	"strings"

	"reassay/internal/kernel/access"
)

const securityPolicy = "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'"

type callerContextKey struct{}

func requestGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, values := range r.URL.Query() {
			if len(values) > 1 {
				writeAPIError(w, failureInvalidInput)
				return
			}
		}
		if unsafeRequestPath(r.URL.Path) {
			writeAPIError(w, failureInvalidInput)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func unsafeRequestPath(path string) bool {
	if path == "" || strings.Contains(path, "\\") || strings.Contains(path, "//") || strings.ContainsRune(path, 0) {
		return true
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == ".." {
			return true
		}
	}
	return false
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Content-Security-Policy", securityPolicy)
		header.Set("X-Content-Type-Options", "nosniff")
		header.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func hostGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !allowedHost(r.Host) {
			writeAPIError(w, failureForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func allowedHost(raw string) bool {
	if raw == "" || strings.TrimSpace(raw) != raw || strings.ContainsAny(raw, "/\\@") {
		return false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] <= 0x20 || raw[i] == 0x7f {
			return false
		}
	}
	if strings.HasPrefix(raw, "[") {
		if raw == "[::1]" {
			return true
		}
		host, port, err := net.SplitHostPort(raw)
		return err == nil && host == "::1" && validPort(port)
	}
	if strings.Contains(raw, "]") || strings.Count(raw, ":") > 1 {
		return false
	}
	hostname := raw
	if strings.Contains(raw, ":") {
		var port string
		hostname, port, _ = strings.Cut(raw, ":")
		if !validPort(port) {
			return false
		}
	}
	if strings.HasSuffix(hostname, ".") {
		return false
	}
	hostname = strings.ToLower(hostname)
	if hostname == "localhost" {
		return true
	}
	ip := net.ParseIP(hostname)
	return ip != nil && ip.Equal(net.ParseIP("127.0.0.1"))
}

func validPort(port string) bool {
	if port == "" {
		return false
	}
	for i := 0; i < len(port); i++ {
		if port[i] < '0' || port[i] > '9' {
			return false
		}
	}
	value, err := strconv.Atoi(port)
	return err == nil && value > 0 && value <= 65535
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api" && !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if !s.tokenMatches(r) {
			writeAPIError(w, failureUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), callerContextKey{}, access.Owner("local-owner"))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) tokenMatches(r *http.Request) bool {
	matched := 0
	if authorization := r.Header.Get("Authorization"); len(authorization) >= 7 && strings.EqualFold(authorization[:7], "Bearer ") {
		candidate := authorization[7:]
		matched |= subtle.ConstantTimeCompare([]byte(candidate), []byte(s.token))
	}
	if candidate := r.Header.Get("X-ReAssay-Token"); candidate != "" {
		matched |= subtle.ConstantTimeCompare([]byte(candidate), []byte(s.token))
	}
	return matched == 1
}

func callerFromContext(ctx context.Context) access.Caller {
	if caller, ok := ctx.Value(callerContextKey{}).(access.Caller); ok {
		return caller
	}
	return access.Caller{Subject: "unauthenticated"}
}

func (s *Server) withTurnDeadline(r *http.Request) (*http.Request, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(r.Context(), s.turnRunDeadline)
	return r.WithContext(ctx), cancel
}
