// Stage 2 minimal Edit. There is no save gesture: every edit is recorded
// automatically as one minimal instruction, and undo replays one backward
// delta. Checkpoints are sparse caches, never the primary path.
//
// Original semantics (Python face):
//   - 08-experience.md:16 "界面表现得像保存，底下每次都是新快照"
//   - 06-interface.md:31 "每条改世界的成功动作都带 replay：最小指令组 + 依据的基线"
//   - rollback.py        undo = reverse 表逆序重放；撤回本身也进两张表（可重做）

package main

import (
	"errors"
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
	Checkpoint  bool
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
	CanUndo       bool
	Error         string
	Flash         string
}

func validEditPath(path string) bool {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
		return false
	}
	return !strings.ContainsAny(path, "\\\x00")
}

// EditCommand 是把一次编辑压成的**最小指令组**（单处连续改动就是一条）。
type EditCommand struct {
	Kind string // insert | delete | replace | none
	At   int
	Old  string
	New  string
}

func (c EditCommand) String() string {
	switch c.Kind {
	case "insert":
		return fmt.Sprintf("insert@%d %q", c.At, c.New)
	case "delete":
		return fmt.Sprintf("delete@%d %q", c.At, c.Old)
	case "replace":
		return fmt.Sprintf("replace@%d %q -> %q", c.At, c.Old, c.New)
	default:
		return "no_change"
	}
}

// minimalEdit 用最长公共前后缀把 before→after 压成一条指令。
func minimalEdit(before, after string) EditCommand {
	prefix := 0
	for prefix < len(before) && prefix < len(after) && before[prefix] == after[prefix] {
		prefix++
	}
	suffix := 0
	for suffix < len(before)-prefix && suffix < len(after)-prefix &&
		before[len(before)-1-suffix] == after[len(after)-1-suffix] {
		suffix++
	}
	oldPart := before[prefix : len(before)-suffix]
	newPart := after[prefix : len(after)-suffix]
	cmd := EditCommand{Kind: "replace", At: prefix, Old: oldPart, New: newPart}
	switch {
	case oldPart == "" && newPart == "":
		cmd.Kind = "none"
	case oldPart == "":
		cmd.Kind = "insert"
	case newPart == "":
		cmd.Kind = "delete"
	}
	return cmd
}

func EditInstruction(path string, cmd EditCommand) string {
	return "edit " + path + " " + cmd.String()
}

func editChain(snapshots []SnapshotRecord) []editFrame {
	out := make([]editFrame, 0, 8)
	for i := len(snapshots) - 1; i >= 0 && len(out) < 8; i-- {
		out = append(out, editFrame{
			i, ShortID(snapshots[i].ID), snapshots[i].Origin,
			snapshots[i].Instruction, snapshots[i].Files != nil,
		})
	}
	return out
}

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
		return "", nil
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
	view.CanUndo = len(latest.Forward) == 1
	view.Chain = editChain(s.Journal.Snapshots())

	current := s.Journal.Projected()
	view.Files, path = editFiles(current, path)
	view.Active = path
	body, err := s.editBody(current, path)
	if err != nil {
		view.Error = err.Error()
	}
	view.Body = body
	if path != "" {
		view.Instruction = EditInstruction(path, minimalEdit(body, body))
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
		view.Flash = "Recorded one minimal instruction."
	case r.URL.Query().Get("nochange") == "1":
		view.Flash = "No change — nothing was recorded. no_change never enters the two columns."
	case r.URL.Query().Get("undone") == "1":
		view.Flash = "Undone by replaying one backward delta. The undo itself is recorded (redo is its inverse)."
	case r.URL.Query().Get("checkpointed") == "1":
		view.Flash = "Checkpoint written. It is a replay cache, not a new fact."
	}
	s.renderHTML(w, "edit.html", view)
}

// editCmd is one mutation to apply. It mirrors a Temporal Workflow Task: a unit
// of work handed to the single owner goroutine, which projects the current state
// from the journal (replay) and appends the resulting delta as a new event.
//
// Adapted from temporalio/sdk-go (MIT License, © Temporal Technologies Inc.):
//   - the deterministic runner applies one task at a time, in order
//     (docs/develop/go/best-practices/multithreading)
//   - the event history is the source of truth; state is rebuilt by replay,
//     never from a memory snapshot
//     (docs/queries — "This history is the source of truth for everything that
//      happens in the Workflow")
//   - Workflow code emits Commands; the Service records them as Events
//     (docs/encyclopedia/event-history/event-history-go)
// Our journal IS that event history; each edit delta is one command.
type editCmd struct {
	op     string // "input" | "undo" | "checkpoint" | "save"
	path   string
	body   string
	result string // for input/save: "ok" | "nochange"
	done   chan error
}

// errNoUndo means an undo was requested but there was no editable frame to revert.
var errNoUndo = errors.New("nothing to undo")

// run is the only goroutine that mutates the journal or the live world. Every
// edit, undo, and checkpoint is funneled through it, so the read-latest ->
// compute-delta -> append sequence is atomic with respect to other mutations.
// This is the reassay analogue of Temporal's deterministic runner: one owner,
// one task at a time; causal order equals delivery order, so no wall-clock
// batching is ever needed (the naive scheme this design replaces).
func (s *Server) run() {
	for {
		select {
		case cmd := <-s.cmdCh:
			cmd.done <- s.applyEdit(cmd)
		case <-s.quit:
			return
		}
	}
}

// Close stops the owner goroutine. Safe to call once.
func (s *Server) Close() { close(s.quit) }

// dispatch hands a command to the owner goroutine and waits for it to apply.
// It replaces the previous direct calls to appendEditFrame/appendDelta, which
// were racy under concurrent HTTP handlers (read-latest and append were not
// atomic — a TOCTOU that could fork the chain or make undo restore a stale
// prior value).
func (s *Server) dispatch(op, path, body string) (string, error) {
	cmd := &editCmd{op: op, path: path, body: body, done: make(chan error, 1)}
	s.cmdCh <- cmd
	return cmd.result, <-cmd.done
}

func (s *Server) applyEdit(cmd *editCmd) error {
	switch cmd.op {
	case "input", "save":
		status, err := s.appendEditFrame(cmd.path, cmd.body)
		cmd.result = status
		return err
	case "undo":
		return s.applyUndo(cmd.path)
	case "checkpoint":
		return s.applyCheckpoint(cmd.path)
	default:
		return fmt.Errorf("unknown edit op %q", cmd.op)
	}
}

// applyUndo replays ONE backward delta. The undo is itself recorded, so its own
// inverse is a redo — "撤回撤销" comes for free (rollback.py 纪律 3).
func (s *Server) applyUndo(path string) error {
	frames := s.Journal.Snapshots()
	idx := -1
	for i := len(frames) - 1; i >= 0; i-- {
		if len(frames[i].Forward) == 1 {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errNoUndo
	}
	undoForward := frames[idx].Backward[0]
	instruction := "undo " + frames[idx].Instruction
	return s.appendDelta(undoForward, undoForward.Invert(), instruction, "undo")
}

// applyCheckpoint writes a sparse replay cache (interface.py:871 "快照是缓存,
// 多几条只省时间"). It goes through the owner goroutine so it can never race a
// concurrent edit for the same latest frame.
func (s *Server) applyCheckpoint(path string) error {
	latest, ok := s.Journal.LatestSnapshot()
	if !ok {
		return fmt.Errorf("no checkpoint to fork from")
	}
	files := s.Journal.Projected()
	return s.Journal.Append(SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID: SnapshotID(latest.ID, files), Parent: latest.ID, At: s.Now(),
		Origin: "checkpoint", Files: files,
	})
}

// appendDelta is the core append, called only from the owner goroutine
// (applyEdit). One forward/backward pair, one frame.
func (s *Server) appendDelta(forward Change, backward Change, instruction, origin string) error {
	latest, ok := s.Journal.LatestSnapshot()
	if !ok {
		return fmt.Errorf("no checkpoint to fork from")
	}
	frame := SnapshotRecord{
		V:           FormatVersion,
		Kind:        KindSnapshot,
		ID:          DeltaID(latest.ID, []Change{forward}, []Change{backward}, instruction),
		Parent:      latest.ID,
		At:          s.Now(),
		Origin:      origin,
		Instruction: instruction,
		Forward:     []Change{forward},
		Backward:    []Change{backward},
	}
	if err := s.Journal.Append(frame); err != nil {
		return err
	}
	if s.World.Dir == "" {
		s.World.Files = s.Journal.Projected()
	}
	return nil
}

// appendEditFrame records one edit instruction automatically. It returns
// "nochange" when the bytes did not move, which must not enter either column.
func (s *Server) appendEditFrame(path, body string) (string, error) {
	current := s.Journal.Projected()
	before, err := s.editBody(current, path)
	if err != nil {
		return "", err
	}
	cmd := minimalEdit(before, body)
	if cmd.Kind == "none" {
		return "nochange", nil
	}
	blob, err := s.Store.Put([]byte(body))
	if err != nil {
		return "", err
	}
	forward := Change{Path: path, Before: current[path], After: blob}
	if forward.Before == forward.After {
		return "nochange", nil
	}
	if err := s.appendDelta(forward, forward.Invert(),
		EditInstruction(path, cmd), "edit"); err != nil {
		return "", err
	}
	return "ok", nil
}

// renderEditSave is the explicit/batch form of the same write path (kept for
// API and contract callers). The UI never shows a save button.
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
	if !validEditPath(path) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	status, err := s.dispatch("save", path, r.FormValue("body"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flag := "saved=1"
	if status == "nochange" {
		flag = "nochange=1"
	}
	http.Redirect(w, r, "/edit?path="+url.QueryEscape(path)+"&"+flag, http.StatusSeeOther)
}

// renderEditInput is the auto path: htmx posts on every input change, so there
// is no save gesture. It swaps only the instruction trace, never the textarea.
func (s *Server) renderEditInput(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := r.FormValue("path")
	if !validEditPath(path) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	if _, err := s.dispatch("input", path, r.FormValue("body")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.renderHTML(w, "edit-trace", s.editView(path))
}

// renderEditUndo replays ONE backward delta via the owner goroutine; the undo is
// itself recorded, so its own inverse is a redo — "撤回撤销" comes for free
// (rollback.py 纪律 3). See applyUndo for the core logic.
func (s *Server) renderEditUndo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := r.FormValue("path")
	if !validEditPath(path) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	flag := "undone=1"
	if _, err := s.dispatch("undo", path, ""); err != nil {
		if err == errNoUndo {
			flag = "nochange=1"
		} else {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	http.Redirect(w, r, "/edit?path="+url.QueryEscape(path)+"&"+flag, http.StatusSeeOther)
}

// renderEditCheckpoint writes a sparse replay cache via the owner goroutine.
// interface.py:871: "下次打开从最近那一条重放，而不是从链头。快照是缓存，多几条
// 只省时间". See applyCheckpoint for the core logic.
func (s *Server) renderEditCheckpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	path := r.FormValue("path")
	if !validEditPath(path) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	if _, err := s.dispatch("checkpoint", path, ""); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r,
		"/edit?path="+url.QueryEscape(path)+"&checkpointed=1", http.StatusSeeOther)
}
