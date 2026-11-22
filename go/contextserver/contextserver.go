// Package contextserver 是上下文侧的微服务：决定模型这次看见什么，并替它记下读过什么。
//
// 和 modelserver 分开的理由：两边的状态完全不同。modelserver 的状态是钱和座位（全局、
// 跨工程），contextserver 的状态是这个工程的读取面（每个世界一份）。混在一个进程里，
// 「最近读了哪些文件」会变成跨工程的串味。
//
// 它的本职是把上下文变成执行，不是把上下文变成一段文字：
//
//	GET  /v1/context?session=&budget=   推导一次上下文（目标、改过什么、读过什么）
//	POST /v1/exec                       API 返回的「接下来该执行什么」：读上下文 → 问模型 → 经 filesystem 执行 → 记进会话
//	POST /v1/read                       记一次读：谁、读了哪个路径、那一刻是哪一版
//	GET  /v1/reads?session=             这个会话的读取账
//
// 会话只有 append 一种变更：没有 update、没有 rewrite、没有 delete。凡是看起来
// 像「改会话」的动作，都是一次新的 append（store.Session.Append）。
//
// 文字是中间产物：/v1/context 的 Text 是给模型的 system，/v1/exec 才把模型
// 要求的工具调用真正落到世界与链上。
//
// 它**不**自己解析命令、不拼 bash：执行走 agent 与 FS manager（那里有视角、
// 读屏障、可逆记账）。这里只负责驱动与记账——链上的改动由 FS manager 写，
// 会话里的工具结果、读凭据由这里写。
//
// 读记录只落会话，不落链：读不改世界，不能撤销，也不该占一个链号。这是
// 「读操作只有读取方记录」的落点。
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

// Config 是启动参数。
type Config struct {
	// Root 是世界根，必需。
	Root string
	// DB 是会话库 URL，空串表示默认 SQLite。
	DB string
	// Token 为测试指定令牌；空表示从 <root>/.reassay/token 读或生成。
	Token string
	// ModelURL 是 modelserver 的地址（例如 http://127.0.0.1:8790）。空表示没配：
	// /v1/exec 会明确回 503，而不是拿一个空地址去调。
	ModelURL string
	// ModelToken 是 modelserver 的 Bearer 令牌。
	ModelToken string
	// Provider / Model 是 /v1/exec 请求里没写时的默认值。
	Provider string
	Model    string
	// Owner / Project 是 FS manager 的虚拟挂载点。空表示用缺省值：
	// owner = 当前操作系统用户名，project = 世界根的 base name。
	Owner   string
	Project string
	// Now 只用来让测试控制时间戳。
	Now func() time.Time
}

// Server 是一个 contextserver。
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

// New 打开内核（世界、链、跨进程锁）、FS manager 和会话库。
//
// 链校验失败一律拒绝启动：不给一条来路不明的链推导上下文——那会让模型
// 看见一个「改过什么」的假答案；也不在它上面追加新的执行记录。
//
// 世界只经 kernel 打开：contextserver 自己不再调 world.Open/world.OpenChain。
// FS manager 拿的是 k.World()/k.Chain()，执行走 filesystem；kernel 写门尚未接入
// （M1 待迁入）。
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
	// 链记录要带逻辑戳：跨设备排序靠它，会话也要靠它判断因果。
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

// handleContext 从会话、链和世界推导一次上下文。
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

// resolveMount 决定这次服务的执行挂在哪。
//
// owner 缺省取当前操作系统用户名（去掉 DOMAIN\ 前缀）；取不到合法名字就退回
// "me"。project 缺省是工程根目录的 base name。显式给的名字不做兜底：不合法
// 就启动失败并说清楚，免得运行中变成一个 ENOENT 之谜。
//
// 规则与 cmd/msg 一致：虚拟命名空间里的名字只允许 ASCII 字母数字、- 和 _。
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

// defaultOwner 是注册名的缺省值：当前操作系统用户名。
//
// Windows 上 user.Current().Username 常带 DOMAIN\ 前缀，那不是合法的路径
// 段，去掉前缀再校验。仍然不合法（空格、非 ASCII…）就退回 "me"：缺省值不
// 该让程序起不来，用户仍然可以在启动行里看见自己挂在哪。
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

// validMountName 是命名空间里一段名字的规则：只允许 ASCII 字母数字、- 和 _，
// 非空，不能是 . 或 ..。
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
