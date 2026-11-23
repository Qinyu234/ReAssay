package mcpserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reassay/configuration"
	"reassay/executor"
	"reassay/localtoken"
	"reassay/modelserver"
	"reassay/persona"
	"reassay/store"
	"reassay/telemetry"
	"reassay/world"
)

type Config struct {
	Root               string
	DB                 string
	Token              string
	ModelURL           string
	ModelToken         string
	Provider           string
	Model              string
	ConfigurationsPath string
	PersonasPath       string
	Executor           *executor.Executor
	Now                func() time.Time
}

type Server struct {
	executor *executor.Executor
	world    *world.World
	chain    *world.Chain
	store    *store.Store
	token    string
	now      func() time.Time

	model          *modelserver.Client
	modelProvider  string
	modelModel     string
	configurations *configuration.Store
	personas       *persona.Catalog

	recorder *telemetry.Recorder

	mux *http.ServeMux
}

func New(cfg Config) (*Server, error) {
	if cfg.Executor == nil {
		return nil, errors.New("mcpserver: 必须给出执行器")
	}
	root := cfg.Root
	if root == "" {
		root = cfg.Executor.World().Root()
	}
	st, err := store.Open(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("mcpserver: 打开会话库：%w", err)
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	token := cfg.Token
	if token == "" {
		dir := filepath.Join(root, world.StateDir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			st.Close()
			return nil, fmt.Errorf("mcpserver: 建状态目录失败：%w", err)
		}
		token, err = localtoken.Ensure(dir)
		if err != nil {
			st.Close()
			return nil, fmt.Errorf("mcpserver: %w", err)
		}
	}
	recorder, err := telemetry.Open(filepath.Join(root, world.StateDir))
	if err != nil {
		st.Close()
		return nil, err
	}

	var model *modelserver.Client
	if strings.TrimSpace(cfg.ModelURL) != "" {
		model = &modelserver.Client{BaseURL: cfg.ModelURL, Token: cfg.ModelToken}
	}
	var configurations *configuration.Store
	if strings.TrimSpace(cfg.ConfigurationsPath) != "" {
		configurations, err = configuration.Open(cfg.ConfigurationsPath)
		if err != nil {
			recorder.Close()
			st.Close()
			return nil, fmt.Errorf("mcpserver: 打开配置库：%w", err)
		}
	}
	personasPath := strings.TrimSpace(cfg.PersonasPath)
	if personasPath == "" {
		personasPath = filepath.Join(root, world.StateDir, "personas.json")
	}
	personas, err := persona.Open(personasPath)
	if err != nil {
		if configurations != nil {
			configurations.Close()
		}
		recorder.Close()
		st.Close()
		return nil, fmt.Errorf("mcpserver: 打开人格库：%w", err)
	}
	s := &Server{
		executor: cfg.Executor,
		world:    cfg.Executor.World(),
		chain:    cfg.Executor.Chain(),
		store:    st, token: token, now: now,
		model: model, modelProvider: cfg.Provider, modelModel: cfg.Model,
		configurations: configurations,
		personas:       personas,
		recorder:       recorder,
	}
	s.mux = http.NewServeMux()
	s.mux.HandleFunc("GET /v1/health", s.handleHealth)
	s.mux.HandleFunc("GET /v1/sessions", s.handleSessionsList)
	s.mux.HandleFunc("POST /v1/sessions", s.handleSessionsCreate)
	s.mux.HandleFunc("GET /v1/sessions/{id}", s.handleSessionGet)
	s.mux.HandleFunc("POST /v1/sessions/{id}/append", s.handleSessionAppend)
	s.mux.HandleFunc("POST /v1/sessions/{id}/send", s.handleSessionSend)
	s.mux.HandleFunc("POST /v1/sessions/{id}/compact", s.handleSessionCompact)
	s.mux.HandleFunc("POST /v1/sessions/{id}/clear", s.handleSessionClear)
	s.mux.HandleFunc("POST /v1/sessions/{id}/kill", s.handleSessionKill)
	return s, nil
}

func (s *Server) Handler() http.Handler { return s.recorder.Middleware("mcpserver", s.mux) }

func (s *Server) Token() string { return s.token }

func (s *Server) Close() error {
	var closeErr error
	if s.configurations != nil {
		if err := s.configurations.Close(); err != nil {
			closeErr = err
		}
	}
	if err := s.store.Close(); err != nil && closeErr == nil {
		closeErr = err
	}
	if err := s.recorder.Close(); err != nil && closeErr == nil {
		closeErr = err
	}
	return closeErr
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.store.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	head, err := s.chain.Head()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"root":     s.world.Root(),
		"chain":    head,
		"sessions": len(sessions),
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
