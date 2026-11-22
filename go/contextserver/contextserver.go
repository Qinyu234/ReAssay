package contextserver

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"reassay/bash"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/kernel"
	"reassay/localtoken"
	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

type Config struct {
	Root       string
	DB         string
	Token      string
	ModelURL   string
	ModelToken string
	Provider   string
	Model      string
	Owner      string
	Project    string
	Now        func() time.Time
}

type Server struct {
	k     *kernel.K
	world *world.World
	chain *world.Chain
	fs    *filesystem.Manager
	store *store.Store
	token string
	now   func() time.Time

	model         *modelserver.Client
	modelProvider string
	modelModel    string

	mux *http.ServeMux
}

func New(cfg Config) (*Server, error) {
	if cfg.Root == "" {
		return nil, errors.New("contextserver: 必须给出世界根")
	}
	k, err := kernel.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("contextserver: 打开内核：%w", err)
	}
	st, err := store.Open(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("contextserver: 打开会话库：%w", err)
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	token := cfg.Token
	if token == "" {
		dir := filepath.Join(cfg.Root, world.StateDir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			st.Close()
			return nil, fmt.Errorf("contextserver: 建状态目录失败：%w", err)
		}
		token, err = localtoken.Ensure(dir)
		if err != nil {
			st.Close()
			return nil, fmt.Errorf("contextserver: %w", err)
		}
	}

	mount, err := resolveMount(cfg.Owner, cfg.Project, cfg.Root)
	if err != nil {
		st.Close()
		return nil, fmt.Errorf("contextserver: %w", err)
	}
	manager, err := filesystem.New(k.World(), k.Chain(), mount)
	if err != nil {
		st.Close()
		return nil, fmt.Errorf("contextserver: 起不了 FS manager：%w", err)
	}
	clock, err := hlc.Open(k.World().State())
	if err != nil {
		st.Close()
		return nil, fmt.Errorf("contextserver: 打不开逻辑时钟：%w", err)
	}
	manager.Clock = clock

	var model *modelserver.Client
	if strings.TrimSpace(cfg.ModelURL) != "" {
		model = &modelserver.Client{BaseURL: cfg.ModelURL, Token: cfg.ModelToken}
	}
	s := &Server{
		k: k, world: k.World(), chain: k.Chain(), fs: manager,
		store: st, token: token, now: now,
		model: model, modelProvider: cfg.Provider, modelModel: cfg.Model,
	}
	s.mux = http.NewServeMux()
	s.mux.HandleFunc("/v1/health", s.handleHealth)
	s.mux.HandleFunc("/v1/context", s.handleContext)
	s.mux.HandleFunc("/v1/exec", s.handleExec)
	s.mux.HandleFunc("/v1/read", s.handleRead)
	s.mux.HandleFunc("/v1/reads", s.handleReads)
	return s, nil
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Token() string { return s.token }

func (s *Server) Close() error { return s.store.Close() }

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "只接受 GET")
		return
	}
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

type readRequest struct {
	Session string `json:"session"`
	Path    string `json:"path"`
	Via     string `json:"via,omitempty"`
	Call    string `json:"call,omitempty"`
	Lines   int    `json:"lines,omitempty"`
	Bytes   int    `json:"bytes,omitempty"`
	Offset  int    `json:"offset,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	Dir     bool   `json:"dir,omitempty"`
}

func (s *Server) handleRead(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "/v1/read 只接受 POST")
		return
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在 .reassay/token")
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	var req readRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体不是合法 JSON："+err.Error())
		return
	}
	if req.Session == "" {
		writeError(w, http.StatusBadRequest, "缺 session：读记录必须有一个读取方")
		return
	}
	if strings.TrimSpace(req.Path) == "" {
		writeError(w, http.StatusBadRequest, "缺 path")
		return
	}
	session, err := s.store.Load(req.Session)
	if err != nil {
		writeError(w, http.StatusNotFound, "没有这个会话："+req.Session)
		return
	}

	ref := store.ReadRef{
		Path: req.Path, Via: orDefault(req.Via, "contextserver"), Call: req.Call,
		Lines: req.Lines, Bytes: req.Bytes, Offset: req.Offset, Limit: req.Limit, Dir: req.Dir,
	}
	if !req.Dir {
		content, err := s.world.ReadBytes(req.Path)
		if err != nil {
			writeError(w, http.StatusNotFound, fmt.Sprintf("%s 读不到：%v", req.Path, err))
			return
		}
		ref.Digest = world.DigestOf(content)
		if ref.Bytes == 0 {
			ref.Bytes = len(content)
		}
	}

	seen := false
	for _, earlier := range session.Reads() {
		if earlier.Path == ref.Path && earlier.Digest == ref.Digest {
			seen = true
			break
		}
	}

	event := store.Event{
		Type: "read",
		Dir:  "out",
		Time: s.now().UnixMilli(),
		Read: &ref,
	}
	if err := session.Append(event); err != nil {
		writeError(w, http.StatusInternalServerError, "读记录没写进会话："+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"path": ref.Path, "digest": ref.Digest, "bytes": ref.Bytes,
		"first_time": !seen,
	})
}

func (s *Server) handleReads(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	id := r.URL.Query().Get("session")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺 session")
		return
	}
	session, err := s.store.Load(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "没有这个会话："+id)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session": id, "reads": session.Reads()})
}

func (s *Server) handleContext(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	query := r.URL.Query()
	id := query.Get("session")
	if id == "" {
		writeError(w, http.StatusBadRequest, "缺 session：上下文是相对一次会话说的")
		return
	}
	budget := 8000
	if raw := query.Get("budget"); raw != "" {
		parsed, err := parsePositive(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "budget 要是正整数（字节）："+err.Error())
			return
		}
		budget = parsed
	}
	session, err := s.store.Load(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "没有这个会话："+id)
		return
	}
	context, err := s.Derive(session, budget)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, context)
}

func (s *Server) authorize(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "只接受 GET")
		return false
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在 .reassay/token")
		return false
	}
	return true
}

func orDefault(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func parsePositive(raw string) (int, error) {
	value := 0
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("%q 不是整数", raw)
		}
		value = value*10 + int(ch-'0')
		if value > 1<<30 {
			return 0, errors.New("太大")
		}
	}
	if value <= 0 {
		return 0, errors.New("要大于 0")
	}
	return value, nil
}

func resolveMount(owner, project, root string) (bash.Mount, error) {
	if owner == "" {
		owner = defaultOwner()
	}
	if project == "" {
		absolute, err := filepath.Abs(root)
		if err != nil {
			absolute = filepath.Clean(root)
		}
		project = filepath.Base(absolute)
	}
	if !validMountName(owner) {
		return bash.Mount{}, fmt.Errorf("-owner %q 不合法：只允许字母数字、- 和 _，不能为空，也不能是 . 或 ..", owner)
	}
	if !validMountName(project) {
		return bash.Mount{}, fmt.Errorf("-project %q 不合法：只允许字母数字、- 和 _，不能为空，也不能是 . 或 ..", project)
	}
	return bash.Mount{Owner: owner, Project: project}, nil
}

func defaultOwner() string {
	if current, err := user.Current(); err == nil {
		name := current.Username
		if index := strings.LastIndexAny(name, `\/`); index >= 0 {
			name = name[index+1:]
		}
		if validMountName(name) {
			return name
		}
	}
	return "me"
}

func validMountName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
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
