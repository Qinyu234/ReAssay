package api

import (
	"context"
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/kernel/provider"
	"reassay/internal/alt/kernel/secret"
	"reassay/internal/alt/kernel/tape"
	"reassay/internal/alt/user/project"
	"reassay/internal/alt/user/telemetry"
	"reassay/internal/alt/user/workspace"
)

const defaultTurnRunDeadline = 120 * time.Second

func New(options Options) (*Server, error) {
	if strings.TrimSpace(options.Root) == "" {
		return nil, errors.New("api: root is required")
	}
	if options.Token == "" {
		return nil, errors.New("api: token is required")
	}
	deadline := options.TurnRunDeadline
	if deadline <= 0 {
		deadline = defaultTurnRunDeadline
	}
	version := options.Version
	if version == "" {
		version = "dev"
	}
	store, err := journal.Open(options.Root)
	if err != nil {
		return nil, errors.New("api: authoritative store is unavailable")
	}
	vault, err := secret.OpenVault(store.Dir())
	if err != nil {
		_ = store.Close()
		return nil, errors.New("api: secret vault is unavailable")
	}
	workspaces, err := workspace.New(store)
	if err != nil {
		_ = vault.Close()
		_ = store.Close()
		return nil, errors.New("api: workspace service is unavailable")
	}
	configurations, err := configuration.New(store)
	if err != nil {
		_ = workspaces.Close()
		_ = vault.Close()
		_ = store.Close()
		return nil, errors.New("api: configuration service is unavailable")
	}
	configurations.SetSecretValidator(func(ctx context.Context, caller access.Caller, settings configuration.ProviderSettings) error {
		return vault.ValidateRef(ctx, caller, settings.SecretRef, settings.BaseURL)
	})
	projects, err := project.New(store, workspaces, configurations)
	if err != nil {
		_ = workspaces.Close()
		_ = vault.Close()
		_ = store.Close()
		return nil, errors.New("api: project service is unavailable")
	}
	providers := provider.NewFactoryWithVault(vault, access.Owner("local-owner"))
	tapes, err := tape.New(store, configurations, providers)
	if err != nil {
		_ = workspaces.Close()
		_ = vault.Close()
		_ = store.Close()
		return nil, errors.New("api: session service is unavailable")
	}
	tapes.SetProjectValidator(func(ctx context.Context, caller access.Caller, projectID string) error {
		_, err := projects.Get(ctx, caller, projectID)
		return err
	})
	tapes.SetWorkspaceValidator(func(ctx context.Context, caller access.Caller, workspaceID string) error {
		_, err := workspaces.Get(ctx, caller, workspaceID)
		return err
	})
	recorder, err := telemetry.New(telemetry.Options{Root: store.Dir(), OTLPEndpoint: os.Getenv("REASSAY_OTLP_ENDPOINT"), ServiceVersion: version})
	if err != nil {
		_ = workspaces.Close()
		_ = vault.Close()
		_ = store.Close()
		return nil, errors.New("api: telemetry is unavailable")
	}
	if authorization := os.Getenv("REASSAY_OTLP_AUTHORIZATION"); authorization != "" {
		recorder.SetHeader("Authorization", authorization)
	}
	server := &Server{token: options.Token, version: version, turnRunDeadline: deadline, store: store, vault: vault, workspaces: workspaces, projects: projects, configurations: configurations, tapes: tapes, telemetry: recorder}
	server.handler = server.buildHandler()
	return server, nil
}

func (s *Server) Handler() http.Handler {
	return s.handler
}

func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		if s.telemetry != nil {
			s.closeErr = s.telemetry.Close()
		}
		if s.workspaces != nil {
			_ = s.workspaces.Close()
		}
		if s.vault != nil {
			if err := s.vault.Close(); err != nil && s.closeErr == nil {
				s.closeErr = err
			}
		}
		if s.store != nil {
			if err := s.store.Close(); err != nil && s.closeErr == nil {
				s.closeErr = err
			}
		}
	})
	return s.closeErr
}

func (s *Server) buildHandler() http.Handler {
	core := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				writeFailure(w, failure("internal", http.StatusInternalServerError, "The request could not be completed."))
			}
		}()
		s.serveHTTP(w, r)
	})
	return telemetry.Middleware(s.telemetry, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		setSecurityHeaders(w)
		if !allowedHost(r.Host) {
			writeFailure(w, failure("forbidden", http.StatusForbidden, "The request host is not allowed."))
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			if !s.authorized(r) {
				writeFailure(w, failure("unauthorized", http.StatusUnauthorized, "A valid local token is required."))
				return
			}
			ctx := contextWithCaller(r.Context(), access.Owner("local-owner"))
			core.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		core.ServeHTTP(w, r)
	}))
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
}

func (s *Server) authorized(r *http.Request) bool {
	headerToken := r.Header.Get("X-ReAssay-Token")
	authorization := r.Header.Get("Authorization")
	bearerToken := ""
	if len(authorization) >= 7 && strings.EqualFold(authorization[:7], "Bearer ") {
		bearerToken = authorization[7:]
	}
	if headerToken != "" && constantTimeEqual(headerToken, s.token) {
		return true
	}
	return bearerToken != "" && constantTimeEqual(bearerToken, s.token)
}

func constantTimeEqual(left, right string) bool {
	if len(left) != len(right) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(left), []byte(right)) == 1
}

func allowedHost(raw string) bool {
	if raw == "" || strings.TrimSpace(raw) != raw || strings.ContainsAny(raw, "/\\@") {
		return false
	}
	for index := 0; index < len(raw); index++ {
		if raw[index] <= 0x20 || raw[index] == 0x7f {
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

func validPort(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	port, err := strconv.Atoi(value)
	return err == nil && port > 0 && port <= 65535
}
