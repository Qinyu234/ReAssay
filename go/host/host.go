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

const maxFileBytes = 512 * 1024

const (
	chainDefaultLimit = 100
	chainMaxLimit     = 500
)

type Config struct {
	Root      string
	DB        string
	StaticDir string
	SetupDir  string
}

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

func (s *Server) Handler() http.Handler { return s.handler }

func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		close(s.done)
		s.wg.Wait()
		s.hub.close()
		s.closeErr = s.store.Close()
	})
	return s.closeErr
}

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

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})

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
	Digest    string `json:"digest"`
}

type fileSaveRequest struct {
	Path string `json:"path"`
	Text string `json:"text"`
	Base string `json:"base"`
}

type fileSaveResponse struct {
	Seq     int64    `json:"seq"`
	Hash    string   `json:"hash,omitempty"`
	Stamp   string   `json:"stamp,omitempty"`
	Changed []string `json:"changed,omitempty"`
}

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
		Root:    s.k.World().Root(),
		Chain:   chainInfo{Head: head, Hash: hash, Pending: pending},
		Running: false,
		Time:    time.Now().UnixMilli(),
	})
}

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

type sessionDetail struct {
	ID     string        `json:"id"`
	Title  string        `json:"title"`
	Time   int64         `json:"time"`
	Events []store.Event `json:"events"`
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "bad id")
		return
	}
	session, err := s.store.Load(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "no such session")
		return
	}
	writeJSON(w, http.StatusOK, sessionDetail{
		ID: session.ID(), Title: sessionTitle(session),
		Time: sessionTime(session), Events: session.Events,
	})
}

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

func (s *Server) handleSyncStatus(w http.ResponseWriter, r *http.Request) {
	_, at, ok, err := s.k.World().LoadBaseline()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "baseline unavailable")
		return
	}
	writeJSON(w, http.StatusOK, syncStatusResponse{Baseline: ok, Time: at})
}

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

func clampLimit(limit int) int {
	if limit > chainMaxLimit {
		return chainMaxLimit
	}
	return limit
}

func childPath(dir, name string) string {
	if dir == "" {
		return name
	}
	return dir + "/" + name
}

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

func oneLine(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return text
}

func writeWorldError(w http.ResponseWriter, err error) {
	writeWorldErrorAs(w, err, "read failed")
}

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
