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

	cmdCh     chan *editCmd
	quit      chan struct{}
	closeOnce sync.Once
	runWG     sync.WaitGroup
	trustMu   sync.Mutex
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
		cmdCh:    make(chan *editCmd, 64),
		quit:     make(chan struct{}),
	}
	server.Journal.onCheckpoint = func() { _ = server.refreshTrust() }

	reg := seedPreRegistry()
	regPath := filepath.Join(root, "registry.json")
	if err := reg.LoadUser(regPath); err != nil {
		return nil, fmt.Errorf("registry load: %w", err)
	}
	server.Registry = reg
	server.RegistryPath = regPath

	settings, err := loadSettings(root)
	if err != nil {
		return nil, fmt.Errorf("settings load: %w", err)
	}
	server.Settings = settings

	snapshot, ok := journal.LatestSnapshot()
	if !ok {
		snapshot, err = SeedDemo(store, journal, now())
		if err != nil {
			return nil, fmt.Errorf("seed: %w", err)
		}
		if err := SeedDemoGrants(journal, snapshot.At, now()); err != nil {
			return nil, fmt.Errorf("seed grants: %w", err)
		}
	}

	if bootstrap, err := verifyTrustAnchor(root, regPath, journal); err != nil {
		return nil, err
	} else if bootstrap {
		if err := writeTrustAnchor(root, regPath, journal, now()); err != nil {
			return nil, err
		}
	}

	if worldDir == "" {
		world.setFiles(journal.Projected())
	}
	server.runWG.Add(1)
	go func() {
		defer server.runWG.Done()
		server.run()
	}()
	return server, nil
}

func (s *Server) checkpointAt(snapshot SnapshotRecord) int64 { return snapshot.At }

// refreshTrust rewrites the chain-outside trust anchor (P1) from the current
// registry.json hash and latest journal checkpoint. Serialized so concurrent
// snapshot appends cannot leave a half-written anchor.
func (s *Server) refreshTrust() error {
	s.trustMu.Lock()
	defer s.trustMu.Unlock()
	return writeTrustAnchor(filepath.Dir(s.RegistryPath), s.RegistryPath, s.Journal, s.Now())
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
	variant, err := LookupVariant(request.Variant)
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

	baselineVariant, err := LookupVariant(BaselineVariant)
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

	if err := s.record(report, now); err != nil {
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
	case errors.Is(err, ErrFormat):
		code = "unsupported_format"
	case errors.Is(err, ErrUnsupported):
		status = http.StatusNotImplemented
		code = "not_implemented"
	}
	writeJSON(w, status, map[string]any{"error": code, "detail": err.Error()})
}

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
		r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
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
	mux.HandleFunc("/ui/edit/save", s.renderEditSave)
	mux.HandleFunc("/ui/edit/input", s.renderEditInput)
	mux.HandleFunc("/ui/edit/undo", s.renderEditUndo)
	mux.HandleFunc("/ui/edit/checkpoint", s.renderEditCheckpoint)
	mux.HandleFunc("/edit", s.renderEdit)
	mux.HandleFunc("/brief", s.renderBrief)
	mux.HandleFunc("/ui/brief/file", s.renderBriefFile)
	mux.HandleFunc("/ui/brief/compose", s.renderBriefCompose)
	mux.HandleFunc("/ui/brief/model", s.renderBriefModel)
	mux.HandleFunc("/v1/snapshots/{id}/files/{path...}", s.renderSnapshotFile)
	mux.HandleFunc("/", s.renderAssay)

	mux.HandleFunc("/v1/health", func(w http.ResponseWriter, _ *http.Request) {
		snapshot, ok := s.Journal.LatestSnapshot()
		payload := map[string]any{
			"ok":             true,
			"face":           "assay",
			"format_version": FormatVersion,
			"state_root":     s.Store.Root(),
			"stubs":          Stubs,
			"has_checkpoint": ok,
		}
		if ok {
			payload["checkpoint"] = ShortID(snapshot.ID)
		}
		writeJSON(w, http.StatusOK, payload)
	})

	mux.HandleFunc("/v1/variants", func(w http.ResponseWriter, _ *http.Request) {
		rows := make([]map[string]string, 0, len(Variants()))
		for _, variant := range Variants() {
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

	mux.HandleFunc("/v1/backtests", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<16))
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
	readOnly := flag.String("read", "", "read a state root without running anything (proves the files are readable)")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	state := flag.String("state", ".reassay-go", "state root")
	worldDir := flag.String("world", "", "directory to read inputs from (empty = built-in sample)")
	flag.Parse()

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

	server, err := OpenServer(*state, *worldDir, now)
	if err != nil {
		log.Fatal(err)
	}
	snapshot, _ := server.Journal.LatestSnapshot()
	log.Printf("reassay-go listening on http://%s (state %s, checkpoint %s)",
		*addr, server.Store.Root(), ShortID(snapshot.ID))
	log.Fatal(http.ListenAndServe(*addr, server.handler()))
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
