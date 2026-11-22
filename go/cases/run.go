package cases

// 跑一个用例：真世界、真链、真 filesystem、真 agent 循环、真会话库，模型那一端
// 换成剧本。跑完把四条断言过一遍，再把整轮会话撤回种子。

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"reassay/agent"
	"reassay/bash"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/llm"
	"reassay/store"
	"reassay/world"
)

// Report 是一个用例的结论。失败时 Run 返回 error，Report 仍带着已经算出来的部分。
type Report struct {
	ID      string
	Lang    string
	Title   string
	Steps   int
	Records int
	// Ops 是这次会话在链上用到的指令种类（按首次出现排序）。词表覆盖不靠猜。
	Ops []world.Kind
	// Reads 是会话里读事件的条数。读不进链，所以它是唯一能证明「读被记下来了」
	// 的数：链长不变、会话多几条。
	Reads   int
	Elapsed time.Duration
}

// toolCall 是一次工具调用和它的结果，按执行顺序记下来，会话与链的断言都靠它。
type toolCall struct {
	Call   llm.ToolCall
	Result agent.Result
}

// Run 执行一个用例目录。日志写进 out。
func Run(ctx context.Context, dir string, out io.Writer) (Report, error) {
	plan, err := Load(dir)
	if err != nil {
		return Report{}, err
	}
	started := time.Now()
	report := Report{ID: plan.ID, Lang: plan.Lang, Title: plan.Title, Steps: len(plan.Steps)}
	logf := func(format string, args ...any) {
		if out != nil {
			fmt.Fprintf(out, format+"\n", args...)
		}
	}

	work, err := os.MkdirTemp("", "reassay-case-")
	if err != nil {
		return report, err
	}
	defer os.RemoveAll(work)
	// 验收命令的编译产物放世界外面：它们不是项目的一部分，也不该进快照。
	spill, err := os.MkdirTemp("", "reassay-case-out-")
	if err != nil {
		return report, err
	}
	defer os.RemoveAll(spill)

	if err := copyTree(filepath.Join(dir, "fixture"), work); err != nil {
		return report, fmt.Errorf("%s: 拷种子：%w", plan.ID, err)
	}
	logf("%s（%s）%s", plan.ID, plan.Lang, plan.Title)

	// 1. 种子状态先验一遍：修复型此刻必须是红的，重构型此刻必须是绿的。
	before, beforeOut, err := runGate(ctx, work, spill, plan.Gate.Command)
	if err != nil {
		return report, fmt.Errorf("%s: 跑验收命令：%w", plan.ID, err)
	}
	// 只比较「是不是 0」：cargo test 失败给的是 101，java 给的是 1，
	// 语言之间没有统一的失败码。0 = 绿，非 0 = 红，这就是 gate 的全部语义。
	if (before == 0) != (plan.Gate.Before == 0) {
		return report, fmt.Errorf("%s: 种子状态退出码 %d，用例说应是 %d\n%s",
			plan.ID, before, plan.Gate.Before, tail(beforeOut))
	}

	w, err := world.Open(work)
	if err != nil {
		return report, fmt.Errorf("%s: 打开世界：%w", plan.ID, err)
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		return report, fmt.Errorf("%s: 打开链：%w", plan.ID, err)
	}
	manager, err := filesystem.New(w, chain, bash.Mount{Owner: "cases", Project: plan.Lang})
	if err != nil {
		return report, fmt.Errorf("%s: 打开 FS manager：%w", plan.ID, err)
	}
	seed, err := w.Capture()
	if err != nil {
		return report, fmt.Errorf("%s: 种子快照：%w", plan.ID, err)
	}
	// 链记录必须带逻辑戳：C1 检查的就是这个。生产路径（cmd/msg）也这样接。
	clock, err := hlc.Open(w.State())
	if err != nil {
		return report, fmt.Errorf("%s: 打开逻辑时钟：%w", plan.ID, err)
	}
	manager.Clock = clock

	// 2. 跑剧本。
	var calls []toolCall
	runner := &agent.Runner{
		Client: &llm.Client{
			HTTP: nil,
			Key:  func(string) (string, error) { return "fake", nil },
		},
		Exec:     agent.FS{Manager: manager},
		Tools:    agent.Files{Manager: manager},
		MaxSteps: len(plan.Steps) + 3,
		OnTool: func(call llm.ToolCall, res agent.Result) {
			calls = append(calls, toolCall{Call: call, Result: res})
			logf("  %-6s %-40s exit=%d seq=%d", call.Name, firstLine(call.Arguments), res.ExitCode, res.Seq)
		},
	}
	vendor := newFakeVendor(plan.Steps)
	defer vendor.Close()
	runner.Client.HTTP = vendor.srv.Client()

	req := llm.Request{
		Provider: vendor.URL(),
		Model:    "fake",
		System:   "You are an agent. Use the tools. When the work is done, answer in one line.",
		Messages: []llm.Message{{Role: "user", Text: plan.Task}},
	}
	if _, err := runner.Run(ctx, req); err != nil {
		return report, fmt.Errorf("%s: agent 循环：%w", plan.ID, err)
	}
	if len(calls) != len(plan.Steps) {
		return report, fmt.Errorf("%s: 执行了 %d 次工具调用，剧本有 %d 步（假厂商只发了 %d 次调用）",
			plan.ID, len(calls), len(plan.Steps), len(vendor.Calls()))
	}

	// 3. 每一步的退出码都要对得上：测试该红的时候红、该绿的时候绿。
	for i, step := range plan.Steps {
		got := calls[i].Result.ExitCode
		if got != step.wantExit() {
			return report, fmt.Errorf("%s: 第 %d 步（%s）退出码 %d，用例说应是 %d\n%s",
				plan.ID, i+1, step.Tool, got, step.wantExit(), tail(calls[i].Result.Output))
		}
	}

	// 4. C1/C2：链可验、调用对得上。
	records, err := chain.Records()
	if err != nil {
		return report, fmt.Errorf("%s: 读链：%w", plan.ID, err)
	}
	report.Records = len(records)
	seen := make(map[world.Kind]bool)
	for _, record := range records {
		for _, pair := range record.Pairs {
			kind := pair.Forward.Kind
			if !seen[kind] {
				seen[kind] = true
				report.Ops = append(report.Ops, kind)
			}
		}
	}
	if err := checkChain(plan, records, calls); err != nil {
		return report, err
	}

	// 5. C4：会话只追加。事件按 cmd/msg 的形状落库，再按 id 读回来核对。
	session, err := writeSession(work, plan, runner.Transcript, calls)
	if err != nil {
		return report, fmt.Errorf("%s: 会话：%w", plan.ID, err)
	}
	if err := checkSession(session, records, calls); err != nil {
		return report, err
	}
	// 5b. C6：读只在读取方记录。会话里读事件的数量必须与执行层报上来的
	// 凭据一一对应，链上一条都不许多。
	reads, err := checkReads(session, calls)
	if err != nil {
		return report, err
	}
	report.Reads = reads

	// 6. 验收：改完必须是绿的。
	after, afterOut, err := runGate(ctx, work, spill, plan.Gate.Command)
	if err != nil {
		return report, fmt.Errorf("%s: 跑验收命令：%w", plan.ID, err)
	}
	if (after == 0) != (plan.Gate.After == 0) {
		return report, fmt.Errorf("%s: 改完的退出码是 %d，用例说应是 %d\n%s",
			plan.ID, after, plan.Gate.After, tail(afterOut))
	}

	// 7. C3：撤回整轮，世界必须逐字节回到种子。
	if len(records) > 0 {
		if _, err := chain.UndoN(w, len(records)); err != nil {
			return report, fmt.Errorf("%s: 撤销 %d 条记录：%w", plan.ID, len(records), err)
		}
	}
	restored, err := w.Capture()
	if err != nil {
		return report, fmt.Errorf("%s: 撤销后快照：%w", plan.ID, err)
	}
	if err := sameSnapshot(seed, restored); err != nil {
		return report, fmt.Errorf("%s: 撤销后没回到种子：%w", plan.ID, err)
	}
	undone, undoneOut, err := runGate(ctx, work, spill, plan.Gate.Command)
	if err != nil {
		return report, fmt.Errorf("%s: 撤销后跑验收命令：%w", plan.ID, err)
	}
	if (undone == 0) != (plan.Gate.Before == 0) {
		return report, fmt.Errorf("%s: 撤销后退出码 %d，应当回到 %d\n%s",
			plan.ID, undone, plan.Gate.Before, tail(undoneOut))
	}

	report.Elapsed = time.Since(started)
	logf("  ok：%d 条记录，撤回后逐字节相同，用时 %s", len(records), report.Elapsed.Round(time.Millisecond))
	return report, nil
}

// checkChain 是 C1 + C2：每条记录都带归因和逻辑戳；写过的调用都能在链上找到，
// 链上的 call 也不会是没发生过的调用。
func checkChain(plan Plan, records []world.Record, calls []toolCall) error {
	ids := make(map[string]bool, len(calls))
	for _, c := range calls {
		if c.Call.ID != "" {
			ids[c.Call.ID] = true
		}
	}
	seen := make(map[string]bool, len(records))
	for _, record := range records {
		if record.Actor == "" {
			return fmt.Errorf("%s: 第 %d 条记录没有 actor", plan.ID, record.Seq)
		}
		if record.Stamp == "" {
			return fmt.Errorf("%s: 第 %d 条记录没有逻辑戳", plan.ID, record.Seq)
		}
		if _, err := hlc.ParseStamp(record.Stamp); err != nil {
			return fmt.Errorf("%s: 第 %d 条记录的逻辑戳不合法：%w", plan.ID, record.Seq, err)
		}
		if record.Call != "" {
			if !ids[record.Call] {
				return fmt.Errorf("%s: 第 %d 条记录挂在 %q 上，但这次会话没有这个调用", plan.ID, record.Seq, record.Call)
			}
			seen[record.Call] = true
		}
		if len(record.Pairs) == 0 {
			return fmt.Errorf("%s: 第 %d 条记录一条指令都没有", plan.ID, record.Seq)
		}
	}
	// 改过世界的调用必须有记录：读、todo 不写，不算。
	for _, c := range calls {
		wrote := len(c.Result.Changed) > 0
		if !wrote {
			continue
		}
		if !seen[c.Call.ID] {
			return fmt.Errorf("%s: 调用 %s（%s）改了 %v，链上却没有它的记录",
				plan.ID, c.Call.ID, c.Call.Name, c.Result.Changed)
		}
	}
	return nil
}

// writeSession 把这一轮按 cmd/msg 的形状写进会话库，再读回来。
//
// 形状要和 cmd/msg 一致：消息是 message 事件，方向 assistant=in、其余=out；
// 工具结果只记指针（fs_seq / fs_group / fs_changed），不复制世界的内容。
func writeSession(work string, plan Plan, transcript []llm.Message, calls []toolCall) (*store.Session, error) {
	db, err := store.Open(filepath.Join(work, ".reassay", "cases.db"))
	if err != nil {
		return nil, err
	}
	defer db.Close()

	session, err := db.Resume(work, "fake", "fake")
	if err != nil {
		return nil, err
	}
	byCall := make(map[string]agent.Result, len(calls))
	for _, c := range calls {
		byCall[c.Call.ID] = c.Result
	}

	parent := ""
	var events []store.Event
	for _, msg := range transcript {
		dir := "out"
		if msg.Role == "assistant" {
			dir = "in"
		}
		// 读事件排在 assistant 的工具调用之后、工具结果之前：读是那次调用造的，
		// 它属于会话，不属于链，所以没有 fs_seq、也不占一个链号。
		if res, ok := byCall[msg.ToolCallID]; ok && msg.Role == "tool" {
			for _, read := range res.Reads {
				readEvent := store.Event{
					Type: "read", Dir: "out", ID: store.NewID(), Parent: parent,
					Read: &store.ReadRef{
						Path: read.Path, Digest: read.Digest, Bytes: read.Bytes,
						Lines: read.Lines, Offset: read.Offset, Limit: read.Limit,
						Via: read.Via, Call: msg.ToolCallID, Dir: read.Dir,
					},
				}
				parent = readEvent.ID
				events = append(events, readEvent)
			}
		}
		event := store.Event{
			Type: "message", Dir: dir, ID: store.NewID(), Parent: parent,
			Role: msg.Role, Content: msg.Text, ToolCallID: msg.ToolCallID,
		}
		if res, ok := byCall[msg.ToolCallID]; ok && msg.Role == "tool" {
			event.FsSeq = res.Seq
			event.FsChanged = res.Changed
			event.FsGroup = res.Group
		}
		parent = event.ID
		events = append(events, event)
	}
	if len(events) == 0 {
		return nil, errors.New("transcript 是空的")
	}
	if err := session.Append(events...); err != nil {
		return nil, err
	}
	return db.Load(session.ID())
}

// checkSession 是 C4：读回来的顺序与写入一致，Seq 严格递增，工具事件指到的
// 链记录确实属于这个调用。
func checkSession(session *store.Session, records []world.Record, calls []toolCall) error {
	bySeq := make(map[int64]world.Record, len(records))
	for _, r := range records {
		bySeq[r.Seq] = r
	}
	// seq 从 0 起（空的会话第一条是 0），所以要的是严格递增，不是从 1 起。
	var last int64 = -1
	pointers := 0
	for i := range session.Events {
		event := session.Events[i]
		if event.Seq <= last {
			return fmt.Errorf("会话第 %d 条事件的 seq 是 %d，没有递增（上一条 %d）", i+1, event.Seq, last)
		}
		last = event.Seq
		if event.Type != "message" || event.FsSeq == 0 {
			continue
		}
		record, ok := bySeq[event.FsSeq]
		if !ok {
			return fmt.Errorf("工具事件指出链上第 %d 条，链里没有", event.FsSeq)
		}
		if record.Call != event.ToolCallID {
			return fmt.Errorf("工具事件 %s 指出链上第 %d 条，那条记录的 call 是 %q",
				event.ToolCallID, event.FsSeq, record.Call)
		}
		pointers++
	}
	// 至少要有一次「改了世界并指对了」：否则这条断言是空转通过的。
	if pointers == 0 {
		return errors.New("这一轮没有一条工具事件指到链记录上，会话断言等于没验")
	}
	return nil
}

// checkReads 是 C6：读只在读取方记录。
//
// 三件事一起查：执行层报上来的每个读凭据都在会话里、每条凭据都有它读的那一版
// （整文件摘要）、以及读事件**没有**指到链上任何一条记录。最后一条是这条断言
// 的全部意义——读要是能进链，撤销就会去撤一次「什么也没改」的读。
func checkReads(session *store.Session, calls []toolCall) (int, error) {
	expected := 0
	paths := make(map[string]bool)
	for _, call := range calls {
		for _, read := range call.Result.Reads {
			expected++
			if read.Path != "" {
				paths[read.Path] = true
			}
		}
	}
	got := session.Reads()
	if len(got) != expected {
		return 0, fmt.Errorf("会话里有 %d 条读事件，执行层报了 %d 条", len(got), expected)
	}
	for _, read := range got {
		if read.Path == "" && !read.Dir {
			return 0, errors.New("有一条读事件没有路径")
		}
		if !read.Dir && len(read.Digest) != 64 {
			return 0, fmt.Errorf("%s 的读凭据摘要不是 64 位 hex：%q", read.Path, read.Digest)
		}
		if read.Via == "" {
			return 0, fmt.Errorf("%s 的读凭据没写通过什么读的", read.Path)
		}
		if _, ok := paths[read.Path]; !ok {
			return 0, fmt.Errorf("会话里的读事件指向 %q，但执行层没报过这个路径", read.Path)
		}
	}
	// 读事件不许带链号：带了就说明有一条「读」被记成了一次写。
	for _, event := range session.Events {
		if event.Type == "read" && event.FsSeq != 0 {
			return 0, fmt.Errorf("读事件 %s 带了链号 %d：读不该进链", event.Read.Path, event.FsSeq)
		}
	}
	return len(got), nil
}

// sameSnapshot 比较两张快照：路径集合与 digest 都要一致。
func sameSnapshot(want, got *world.Snapshot) error {
	if len(want.Files) != len(got.Files) {
		return fmt.Errorf("文件数 %d，种子是 %d", len(got.Files), len(want.Files))
	}
	paths := make([]string, 0, len(want.Files))
	for path := range want.Files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if got.Files[path] != want.Files[path] {
			return fmt.Errorf("%s 的 digest 是 %q，种子是 %q", path, got.Files[path], want.Files[path])
		}
	}
	return nil
}

// runGate 在用例工作区里直接跑验收命令，不经过 filesystem。
//
// 环境里给两个逃生口：CASE_OUT（编译产物写这里，别落进世界）、
// PYTHONDONTWRITEBYTECODE（别在项目里留 __pycache__）。
func runGate(ctx context.Context, dir, spill, command string) (int, string, error) {
	cmd := exec.CommandContext(ctx, "pwsh", "-NoProfile", "-NonInteractive", "-Command", command)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"CASE_OUT="+spill,
		"PYTHONDONTWRITEBYTECODE=1",
		"CARGO_TARGET_DIR="+filepath.Join(spill, "cargo-target"),
		"GOTOOLCHAIN=local",
	)
	combined, err := cmd.CombinedOutput()
	if err == nil {
		return 0, string(combined), nil
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), string(combined), nil
	}
	return -1, string(combined), err
}

// copyTree 把种子目录整棵拷进工作区。
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, info.Mode().Perm())
	})
}

// firstLine 把工具参数压成一行，日志里看得见就行。
func firstLine(s string) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 60 {
		return s[:60] + "…"
	}
	return s
}

// tail 只留错误输出的最后一段：验收命令的 stdout 可能很长。
func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 1200 {
		s = "…" + s[len(s)-1200:]
	}
	return "  " + strings.ReplaceAll(s, "\n", "\n  ")
}
