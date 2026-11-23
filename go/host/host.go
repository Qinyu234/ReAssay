package host

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"reassay/configuration"
	"reassay/kernel"
	"reassay/objects"
	"reassay/setup"
	"reassay/store"
	"reassay/telemetry"
	"reassay/web"
	"reassay/world"
)

const maxFileBytes = 512 * 1024

const (
	chainDefaultLimit = 100
	chainMaxLimit     = 500
)

type Config struct {
	Root               string
	DB                 string
	StaticDir          string
	SetupDir           string
	ObjectsPath        string
	ConfigurationsPath string
	MCPURL             string
	MCPToken           string
	MCPTokenFile       string
}

type Server struct {
	k              *kernel.K
	store          *store.Store
	setup          *setup.Store
	objects        *objects.Store
	configurations *configuration.Store
	root           string
	static         string
	mcpURL         string
	mcpToken       string
	mcpTokenFile   string
	client         *http.Client
	hub            *hub

	recorder *telemetry.Recorder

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

	objectsPath := cfg.ObjectsPath
	if objectsPath == "" {
		objectsPath = filepath.Join(setupStore.Dir(), "objects.json")
	}
	objectsStore, err := objects.Open(objectsPath)
	if err != nil {
		st.Close()
		return nil, fmt.Errorf("host: 打开对象库: %w", err)
	}

	configurationsPath := cfg.ConfigurationsPath
	if configurationsPath == "" {
		configurationsPath = filepath.Join(setupStore.Dir(), "configurations.json")
	}
	configurationsStore, err := configuration.Open(configurationsPath)
	if err != nil {
		objectsStore.Close()
		st.Close()
		return nil, fmt.Errorf("host: 打开配置库: %w", err)
	}
	recorder, err := telemetry.Open(k.World().State())
	if err != nil {
		configurationsStore.Close()
		objectsStore.Close()
		st.Close()
		return nil, fmt.Errorf("host: 打开轨迹: %w", err)
	}

	s := &Server{
		k: k, store: st, setup: setupStore, objects: objectsStore,
		configurations: configurationsStore,
		root:           cfg.Root, static: cfg.StaticDir,
		mcpURL: cfg.MCPURL, mcpToken: cfg.MCPToken, mcpTokenFile: cfg.MCPTokenFile,
		client: &http.Client{Timeout: 120 * time.Second},
		hub:    newHub(), done: make(chan struct{}), recorder: recorder,
	}
	s.handler = s.buildRoutes()
	s.wg.Add(1)
	go s.poll()
	return s, nil
}

func (s *Server) Handler() http.Handler { return s.recorder.Middleware("host", s.handler) }

func (s *Server) Close() error {
	s.closeOnce.Do(func() {
		close(s.done)
		s.wg.Wait()
		s.hub.close()
		s.closeErr = s.store.Close()
		if s.objects != nil {
			if err := s.objects.Close(); err != nil && s.closeErr == nil {
				s.closeErr = err
			}
		}
		if s.configurations != nil {
			if err := s.configurations.Close(); err != nil && s.closeErr == nil {
				s.closeErr = err
			}
		}
		if err := s.recorder.Close(); err != nil && s.closeErr == nil {
			s.closeErr = err
		}
	})
	return s.closeErr
}

func (s *Server) buildRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /api/objects", onlyGet(s.handleObjects))
	mux.Handle("POST /api/objects", requireMutation(s.handleObjectCreate))
	mux.Handle("GET /api/objects/{id}", onlyGet(s.handleObjectGet))
	mux.Handle("PATCH /api/objects/{id}", requireMutation(s.handleObjectPatch))
	mux.Handle("DELETE /api/objects/{id}", requireMutation(s.handleObjectDelete))
	mux.Handle("GET /api/configurations", onlyGet(s.handleConfigurations))
	mux.Handle("POST /api/configurations", requireMutation(s.handleConfigurationCreate))
	mux.Handle("GET /api/configurations/{id}", onlyGet(s.handleConfigurationGet))
	mux.Handle("GET /api/configurations/{id}/revisions", onlyGet(s.handleConfigurationRevisions))
	mux.Handle("GET /api/configurations/{id}/revisions/{revision}", onlyGet(s.handleConfigurationRevision))
	mux.Handle("POST /api/configurations/{id}/revisions", requireMutation(s.handleConfigurationPublish))
	mux.Handle("GET /api/personas", onlyGet(s.handlePersonas))
	mux.Handle("POST /api/personas", requireMutation(s.handlePersonaCreate))
	mux.Handle("GET /api/personas/{id}", onlyGet(s.handlePersonaGet))
	mux.Handle("POST /api/personas/{id}/revisions", requireMutation(s.handlePersonaPublish))
	mux.Handle("GET /api/skills", onlyGet(s.handleSkills))
	mux.Handle("POST /api/skills", requireMutation(s.handleSkillCreate))
	mux.Handle("GET /api/skills/{id}", onlyGet(s.handleSkillGet))
	mux.Handle("POST /api/skills/{id}/revisions", requireMutation(s.handleSkillPublish))
	mux.Handle("/api/workspace", onlyGet(s.handleWorkspace))
	mux.Handle("/api/sessions", onlyGet(s.handleSessions))
	mux.Handle("POST /api/sessions", requireMutation(s.handleSessionCreate))
	mux.Handle("/api/sessions/{id}", onlyGet(s.handleSession))
	mux.Handle("POST /api/sessions/{id}/send", requireMutation(s.handleSessionSend))
	mux.Handle("POST /api/sessions/{id}/compact", requireMutation(s.handleSessionCompact))
	mux.Handle("POST /api/sessions/{id}/clear", requireMutation(s.handleSessionClear))
	mux.Handle("/api/chain", onlyGet(s.handleChain))
	mux.Handle("/api/chain/{seq}", onlyGet(s.handleChainRecord))
	mux.Handle("/api/files", onlyGet(s.handleFiles))
	mux.Handle("/api/references", onlyGet(s.handleReferences))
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
	mux.Handle("/api/file/rename", onlyPost(s.handleFileRename))
	mux.Handle("/api/file/delete", onlyPost(s.handleFileDelete))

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

type fileRenameRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type fileDeleteRequest struct {
	Path string `json:"path"`
}

type fileSaveResponse struct {
	Seq     int64    `json:"seq"`
	Hash    string   `json:"hash,omitempty"`
	Stamp   string   `json:"stamp,omitempty"`
	Changed []string `json:"changed,omitempty"`
	TraceID string   `json:"trace_id,omitempty"`
	SpanID  string   `json:"span_id,omitempty"`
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
	ID       string        `json:"id"`
	Title    string        `json:"title"`
	Time     int64         `json:"time"`
	Parent   string        `json:"parent"`
	Root     string        `json:"root"`
	Depth    int           `json:"depth"`
	Kind     string        `json:"kind"`
	Provider string        `json:"provider"`
	Model    string        `json:"model"`
	Events   []store.Event `json:"events"`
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
		Time:   sessionTime(session),
		Parent: session.Header.Parent, Root: session.Header.Root,
		Depth: session.Header.Depth, Kind: session.Header.Kind,
		Provider: session.Header.Provider, Model: session.Header.Model,
		Events: session.Events,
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
		if errors.Is(err, world.ErrCaseCollision) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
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
	traceID, spanID := telemetry.TraceIDs(r.Context())
	receipt, err := s.k.WriteFile(
		kernel.Meta{Actor: kernel.ActorHuman, Cmd: "保存 " + req.Path, TraceID: traceID, SpanID: spanID},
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
	writeFileReceipt(w, receipt)
}

func (s *Server) handleFileRename(w http.ResponseWriter, r *http.Request) {
	var req fileRenameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if req.From == "" || req.To == "" {
		writeError(w, http.StatusBadRequest, "from and to are required")
		return
	}
	traceID, spanID := telemetry.TraceIDs(r.Context())
	receipt, err := s.k.RenameFile(
		kernel.Meta{Actor: kernel.ActorHuman, Cmd: "重命名 " + req.From + " → " + req.To, TraceID: traceID, SpanID: spanID},
		req.From, req.To,
	)
	if err != nil {
		switch {
		case errors.Is(err, kernel.ErrTargetExists):
			writeError(w, http.StatusConflict, "目标已存在")
		case errors.Is(err, kernel.ErrNoParent):
			writeError(w, http.StatusBadRequest, "目标目录不存在")
		case errors.Is(err, fs.ErrNotExist):
			writeError(w, http.StatusNotFound, "not found")
		default:
			writeWorldErrorAs(w, err, "rename failed")
		}
		return
	}
	writeFileReceipt(w, receipt)
}

func (s *Server) handleFileDelete(w http.ResponseWriter, r *http.Request) {
	var req fileDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if req.Path == "" {
		writeError(w, http.StatusBadRequest, "path is required")
		return
	}
	traceID, spanID := telemetry.TraceIDs(r.Context())
	receipt, err := s.k.DeleteFile(
		kernel.Meta{Actor: kernel.ActorHuman, Cmd: "删除 " + req.Path, TraceID: traceID, SpanID: spanID},
		req.Path,
	)
	if err != nil {
		writeWorldErrorAs(w, err, "delete failed")
		return
	}
	writeFileReceipt(w, receipt)
}

func writeFileReceipt(w http.ResponseWriter, receipt kernel.Receipt) {
	writeJSON(w, http.StatusOK, fileSaveResponse{
		Seq: receipt.Seq, Hash: receipt.Hash, Stamp: receipt.Stamp, Changed: receipt.Changed,
		TraceID: receipt.TraceID, SpanID: receipt.SpanID,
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
	traceID, spanID := telemetry.TraceIDs(r.Context())
	res, err := s.k.Reconcile(kernel.Meta{Actor: kernel.ActorExternal, TraceID: traceID, SpanID: spanID})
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
	guarded := requireMutation(next)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		guarded.ServeHTTP(w, r)
	})
}

func requireMutation(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
	}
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
