package api

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"reassay/internal/kernel/configuration"
	"reassay/internal/kernel/journal"
	"reassay/internal/kernel/provider"
	"reassay/internal/kernel/secret"
	"reassay/internal/kernel/tape"
	"reassay/internal/user/experiment"
	"reassay/internal/user/project"
	"reassay/internal/user/telemetry"
	"reassay/internal/user/workspace"
)

const defaultTurnRunDeadline = 120 * time.Second

type Options struct {
	Root            string
	Token           string
	Version         string
	TurnRunDeadline time.Duration
}

type Server struct {
	root           string
	store          *journal.Store
	workspaces     *workspace.Service
	projects       *project.Service
	configurations *configuration.Service
	sessions       *tape.Service
	experiments    *experiment.Service
	vault          *secret.Vault
	spans          *telemetry.Writer
	token          string
	version        string
	turnRunDeadline time.Duration
	handler        http.Handler
}

func New(in Options) (*Server, error) {
	if in.Root == "" {
		return nil, errors.New("api: root is required")
	}
	if in.Token == "" {
		return nil, errors.New("api: token is required")
	}
	absolute, err := filepath.Abs(in.Root)
	if err != nil {
		return nil, errors.New("api: resolve root failed")
	}
	if err := os.MkdirAll(absolute, 0o700); err != nil {
		return nil, errors.New("api: create root failed")
	}
	dataDir := filepath.Join(absolute, ".reassay")
	store, err := journal.Open(dataDir)
	if err != nil {
		return nil, errors.New("api: open journal failed")
	}
	workspaces, err := workspace.New(store)
	if err != nil {
		_ = store.Close()
		return nil, errors.New("api: initialise workspace service failed")
	}
	configurations, err := configuration.New(store)
	if err != nil {
		_ = store.Close()
		return nil, errors.New("api: initialise configuration service failed")
	}
	projects, err := project.New(store, workspaces)
	if err != nil {
		_ = store.Close()
		return nil, errors.New("api: initialise project service failed")
	}
	projects.SetConfigurations(configurations)
	providers := provider.NewFactory()
	sessions, err := tape.New(store, configurations, workspaces, projects, providers)
	if err != nil {
		_ = store.Close()
		return nil, errors.New("api: initialise session service failed")
	}
	experiments, err := experiment.New(workspaces)
	if err != nil {
		_ = store.Close()
		return nil, errors.New("api: initialise experiment service failed")
	}
	spans, err := telemetry.NewWriter(absolute)
	if err != nil {
		_ = store.Close()
		return nil, errors.New("api: initialise telemetry failed")
	}
	deadline := in.TurnRunDeadline
	if deadline <= 0 {
		deadline = defaultTurnRunDeadline
	}
	version := in.Version
	if version == "" {
		version = "dev"
	}
	server := &Server{
		root:            absolute,
		store:           store,
		workspaces:      workspaces,
		projects:        projects,
		configurations:  configurations,
		sessions:        sessions,
		experiments:     experiments,
		vault:           secret.NewVault(),
		spans:           spans,
		token:           in.Token,
		version:         version,
		turnRunDeadline: deadline,
	}
	server.handler = server.buildHandler()
	return server, nil
}

func (s *Server) Close() error {
	var errs []error
	if s.spans != nil {
		if err := s.spans.Close(); err != nil {
			errs = append(errs, errors.New("api: close span journal failed"))
		}
	}
	if s.store != nil {
		if err := s.store.Close(); err != nil {
			errs = append(errs, errors.New("api: close journal failed"))
		}
	}
	return errors.Join(errs...)
}
