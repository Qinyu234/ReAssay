package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

var uiTemplates = template.Must(template.New("ui").Funcs(template.FuncMap{
	"short":         ShortID,
	"fixtureNotice": func() string { return FixtureNotice },
	"paramsLines": func(m map[string]any) string {
		if len(m) == 0 {
			return ""
		}
		var b strings.Builder
		for k, v := range m {
			fmt.Fprintf(&b, "%s = %v\n", k, v)
		}
		return strings.TrimRight(b.String(), "\n")
	},
}).ParseFS(embedded,
	"static/assay.html", "static/edit.html", "static/brief.html",
	"static/report.html", "static/state.html", "static/step.html",
	"static/steps.html",
	"static/registry.html", "static/edit-trace.html", "static/edit-input.html"))

type assayView struct {
	FormatVersion int
	Stubs         []Stub
	Snapshots     []SnapshotRecord
	Runs          []RunRecord
	Commands      []commandView
	Variants      []Variant
	Baseline      string
	Checkpoint    string
	Fixtures      bool
	Data          FixtureSet
	Step          stepView
	Report        *Report
	Error         string

	RegistryList       []Manifest
	RegistryMsg        string
	RegistryOK         bool
	RegistryConfirm    *pendingReg
	RegistryBreaking   bool
	BreakingCommitment string
	RegistryQuery      string
	RegistryTier       string
	RegistryStore      string
	RegistryEdit       *Manifest
	Verify             VerifyResult

	// Cursor is the one position every other region answers about. The page has
	// no client-side state: the row you are standing on is a query parameter,
	// and the fragment swaps it.
	Cursor cursorView
}

// commandView is one instruction joined with what became of it. The text that
// entered the door and the call's outcome are different records on purpose; the
// UI shows them together because "asked" without "answered" is half a fact.
type commandView struct {
	Seq         uint64
	User        string
	Manifest    string
	Instruction string
	Effect      string
	Code        string
	CallID      string
}

// commandViews joins commands to their effective call record, newest first: the
// last thing asked is the thing being looked at.
func (s *Server) commandViews() []commandView {
	calls := s.Journal.EffectiveCalls()
	effective := make(map[string]CallRecord, len(calls))
	for _, call := range calls {
		effective[call.CallID] = call
	}
	commands := s.Journal.Commands()
	out := make([]commandView, 0, len(commands))
	for _, command := range commands {
		row := commandView{
			Seq:         command.Seq,
			User:        command.User,
			Manifest:    command.Manifest,
			Instruction: command.Instruction,
			CallID:      command.CallID,
		}
		if call, ok := effective[command.CallID]; ok {
			row.Effect = call.Effect
			row.Code = call.Code
		}
		out = append(out, row)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func (s *Server) baselineCheckpoint() string {
	for _, snapshot := range s.Journal.Snapshots() {
		if _, ok := s.Journal.FactualRun(snapshot.ID); ok {
			return snapshot.ID
		}
	}
	return ""
}

func variantArms(s *Server) []Variant {
	if s != nil && s.Registry != nil {
		return s.Registry.arms()
	}
	return Variants()
}

func (s *Server) assayView() assayView {
	snapshots := s.Journal.Snapshots()
	checkpoint := s.baselineCheckpoint()
	if checkpoint == "" {
		if latest, ok := s.Journal.LatestSnapshot(); ok {
			checkpoint = latest.ID
		}
	}
	view := assayView{
		FormatVersion: FormatVersion,
		Stubs:         Stubs,
		Snapshots:     snapshots,
		Runs:          s.Journal.Runs(),
		Commands:      s.commandViews(),
		Variants:      variantArms(s),
		Baseline:      BaselineVariant,
		Checkpoint:    checkpoint,
		Fixtures:      s.Fixtures,
		Step:          s.stepView(len(snapshots) - 1),
	}
	if s.Fixtures {
		view.Data = FixtureData
	}
	if s.Registry != nil {
		if list, err := s.Registry.All(); err == nil {
			view.RegistryList = list
		}
	}
	view.RegistryBreaking = s.Breaking.Load()
	view.BreakingCommitment = breakingCommitment
	view.Verify = s.Journal.Verify(s.Settings.CorePaths)
	view.Cursor = s.cursor("", 0, nil)
	return view
}

func (s *Server) renderHTML(w http.ResponseWriter, name string, view any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := uiTemplates.ExecuteTemplate(w, name, view); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func (s *Server) renderAssay(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	at := 0
	if raw := r.URL.Query().Get("at"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			at = parsed
		}
	}
	view := s.assayView()
	view.Cursor = s.cursor(r.URL.Query().Get("cp"), at, nil)
	s.renderHTML(w, "assay.html", view)
}

func (s *Server) runFromForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	request := backtestRequest{
		Variant:    r.FormValue("variant"),
		Mode:       r.FormValue("mode"),
		Checkpoint: r.FormValue("checkpoint"),
	}
	if request.Checkpoint == "" {
		request.Checkpoint = s.baselineCheckpoint()
	}
	view := s.assayView()
	report, err := s.runBacktest(request)
	if err != nil {
		view.Error = err.Error()
	} else {
		view.Report = &report
	}
	s.renderHTML(w, "report", view)
}

func (s *Server) renderState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	s.renderHTML(w, "state", s.assayView())
}

type pathChange struct {
	Path string
	Kind string
	Blob string
}

type evidenceRow struct {
	Kind   string
	Label  string
	Detail string
	At     string
}

type stepCell struct {
	Index   int
	Current bool
}

type stepView struct {
	Index, Total int
	Last         int
	Prev, Next   int
	IsLatest     bool
	ID           string
	Parent       string
	Origin       string
	At           string
	Tracked      int
	Changes      []pathChange
	Evidence     []evidenceRow
	Cells        []stepCell
	Seek         SeekPlan
}

func clock(at int64) string { return time.Unix(at, 0).Format("15:04:05") }

func frameChanges(frame SnapshotRecord) []pathChange {
	var out []pathChange
	if frame.Files != nil {
		for _, key := range sortedKeys(frame.Files) {
			out = append(out, pathChange{key, "added", ShortID(frame.Files[key])})
		}
		return out
	}
	for _, change := range frame.Forward {
		kind, blob := "changed", change.After
		switch {
		case change.Before == "":
			kind = "added"
		case change.After == "":
			kind, blob = "removed", change.Before
		}
		out = append(out, pathChange{change.Path, kind, ShortID(blob)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

type timedEvidence struct {
	at  int64
	row evidenceRow
}

func (s *Server) runEvidence(cur SnapshotRecord) []timedEvidence {
	var out []timedEvidence
	for _, run := range s.Journal.Runs() {
		if run.Checkpoint != cur.ID {
			continue
		}
		out = append(out, timedEvidence{run.At, evidenceRow{
			"execution", run.Arm + " · " + run.Tool,
			strconv.Itoa(len(run.Samples)) + " observations (" + run.InputOrigin + ")",
			clock(run.At),
		}})
	}
	return out
}

func (s *Server) conclusionEvidence(cur SnapshotRecord) []timedEvidence {
	runsHere := map[string]bool{}
	for _, run := range s.Journal.Runs() {
		if run.Checkpoint == cur.ID {
			runsHere[run.RunID] = true
		}
	}
	var out []timedEvidence
	for _, record := range s.Journal.Conclusions() {
		if !runsHere[record.RunID] {
			continue
		}
		out = append(out, timedEvidence{record.At, evidenceRow{
			"conclusion", record.Conclusion.Claim,
			strconv.Itoa(len(record.Conclusion.Diff)) + " diff rows", clock(record.At),
		}})
	}
	return out
}

func (s *Server) stepEvidence(cur SnapshotRecord) []evidenceRow {
	rows := s.runEvidence(cur)
	rows = append(rows, s.conclusionEvidence(cur)...)
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].at > rows[j].at })
	out := make([]evidenceRow, 0, 8)
	for i, row := range rows {
		if i >= 8 {
			break
		}
		out = append(out, row.row)
	}
	return out
}

func (s *Server) stepView(index int) stepView {
	snapshots := s.Journal.Snapshots()
	total := len(snapshots)
	if total == 0 {
		return stepView{}
	}
	if index < 0 {
		index = 0
	}
	if index >= total {
		index = total - 1
	}
	cur := snapshots[index]
	evidence := s.stepEvidence(cur)

	seekFiles, seek, err := s.Journal.Seek(index)
	tracked := 0
	if err == nil {
		tracked = len(seekFiles)
	}

	prev, next := index, index
	if index > 0 {
		prev = index - 1
	}
	if index+1 < total {
		next = index + 1
	}
	cells := make([]stepCell, 0, total)
	for i := 0; i < total; i++ {
		cells = append(cells, stepCell{i, i == index})
	}
	return stepView{
		Index: index, Total: total, Last: total - 1, Prev: prev, Next: next,
		IsLatest: index == total-1,
		ID:       ShortID(cur.ID), Parent: ShortID(cur.Parent),
		Origin: cur.Origin, At: clock(cur.At), Tracked: tracked,
		Changes: frameChanges(cur), Evidence: evidence,
		Cells: cells, Seek: seek,
	}
}

func (s *Server) renderStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	index := len(s.Journal.Snapshots()) - 1
	if raw := r.URL.Query().Get("i"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			index = parsed
		}
	}
	s.renderHTML(w, "step", s.stepView(index))
}

// --- the cursor -------------------------------------------------------------
//
// One page, one position. `at` is the row's index inside the instructions
// recorded after the checkpoint — the same number the replay calls a swap step,
// so the form hands it to runReplay without a second mapping. Nothing here holds
// client-side state: the position is a query parameter and the fragment swaps it.

// stepRow is one recorded sentence as the Assay face shows it. Asked and
// answered are separate records on purpose; the row joins them because "asked
// without answered" is half a fact. Compared is false until a replay has an
// opinion about this row, so the face never claims a comparison that did not run.
type stepRow struct {
	Idx         int
	At          int
	Seq         uint64
	User        string
	Manifest    string
	Instruction string
	Effect      string
	Code        string
	Swapped     bool
	Same        bool
	Compared    bool
	Replayable  bool
	State       string
}

type cursorView struct {
	Checkpoint string
	Rows       []stepRow
	Cur        stepRow
	CurAt      int
	Total      int
	Prev       int
	Next       int
	HasRows    bool
	Replayable int
	Tested     bool
	Diverged   bool
	First      int
	Complete   bool
	Reproduced bool
	Module     string
	Diff       []DiffRow
	Error      string
}

func (s *Server) cursorCheckpoint(cp string) (SnapshotRecord, bool) {
	if cp != "" {
		if record, _, ok := s.checkpointFiles(cp); ok {
			return record, true
		}
	}
	if id := s.baselineCheckpoint(); id != "" {
		if record, _, ok := s.checkpointFiles(id); ok {
			return record, true
		}
	}
	return s.Journal.LatestSnapshot()
}

func (s *Server) cursor(cp string, at int, report *ReplayReport) cursorView {
	view := cursorView{First: -1}
	checkpoint, ok := s.cursorCheckpoint(cp)
	if !ok {
		return view
	}
	view.Checkpoint = checkpoint.ID

	effects := map[string]CallRecord{}
	for _, call := range s.Journal.EffectiveCalls() {
		effects[call.CallID] = call
	}
	opinions := map[int]ReplayStep{}
	if report != nil {
		view.Tested = true
		view.Diverged = report.Diverged
		view.First = report.FirstDivergence
		view.Complete = report.Complete
		view.Reproduced = report.Reproduced
		view.Module = report.Module
		view.Diff = report.Diff
		for _, step := range report.Steps {
			opinions[step.Index] = step
		}
	}

	// The table is the whole recorded record; the checkpoint only decides which
	// rows a replay may touch. A row at or before the checkpoint is shown — it
	// happened — but it is not a swap candidate: a replay starts after it.
	commands := s.Journal.Commands()
	rows := make([]stepRow, 0, len(commands))
	replayable := 0
	for _, command := range commands {
		row := stepRow{
			Idx: len(rows), At: -1, Seq: command.Seq, User: command.User,
			Manifest: command.Manifest, Instruction: command.Instruction,
			State: "recorded",
		}
		if command.Seq > checkpoint.Seq {
			row.At = replayable
			row.Replayable = true
			row.State = "pending"
			replayable++
		}
		if call, ok := effects[command.CallID]; ok {
			row.Effect, row.Code = call.Effect, call.Code
		}
		if row.Replayable {
			if step, ok := opinions[row.At]; ok {
				row.Compared, row.Same, row.Swapped = true, step.Same, step.Swapped
				row.State = "differs"
				if step.Same {
					row.State = "same"
				}
				if step.Effect != "" {
					row.Effect = step.Effect
				}
				if step.Code != "" {
					row.Code = step.Code
				}
			}
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return view
	}
	view.HasRows = true
	view.Replayable = replayable
	view.Total = len(rows) - 1
	if at < 0 {
		at = 0
	}
	if at > view.Total {
		at = view.Total
	}
	view.CurAt = at
	view.Prev, view.Next = at, at
	if at > 0 {
		view.Prev = at - 1
	}
	if at < view.Total {
		view.Next = at + 1
	}
	// The face reads newest first — the last thing asked is the thing being
	// looked at — while At stays the replay's own numbering (0 at the first row
	// after the checkpoint), so the form can hand it straight to runReplay.
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	view.Rows = rows
	view.Cur = rows[at]
	return view
}

func (s *Server) renderCursor(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	at := 0
	if raw := r.URL.Query().Get("at"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			at = parsed
		}
	}
	s.renderHTML(w, "steps", s.cursor(r.URL.Query().Get("cp"), at, nil))
}

// replayFromForm is the same door as POST /v1/replay, with a form instead of
// JSON. It calls runReplay directly: a UI that re-implemented the replay would
// be a second way in, which is the one thing this kernel does not allow.
func (s *Server) replayFromForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	checkpoint := r.FormValue("checkpoint")
	cur, _ := strconv.Atoi(r.FormValue("cur"))
	at, _ := strconv.Atoi(r.FormValue("swap_at"))
	instruction := strings.TrimSpace(r.FormValue("instruction"))
	if instruction == "" {
		view := s.cursor(checkpoint, cur, nil)
		view.Error = "a swap needs replacement text — nothing ran"
		s.renderHTML(w, "steps", view)
		return
	}
	report, err := s.runReplay(ReplayRequest{
		Checkpoint: checkpoint,
		Swap:       &ReplaySwap{At: at, Instruction: instruction},
	})
	if err != nil {
		view := s.cursor(checkpoint, cur, nil)
		view.Error = err.Error()
		s.renderHTML(w, "steps", view)
		return
	}
	s.renderHTML(w, "steps", s.cursor(checkpoint, cur, &report))
}

type FixtureTask struct {
	ID     string
	Label  string
	Group  string
	Status string
}

type FixtureDimension struct {
	Name   string
	Values string
	Mode   string
}

type FixturePolicy struct {
	Key   string
	Value string
}

type FixtureMetric struct {
	Name  string
	Value string
	Note  string
}

type FixtureApproval struct {
	ID    string
	Kind  string
	State string
	Age   string
}

type FixtureSet struct {
	Tasks      []FixtureTask
	Dimensions []FixtureDimension
	Policy     []FixturePolicy
	Metrics    []FixtureMetric
	Approvals  []FixtureApproval
}

var FixtureData = FixtureSet{
	Tasks: []FixtureTask{
		{"T-104", "read clause 7", "contracts", "ready"},
		{"T-105", "summarize indemnity", "contracts", "ready"},
		{"T-106", "compare two readers", "readers", "ready"},
		{"T-107", "audit grant window", "policy", "blocked"},
	},
	Dimensions: []FixtureDimension{
		{"tool version", "read@v1 / read@v2 / read@v3", "variable"},
		{"input origin", "pin / acquire", "controlled"},
		{"capability", "read (fixed)", "fixed"},
	},
	Policy: []FixturePolicy{
		{"objective", "understand, not select"},
		{"budget", "not configured"},
		{"selection", "disabled · see 09"},
	},
	Metrics: []FixtureMetric{
		{"paired runs", "12", "synthetic"},
		{"reproducible", "9 / 12", "synthetic"},
		{"mean diff keys", "2.4", "synthetic"},
		{"verdicts emitted", "0", "by design"},
	},
	Approvals: []FixtureApproval{
		{"A-21", "human call", "pending", "2m ago"},
		{"A-22", "write grant", "pending", "8m ago"},
	},
}

const FixtureNotice = "Synthetic values for layout only — not recorded by the kernel."
