// Package host 是界面与运行时之间的只读 HTTP 层（core/HOST-API.md §4 切片 1）。
//
// 它把 world 的文件视图、chain 的指令链、store 的会话列表摊成 JSON，把链的
// 追加摊成 SSE。它自己不解析路径、不碰 fsman、不写磁盘：路径参数原样交给
// world，world 说不行就是不行。
package host

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"reassay/store"
	"reassay/web"
	"reassay/world"
)

// maxFileBytes 是 /api/file 单次返回的内容上限，超出就截断并置 truncated。
const maxFileBytes = 512 * 1024

// chainDefaultLimit / chainMaxLimit 是 /api/chain 的默认与上限条数。
const (
	chainDefaultLimit = 100
	chainMaxLimit     = 500
)

// Config 是 Open 的参数。
type Config struct {
	Root      string // 工作区根，必需
	DB        string // 会话库 URL，空串表示默认 SQLite
	StaticDir string // 可选：静态界面目录，挂在 /
}

// Server 是一个只读 host。Open 之后必须 Close 才能结束轮询 goroutine。
type Server struct {
	world  *world.World
	chain  *world.Chain
	store  *store.Store
	static string
	hub    *hub

	handler http.Handler
	done    chan struct{}
	wg      sync.WaitGroup

	closeOnce sync.Once
	closeErr  error
}

// Open 打开世界、指令链、会话库，然后起后台轮询。
//
// 链校验失败一律拒绝启动：不给一个来路不明的链做前端。
func Open(cfg Config) (*Server, error) {
	if cfg.Root == "" {
		return nil, errors.New("host: 必须给出工作区根")
	}
	w, err := world.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("host: 打开世界: %w", err)
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		return nil, fmt.Errorf("host: 打开指令链: %w", err)
	}
	if err := chain.Verify(); err != nil {
		return nil, fmt.Errorf("host: 指令链校验失败，拒绝启动: %w", err)
	}
	st, err := store.Open(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("host: 打开会话库: %w", err)
	}

	s := &Server{
		world: w, chain: chain, store: st, static: cfg.StaticDir,
		hub: newHub(), done: make(chan struct{}),
	}
	s.handler = s.buildRoutes()
	s.wg.Add(1)
	go s.poll()
	return s, nil
}

// Handler 返回全部路由。
func (s *Server) Handler() http.Handler { return s.handler }

// Close 停掉轮询、结束 SSE 订阅、关掉会话库。可以重复调用。
func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		close(s.done)
		s.wg.Wait()
		s.hub.close()
		s.closeErr = s.store.Close()
	})
	return s.closeErr
}

// buildRoutes 只注册切片 1 的只读路由。
//
// 方法检查放在 onlyGet 里而不是写成 `GET /api/...` 模式：ServeMux 只在
// 「没有任何模式匹配这条路径」时才回 405，而下面的 /api/ 兜底会接住所有
// 方法，POST 就变成 404 了。这里让兜底只管「未知路径」。
func (s *Server) buildRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/workspace", onlyGet(s.handleWorkspace))
	mux.Handle("/api/sessions", onlyGet(s.handleSessions))
	mux.Handle("/api/sessions/{id}", onlyGet(s.handleSession))
	mux.Handle("/api/chain", onlyGet(s.handleChain))
	mux.Handle("/api/chain/{seq}", onlyGet(s.handleChainRecord))
	mux.Handle("/api/files", onlyGet(s.handleFiles))
	mux.Handle("/api/file", onlyGet(s.handleFile))
	mux.Handle("/api/events", onlyGet(s.handleEvents))

	// 未知的 /api/* 不落进静态目录：那是界面，不是 API。
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

	// 界面挂在 /：StaticDir 为空用编进二进制的 go/web，非空仍指向磁盘目录
	// （开发时改完刷新即可，不用重编）。
	var files http.Handler
	if s.static != "" {
		files = http.FileServer(http.Dir(s.static))
	} else {
		files = http.FileServer(http.FS(web.FS))
	}
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	}))
	return mux
}

// --- 响应形状 -------------------------------------------------------------

type chainInfo struct {
	Head    int64  `json:"head"`
	Hash    string `json:"hash"`
	Pending bool   `json:"pending"`
}

type workspaceResponse struct {
	Root    string    `json:"root"`
	Chain   chainInfo `json:"chain"`
	Running bool      `json:"running"`
	Time    int64     `json:"time"`
}

type sessionSummary struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Time   int64  `json:"time"`
	Events int    `json:"events"`
}

type chainResponse struct {
	Head    int64          `json:"head"`
	Records []world.Record `json:"records"`
}

type fileEntry struct {
	Name string `json:"name"`
	Dir  bool   `json:"dir"`
}

type filesResponse struct {
	Path    string      `json:"path"`
	Entries []fileEntry `json:"entries"`
}

type fileResponse struct {
	Path      string `json:"path"`
	Content   string `json:"content"`
	Bytes     int    `json:"bytes"`
	Truncated bool   `json:"truncated"`
}

// --- handlers -------------------------------------------------------------

// handleWorkspace 返回根、链头、崩溃记号与「没有运行状态可查」的 running。
func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	records, err := s.chain.Records()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chain unavailable")
		return
	}
	var head int64
	var hash string
	if n := len(records); n > 0 {
		head = records[n-1].Seq
		hash = records[n-1].Hash
	}
	_, pending, err := s.chain.Interrupted()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "pending marker unavailable")
		return
	}
	writeJSON(w, http.StatusOK, workspaceResponse{
		Root:  s.world.Root(),
		Chain: chainInfo{Head: head, Hash: hash, Pending: pending},
		// 切片 1 没有运行状态可查：不编造 true。
		Running: false,
		Time:    time.Now().UnixMilli(),
	})
}

// handleSessions 列出全部会话，按 time 降序。
func (s *Server) handleSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := s.store.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sessions unavailable")
		return
	}
	out := make([]sessionSummary, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, sessionSummary{
			ID:     session.ID(),
			Title:  sessionTitle(session),
			Time:   sessionTime(session),
			Events: len(session.Events),
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Time != out[j].Time {
			return out[i].Time > out[j].Time
		}
		return out[i].ID < out[j].ID
	})
	writeJSON(w, http.StatusOK, out)
}

// sessionDetail 是一个会话的全部事件。brief 的消息流就靠它。
//
// 事件是流水账，原样给出：界面要自己决定哪些算「用户说的」、哪些算「模型说
// 的」、哪些带着 tool_call_id 可以去链里找对应的记录。
type sessionDetail struct {
	ID     string        `json:"id"`
	Title  string        `json:"title"`
	Time   int64         `json:"time"`
	Events []store.Event `json:"events"`
}

// handleSession 返回单个会话的事件列表；不存在 404。
func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "bad id")
		return
	}
	session, err := s.store.Load(id)
	if err != nil {
		// 不区分「库出错」和「没有这个会话」之外的东西：两者都不是客户端的错，
		// 但只有后者该是 404。Load 对不存在的 id 返回错误，这里不拆它的文本。
		writeError(w, http.StatusNotFound, "no such session")
		return
	}
	writeJSON(w, http.StatusOK, sessionDetail{
		ID: session.ID(), Title: sessionTitle(session),
		Time: sessionTime(session), Events: session.Events,
	})
}

// handleChain 返回 seq 降序的一页记录。before 是排他上界，limit 夹到 500。
func (s *Server) handleChain(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	var before int64
	hasBefore := false
	if raw := query.Get("before"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusBadRequest, "bad before")
			return
		}
		before, hasBefore = parsed, true
	}

	limit := chainDefaultLimit
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "bad limit")
			return
		}
		limit = clampLimit(parsed)
	}

	records, err := s.chain.Records()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chain unavailable")
		return
	}
	var head int64
	if n := len(records); n > 0 {
		head = records[n-1].Seq
	}
	out := make([]world.Record, 0, limit)
	for i := len(records) - 1; i >= 0 && len(out) < limit; i-- {
		if hasBefore && records[i].Seq >= before {
			continue
		}
		out = append(out, records[i])
	}
	writeJSON(w, http.StatusOK, chainResponse{Head: head, Records: out})
}

// handleChainRecord 返回单条记录；不存在 404。
func (s *Server) handleChainRecord(w http.ResponseWriter, r *http.Request) {
	seq, err := strconv.ParseInt(r.PathValue("seq"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad seq")
		return
	}
	records, err := s.chain.Records()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "chain unavailable")
		return
	}
	for i := len(records) - 1; i >= 0; i-- {
		if records[i].Seq == seq {
			writeJSON(w, http.StatusOK, records[i])
			return
		}
	}
	writeError(w, http.StatusNotFound, "no such record")
}

// handleFiles 列一个目录的直接子项。path 缺省为世界根。
func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	names, err := s.world.ListDir(path)
	if err != nil {
		writeWorldError(w, err)
		return
	}
	entries := make([]fileEntry, 0, len(names))
	for _, raw := range names {
		name := strings.TrimSuffix(raw, "/")
		dir, err := s.world.IsDir(childPath(path, name))
		if err != nil {
			writeWorldError(w, err)
			return
		}
		entries = append(entries, fileEntry{Name: name, Dir: dir})
	}
	writeJSON(w, http.StatusOK, filesResponse{Path: path, Entries: entries})
}

// handleFile 读一个文件，超过 512 KiB 截断。
func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	content, err := s.world.ReadBytes(path)
	if err != nil {
		writeWorldError(w, err)
		return
	}
	truncated := false
	if len(content) > maxFileBytes {
		content = content[:maxFileBytes]
		truncated = true
	}
	writeJSON(w, http.StatusOK, fileResponse{
		Path: path, Content: string(content), Bytes: len(content), Truncated: truncated,
	})
}

// --- 工具 -----------------------------------------------------------------

// clampLimit 把用户给的条数夹在 (0, chainMaxLimit]。
func clampLimit(limit int) int {
	if limit > chainMaxLimit {
		return chainMaxLimit
	}
	return limit
}

// childPath 拼世界内的子路径。只用 `/`：world 的路径分隔符不是宿主的。
func childPath(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

// sessionTitle 是界面要的一行标题。会话没存标题，取第一条用户消息；
// 没有消息就退回工程标识，再没有就用 id。
func sessionTitle(session *store.Session) string {
	for _, ev := range session.Events {
		if ev.Type == "message" && ev.Role == "user" {
			if title := oneLine(ev.Content, 60); title != "" {
				return title
			}
		}
	}
	if session.Header.Project != "" {
		return session.Header.Project
	}
	return session.Header.ID
}

func sessionTime(session *store.Session) int64 {
	if n := len(session.Events); n > 0 {
		return session.Events[n-1].Time
	}
	return session.Header.CreatedAt
}

// oneLine 把多行内容压成一行并截断，标题不过期长。
func oneLine(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}

// writeWorldError 把 world 的错误折成固定短句。
//
// 绝不把 err 原文写回响应：world 的错误可能带宿主绝对路径，而 HTTP 层只该
// 说「这个路径不行」或「没有这个东西」。细节留在服务端，不进客户端。
func writeWorldError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, world.ErrInvalidPath),
		errors.Is(err, world.ErrEscapes),
		errors.Is(err, world.ErrNotRegular),
		errors.Is(err, world.ErrCaseCollision):
		writeError(w, http.StatusBadRequest, "invalid path")
	case errors.Is(err, world.ErrNotVisible), errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusNotFound, "not found")
	default:
		writeError(w, http.StatusInternalServerError, "read failed")
	}
}

// onlyGet 把只读端点钉死在 GET/HEAD；别的方法回 405 并带上 Allow。
func onlyGet(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		next(w, r)
	})
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeJSON 先序列化再写头：编码失败时还能干净地回 500。
func writeJSON(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		body = []byte(`{"error":"encode failed"}`)
		status = http.StatusInternalServerError
	}
	header := w.Header()
	header.Set("Content-Type", "application/json; charset=utf-8")
	header.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	w.Write(append(body, '\n'))
}
