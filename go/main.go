package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed static/*
var embedded embed.FS

type Server struct {
	Store    *Store
	Journal  *Journal
	World    *World
	Now      func() int64
	Fixtures bool

	Registry     *Registry
	RegistryPath string

	Settings Settings
	Breaking atomic.Bool

	// Retry bounds automatic retries of a failed execution. A test replaces the
	// seams; production runs DefaultRetry.
	Retry RetryPolicy

	// Clock stamps message ids. It is a hybrid logical clock, so an id never
	// goes backwards even when the wall clock does.
	Clock *HLC

	cmdCh     chan *editCmd
	quit      chan struct{}
	closeOnce sync.Once
	runWG     sync.WaitGroup
}

func OpenServer(root, worldDir string, now func() int64) (*Server, error) {
	store, err := OpenStore(root)
	if err != nil {
		return nil, err
	}
	journal, err := OpenJournal(filepath.Join(root, JournalFile))
	if err != nil {
		return nil, err
	}
	world, err := OpenWorld(store, worldDir)
	if err != nil {
		return nil, err
	}
	server := &Server{
		Store: store, Journal: journal, World: world, Now: now,
		Fixtures: os.Getenv("REASSAY_FIXTURES") != "off",
		Retry:    DefaultRetry(),
		Clock:    &HLC{},
		cmdCh:    make(chan *editCmd, 64),
		quit:     make(chan struct{}),
	}
	// The clock resumes from the last id the log issued, so a restart cannot
	// reissue a name history already holds.
	server.Clock.Seed(journal.LastMessageID(), now())

	// A delivery left in flight by a previous process is not replayed: the kernel
	// cannot tell a dead consumer from a slow one, so it reports the count and a
	// person settles it (POST /v1/pending/abandon).
	if pending := journal.Pending(); len(pending) > 0 {
		log.Printf("reassay: %d delivery(ies) left in flight — see GET /v1/pending", len(pending))
	}

	reg := seedPreRegistry()
	regPath := filepath.Join(root, "registry.json")
	// Journal register records are the authority for the user table. The JSON
	// file is only a cache for empty journals / older states.
	if regs := journal.Registers(); len(regs) > 0 {
		reg.ApplyRegisters(regs)
	} else if err := reg.LoadUser(regPath); err != nil {
		return nil, fmt.Errorf("registry load: %w", err)
	}
	server.Registry = reg
	server.RegistryPath = regPath

	settings, err := loadSettings(root)
	if err != nil {
		return nil, fmt.Errorf("settings load: %w", err)
	}
	server.Settings = settings

	// Seed the demo world only when no mount is given. A mount is the sole
	// source of a mounted deployment: injecting demo files beside imported
	// ones would put files in history that nobody imported.
	snapshot, ok := journal.LatestSnapshot()
	if !ok && worldDir == "" {
		snapshot, err = SeedDemo(store, journal, now())
		if err != nil {
			return nil, fmt.Errorf("seed: %w", err)
		}
		if err := SeedDemoGrants(journal, snapshot.At, now()); err != nil {
			return nil, fmt.Errorf("seed grants: %w", err)
		}
	}

	world.setFiles(journal.Projected())
	server.runWG.Add(1)
	go func() {
		defer server.runWG.Done()
		server.run()
	}()

	// A -world directory is the working tree. It is committed once, as the seed
	// frame; afterwards the journal is the truth about it (I-R5). Drift on disk
	// is reported here, never absorbed: a change nobody recorded is exactly the
	// thing a replay must not silently adopt.
	if worldDir != "" {
		if err := server.seedWorld(); err != nil {
			server.Close()
			return nil, fmt.Errorf("seed from %s: %w", worldDir, err)
		}
	}
	return server, nil
}

// seedWorld commits the directory as the seed frame, once.
func (s *Server) seedWorld() error {
	disk, err := s.World.Read()
	if err != nil {
		return err
	}
	return s.mutate(func() error {
		if _, seeded := s.Journal.LatestSnapshot(); seeded {
			if drift := diffWorlds(s.Journal.Projected(), disk); len(drift) > 0 {
				log.Printf("reassay: %d file(s) on disk differ from the journal; they stay invisible to replay until imported", len(drift))
			}
			return nil
		}
		// A directory with nothing addressable commits nothing: an empty seed
		// frame would let a broken deployment look initialised.
		if len(disk) == 0 {
			return nil
		}
		return s.World.commitFrame(s.Journal, SnapshotRecord{
			V: FormatVersion, Kind: KindSnapshot,
			ID: SnapshotID("", disk), Parent: "",
			At: s.Now(), Origin: "import", Files: disk,
		})
	})
}

func (s *Server) checkpointAt(snapshot SnapshotRecord) int64 { return snapshot.At }

// module is the module this server serves. A server built without a world still
// validates keys against the fs rules, because that is the only module compiled
// in and a key has to be checked before it becomes a record.
func (s *Server) module() Module {
	if s.World != nil && s.World.Mod != nil {
		return s.World.Mod
	}
	return fsDefault
}

func loadSettings(root string) (Settings, error) {
	path := filepath.Join(root, "settings.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Settings{}, nil
		}
		return Settings{}, err
	}
	if len(data) == 0 {
		return Settings{}, nil
	}
	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return Settings{}, fmt.Errorf("settings: bad file: %w", err)
	}
	return s, nil
}

type backtestRequest struct {
	Variant    string `json:"variant"`
	Mode       string `json:"mode"`
	Checkpoint string `json:"checkpoint"`
}

func (s *Server) runBacktest(request backtestRequest) (Report, error) {
	mode, err := ParseMode(orDefault(request.Mode, string(ModeReplay)))
	if err != nil {
		return Report{}, err
	}
	reg := s.Registry
	if reg == nil {
		reg = preManifests
	}
	variant, err := reg.LookupVariant(request.Variant)
	if err != nil {
		return Report{}, err
	}

	var snapshot SnapshotRecord
	if request.Checkpoint == "" {
		found, ok := s.Journal.LatestSnapshot()
		if !ok {
			return Report{}, fmt.Errorf("no checkpoint exists")
		}
		snapshot = found
	} else {
		found, ok := s.Journal.Snapshot(request.Checkpoint)
		if !ok {
			return Report{}, fmt.Errorf("%w: %s", ErrMissingPin, request.Checkpoint)
		}
		snapshot = found
	}

	baselineVariant, err := reg.LookupVariant(BaselineVariant)
	if err != nil {
		return Report{}, err
	}
	baseline := baselineVariant.Build()
	variantTool := variant.Build()
	now := s.Now()

	authorizer := NewAuthorizer(s.Journal.Grants())
	if _, err := authorizer.Permit(variantTool, s.checkpointAt(snapshot), now); err != nil {
		return Report{}, err
	}

	var inputs InputSet
	switch mode {
	case ModeReplay:
		factual, ok := s.Journal.FactualRun(snapshot.ID)
		if !ok {
			return Report{}, fmt.Errorf(
				"%w: checkpoint %s has no factual run; run explore first, or replay has nothing to pin to",
				ErrMissingPin, ShortID(snapshot.ID))
		}
		inputs, err = PinnedInputs(factual)
		if err != nil {
			return Report{}, err
		}
		if factual.Tool != baseline.Name() {

			return Report{}, fmt.Errorf(
				"%w: factual run used %s, this build's baseline is %s",
				ErrMixedInput, factual.Tool, baseline.Name())
		}
	case ModeExplore:
		inputs, err = s.World.Acquire()
		if err != nil {
			return Report{}, err
		}
	}

	current, err := s.World.Current()
	if err != nil {
		return Report{}, err
	}

	runID := fmt.Sprintf("run-%d", now)
	backtest := Backtest{
		RunID:        runID,
		Checkpoint:   snapshot.ID,
		CheckpointAt: s.checkpointAt(snapshot),
		Mode:         mode,
		Inputs:       inputs,
		Baseline:     baseline,
		Variant:      variantTool,
		Store:        s.Store,
		CurrentWorld: current,
		Now:          now,
	}
	report, err := backtest.Run()
	if err != nil {
		return Report{}, err
	}

	if err := s.mutate(func() error { return s.record(report, now) }); err != nil {
		return report, fmt.Errorf("record: %w", err)
	}
	return report, nil
}

func (s *Server) record(report Report, now int64) error {
	for _, arm := range report.Arms {
		if !arm.Executed {

			continue
		}
		row := RunRecord{
			V:           FormatVersion,
			Kind:        KindRun,
			RunID:       report.RunID,
			Checkpoint:  report.Checkpoint,
			Arm:         arm.Arm,
			Tool:        arm.Tool,
			Capability:  capabilityOf(arm.Tool),
			Mode:        report.Mode,
			InputOrigin: report.InputOrigin,
			Samples:     arm.Obs,
			At:          now,
		}
		if err := s.Journal.Append(row); err != nil {
			return err
		}
	}
	if report.Conclusion == nil {
		return nil
	}
	return s.Journal.Append(ConclusionRecord{
		V:          FormatVersion,
		Kind:       KindConclusion,
		RunID:      report.RunID,
		Conclusion: *report.Conclusion,
		At:         now,
	})
}

func capabilityOf(tool string) string {
	variant, err := LookupVariant(tool)
	if err != nil {
		return ""
	}
	return variant.Capability
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Print(err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	code := "bad_request"

	var denied Denied
	switch {
	case errors.As(err, &denied):
		status = http.StatusForbidden
		code = string(denied.Denial)
	case errors.Is(err, ErrUnknownVar):
		code = "unknown_variant"
	case errors.Is(err, ErrMixedInput):
		code = "mixed_input"
	case errors.Is(err, ErrMissingPin):
		code = "missing_pinned_input"
	case errors.Is(err, ErrSameTool):
		code = "no_variable_changed"
	case errors.Is(err, ErrClaim):
		code = "claim_rejected"
	case errors.Is(err, ErrReplay):
		code = "replay_refused"
	case errors.Is(err, ErrFormat):
		code = "unsupported_format"
	case errors.Is(err, ErrUnsupported):
		status = http.StatusNotImplemented
		code = "not_implemented"
	}
	writeJSON(w, status, map[string]any{"error": code, "detail": err.Error()})
}

// handleCommands is the two halves of the text door: read the grammar, or send an
// instruction. They are one route because they are one question — `help` is the
// same door, answered without running anything.
func (s *Server) handleCommands(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		doc, err := s.CommandHelp("")
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, doc)
	case http.MethodPost:
		s.runCommands(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
	}
}

// runCommands admits the whole batch before running any of it, then stops at the
// first step that does not apply. Admitting first is what makes a 400 mean
// "nothing ran" even for a batch of twenty; stopping is what makes the record
// readable afterwards — the steps before the stop are history, and they are not
// compensated, because undoing them is a decision someone makes after reading the
// log, not something a failed batch does quietly.
func (s *Server) runCommands(w http.ResponseWriter, r *http.Request) {
	texts, ok := readCommandTexts(w, r)
	if !ok {
		return
	}
	// `help` is answered before admission because it is not an instruction: it has
	// to work even when no instruction would.
	if len(texts) == 1 {
		if prefix, isHelp := cutHelpWord(texts[0]); isHelp {
			writeCommandHelp(w, s, prefix)
			return
		}
	}
	admitted, ok := s.admitTexts(w, texts)
	if !ok {
		return
	}
	steps, stopped := s.runTexts(texts, admitted)
	reply := map[string]any{"ok": stopped < 0, "total": len(texts), "steps": steps}
	if stopped >= 0 {
		reply["stopped_at"] = stopped
	}
	writeJSON(w, http.StatusOK, reply)
}

// readCommandTexts reads the body and settles the outer shape: one instruction or
// a batch, and how big it may be.
func readCommandTexts(w http.ResponseWriter, r *http.Request) ([]string, bool) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unreadable_body"})
		return nil, false
	}
	var request struct {
		Instruction  string   `json:"instruction"`
		Instructions []string `json:"instructions"`
		// Contract is optional: a caller that has read `help` can say which
		// vocabulary it wrote for, and be refused by name if this build speaks a
		// different one. Absent means "I did not check", which is allowed — the
		// gate below still decides whether the text is legal.
		Contract string `json:"contract"`
	}
	if err := json.Unmarshal(body, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad_json"})
		return nil, false
	}
	if request.Contract != "" && request.Contract != Contract() {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "contract_mismatch", "want": Contract(), "got": request.Contract,
		})
		return nil, false
	}
	texts := request.Instructions
	if request.Instruction != "" {
		texts = append([]string{request.Instruction}, texts...)
	}
	if len(texts) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "instruction_required"})
		return nil, false
	}
	if len(texts) > maxInstructions {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":  "too_many_instructions",
			"detail": fmt.Sprintf("%d instructions, the limit is %d", len(texts), maxInstructions),
		})
		return nil, false
	}
	return texts, true
}

func writeCommandHelp(w http.ResponseWriter, s *Server, prefix string) {
	doc, err := s.CommandHelp(prefix)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error": "bad_instruction", "detail": err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "total": 0, "steps": []any{}, "help": doc,
	})
}

// admitTexts settles every step before the first one runs, and names the step that
// was wrong: a batch is refused as a whole or not at all.
func (s *Server) admitTexts(w http.ResponseWriter, texts []string) ([]Instruction, bool) {
	admitted := make([]Instruction, len(texts))
	for i, text := range texts {
		inst, err := s.Admit(text)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "bad_instruction", "detail": err.Error(), "index": i,
			})
			return nil, false
		}
		admitted[i] = inst
	}
	return admitted, true
}

// runTexts runs the steps in order and returns where it stopped (-1: it did not).
func (s *Server) runTexts(texts []string, admitted []Instruction) ([]map[string]any, int) {
	steps := make([]map[string]any, 0, len(texts))
	for i, inst := range admitted {
		out, err := s.invoke(Invocation{
			User:       "local",
			Capability: inst.Capability,
			Manifest:   inst.Manifest,
			Origin:     "api",
		}, texts[i], inst.Args, inst.Meta)
		if err != nil {
			steps = append(steps, map[string]any{"index": i, "error": err.Error()})
			return steps, i
		}
		payload := outcomePayload(i, out)
		// The caller may have named a version, so the reply names the one that
		// actually ran: a step that reports only its word would leave the caller
		// guessing whether `@manifest` was honoured.
		payload["manifest"] = inst.Manifest
		steps = append(steps, payload)
		if out.Effect != EffectOK {
			return steps, i
		}
	}
	return steps, -1
}

// handleExternals lists the registered external entities and the identity each
// one records. It is a formal view: this process does not verify the identity
// over a network, and it does not call the entity.
func (s *Server) handleExternals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	type row struct {
		Impl    string `json:"impl"`
		AuthRef string `json:"auth_ref"`
	}
	rows := []row{}
	for impl, c := range capabilityTable {
		if c.Class == ClassExternal {
			rows = append(rows, row{Impl: impl, AuthRef: c.AuthRef})
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Impl < rows[j].Impl })
	writeJSON(w, http.StatusOK, map[string]any{"externals": rows})
}

// handleAt is the HTTP face of the timetravel query: the committed world at a
// logical time. It is read-only; asking for a past world must not append one.
func (s *Server) handleAt(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	seq, err := strconv.Atoi(r.PathValue("seq"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad_seq", "detail": err.Error()})
		return
	}
	files, plan, err := s.FilesAt(seq)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no_such_frame", "detail": err.Error()})
		return
	}
	frames := s.Journal.Snapshots()
	if seq < 0 || seq >= len(frames) {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "no_such_frame"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"seq": seq, "frame": frames[seq].ID, "files": files, "seek": plan,
	})
}

// handleReplay is the counterfactual endpoint. It is a read operation on
// history: the recorded journal is never appended to, and both arms live in
// scratch journals that are removed before the reply is written.
func (s *Server) handleReplay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unreadable_body"})
		return
	}
	var request ReplayRequest
	if err := json.Unmarshal(body, &request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"error":  "bad_json",
			"detail": err.Error(),
		})
		return
	}
	report, err := s.runReplay(request)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// wireFields is the response envelope a caller is allowed to read. It is declared
// beside the code that produces it because it is part of the contract fingerprint
// (see Contract): renaming `steps` breaks a peer as surely as renaming a word. A
// test checks live responses against this list, so the declaration cannot quietly
// rot — adding a field fails that test until the list is updated, and updating the
// list moves the fingerprint, which is the point.
var wireFields = []string{
	// the command envelope
	"ok", "total", "stopped_at", "steps", "help",
	"error", "detail", "want", "got", "index",
	"call_id", "effect", "rule_id", "attempts", "mutated", "frame", "code", "backward", "out",
	// the version that actually ran, which may differ from the word's canonical one
	"manifest",
	// the doc inside `help`: these names are what a caller reads to learn the
	// vocabulary, so they are as much a part of the contract as the words.
	"grammar", "reserved", "tools", "contract",
	"prefix", "tool", "permission", "mutates", "summary", "meta", "manifests",
}

// outcomePayload is the caller's view of one recorded call: the ids it needs to
// keep, the effect it must act on, and the inverse text if the world moved.
func outcomePayload(index int, out Outcome) map[string]any {
	payload := map[string]any{
		"index":    index,
		"call_id":  out.CallID,
		"effect":   out.Effect,
		"rule_id":  out.RuleID,
		"attempts": out.Attempts,
		"mutated":  out.Mutated,
	}
	if out.Frame != "" {
		payload["frame"] = out.Frame
	}
	if out.Code != "" {
		payload["code"] = out.Code
	}
	if out.Detail != "" {
		payload["detail"] = out.Detail
	}
	if out.Backward != "" {
		payload["backward"] = out.Backward
	}
	if len(out.Out) > 0 {
		payload["out"] = string(out.Out)
	}
	return payload
}

const maxRequestBody = 1 << 20

func guardStateChangingRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		default:
			next.ServeHTTP(w, r)
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			parsed, err := url.Parse(origin)
			scheme := "http"
			if r.TLS != nil {
				scheme = "https"
			}
			if err != nil || !strings.EqualFold(parsed.Scheme, scheme) || !strings.EqualFold(parsed.Host, r.Host) {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "cross_origin_denied"})
				return
			}
		}
		if r.Body == nil {
			r.Body = http.NoBody
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()

	sub, err := fs.Sub(embedded, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("/ui/backtests", s.runFromForm)
	mux.HandleFunc("/ui/registry", s.renderRegistry)
	mux.HandleFunc("/ui/registry/register", s.registerManifest)
	mux.HandleFunc("/ui/registry/confirm", s.confirmRegister)
	mux.HandleFunc("/ui/registry/breaking", s.confirmBreaking)
	mux.HandleFunc("/ui/registry/emit", s.emitEffect)
	mux.HandleFunc("/ui/registry/tombstone", s.tombstoneEntry)
	mux.HandleFunc("/ui/state", s.renderState)
	mux.HandleFunc("/ui/step", s.renderStep)
	mux.HandleFunc("/ui/cursor", s.renderCursor)
	mux.HandleFunc("/ui/replay", s.replayFromForm)
	mux.HandleFunc("/ui/edit/save", s.renderEditSave)
	mux.HandleFunc("/ui/edit/input", s.renderEditInput)
	mux.HandleFunc("/ui/edit/undo", s.renderEditUndo)
	mux.HandleFunc("/ui/edit/checkpoint", s.renderEditCheckpoint)
	mux.HandleFunc("/edit", s.renderEdit)
	mux.HandleFunc("/brief", s.renderBrief)
	mux.HandleFunc("/ui/brief/file", s.renderBriefFile)
	mux.HandleFunc("/ui/brief/compose", s.renderBriefCompose)
	mux.HandleFunc("/ui/brief/model", s.renderBriefModel)
	mux.HandleFunc("/v1/at/{seq}", s.handleAt)
	mux.HandleFunc("/v1/snapshots/{id}/files/{path...}", s.renderSnapshotFile)
	mux.HandleFunc("/", s.renderAssay)

	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		snapshot, ok := s.Journal.LatestSnapshot()
		payload := map[string]any{
			"ok":             true,
			"face":           "assay",
			"product":        Product,
			"version":        ProductVersion,
			"built":          buildStamp(),
			"format_version": FormatVersion,
			"contract":       Contract(),
			"state_root":     s.Store.Root(),
			"stubs":          Stubs,
			"has_checkpoint": ok,
			"pending":        len(s.Journal.Pending()),
		}
		if ok {
			payload["checkpoint"] = ShortID(snapshot.ID)
		}
		// The module's state digest is the comparable form of "the same world":
		// two runs at the same state report the same value.
		if digest, err := s.World.Digest(); err == nil && digest != "" {
			payload["world_digest"] = digest
			payload["module"] = s.module().Name()
		}
		writeJSON(w, http.StatusOK, payload)
	})

	mux.HandleFunc("/v1/variants", func(w http.ResponseWriter, _ *http.Request) {
		reg := s.Registry
		if reg == nil {
			reg = preManifests
		}
		arms := reg.arms()
		rows := make([]map[string]string, 0, len(arms))
		for _, variant := range arms {
			rows = append(rows, map[string]string{
				"name":       variant.Name,
				"capability": variant.Capability,
				"documented": variant.Documented,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"baseline": BaselineVariant,
			"variants": rows,
		})
	})

	// Mock inputs from a historical run: pin set for controlled experiments.
	// Not statistical selection — just reusable history (00 Mock).
	mux.HandleFunc("/v1/mock", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "GET only"})
			return
		}
		runID := strings.TrimSpace(r.URL.Query().Get("run"))
		runs := s.Journal.Runs()
		var found *RunRecord
		if runID == "" {
			if len(runs) == 0 {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "no runs"})
				return
			}
			found = &runs[len(runs)-1]
		} else {
			for i := range runs {
				if runs[i].RunID == runID {
					found = &runs[i]
					break
				}
			}
			if found == nil {
				writeJSON(w, http.StatusNotFound, map[string]string{"error": "run not found"})
				return
			}
		}
		pins := make([]map[string]string, 0, len(found.Samples))
		for _, sample := range found.Samples {
			pins = append(pins, map[string]string{
				"key": sample.Key,
				"in":  sample.In,
				"out": sample.Out,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"run_id":        found.RunID,
			"checkpoint":    found.Checkpoint,
			"tool":          found.Tool,
			"mode":          found.Mode,
			"input_origin":  found.InputOrigin,
			"pins":          pins,
			"note":          "historical observations reused as mock inputs; not a selection verdict",
		})
	})

	mux.HandleFunc("/v1/snapshots", func(w http.ResponseWriter, _ *http.Request) {
		records := s.Journal.Snapshots()

		worlds := s.Journal.FrameFilesAll()
		rows := make([]map[string]any, 0, len(records))
		for i, record := range records {
			rows = append(rows, map[string]any{
				"id":       record.ID,
				"short":    ShortID(record.ID),
				"parent":   record.Parent,
				"at":       record.At,
				"origin":   record.Origin,
				"files":    sortedKeys(worlds[i]),
				"forward":  len(record.Forward),
				"backward": len(record.Backward),
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"snapshots": rows})
	})

	mux.HandleFunc("/v1/runs", func(w http.ResponseWriter, _ *http.Request) {
		runs := s.Journal.Runs()
		rows := make([]map[string]any, 0, len(runs))
		for _, run := range runs {
			rows = append(rows, map[string]any{
				"run_id":       run.RunID,
				"checkpoint":   ShortID(run.Checkpoint),
				"arm":          run.Arm,
				"tool":         run.Tool,
				"mode":         run.Mode,
				"input_origin": run.InputOrigin,
				"observations": len(run.Samples),
				"at":           run.At,
			})
		}
		writeJSON(w, http.StatusOK, map[string]any{"runs": rows})
	})

	mux.HandleFunc("/v1/pending", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
			return
		}
		rows := make([]map[string]any, 0, 4)
		for _, entry := range s.Journal.Pending() {
			row := map[string]any{
				"call_id":  entry.CallID,
				"state":    entry.State,
				"attempts": len(entry.Attempts),
			}
			if entry.Effect != "" {
				row["effect"] = entry.Effect
			}
			if entry.Code != "" {
				row["code"] = entry.Code
			}
			if command := entry.Command; command != nil {
				row["instruction"] = command.Instruction
				row["manifest"] = command.Manifest
				row["user"] = command.User
				row["at"] = command.At
				if command.Run != "" {
					row["run"] = command.Run
					row["step"] = command.Step
				}
			}
			rows = append(rows, row)
		}
		writeJSON(w, http.StatusOK, map[string]any{"pending": rows})
	})

	// Settling an in-flight delivery by hand: the broker's dead-letter action.
	// The decision is a form post so the same call works from the UI later.
	mux.HandleFunc("/v1/pending/abandon", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
			return
		}
		if err := r.ParseForm(); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad_form"})
			return
		}
		callID := r.FormValue("call_id")
		if callID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "call_id_required"})
			return
		}
		if err := s.Abandon(callID, r.FormValue("reason")); err != nil {
			if errors.Is(err, ErrNotPending) {
				writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"abandoned": callID})
	})

	// The text door. GET is `help` — the grammar and the tools this build can be
	// asked to run; POST takes one instruction, or a batch of them.
	//
	// `command` here is a record kind (the instruction as it entered) and a
	// transport, never a capability: the first word picks which registered tool
	// runs. Identity never comes from the body — a caller that sends
	// {"user":"root"} is still "local", because the grant lookup uses the
	// server's user, not the caller's claim.
	//
	// A denial is 200: it happened, it was recorded, and the caller needs the
	// record. Only text that is not an instruction at all is a 400, because then
	// nothing was accepted and there is nothing to record.
	mux.HandleFunc("/v1/externals", s.handleExternals)
	mux.HandleFunc("/v1/commands", s.handleCommands)

	// Minimal agent: planner → registered instructions → same executor door.
	// Scripted needs no model; model planner is a Network event (spaces-v1).
	mux.HandleFunc("/v1/agent/runs", s.handleAgentRuns)

	// A counterfactual replay: one checkpoint, the instructions recorded after
	// it, and at most one replaced. It reads history and writes none — the two
	// arms run on scratch journals — so it is safe to call while the server is
	// serving.
	mux.HandleFunc("/v1/replay", s.handleReplay)

	mux.HandleFunc("/v1/backtests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody))
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unreadable_body"})
			return
		}
		var request backtestRequest
		if err := json.Unmarshal(body, &request); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error":  "bad_json",
				"detail": err.Error(),
			})
			return
		}
		report, err := s.runBacktest(request)
		if err != nil {
			writeError(w, err)
			return
		}
		report.Warning = strings.TrimSpace(report.Warning)
		writeJSON(w, http.StatusOK, report)
	})

	return guardStateChangingRequests(mux)
}

func main() {
	smoke := flag.Bool("smoke", false, "run the closed loop once and exit")
	version := flag.Bool("version", false, "print what this binary is and exit")
	readOnly := flag.String("read", "", "read a state root without running anything (proves the files are readable)")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	project := flag.String("project", "", "project under user/ to serve (default: the only one)")
	grants := flag.String("grants", "none", "issue this user's grants when serving a project: none or all")
	state := flag.String("state", "", "state root (default: <exe>/.reassay/<project>)")
	worldDir := flag.String("world", "", "world root (default: <exe>/user/<project>)")
	flag.Parse()

	if *version {
		fmt.Println(VersionLine())
		return
	}

	if *readOnly != "" {
		if err := readState(*readOnly); err != nil {
			log.Fatal(err)
		}
		return
	}

	now := func() int64 { return time.Now().Unix() }

	if *smoke {
		if err := runSmoke(now); err != nil {
			log.Fatal(err)
		}
		return
	}

	world, stateRoot, err := resolveRoots(*project, *worldDir, *state)
	if err != nil {
		log.Fatal(err)
	}
	server, err := OpenServer(stateRoot, world, now)
	if err != nil {
		log.Fatal(err)
	}
	switch *grants {
	case "none":
	case "all":
		// A project under user/ is the operator's own tree, so -grants all is
		// the same trust domain as the demo world. It stays off by default:
		// serving a directory must not hand out permissions nobody asked for.
		if len(server.Journal.Grants()) == 0 {
			snapshot, ok := server.Journal.LatestSnapshot()
			if !ok {
				log.Fatal("no committed world to grant against")
			}
			if err := SeedDemoGrants(server.Journal, snapshot.At, now()); err != nil {
				log.Fatal(err)
			}
			log.Printf("granted every runnable capability to user local")
		}
	default:
		log.Fatalf("-grants takes none or all, got %q", *grants)
	}
	snapshot, _ := server.Journal.LatestSnapshot()
	log.Printf("reassay-go listening on http://%s (world %s, state %s, checkpoint %s)",
		*addr, world, stateRoot, ShortID(snapshot.ID))
	log.Fatal(http.ListenAndServe(*addr, server.handler()))
}

// resolveRoots turns the root flags into the two directories the runtime needs:
// where the files are, and where their history lives.
//
// A project is a directory under <exe>/user/. Naming one is enough; leaving it
// out means "the only one", which is the common case and an error the moment
// there is a choice — guessing which project to write to is not a default worth
// having.
func resolveRoots(project, world, state string) (string, string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	here := filepath.Dir(exe)
	userDir := filepath.Join(here, "user")
	if world == "" {
		if project == "" {
			project, err = onlyProject(userDir)
			if err != nil {
				return "", "", err
			}
		}
		world = filepath.Join(userDir, project)
	} else if project == "" {
		project = filepath.Base(filepath.Clean(world))
	}
	if state == "" {
		if project == "" {
			state = ".reassay-go"
		} else {
			state = filepath.Join(here, ".reassay", project)
		}
	}
	return world, state, nil
}

func onlyProject(userDir string) (string, error) {
	entries, err := os.ReadDir(userDir)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("no %s directory next to the binary: create %s<project>/, or pass -world", userDir, userDir+string(filepath.Separator))
		}
		return "", err
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	switch len(names) {
	case 0:
		return "", fmt.Errorf("%s holds no project: create %s<project>/, or pass -world", userDir, userDir+string(filepath.Separator))
	case 1:
		return names[0], nil
	default:
		return "", fmt.Errorf("%s holds %d projects (%s): pass -project",
			userDir, len(names), strings.Join(names, ", "))
	}
}

func readState(root string) error {
	formatRaw, err := os.ReadFile(filepath.Join(root, FormatFile))
	if err != nil {
		return err
	}
	fmt.Printf("== %s\n%s\n", FormatFile, strings.TrimSpace(string(formatRaw)))

	journalRaw, err := os.ReadFile(filepath.Join(root, JournalFile))
	if err != nil {
		return err
	}
	counts := map[string]int{}
	anchors, deltaFrames, forwardRows, backwardRows := 0, 0, 0, 0
	for _, line := range strings.Split(string(journalRaw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var header struct {
			V    int    `json:"v"`
			Kind string `json:"kind"`
		}
		if err := json.Unmarshal([]byte(line), &header); err != nil {
			return fmt.Errorf("%s: %w", JournalFile, err)
		}
		counts[fmt.Sprintf("v%d %s", header.V, header.Kind)]++
		if header.Kind == KindSnapshot {
			var frame struct {
				Files    map[string]string `json:"files"`
				Forward  []Change          `json:"forward"`
				Backward []Change          `json:"backward"`
			}
			if err := json.Unmarshal([]byte(line), &frame); err != nil {
				return fmt.Errorf("%s: %w", JournalFile, err)
			}
			if frame.Files != nil {
				anchors++
			} else {
				deltaFrames++
				forwardRows += len(frame.Forward)
				backwardRows += len(frame.Backward)
			}
		}
	}

	kinds := make([]string, 0, len(counts))
	for kind := range counts {
		kinds = append(kinds, kind)
	}
	sort.Strings(kinds)
	fmt.Printf("\n== %s (plain JSONL)\n", JournalFile)
	for _, kind := range kinds {
		fmt.Printf("  %-20s %d\n", kind, counts[kind])
	}
	fmt.Printf("  anchors           %d full file table(s)\n", anchors)
	fmt.Printf("  delta frames      %d (forward %d / backward %d rows)\n",
		deltaFrames, forwardRows, backwardRows)

	objects, err := filepath.Glob(filepath.Join(root, "objects", "*", "*"))
	if err != nil {
		return err
	}
	fmt.Printf("  objects             %d blobs\n", len(objects))
	return nil
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
