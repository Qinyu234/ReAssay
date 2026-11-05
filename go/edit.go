// Stage 2 minimal Edit: open / edit / save. Every save is one addressable
// snapshot, and the gesture is compiled into instruction text before it is
// recorded. No undo, no rollback, no syntax highlighting: those are later.
//
// The write path is deliberately single: the form submits instruction-shaped
// text (path + bytes), the kernel appends exactly one snapshot record. There
// is no second write entry and no client-side state.

package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type editFile struct {
	Path   string
	Blob   string
	Active bool
}

type editFrame struct {
	Index       int
	ID          string
	Origin      string
	Instruction string
}

type editView struct {
	FormatVersion int
	Stubs         []Stub
	Files         []editFile
	Chain         []editFrame
	Active        string
	Body          string
	Instruction   string
	Checkpoint    string
	SnapshotCount int
	LastSaved     string
	Error         string
	Flash         string
}

// validEditPath keeps the skeleton's write surface small: relative, no parent
// traversal, no separators, no NUL. New paths are allowed; they show up as
// "added" in the replay timeline.
func validEditPath(path string) bool {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
		return false
	}
	return !strings.ContainsAny(path, "\\\x00")
}

// EditInstruction compiles one save gesture into deterministic text. It is
// the "instruction text in" half of the kernel seam; the snapshot record is
// the "execution record out" half.
func EditInstruction(path, body string) string {
	sum := sha256.Sum256([]byte(body))
	return fmt.Sprintf("replace %s with %d bytes (%x)", path, len(body), sum[:4])
}

func editChain(snapshots []SnapshotRecord) []editFrame {
	out := make([]editFrame, 0, 8)
	for i := len(snapshots) - 1; i >= 0 && len(out) < 8; i-- {
		out = append(out, editFrame{
			i, ShortID(snapshots[i].ID), snapshots[i].Origin, snapshots[i].Instruction,
		})
	}
	return out
}

// editFiles returns the tree plus the path that actually resolved (which may
// be the first file when the requested path is empty or unknown).
func editFiles(current map[string]string, path string) ([]editFile, string) {
	keys := sortedKeys(current)
	files := make([]editFile, 0, len(keys))
	for _, key := range keys {
		files = append(files, editFile{key, ShortID(current[key]), key == path})
	}
	if path == "" && len(keys) > 0 {
		path = keys[0]
	}
	found := false
	for i := range files {
		if files[i].Path == path {
			files[i].Active = true
			found = true
		}
	}
	if !found && len(files) > 0 {
		path = files[0].Path
		files[0].Active = true
	}
	return files, path
}

func (s *Server) editBody(current map[string]string, path string) (string, error) {
	blob, ok := current[path]
	if !ok {
		return "", nil // a brand-new path has no bytes yet
	}
	body, err := s.Store.Get(blob)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

func (s *Server) editView(path string) editView {
	view := editView{
		FormatVersion: FormatVersion,
		Stubs:         Stubs,
		SnapshotCount: len(s.Journal.Snapshots()),
	}
	latest, ok := s.Journal.LatestSnapshot()
	if !ok {
		view.Error = "no checkpoint yet"
		return view
	}
	view.Checkpoint = ShortID(latest.ID)
	view.LastSaved = latest.Instruction
	view.Chain = editChain(s.Journal.Snapshots())

	current := s.Journal.Projected() // 重放 forward 表得到，不是某一帧的全量副本
	view.Files, path = editFiles(current, path)
	view.Active = path
	body, err := s.editBody(current, path)
	if err != nil {
		view.Error = err.Error()
	}
	view.Body = body
	if path != "" {
		view.Instruction = EditInstruction(path, body)
	}
	return view
}

func (s *Server) renderEdit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	view := s.editView(r.URL.Query().Get("path"))
	switch {
	case r.URL.Query().Get("saved") == "1":
		view.Flash = "Saved as a new frame: one forward/backward delta pair."
	case r.URL.Query().Get("nochange") == "1":
		view.Flash = "No change — nothing was recorded. no_change never enters the two columns."
	}
	s.renderHTML(w, "edit.html", view)
}

// renderEditSave is the only write entry of the Edit face. It appends one
// snapshot, then redirects so the whole page (tree, editor, chain) is rebuilt
// from the journal. hx-boost turns this into an asynchronous body swap.
func (s *Server) renderEditSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := r.FormValue("path")
	body := r.FormValue("body")
	if !validEditPath(path) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	latest, ok := s.Journal.LatestSnapshot()
	if !ok {
		http.Error(w, "no checkpoint to fork from", http.StatusConflict)
		return
	}
	blob, err := s.Store.Put([]byte(body))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 存的是两列 diff，不是新的一份全量世界。Backward 是执行那一刻构造的
	// 严格逆元：逆元缺失是错误，不允许留下一条撤不回去的 forward。
	forward := Change{Path: path, Before: s.Journal.Projected()[path], After: blob}
	if forward.Before == forward.After {
		// commands.py 的硬约束：no_change 不进两张表。内容寻址让"没变"
		// 就是同一个 blob，所以这里不需要比较正文，也不该为它留下一帧。
		http.Redirect(w, r,
			"/edit?path="+url.QueryEscape(path)+"&nochange=1",
			http.StatusSeeOther)
		return
	}
	backward := forward.Invert()
	instruction := EditInstruction(path, body)

	frame := SnapshotRecord{
		V:           FormatVersion,
		Kind:        KindSnapshot,
		ID:          DeltaID(latest.ID, []Change{forward}, []Change{backward}, instruction),
		Parent:      latest.ID,
		At:          s.Now(),
		Origin:      "edit",
		Instruction: instruction,
		Forward:     []Change{forward},
		Backward:    []Change{backward},
	}
	if err := s.Journal.Append(frame); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	// 当前世界是重放结果；同步给内置世界后，旧 checkpoint 的 replay 会按
	// F8 报 diverged——世界变了就说复现不了，不给干净的假结果。
	if s.World.Dir == "" {
		s.World.Files = s.Journal.Projected()
	}
	http.Redirect(w, r,
		"/edit?path="+url.QueryEscape(path)+"&saved=1",
		http.StatusSeeOther)
}
