// Server-rendered UI. Pure html/template + htmx: no TypeScript, no npm,
// no build step, no hand-written JavaScript. Everything is embedded in the
// one binary. English only.
//
// Faces follow the roadmap order: Assay is the product; Edit and Brief are
// declared placeholders for stages 2 and 3, not half-built imitations.
//
// Step replay is a read-only projection of the snapshot chain: every frame
// is served as an htmx fragment, so scrubbing never writes history.

package main

import (
	"html/template"
	"log"
	"net/http"
	"sort"
	"strconv"
	"time"
)

var uiTemplates = template.Must(template.New("ui").Funcs(template.FuncMap{
	"short":         ShortID,
	"fixtureNotice": func() string { return FixtureNotice },
}).ParseFS(embedded,
	"static/assay.html", "static/edit.html", "static/brief.html",
	"static/report.html", "static/state.html", "static/step.html",
	"static/edit-trace.html"))

type assayView struct {
	FormatVersion int
	Stubs         []Stub
	Snapshots     []SnapshotRecord
	Runs          []RunRecord
	Variants      []Variant
	Baseline      string
	Checkpoint    string
	Fixtures      bool
	Data          FixtureSet
	Step          stepView
	Report        *Report
	Error         string
}

// baselineCheckpoint is the frame that actually has a factual (baseline) run.
// Editing appends frames with no factual arm, so replay must not silently
// follow the newest frame — that would report a missing pin instead of a
// reproducible comparison.
func (s *Server) baselineCheckpoint() string {
	for _, snapshot := range s.Journal.Snapshots() {
		if _, ok := s.Journal.FactualRun(snapshot.ID); ok {
			return snapshot.ID
		}
	}
	return ""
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
		Variants:      Variants(),
		Baseline:      BaselineVariant,
		Checkpoint:    checkpoint,
		Fixtures:      s.Fixtures,
		Step:          s.stepView(len(snapshots) - 1),
	}
	if s.Fixtures {
		view.Data = FixtureData
	}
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
	s.renderHTML(w, "assay.html", s.assayView())
}

// runFromForm is the only write entry of the UI. It resolves a variant by name
// from the closed table; no code is ever accepted from the browser.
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

// ---------- read-only step replay ----------

// pathChange is one real difference between a frame and its parent. Files
// holds blob ids, so "changed" means the id changed. Nothing is synthesised.
type pathChange struct {
	Path string
	Kind string // added | removed | changed
	Blob string
}

type evidenceRow struct {
	Kind   string // execution | authorization | conclusion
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

// frameChanges reads the diff that was **recorded at write time**. It does not
// compare two full file tables after the fact — that would make the two delta
// columns pointless. An anchor frame has no Forward, so its whole file table
// is the initial set of additions.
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
		if run.Checkpoint != cur.ID && run.At != cur.At {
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

func (s *Server) grantEvidence(cur SnapshotRecord) []timedEvidence {
	var out []timedEvidence
	for _, grant := range s.Journal.Grants() {
		if grant.IssuedAt > cur.At {
			continue
		}
		out = append(out, timedEvidence{grant.IssuedAt, evidenceRow{
			"authorization", grant.Capability, grant.Version, clock(grant.IssuedAt),
		}})
	}
	return out
}

func (s *Server) conclusionEvidence(cur SnapshotRecord, snapshots []SnapshotRecord, index int) []timedEvidence {
	var nextAt int64 = 1<<62 - 1
	if index+1 < len(snapshots) {
		nextAt = snapshots[index+1].At
	}
	var out []timedEvidence
	for _, record := range s.Journal.Conclusions() {
		if record.At < cur.At || record.At >= nextAt {
			continue
		}
		out = append(out, timedEvidence{record.At, evidenceRow{
			"conclusion", record.Conclusion.Claim,
			strconv.Itoa(len(record.Conclusion.Diff)) + " diff rows", clock(record.At),
		}})
	}
	return out
}

// stepEvidence pins evidence to one frame: runs on its checkpoint, grants
// issued no later than it, conclusions recorded before the next frame. This
// mirrors the "facts at <= step, executions at step" rule of the TS face.
func (s *Server) stepEvidence(cur SnapshotRecord, snapshots []SnapshotRecord, index int) []evidenceRow {
	rows := s.runEvidence(cur)
	rows = append(rows, s.grantEvidence(cur)...)
	rows = append(rows, s.conclusionEvidence(cur, snapshots, index)...)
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

// stepView projects one frame. Index outside the chain is clamped, never
// rejected: scrubbing past either end simply stays on the end frame.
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
	evidence := s.stepEvidence(cur, snapshots, index)
	// time travel = 找最近检查点 + 选较短方向重放。把这条路径显示出来，
	// 而不是假装"给 id 查一张表"。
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

func (s *Server) renderBrief(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	s.renderHTML(w, "brief.html", s.assayView())
}
