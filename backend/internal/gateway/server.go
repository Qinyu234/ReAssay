package gateway

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// Server is the loopback gateway: Host/Origin hardening, dual-plane auth, one
// dispatch table, JSON-RPC over POST /rpc, and SSE over GET /rpc/events.
//
// Everything is a value handed in at construction (style.md §5.10: config parsed
// once at boot, passed down). The server never reads the environment and never
// mints its own entropy or clock; both are injected.
type Server struct {
	backend Backend
	routes  *Routes
	admin   AdminToken
	hub     *Hub
	log     *slog.Logger
	host    *HostAllow
	origin  OriginPolicy
	cross   crossOriginGate
	now     func() time.Time
	sseWait time.Duration
}

// Options is the boot configuration for New. Zero values are invalid for
// Backend/Admin/Logger/Port; New refuses rather than guessing.
type Options struct {
	// Backend receives every dispatched method.
	Backend Backend
	// Admin is the per-boot human-plane token.
	Admin AdminToken
	// Port is the port the listener will bind. It must be the real bound port
	// (bind :0, learn the port, then construct), because the Host allowlist names
	// exactly that authority and nothing else.
	Port int
	// Logger receives structured decision logs. Required: a gateway with no logger
	// silently drops the audit trail.
	Logger *slog.Logger
	// Now is the injected clock.
	Now func() time.Time
	// SSEHold is the idle interval before the SSE keepalive comment. Zero means
	// DefaultSSEKeepalive.
	SSEHold time.Duration
}

// DefaultSSEKeepalive is the idle interval before a keepalive frame, so dead
// peers and buffering proxies are detected.
const DefaultSSEKeepalive = 15 * time.Second

// New builds a server. Every validation failure is a boot-time configuration
// defect, so it returns an error rather than degrading to an insecure default.
func New(opts Options) (*Server, error) {
	if opts.Backend == nil {
		return nil, fmt.Errorf("gateway: no backend")
	}
	if !opts.Admin.Valid() {
		return nil, fmt.Errorf("gateway: admin token is missing or the wrong width")
	}
	if opts.Logger == nil {
		return nil, fmt.Errorf("gateway: no logger")
	}
	if opts.Now == nil {
		return nil, fmt.Errorf("gateway: no clock injected")
	}
	allow, err := NewHostAllow(opts.Port)
	if err != nil {
		return nil, err
	}
	keepalive := opts.SSEHold
	if keepalive <= 0 {
		keepalive = DefaultSSEKeepalive
	}
	s := &Server{
		backend: opts.Backend,
		routes:  NewRoutes(),
		admin:   opts.Admin,
		hub:     NewHub(opts.Now),
		log:     opts.Logger,
		host:    allow,
		origin:  NewOriginPolicy(allow),
		cross:   newCrossOriginGate(fmt.Sprintf("http://127.0.0.1:%d", opts.Port)),
		now:     opts.Now,
		sseWait: keepalive,
	}
	opts.Logger.Info("gateway routes", "summary", s.routes.String())
	return s, nil
}

// Routes exposes the routing table for boot logging and the README table.
func (s *Server) Routes() *Routes { return s.routes }

// Hub exposes the notification fan-out so producers can publish.
func (s *Server) Hub() *Hub { return s.hub }

// AdminToken returns the per-boot token. The daemon prints it once at boot;
// nothing in the request path reads it except the auth gate.
func (s *Server) AdminToken() AdminToken { return s.admin }

// Handler returns the fully wrapped http.Handler (hardening outermost).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/rpc", http.HandlerFunc(s.handleRPC))
	mux.Handle("/rpc/events", http.HandlerFunc(s.handleEvents))
	mux.HandleFunc("/healthz", s.handleHealth)
	return s.hardened(mux)
}

// Serve starts an http.Server on the given listener and blocks until ctx is done.
//
// The listener is passed in (not an address string) so the caller owns the bind
// and can learn the ephemeral port before New.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	srv := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// A shutdown error is logged, not returned: the process is exiting anyway.
		if err := srv.Shutdown(shutdownCtx); err != nil {
			s.log.Warn("gateway shutdown incomplete", "err", err)
		}
		return nil
	case err := <-errCh:
		if err == http.ErrServerClosed {
			return nil
		}
		return fmt.Errorf("gateway serve: %w", err)
	}
}

// handleHealth is the only unauthenticated route: the supervisor uses it to learn
// the process is up. It reveals nothing beyond liveness and the route count.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, nil, newError(ErrBadEnvelope))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "routes": len(s.routes.All())})
}

// handleRPC is the single JSON-RPC entry point.
func (s *Server) handleRPC(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, nil, newError(ErrBadEnvelope))
		return
	}
	body, readErr := readBounded(r.Body)
	if readErr != nil {
		writeError(w, http.StatusOK, nil, readErr)
		return
	}
	req, parseErr := ParseRequest(body)
	if parseErr != nil {
		// The id may be unknowable on a malformed envelope; ErrorResponse echoes
		// null, which the contract's shape allows.
		writeError(w, http.StatusOK, nil, parseErr)
		return
	}
	status, resp := s.dispatch(r.Context(), req, r)
	writeJSON(w, status, resp)
}

// dispatch routes one validated request: plane check, then method, then exactly
// one backend call. It returns the HTTP status and the response envelope.
func (s *Server) dispatch(ctx context.Context, req *Request, r *http.Request) (int, Response) {
	route, ok := s.routes.Lookup(req.Method)
	if !ok {
		return http.StatusOK, ErrorResponse(req.ID, errorf(ErrUnknownMethod, "method", req.Method))
	}
	if err := s.authorize(route, req.Params, r); err != nil {
		// 403 for credential/plane failures: these are refused before dispatch, so
		// a method's own contract errors stay at 200.
		s.log.Debug("gateway refused request", "method", req.Method, "plane", route.Plane.String(), "err", err.Code)
		return http.StatusForbidden, ErrorResponse(req.ID, err)
	}
	result, err := s.invoke(ctx, req.Method, req.Params)
	if err != nil {
		return http.StatusOK, ErrorResponse(req.ID, mapError(err))
	}
	return http.StatusOK, ResultResponse(req.ID, result)
}

// mapError converts a backend error to a contract error. A backend returning a
// plain Go error is a backend bug; it surfaces as ErrInternal with no detail (the
// message could contain a path or a secret).
func mapError(err error) *Error {
	if e, ok := asError(err); ok {
		return e
	}
	return newError(ErrInternal)
}
