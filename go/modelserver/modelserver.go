// Package modelserver 是模型侧的微服务：唯一一个知道密钥、知道座位、知道用量的进程。
//
// 为什么是一个服务而不是一个库：密钥只能有一处，座位是进程级的（并发上限不能
// 靠调用方自觉），而「同一请求重发一次不该被计两次费」只有在有身份（请求 id）
// 的地方才能做到。调用方（hostserver、msg）只发 id 和消息，不碰密钥。
//
// 它只做转发与记账：不拼提示、不裁剪历史、不决定模型看到什么。那是 contextserver
// 的事。两个服务分开，是因为它们的状态完全不同——modelserver 的状态是钱和并发，
// contextserver 的状态是这个工程的读取面。
//
// 三个端点：
//
//	GET  /v1/health   活着吗、几个座位在用、跑过多少次
//	POST /v1/chat     一次调用（可选 SSE 流式回传）
//	GET  /v1/usage    用量账本的总计与最近几条
//
// 令牌：<root>/token，0600，启动时没有就生成。除 /v1/health 外都要带
// `Authorization: Bearer <token>`。为什么 health 不要：界面拿它探活，探活
// 不该需要口令；它不返回任何内容。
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

// Config 是启动参数。
type Config struct {
	// Root 是状态目录：令牌、请求回执、用量账本都在它下面。
	// 空表示默认（见 DefaultRoot）。
	Root string
	// Client 是模型调用客户端。为 nil 时用 llm.NewClient()：测试靠它注入
	// 假厂商和假密钥。
	Client *llm.Client
	// Seats 是每个厂商同时在飞的调用上限。<=0 用 4。
	//
	// 为什么按厂商分：不同厂商的限流是分开的，一条全局上限会让一个慢厂商
	// 把别的厂商也堵住。为什么是常数而不是推导：D9 定的就是可配常数。
	Seats int
	// Now 只用来让测试控制时间戳。为 nil 时用 time.Now。
	Now func() time.Time
}

// DefaultRoot 是状态目录的默认位置，尊重 REASSAY_HOME。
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

// Server 是 modelserver 的实例。它不监听端口：调用方拿 Handler 自己起。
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

// flight 是一次正在跑的调用。同一个请求 id 的第二个调用方等它，不重复发。
type flight struct {
	done    chan struct{}
	receipt *Receipt
	err     error
}

// New 打开（必要时创建）状态目录并准备服务。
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

// Handler 是全部端点，已经套好令牌校验。
func (s *Server) Handler() http.Handler { return s.mux }

// Token 是这次启动的令牌。给启动日志和测试用。
func (s *Server) Token() string { return s.token }

// Root 是状态目录。
func (s *Server) Root() string { return s.root }

// require 是统一的鉴权失败形状：不解释、不区分「没带」和「带错了」。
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

// handleHealth 返回活着、座位占用、累计调用数。不需要令牌。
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

// handleUsage 返回账本总计与最近 20 条。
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

// gateFor 返回某个厂商的座位信号量。第一次遇到某个厂商时建。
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

// takeSeat 占一个座位，等不到就看 context。
func (s *Server) takeSeat(ctx context.Context, provider string) (func(), error) {
	gate := s.gateFor(provider)
	select {
	case gate <- struct{}{}:
		return func() { <-gate }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("等 %s 的座位时超时：%w", provider, ctx.Err())
	}
}

// ledger 是用量账本：一行一次**真实**调用（重放不记，否则会重复计费）。
type ledger struct {
	path string
	mu   sync.Mutex
}

// append 追加一行。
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

// count 是账本里的行数，也就是真实调用次数。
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

// tail 返回最近 n 条；账本坏了就报错，不猜。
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

// UsageLine 是账本一行。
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

// writeJSON 写一个 JSON 回应。
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}

// writeError 是统一的错误形状：{"error": "..."}。中文，说清楚下一步。
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
