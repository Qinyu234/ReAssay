// Package host 是界面与运行时之间的 HTTP 层（core/API.md §4 切片 1）。
//
// 它把 world 的文件视图、chain 的指令链、store 的会话列表摊成 JSON，把链的
// 追加摊成 SSE。界面 API 只读；写端点只有两个：POST /api/sync 把已经发生在
// 磁盘上的改动补进链、更新 baseline，POST /api/file 做受控保存。两者都经
// kernel 过门，host 不再自己拿链写世界。
//
// 它自己不解析路径、不碰 filesystem：路径参数原样交给 world，world 说不行就是不行。
package host

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"reassay/kernel"
	"reassay/setup"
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
	Root      string // 世界根，必需
	DB        string // 会话库 URL，空串表示默认 SQLite
	StaticDir string // 可选：静态界面目录，挂在 /
	SetupDir  string // 可选：本地注册与 BYOK 的配置目录；空表示 <Home>/reassay
}

// Server 是一个 host。Open 之后必须 Close 才能结束轮询 goroutine。
type Server struct {
	k      *kernel.K
	store  *store.Store
	setup  *setup.Store
	root   string
	static string
	hub    *hub

	handler http.Handler
	done    chan struct{}
	wg      sync.WaitGroup

	closeOnce sync.Once
	closeErr  error
}

// Open 打开内核（世界、指令链、时钟、写锁）和会话库，然后起后台轮询。
//
// 链校验失败一律拒绝启动：不给一个来路不明的链做前端。
func Open(cfg Config) (*Server, error) {
	if cfg.Root == "" {
		return nil, errors.New("host: 必须给出世界根")
	}
	k, err := kernel.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("host: 打开内核: %w", err)
	}
	st, err := store.Open(cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("host: 打开会话库: %w", err)
	}

	setupStore, err := setup.Open(cfg.SetupDir)
	if err != nil {
		st.Close()
		return nil, fmt.Errorf("host: 打不开注册配置: %w", err)
	}

	s := &Server{
		k: k, store: st, setup: setupStore, root: cfg.Root, static: cfg.StaticDir,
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

// buildRoutes 注册界面路由：只有 /api/sync 与 /api/file 有写方法。
//
// 方法检查放在 onlyGet / onlyPost 里而不是写成 `GET /api/...` 模式：
// ServeMux 只在「没有任何模式匹配这条路径」时才回 405，而下面的 /api/ 兜底
// 会接住所有方法，POST 就变成 404 了。这里让兜底只管「未知路径」。
func (s *Server) buildRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/workspace", onlyGet(s.handleWorkspace))
	mux.Handle("/api/sessions", onlyGet(s.handleSessions))
	mux.Handle("/api/sessions/{id}", onlyGet(s.handleSession))
	mux.Handle("/api/chain", onlyGet(s.handleChain))
	mux.Handle("/api/chain/{seq}", onlyGet(s.handleChainRecord))
	mux.Handle("/api/files", onlyGet(s.handleFiles))
	mux.Handle("/api/events", onlyGet(s.handleEvents))
	mux.Handle("/api/setup", onlyGet(s.handleSetup))
	mux.Handle("/api/setup/providers", onlyGet(s.handleSetupProviders))
	mux.Handle("/api/setup/profile", onlyPost(s.handleSetupProfile))
	mux.Handle("/api/setup/provider", onlyPost(s.handleSetupProvider))
	mux.Handle("/api/setup/check", onlyPost(s.handleSetupCheck))

	// /api/sync 同时有读（有没有基准）和写（补账）：方法和路径都由这里分派。
	// 不用 `GET /api/sync` 模式，因为 /api/ 兜底会接住所有方法，方法不匹配
	// 会变成 404 而不是 405——与其余端点同样的理由，见 buildRoutes 上方注释。
	getSync := onlyGet(s.handleSyncStatus)
	postSync := onlyPost(s.handleSync)
	mux.Handle("/api/sync", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead:
			getSync.ServeHTTP(w, r)
		case http.MethodPost:
			postSync.ServeHTTP(w, r)
		default:
			w.Header().Set("Allow", "GET, HEAD, POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}))

	// /api/file 的读写也一样按方法分派：GET 读字节，POST 受控保存。
	getFile := onlyGet(s.handleFile)
	postFile := onlyPost(s.handleFileSave)
	mux.Handle("/api/file", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead:
			getFile.ServeHTTP(w, r)
		case http.MethodPost:
			postFile.ServeHTTP(w, r)
		default:
			w.Header().Set("Allow", "GET, HEAD, POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
	}))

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
	// Digest 是整份内容的摘要（不是截断后的），保存时原样作为 base 传回。
	Digest string `json:"digest"`
}

// fileSaveRequest 是一次受控保存。text 用 base64：世界是字节精确的，JSON
// 字符串会弄坏非 UTF-8 文件。base 是读到的内容摘要，空串表示「文件必须还不存在」。
type fileSaveRequest struct {
	Path string `json:"path"`
	Text string `json:"text"`
	Base string `json:"base"`
}

// fileSaveResponse 是保存的回执。内容没变时没有记录，只回 seq=0。
type fileSaveResponse struct {
	Seq     int64    `json:"seq"`
	Hash    string   `json:"hash,omitempty"`
	Stamp   string   `json:"stamp,omitempty"`
	Changed []string `json:"changed,omitempty"`
}

// syncStatusResponse 只说「有没有基准、什么时候建的」。不扫描世界：首页
// 不该为了一行状态把全盘读一遍，也不该给一个算不准的「待对账数」。
type syncStatusResponse struct {
	Baseline bool  `json:"baseline"`
	Time     int64 `json:"time,omitempty"`
}

type syncResponse struct {
	Baseline bool   `json:"baseline"`
	Time     int64  `json:"time"`
	Created  bool   `json:"created"`
	Pairs    int    `json:"pairs"`
	Changed  int    `json:"changed"`
	Added    int    `json:"added"`
	Removed  int    `json:"removed"`
	Seq      int64  `json:"seq"`
	Hash     string `json:"hash,omitempty"`
}

// --- handlers -------------------------------------------------------------

// handleWorkspace 返回根、链头、崩溃记号与「没有运行状态可查」的 running。
func (s *Server) handleWorkspace(w http.ResponseWriter, r *http.Request) {
	records, err := s.k.Chain().Records()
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
	_, pending, err := s.k.Chain().Interrupted()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "pending marker unavailable")
		return
	}
	writeJSON(w, http.StatusOK, workspaceResponse{
		Root:  s.k.World().Root(),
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

	records, err := s.k.Chain().Records()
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
	records, err := s.k.Chain().Records()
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
	names, err := s.k.World().ListDir(path)
	if err != nil {
		writeWorldError(w, err)
		return
	}
	entries := make([]fileEntry, 0, len(names))
	for _, raw := range names {
		name := strings.TrimSuffix(raw, "/")
		dir, err := s.k.World().IsDir(childPath(path, name))
		if err != nil {
			writeWorldError(w, err)
			return
		}
		entries = append(entries, fileEntry{Name: name, Dir: dir})
	}
	writeJSON(w, http.StatusOK, filesResponse{Path: path, Entries: entries})
}

// handleFile 读一个文件，超过 512 KiB 截断。digest 算整份内容，供保存时作 base。
func (s *Server) handleFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	content, err := s.k.World().ReadBytes(path)
	if err != nil {
		writeWorldError(w, err)
		return
	}
	digest := kernel.Digest(content)
	truncated := false
	if len(content) > maxFileBytes {
		content = content[:maxFileBytes]
		truncated = true
	}
	writeJSON(w, http.StatusOK, fileResponse{
		Path: path, Content: string(content), Bytes: len(content), Truncated: truncated,
		Digest: digest,
	})
}

// handleFileSave 是受控保存：只有调用方读到的版本仍是现在的版本才写。
//
// base 空串表示「这个文件必须还不存在」；不一致回 409，世界不动、链不增。
// 内容与磁盘完全相同不产生记录，回 seq=0。
func (s *Server) handleFileSave(w http.ResponseWriter, r *http.Request) {
	var req fileSaveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	raw, err := base64.StdEncoding.DecodeString(req.Text)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	receipt, err := s.k.WriteFile(
		kernel.Meta{Actor: kernel.ActorHuman, Cmd: "保存 " + req.Path},
		req.Path, raw, req.Base,
	)
	if err != nil {
		if errors.Is(err, kernel.ErrConflict) {
			writeError(w, http.StatusConflict, "版本冲突")
			return
		}
		writeWorldErrorAs(w, err, "save failed")
		return
	}
	writeJSON(w, http.StatusOK, fileSaveResponse{
		Seq: receipt.Seq, Hash: receipt.Hash, Stamp: receipt.Stamp, Changed: receipt.Changed,
	})
}

// handleSyncStatus 只读 baseline 的元信息，不碰世界。
func (s *Server) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	_, at, ok, err := s.k.World().LoadBaseline()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "baseline unavailable")
		return
	}
	writeJSON(w, http.StatusOK, syncStatusResponse{Baseline: ok, Time: at})
}

// handleSync 把「上次对账之后、人直接在磁盘上做的改动」补进链。
//
// 整个读基准 → 拍快照 → 补指令对 → 写链 → 存基准都在 kernel 的临界区里
// （kernel.Reconcile）。放在这里做的话，两个并发请求会各拍一张快照，
// 后一张的前像还是前一张的旧基准；而且补删除时要写文件，那不该由 HTTP 层动手。
func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	res, err := s.k.Reconcile(kernel.Meta{Actor: kernel.ActorExternal})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "sync failed")
		return
	}
	writeJSON(w, http.StatusOK, syncResponse{
		Baseline: true, Time: res.Time, Created: res.Created,
		Changed: res.Changed, Added: res.Added, Removed: res.Removed,
		Pairs: res.Pairs, Seq: res.Seq, Hash: res.Hash,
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
	writeWorldErrorAs(w, err, "read failed")
}

// writeWorldErrorAs 同 writeWorldError，只是兜底短句由调用方给（读用 read，
// 写用 save）。仍然不回显 err 原文。
func writeWorldErrorAs(w http.ResponseWriter, err error, fallback string) {
	switch {
	case errors.Is(err, world.ErrInvalidPath),
		errors.Is(err, world.ErrEscapes),
		errors.Is(err, world.ErrNotRegular),
		errors.Is(err, world.ErrCaseCollision):
		writeError(w, http.StatusBadRequest, "invalid path")
	case errors.Is(err, world.ErrNotVisible), errors.Is(err, fs.ErrNotExist):
		writeError(w, http.StatusNotFound, "not found")
	default:
		writeError(w, http.StatusInternalServerError, fallback)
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

// onlyPost 把写端点钉死在 POST，并挡掉浏览器跨站构造的请求。
//
// 只监听回环不够：任意网页都能向 127.0.0.1:<port> 发一个不带 body 的 POST，
// 不需要读到响应就已经生效。自定义头 X-Reassay 会让浏览器先发 CORS 预检，
// 而我们对 OPTIONS 回 405，预检过不去；再补一道 Origin 同源检查，挡住
// 不带预检的旧式跨源表单。没有 Origin 的请求（同源 fetch、curl）由自定义
// 头兜底，不额外强制。
func onlyPost(next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		if r.Header.Get("X-Reassay") != "1" {
			writeError(w, http.StatusForbidden, "forbidden")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			if err != nil || !strings.EqualFold(parsed.Host, r.Host) {
				writeError(w, http.StatusForbidden, "forbidden")
				return
			}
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
