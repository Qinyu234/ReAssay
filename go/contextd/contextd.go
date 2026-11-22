// Package contextd 是上下文侧的微服务：决定模型这次看见什么，并替它记下读过什么。
//
// 和 modeld 分开的理由：两边的状态完全不同。modeld 的状态是钱和座位（全局、
// 跨工程），contextd 的状态是这个工程的读取面（每个世界一份）。混在一个进程里，
// 「最近读了哪些文件」会变成跨工程的串味。
//
// 它只做三件事：
//
//	GET  /v1/context?session=&budget=   装配一次上下文（目标、改过什么、读过什么）
//	POST /v1/read                       记一次读：谁、读了哪个路径、那一刻是哪一版
//	GET  /v1/reads?session=             这个会话的读取账
//
// 它**不**执行读、不返回文件正文：读字节是 FS manager 的事（那里有视角、有
// 读屏障）。这里只回答「读到的是哪一版」——摘要由世界现算，不采信调用方报上
// 来的值。
//
// 读记录只落会话，不落链：读不改世界，不能撤销，也不该占一个链号。这是
// 「读操作只有读取方记录」的落点。
package contextd

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reassay/localtoken"
	"reassay/store"
	"reassay/world"
)

// Config 是启动参数。
type Config struct {
	// Root 是世界根，必需。
	Root string
	// DB 是会话库 URL，空串表示默认 SQLite。
	DB string
	// Token 为测试指定令牌；空表示从 <root>/.reassay/contextd-token 读或生成。
	Token string
	// Now 只用来让测试控制时间戳。
	Now func() time.Time
}

// Server 是一个 contextd。
type Server struct {
	world *world.World
	chain *world.Chain
	store *store.Store
	token string
	now   func() time.Time
	mux   *http.ServeMux
}

// New 打开世界、链和会话库。
//
// 链校验失败一律拒绝启动：不给一条来路不明的链装配上下文——那会让模型
// 看见一个「改过什么」的假答案。
func New(cfg Config) (*Server, error) {
	if cfg.Root == "" {
		return nil, errors.New("contextd: 必须给出世界根")
	}
	w, err := world.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("contextd: 打开世界：%w", err)
	}
	chain, err := world.OpenChain(filepath.Join(cfg.Root, world.StateDir))
	if err != nil {
		return nil, fmt.Errorf("contextd: 打开指令链：%w", err)
	}
	if err := chain.Verify(); err != nil {
		return nil, fmt.Errorf("contextd: 指令链校验失败，拒绝装配上下文：%w", err)
	}
	st, err := store.Open(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("contextd: 打开会话库：%w", err)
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
			return nil, fmt.Errorf("contextd: 建状态目录失败：%w", err)
		}
		token, err = localtoken.Ensure(dir)
		if err != nil {
			st.Close()
			return nil, fmt.Errorf("contextd: %w", err)
		}
	}
	s := &Server{world: w, chain: chain, store: st, token: token, now: now}
	s.mux = http.NewServeMux()
	s.mux.HandleFunc("/v1/health", s.handleHealth)
	s.mux.HandleFunc("/v1/context", s.handleContext)
	s.mux.HandleFunc("/v1/read", s.handleRead)
	s.mux.HandleFunc("/v1/reads", s.handleReads)
	return s, nil
}

// Handler 是全部端点。
func (s *Server) Handler() http.Handler { return s.mux }

// Token 是这次启动的令牌。
func (s *Server) Token() string { return s.token }

// Close 关掉会话库。
func (s *Server) Close() error { return s.store.Close() }

// handleHealth 不需要令牌：界面拿它探活，探活不该要口令。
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

// readRequest 是 POST /v1/read 的请求体。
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

// handleRead 记一次读。摘要由世界现算：调用方说的「我读的是哪一版」不算数。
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
		Path: req.Path, Via: orDefault(req.Via, "contextd"), Call: req.Call,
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

// handleReads 返回这个会话的读取账。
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

// handleContext 装配一次上下文。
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
	context, err := s.Assemble(session, budget)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, context)
}

// authorize 是 GET 端点的鉴权。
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

// writeJSON / writeError 是统一的回应形状。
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
