package modelserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"reassay/configuration"
	"reassay/llm"
	"reassay/localtoken"
	"reassay/store"
	"reassay/telemetry"
)

type Config struct {
	Root                string
	SessionDB           string
	Client              *llm.Client
	Seats               int
	Now                 func() time.Time
	ConfigurationsPath  string
	ProviderEndpoints   []string
	ProviderCredentials map[string]string
}

type Server struct {
	root           string
	client         *llm.Client
	seats          int
	now            func() time.Time
	token          string
	mux            *http.ServeMux
	configurations *configuration.Store
	sessions       *store.Store
	recorder       *telemetry.Recorder
	endpoints      *endpointPolicy
	locks          *sessionLocks
	flights        *flightRegistry
	usage          *ledger
	closers        []io.Closer
}

type infrastructure struct {
	configurations *configuration.Store
	sessions       *store.Store
	recorder       *telemetry.Recorder
	token          string
}

func DefaultRoot() string {
	if home := os.Getenv("REASSAY_HOME"); home != "" {
		return filepath.Join(home, "modelserver")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(os.TempDir(), "reassay", "modelserver")
	}
	return filepath.Join(home, ".reassay", "modelserver")
}

func New(cfg Config) (*Server, error) {
	root, err := stateRoot(cfg.Root)
	if err != nil {
		return nil, err
	}
	infra, err := openInfrastructure(cfg, root)
	if err != nil {
		return nil, err
	}
	endpoints, err := newEndpointPolicy(cfg)
	if err != nil {
		infra.close()
		return nil, err
	}
	s := &Server{
		root: root, client: defaultClient(cfg.Client), seats: defaultSeats(cfg.Seats),
		now: defaultClock(cfg.Now), token: infra.token, configurations: infra.configurations,
		sessions: infra.sessions, recorder: infra.recorder, endpoints: endpoints,
		locks: newSessionLocks(), flights: newFlightRegistry(), usage: &ledger{path: filepath.Join(root, "usage.jsonl")},
		closers: []io.Closer{infra.sessions, infra.configurations, infra.recorder},
	}
	s.registerRoutes()
	return s, nil
}

func stateRoot(configured string) (string, error) {
	root := configured
	if root == "" {
		root = DefaultRoot()
	}
	if err := os.MkdirAll(filepath.Join(root, "requests"), 0o700); err != nil {
		return "", fmt.Errorf("modelserver: failed to create state directory %s: %w", root, err)
	}
	return root, nil
}

func configurationPath(cfg Config, root string) string {
	if cfg.ConfigurationsPath != "" {
		return cfg.ConfigurationsPath
	}
	return filepath.Join(filepath.Dir(root), "configurations.json")
}

func sessionDBPath(cfg Config) string {
	if cfg.SessionDB != "" {
		return cfg.SessionDB
	}
	if cfg.Root != "" {
		return filepath.Join(cfg.Root, "sessions.db")
	}
	return filepath.Join(store.Home(), "reassay.db")
}

func openInfrastructure(cfg Config, root string) (infra infrastructure, err error) {
	defer func() {
		if err != nil {
			infra.close()
		}
	}()
	var configErr, sessionErr, tokenErr, recorderErr error
	infra.configurations, configErr = configuration.Open(configurationPath(cfg, root))
	infra.sessions, sessionErr = openSessions(sessionDBPath(cfg))
	infra.token, tokenErr = localtoken.Ensure(root)
	infra.recorder, recorderErr = telemetry.Open(root)
	err = errors.Join(configErr, sessionErr, tokenErr, recorderErr)
	return infra, err
}

func openSessions(path string) (*store.Store, error) {
	sessions, err := store.Open(path)
	if err != nil {
		return nil, fmt.Errorf("modelserver: failed to open session store %s: %w", path, err)
	}
	return sessions, nil
}

func (i *infrastructure) close() {
	_ = closeStore(i.sessions)
	_ = closeConfigurations(i.configurations)
	_ = closeRecorder(i.recorder)
}

func defaultClient(client *llm.Client) *llm.Client {
	if client != nil {
		return client
	}
	return llm.NewClient()
}

func defaultSeats(seats int) int {
	if seats > 0 {
		return seats
	}
	return 4
}

func defaultClock(now func() time.Time) func() time.Time {
	if now != nil {
		return now
	}
	return time.Now
}

func (s *Server) Close() error {
	if len(s.closers) == 0 {
		return nil
	}
	errs := make([]error, 0, len(s.closers))
	for _, closer := range s.closers {
		errs = append(errs, closer.Close())
	}
	return errors.Join(errs...)
}

func (s *Server) Handler() http.Handler { return s.recorder.Middleware("modelserver", s.mux) }

func (s *Server) Token() string { return s.token }

func (s *Server) Root() string { return s.root }

func (s *Server) require(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "accepts GET and POST only")
		return false
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "Authorization: Bearer <token> is required")
		return false
	}
	return true
}

func (s *Server) gateFor(provider string) chan struct{} {
	s.flights.mu.Lock()
	defer s.flights.mu.Unlock()
	gate, ok := s.flights.gates[provider]
	if !ok {
		gate = make(chan struct{}, s.seats)
		s.flights.gates[provider] = gate
	}
	return gate
}

func (s *Server) takeSeat(ctx context.Context, provider string) (func(), error) {
	gate := s.gateFor(provider)
	select {
	case gate <- struct{}{}:
		return func() { <-gate }, nil
	case <-ctx.Done():
		return nil, wrapFail(errTimeout, ctx.Err(), "timed out waiting for a provider seat")
	}
}
