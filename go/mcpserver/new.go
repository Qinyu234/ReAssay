package mcpserver

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"reassay/configuration"
	"reassay/localtoken"
	"reassay/modelserver"
	"reassay/persona"
	"reassay/store"
	"reassay/telemetry"
	"reassay/world"
)

func New(cfg Config) (*Server, error) {
	if cfg.Executor == nil {
		return nil, errors.New("mcpserver: an executor is required")
	}
	root := cfg.Root
	if root == "" {
		root = cfg.Executor.World().Root()
	}
	st, err := store.Open(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("mcpserver: open session store: %w", err)
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	token, err := ensureToken(root, cfg.Token)
	if err != nil {
		st.Close()
		return nil, err
	}
	recorder, err := telemetry.Open(filepath.Join(root, world.StateDir))
	if err != nil {
		st.Close()
		return nil, err
	}
	model := optionalModel(cfg.ModelURL, cfg.ModelToken)
	configurations, err := openConfigurations(cfg.ConfigurationsPath)
	if err != nil {
		recorder.Close()
		st.Close()
		return nil, err
	}
	personas, err := openPersonas(root, cfg.PersonasPath)
	if err != nil {
		if configurations != nil {
			configurations.Close()
		}
		recorder.Close()
		st.Close()
		return nil, err
	}
	s := &Server{
		executor: cfg.Executor, world: cfg.Executor.World(), chain: cfg.Executor.Chain(),
		store: st, token: token, now: now, model: model,
		modelProvider: cfg.Provider, modelModel: cfg.Model,
		configurations: configurations, personas: personas, recorder: recorder,
	}
	s.registerRoutes()
	return s, nil
}

func ensureToken(root, token string) (string, error) {
	if token != "" {
		return token, nil
	}
	dir := filepath.Join(root, world.StateDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("mcpserver: failed to create state directory: %w", err)
	}
	token, err := localtoken.Ensure(dir)
	if err != nil {
		return "", fmt.Errorf("mcpserver: %w", err)
	}
	return token, nil
}

func optionalModel(url, token string) *modelserver.Client {
	if strings.TrimSpace(url) == "" {
		return nil
	}
	return &modelserver.Client{BaseURL: url, Token: token}
}

func openConfigurations(path string) (*configuration.Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, nil
	}
	store, err := configuration.Open(path)
	if err != nil {
		return nil, fmt.Errorf("mcpserver: open configuration store: %w", err)
	}
	return store, nil
}

func openPersonas(root, path string) (*persona.Catalog, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		path = filepath.Join(root, world.StateDir, "personas.json")
	}
	catalog, err := persona.Open(path)
	if err != nil {
		return nil, fmt.Errorf("mcpserver: open persona catalog: %w", err)
	}
	return catalog, nil
}
