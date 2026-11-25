package modelserver

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reassay/configuration"
	"reassay/llm"
	"reassay/localtoken"
	"reassay/store"
	"reassay/telemetry"
	"time"
)

func _ra6ba246feAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6ba246feAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
func (s *Server) Handler() http.Handler {
	return s.recorder.Middleware("modelserver", s.mux)
}
func (s *Server) Token() string {
	return s.token
}
