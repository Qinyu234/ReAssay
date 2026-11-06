package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

type briefSession struct {
	Index   int
	ShortID string
	Origin  string
	At      string
	IsSeed  bool
}

type briefFile struct {
	Path   string
	Blob   string
	Active bool
}

type briefView struct {
	FormatVersion int
	Sessions      []briefSession
	Selected      int
	SelectedShort string
	Files         []briefFile
	ModelLabel    string
	ModelWired    bool
}

func (s *Server) briefSessions() []briefSession {
	snapshots := s.Journal.Snapshots()
	out := make([]briefSession, 0, len(snapshots))
	for i, record := range snapshots {
		out = append(out, briefSession{
			Index:   i,
			ShortID: ShortID(record.ID),
			Origin:  record.Origin,
			At:      clock(record.At),
			IsSeed:  record.Files != nil,
		})
	}
	return out
}

func (s *Server) buildBriefView(frame int) briefView {
	total := len(s.Journal.Snapshots())
	if total == 0 {
		return briefView{FormatVersion: FormatVersion, ModelLabel: "Human (this build)"}
	}
	if frame < 0 {
		frame = 0
	}
	if frame >= total {
		frame = total - 1
	}
	files := s.Journal.FrameFiles(frame)
	bf := make([]briefFile, 0, len(files))
	for _, key := range sortedKeys(files) {
		bf = append(bf, briefFile{Path: key, Blob: ShortID(files[key])})
	}
	if len(bf) > 0 {
		bf[0].Active = true
	}
	return briefView{
		FormatVersion: FormatVersion,
		Sessions:      s.briefSessions(),
		Selected:      frame,
		SelectedShort: ShortID(s.Journal.Snapshots()[frame].ID),
		Files:         bf,
		ModelLabel:    "Human (this build)",
		ModelWired:    false,
	}
}

func (s *Server) renderBrief(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/brief" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	frame := len(s.Journal.Snapshots()) - 1
	if raw := r.URL.Query().Get("frame"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			frame = parsed
		}
	}
	s.renderHTML(w, "brief.html", s.buildBriefView(frame))
}

func (s *Server) renderBriefFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	total := len(s.Journal.Snapshots())
	frame := total - 1
	if raw := r.URL.Query().Get("frame"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			frame = parsed
		}
	}
	path := r.URL.Query().Get("path")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if frame < 0 || frame >= total || path == "" {
		fmt.Fprintf(w, `<p class="notice warn-soft">No such path <code>%s</code> in frame %d (404).</p>`,
			template.HTMLEscapeString(path), frame)
		return
	}
	files := s.Journal.FrameFiles(frame)
	blob, ok := files[path]
	if !ok {
		fmt.Fprintf(w, `<p class="notice warn-soft">No such path <code>%s</code> in frame %s (404).</p>`,
			template.HTMLEscapeString(path), ShortID(s.Journal.Snapshots()[frame].ID))
		return
	}
	body, err := s.Store.Get(blob)
	if err != nil {
		fmt.Fprintf(w, `<p class="notice error">Cannot read blob %s: %s</p>`, ShortID(blob), template.HTMLEscapeString(err.Error()))
		return
	}
	fmt.Fprintf(w, `<div class="reader-head"><code>%s</code> <span class="mono">%s</span></div><pre class="reader">%s</pre>`,
		template.HTMLEscapeString(path), ShortID(blob), template.HTMLEscapeString(string(body)))
}

func (s *Server) renderBriefCompose(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	text := r.FormValue("message")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w,
		`<div class="msg"><span class="msg-role you">you</span><span class="msg-text">%s</span></div>`+
			`<div class="msg"><span class="msg-role sys">system</span><span class="msg-text muted">Delegation is not wired in this build — there is no agent backend to receive it. (stub, like H5/H6)</span></div>`,
		template.HTMLEscapeString(text))
}

func (s *Server) renderBriefModel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<span class="muted">not wired — “Human (this build)” is the only actor; no model backend is compiled into this binary.</span>`))
}

func (s *Server) renderSnapshotFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	id := r.PathValue("id")
	path := r.PathValue("path")
	if _, ok := s.Journal.Snapshot(id); !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no_such_frame", "id": id})
		return
	}
	idx := -1
	for i, record := range s.Journal.Snapshots() {
		if record.ID == id {
			idx = i
			break
		}
	}
	files := s.Journal.FrameFiles(idx)
	blob, ok := files[path]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"error": "no_such_path", "id": id, "path": path,
		})
		return
	}
	body, err := s.Store.Get(blob)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "blob_error", "detail": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"id":      id,
		"path":    path,
		"blob":    blob,
		"size":    len(body),
		"content": string(body),
	})
}
