// Reassay — 反事实回测运行时，单二进制。
//
// 阶段 1（Assay）：基础 AB 测试可跑——同 checkpoint、同输入、只换一个变量、
// 两臂都跑、输出 diff；输入钉住；不可复现显式报出；`claim` 拒绝 `selection`。
//
// 纯标准库。UI 用 `go:embed` 打进来，所以运行时不依赖 Python / Node / 任何服务。
// 状态是一个目录：`format.json` + `journal.jsonl` + `objects/`，都能用别的工具读。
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
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed static/*
var embedded embed.FS

// ---------- 状态根 ----------

// Server 把一次进程的全部状态收在一起。没有包级变量：两个 Server 实例
// 指向两个状态根时应当互不相见。
type Server struct {
	Store    *Store
	Journal  *Journal
	World    *World
	Now      func() int64
	Fixtures bool // display-only synthetic panels; REASSAY_FIXTURES=off disables

	// cmdCh is the single-owner mutation queue. Every edit, undo, and checkpoint
	// is funneled through one goroutine (run) that owns all writes — the reassay
	// analogue of Temporal's deterministic runner, which applies one workflow
	// task at a time, in delivery order (docs/develop/go/best-practices/
	// multithreading). Adapted from temporalio/sdk-go (MIT, © Temporal
	// Technologies Inc.). A *editCmd pointer is sent so the result field set by
	// the owner goroutine propagates back to the caller.
	cmdCh chan *editCmd
	quit  chan struct{}
}

// OpenServer 打开（必要时初始化）一个状态根。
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
		cmdCh:     make(chan *editCmd, 64),
		quit:      make(chan struct{}),
	}

	// 第一次跑：铺一份最小世界 + 事实臂记录 + 授权。已有历史就沿用。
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
	// 内置样本世界 = 从锚点重放 forward 表得到的当前世界。启动时重放，
	// 不额外存一份全量快照（Gateway.open 的语义）。
	if worldDir == "" {
		world.Files = journal.Projected()
	}
	go server.run()
	return server, nil
}

func (s *Server) checkpointAt(snapshot SnapshotRecord) int64 { return snapshot.At }

// ---------- 回测 ----------

// backtestRequest 是 POST /v1/backtests 的入参。
//
// **不收代码**：`variant` 只能是闭表里的名字。如果这里能塞一个实现进去，
// 这条路由就是远程代码执行。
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

	// 授权：换工具必须换版本，换版本必须有覆盖新版本的授权。
	authorizer := NewAuthorizer(s.Journal.Grants())
	if _, err := authorizer.Permit(variantTool, s.checkpointAt(snapshot), now); err != nil {
		return Report{}, err
	}

	// F4：输入按模式取，两种来源不许混。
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
			// 记录里的基线不是当前基线：不能拿 A 的历史去解释 B 的实现。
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

// record 把两臂与结论写进只增日志。**不可复现时不写结论**——
// 拒绝下结论不是一条结论。
func (s *Server) record(report Report, now int64) error {
	for _, arm := range report.Arms {
		if !arm.Executed {
			// replay 的事实臂没有真的跑：它已经有记录了，重复写会让历史看起来
			// 比实际发生过的更多。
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

// ---------- HTTP ----------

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

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()

	sub, err := fs.Sub(embedded, "static")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(sub))))
	mux.HandleFunc("/ui/backtests", s.runFromForm)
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
		// 一次前向扫描得到每一帧的世界，避免逐帧独立重放的 O(n²)。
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

	return mux
}

// ---------- 命令行 ----------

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

// ---------- 只读：证明不启动也能读 ----------

// readState 只用 `encoding/json` 读一个状态根。它刻意不碰 Store / Journal，
// 因为要证明的是"这些文件是普通格式，别的工具也能读"。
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

// ---------- 小工具 ----------

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
