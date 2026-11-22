package modelserver

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"reassay/llm"
	"reassay/localtoken"
)

type Config struct {
	Root   string
	Client *llm.Client
	Seats  int
	Now    func() time.Time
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

type Server struct {
	root   string
	client *llm.Client
	seats  int
	now    func() time.Time
	token  string
	mux    *http.ServeMux

	mu     sync.Mutex
	gates  map[string]chan struct{}
	flight map[string]*flight
	usage  *ledger
}

type flight struct {
	done    chan struct{}
	receipt *Receipt
	err     error
}

func New(cfg Config) (*Server, error) {
	root := cfg.Root
	if root == "" {
		root = DefaultRoot()
	}
	if err := os.MkdirAll(filepath.Join(root, "requests"), 0o700); err != nil {
		return nil, fmt.Errorf("modelserver: 建状态目录 %s 失败：%w", root, err)
	}
	client := cfg.Client
	if client == nil {
		client = llm.NewClient()
	}
	seats := cfg.Seats
	if seats <= 0 {
		seats = 4
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	token, err := localtoken.Ensure(root)
	if err != nil {
		return nil, err
	}
	s := &Server{
		root:   root,
		client: client,
		seats:  seats,
		now:    now,
		token:  token,
		gates:  map[string]chan struct{}{},
		flight: map[string]*flight{},
	}
	s.usage = &ledger{path: filepath.Join(root, "usage.jsonl")}
	s.mux = http.NewServeMux()
	s.mux.HandleFunc("/v1/health", s.handleHealth)
	s.mux.HandleFunc("/v1/chat", s.handleChat)
	s.mux.HandleFunc("/v1/usage", s.handleUsage)
	return s, nil
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Token() string { return s.token }

func (s *Server) Root() string { return s.root }

func (s *Server) require(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "只接受 GET 与 POST")
		return false
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在状态目录的 token 文件里")
		return false
	}
	return true
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "只接受 GET")
		return
	}
	s.mu.Lock()
	inUse := 0
	for _, gate := range s.gates {
		inUse += len(gate)
	}
	running := len(s.flight)
	s.mu.Unlock()

	total, err := s.usage.count()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"seats":    s.seats,
		"in_use":   inUse,
		"running":  running,
		"requests": total,
		"root":     s.root,
	})
}

func (s *Server) handleUsage(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	lines, err := s.usage.tail(20)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	total, err := s.usage.count()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": total, "recent": lines})
}

func (s *Server) gateFor(provider string) chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	gate, ok := s.gates[provider]
	if !ok {
		gate = make(chan struct{}, s.seats)
		s.gates[provider] = gate
	}
	return gate
}

func (s *Server) takeSeat(ctx context.Context, provider string) (func(), error) {
	gate := s.gateFor(provider)
	select {
	case gate <- struct{}{}:
		return func() { <-gate }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("等 %s 的座位时超时：%w", provider, ctx.Err())
	}
}

type ledger struct {
	path string
	mu   sync.Mutex
}

func (l *ledger) append(line UsageLine) error {
	raw, err := json.Marshal(line)
	if err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("modelserver: 打不开账本 %s：%w", l.path, err)
	}
	defer f.Close()
	if _, err := f.Write(append(raw, '\n')); err != nil {
		return fmt.Errorf("modelserver: 写账本失败：%w", err)
	}
	return nil
}

func (l *ledger) count() (int, error) {
	raw, err := os.ReadFile(l.path)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("modelserver: 读账本失败：%w", err)
	}
	count := 0
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) != "" {
			count++
		}
	}
	return count, nil
}

func (l *ledger) tail(n int) ([]UsageLine, error) {
	raw, err := os.ReadFile(l.path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("modelserver: 读账本失败：%w", err)
	}
	var all []UsageLine
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var entry UsageLine
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			return nil, fmt.Errorf("modelserver: 账本有一行读不出来：%w", err)
		}
		all = append(all, entry)
	}
	if len(all) > n {
		all = all[len(all)-n:]
	}
	return all, nil
}

type UsageLine struct {
	At         int64  `json:"at"`
	ID         string `json:"id"`
	Provider   string `json:"provider"`
	Model      string `json:"model"`
	Ms         int    `json:"ms"`
	TTFTMs     int    `json:"ttft_ms,omitempty"`
	Input      int    `json:"input"`
	CacheRead  int    `json:"cache_read,omitempty"`
	CacheWrite int    `json:"cache_write,omitempty"`
	Output     int    `json:"output"`
	Error      string `json:"error,omitempty"`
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
