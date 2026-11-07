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
	Base          string
	Stale         string
	OOB           bool
}

func validEditPath(path string) bool {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "..") {
		return false
	}
	return !strings.ContainsAny(path, "\\\x00")
}

type EditCommand struct {
	Kind string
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
	view.Base = latest.ID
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
		view.Flash = "Checkpoint sealed. Trust anchor committed; the world can be rebuilt from it."
	}
	s.renderHTML(w, "edit.html", view)
}

type editCmd struct {
	op     string
	path   string
	body   string
	base   string
	fn     func() error
	result string
	done   chan error
}

var (
	errNoUndo     = errors.New("nothing to undo")
	errSuperseded = errors.New("superseded")
	errClosed     = errors.New("server closed")
)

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

func (s *Server) Close() {
	s.closeOnce.Do(func() { close(s.quit) })
	s.runWG.Wait()
}

func (s *Server) dispatch(op, path, body string) (string, error) {
	return s.dispatchAt(op, path, body, "")
}

// dispatchAt runs one editor op on the writer, retrying a failed attempt under
// the same policy the executor uses. A retry re-enqueues instead of waiting on
// the actor, so the backoff never holds the writer.
func (s *Server) dispatchAt(op, path, body, base string) (string, error) {
	policy := s.Retry.orDefault()
	started := policy.Clock()
	for attempt := 1; ; attempt++ {
		cmd := &editCmd{op: op, path: path, body: body, base: base, done: make(chan error, 1)}
		err := s.enqueue(cmd)
		if err == nil {
			return cmd.result, nil
		}
		if !retryableError(err) {
			return "", err
		}
		wait, ok := policy.Next(attempt, policy.Clock().Sub(started))
		if !ok {
			return "", err
		}
		policy.Sleep(wait)
	}
}

// mutate runs fn on the single writer. Every mutation goes through here so
// seq allocation, journal appends and registry commits share one order.
func (s *Server) mutate(fn func() error) error {
	if fn == nil {
		return fmt.Errorf("nil mutation")
	}
	if s.cmdCh == nil {
		// Tests build a bare Server with no writer goroutine.
		return fn()
	}
	return s.enqueue(&editCmd{op: "fn", fn: fn, done: make(chan error, 1)})
}

func (s *Server) enqueue(cmd *editCmd) error {
	select {
	case <-s.quit:
		return errClosed
	default:
	}
	select {
	case s.cmdCh <- cmd:
	case <-s.quit:
		return errClosed
	}
	select {
	case err := <-cmd.done:
		return err
	case <-s.quit:
		return errClosed
	}
}

func (s *Server) applyEdit(cmd *editCmd) error {
	switch cmd.op {
	case "input", "save":
		status, err := s.appendEditFrame(cmd.path, cmd.body, cmd.base)
		cmd.result = status
		return err
	case "undo":
		return s.applyUndo(cmd.path)
	case "checkpoint":
		return s.applyCheckpoint(cmd.path)
	case "fn":
		return cmd.fn()
	default:
		return fmt.Errorf("unknown edit op %q", cmd.op)
	}
}

// applyUndo puts the last reversible frame's change back. It is an instruction
// like any other, so it enters the pool, is authorized, and is retried — a frame
// written without a call would be a world change nobody asked for.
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
	// The backward change is the one that puts the world back: it names the blob
	// that was there before, or the absence that was there before.
	undo := frames[idx].Backward[0]
	instruction := "undo " + frames[idx].Instruction

	capability, manifest := "write_blob", "write_blob@v1"
	args := []string{undo.Path, undo.After}
	switch tombstone := s.Journal.Tombstones()[undo.Path]; {
	case undo.After == "":
		// Nothing was there before: undoing a creation removes the name.
		capability, manifest = "delete_path", "delete_path@v1"
		args = []string{undo.Path}
	case tombstone == undo.After:
		// The name was deleted by the frame being undone, so the content we want
		// back is exactly the content the tombstone kept: restore it rather than
		// writing over a locked name.
		capability, manifest = "restore_path", "restore_path@v1"
		args = []string{undo.Path}
	}

	inv := Invocation{
		User: "local", Capability: capability, Manifest: manifest,
		Paths: []string{undo.Path}, Origin: "undo",
	}
	out := s.invokeOnActor(inv, instruction, args, nil)
	if !out.Permitted() {
		// Nothing else will conclude this call: the retry loop is not involved
		// when the executor runs directly on the writer.
		_ = s.closeCallOnActor(inv, out, 1, 0)
		return outcomeError{detail: out.Detail, retry: out.MayRetry}
	}
	return nil
}

func (s *Server) applyCheckpoint(path string) error {
	latest, ok := s.Journal.LatestSnapshot()
	if !ok {
		return fmt.Errorf("no checkpoint to fork from")
	}
	files := s.Journal.Projected()
	return s.World.commitFrame(s.Journal, SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID: SnapshotID(latest.ID, files), Parent: latest.ID, At: s.Now(),
		Origin: "checkpoint", Files: files,
	})
}

func (s *Server) appendEditFrame(path, body, base string) (string, error) {
	if _, ok := s.Journal.LatestSnapshot(); !ok {
		return "", fmt.Errorf("no checkpoint to fork from")
	}
	current := s.Journal.Projected()
	before, err := s.editBody(current, path)
	if err != nil {
		return "", err
	}
	cmd := minimalEdit(before, body)
	blob, err := s.Store.Put([]byte(body))
	if err != nil {
		return "", err
	}
	forward := Change{Path: path, Before: current[path], After: blob}

	// A save that changes nothing is still an instruction: the caller asked for
	// this body here, and "asked and nothing moved" is a different fact from
	// "never asked". It enters the pool, produces no frame, and therefore adds no
	// step to the timeline.
	instruction := EditInstruction(path, cmd)
	if cmd.Kind == "none" || forward.Before == forward.After {
		instruction = "save " + path + " (unchanged)"
	}

	// A save is a write call, not a special edit handler: it is authorized,
	// recorded and committed like any other capability use. We are already on
	// the writer here, so the executor body runs directly.
	inv := Invocation{
		User:       "local",
		Capability: CapabilityWrite,
		Manifest:   "write@v1",
		Paths:      []string{path},
		Base:       base,
		Origin:     "edit",
	}
	out := s.invokeOnActor(inv, instruction, []string{path, body}, nil)
	if !out.Permitted() {
		// Nothing else will conclude this call: the retry loop is not involved
		// when the executor runs directly on the writer.
		_ = s.closeCallOnActor(inv, out, 1, 0)
		if out.Code == CodeSuperseded {
			// The editor keeps its 409: this is the one failure the UI must show
			// rather than swallow, because the user's text was computed from a
			// world that has moved.
			return "", fmt.Errorf("%w: %s", errSuperseded, out.Detail)
		}
		return "", outcomeError{detail: out.Detail, retry: out.MayRetry}
	}
	if !out.Mutated {
		return "nochange", nil
	}
	return "ok", nil
}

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
	status, err := s.dispatchAt("save", path, r.FormValue("body"), r.FormValue("base"))
	if err != nil {
		if errors.Is(err, errSuperseded) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flag := "saved=1"
	if status == "nochange" {
		flag = "nochange=1"
	}
	http.Redirect(w, r, "/edit?path="+url.QueryEscape(path)+"&"+flag, http.StatusSeeOther)
}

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
	view := s.editView(path)
	_, err := s.dispatchAt("input", path, r.FormValue("body"), r.FormValue("base"))
	if err != nil {
		if errors.Is(err, errSuperseded) {
			view.Stale = err.Error()
			s.renderHTML(w, "edit-trace", view)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	view = s.editView(path)
	view.OOB = true
	s.renderHTML(w, "edit-input", view)
}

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
