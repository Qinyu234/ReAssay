package gateway

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"
)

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

type Options struct {
	Backend Backend

	Admin AdminToken

	Port int

	Logger *slog.Logger

	Now func() time.Time

	SSEHold time.Duration
}

const DefaultSSEKeepalive = 15 * time.Second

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

func (s *Server) Routes() *Routes { return s.routes }

func (s *Server) Hub() *Hub { return s.hub }

func (s *Server) AdminToken() AdminToken { return s.admin }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/rpc", http.HandlerFunc(s.handleRPC))
	mux.Handle("/rpc/events", http.HandlerFunc(s.handleEvents))
	mux.HandleFunc("/healthz", s.handleHealth)
	return s.hardened(mux)
}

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

		if err := srv.Shutdown(shutdownCtx); err != nil {
			s.log.Warn("gateway shutdown incomplete", "err", err)
		}
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("gateway serve: %w", err)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeError(w, http.StatusMethodNotAllowed, nil, newError(ErrBadEnvelope))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "routes": len(s.routes.All())})
}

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

		writeError(w, http.StatusOK, nil, parseErr)
		return
	}
	status, resp := s.dispatch(r.Context(), req, r)
	writeJSON(w, status, resp)
}

func (s *Server) dispatch(ctx context.Context, req *Request, r *http.Request) (int, Response) {
	route, ok := s.routes.Lookup(req.Method)
	if !ok {
		return http.StatusOK, ErrorResponse(req.ID, errorf(ErrUnknownMethod, "method", req.Method))
	}
	if err := s.authorize(route, req.Params, r); err != nil {

		s.log.Debug("gateway refused request", "method", req.Method, "plane", route.Plane.String(), "err", err.Code)
		return http.StatusForbidden, ErrorResponse(req.ID, err)
	}
	result, err := s.invoke(ctx, req.Method, req.Params)
	if err != nil {
		return http.StatusOK, ErrorResponse(req.ID, mapError(err))
	}
	return http.StatusOK, ResultResponse(req.ID, result)
}

func mapError(err error) *Error {
	if e, ok := asError(err); ok {
		return e
	}
	return newError(ErrInternal)
}
