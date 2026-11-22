package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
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

func main() {
	providerFlag := flag.String("provider", "", "厂商名，或 http(s) 地址（按 OpenAI 形状发）；默认 openai")
	modelFlag := flag.String("model", "", "模型名，原样传给厂商；也可在 .env 里设 LLM_MODEL")
	system := flag.String("system", "", "system 提示，只作用于这一次调用，不写进日志")
	maxTokens := flag.Int("max", 0, "最大输出 token，0 = 交给厂商默认")
	temperature := flag.Float64("temp", -1, "采样温度，负数 = 不传")
	stream := flag.Bool("stream", true, "流式接收（只有 openai 形状支持；关掉就等整段）")
	raw := flag.Bool("raw", false, "把厂商原始回应打到 stderr（仅非流式）")
	tools := flag.Bool("tools", false, "注册工具：可逆 bash + read/write/edit/todo（执行器是 FS manager）")
	owner := flag.String("owner", "", "虚拟根下的注册名；默认当前操作系统用户名")
	project := flag.String("project", "", "挂载点的项目名；默认工程根目录的 base name")
	db := flag.String("db", "", "库文件路径；默认读 REASSAY_DB，再没有就用 ~/.reassay/reassay.db")
	flag.Parse()

	loadDotEnv()

	provider := firstNonEmpty(*providerFlag, os.Getenv("LLM_PROVIDER"), "openai")
	model := firstNonEmpty(*modelFlag, os.Getenv("LLM_MODEL"))
	if model == "" {
		fail("必须给 -model，或在 .env 里设 LLM_MODEL")
	}

	text, err := gatherInput(flag.Args())
	if err != nil {
		fail(err.Error())
	}
	text = strings.TrimSpace(text)
	if text == "" {
		fail("没有消息内容")
	}

	workspace, err := os.Getwd()
	if err != nil {
		fail(err.Error())
	}

	dbStore, err := store.Open(firstNonEmpty(*db, os.Getenv("REASSAY_DB")))
	if err != nil {
		fail(err.Error())
	}
	defer dbStore.Close()
	session, err := dbStore.Resume(workspace, provider, model)
	if err != nil {
		fail(err.Error())
	}
	history := session.History()
	messages := session.Messages()

	var manager *filesystem.Manager
	var chain *world.Chain
	if *tools {
		fsWorld, worldErr := world.Open(".")
		if worldErr != nil {
			fail("打不开世界：" + worldErr.Error())
		}
		chain, err = world.OpenChain(fsWorld.State())
		if err != nil {
			fail("打不开指令链：" + err.Error())
		}
		mount, mountErr := resolveMount(*owner, *project, workspace)
		if mountErr != nil {
			fail(mountErr.Error())
		}
		manager, err = filesystem.New(fsWorld, chain, mount)
		if err != nil {
			fail("起不了 FS manager：" + err.Error())
		}
		clock, err := hlc.Open(fsWorld.State())
		if err != nil {
			fail("打不开逻辑时钟：" + err.Error())
		}
		manager.Clock = clock
		fmt.Fprintf(os.Stderr, "命名空间 %s\n", mount.Path())
	}

	systemText := *system
	notice := ""
	if *tools {
		tail, ok, tailErr := chain.Tail()
		if tailErr != nil {
			fail("读不了链尾：" + tailErr.Error())
		}
		interrupt, interrupted, interruptErr := chain.Interrupted()
		if interruptErr != nil {
			fail("读不了中断记号：" + interruptErr.Error())
		}
		notice = strings.Join(notices(tail, ok, session.LastFsSeq(), interrupt, interrupted), "\n")
		if notice != "" {
			if appendErr := session.Append(store.Event{Type: "notice", Dir: "out", Content: notice}); appendErr != nil {
				fail("写不进会话：" + appendErr.Error())
			}
			text = "[环境] " + notice + "\n\n" + text
		}
	}
	systemText = withTodo(systemText, session)

	req := llm.Request{
		Provider:  provider,
		Model:     model,
		System:    systemText,
		MaxTokens: *maxTokens,
	}
	if *temperature >= 0 {
		req.Temperature = temperature
	}
	for _, ev := range messages {
		m := llm.Message{Role: ev.Role, Text: ev.Content, ToolCallID: ev.ToolCallID}
		for _, tc := range ev.ToolCalls {
			m.ToolCalls = append(m.ToolCalls, llm.ToolCall{ID: tc.ID, Name: tc.Name, Arguments: tc.Arguments})
		}
		req.Messages = append(req.Messages, m)
	}
	req.Messages = append(req.Messages, llm.Message{Role: "user", Text: text})

	client := llm.NewClient()
	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Second)
	defer cancel()

	var resp *llm.Response
	var transcript []llm.Message
	fsResults := make(map[string]agent.Result)
	if *tools {
		req.Tools = agent.Tools()
		fsByCall := make(map[string]agent.Result)
		runner := &agent.Runner{
			Client: client,
			Exec:   agent.FS{Manager: manager},
			Tools:  agent.Files{Manager: manager},
			OnText: func(d string) { fmt.Print(d) },
			OnTool: func(call llm.ToolCall, res agent.Result) {
				fsByCall[call.ID] = res
				if call.Name == "todo" {
					fmt.Fprintf(os.Stderr, "\n  ⟩ todo\n    %s\n%s\n", atomNote(res), strings.TrimRight(res.Output, "\n"))
					return
				}
				fmt.Fprintf(os.Stderr, "\n  ⟩ %s %s\n    %s\n",
					call.Name, firstLine(call.Arguments), atomNote(res))
			},
		}
		resp, err = runner.Run(ctx, req)
		transcript = runner.Transcript
		fsResults = fsByCall
		if err == nil {
			fmt.Println()
		}
	} else if *stream {
		resp, err = llm.Stream(ctx, client, req, func(d string) {
			fmt.Print(d)
		})
		if err == nil {
			fmt.Println()
		}
	} else {
		resp, err = llm.Call(ctx, client, req)
		if err == nil {
			fmt.Println(resp.Text)
		}
	}
	elapsed := time.Since(start)
	fresh := transcript
	if len(fresh) > len(messages) {
		fresh = fresh[len(messages):]
	}
	if err != nil {
		if len(fresh) > 0 {
			partial := toEvents(fresh, &llm.Response{}, elapsed, store.LastID(history), fsResults)
			if appendErr := session.Append(partial...); appendErr != nil {
				fail(err.Error() + "（日志也没写进去：" + appendErr.Error() + "）")
			}
		}
		fail(err.Error())
	}
	if resp == nil {
		fail("这一轮没有拿到回答（resp 为空）")
	}
	if transcript == nil {
		transcript = []llm.Message{{Role: "user", Text: text}, {Role: "assistant", Text: resp.Text}}
	}

	if err := session.Append(toEvents(fresh, resp, elapsed, store.LastID(history), fsResults)...); err != nil {
		fail("回答拿到了，但写日志失败：" + err.Error())
	}

	if *raw && len(resp.Raw) > 0 {
		fmt.Fprintf(os.Stderr, "%s\n", resp.Raw)
	}
	fmt.Fprintf(os.Stderr, "— %s [%s] | 输入 %d 未命中 + %d 命中 | 输出 %d | TTFT %s | 总 %s | %.0f tok/s\n",
		resp.Model, session.ID(),
		resp.Usage.Input, resp.Usage.CacheRead, resp.Usage.Output,
		ms(resp.TTFT), ms(elapsed), tokPerSec(resp.Usage.Output, elapsed))
}

func ms(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	return fmt.Sprintf("%dms", d.Milliseconds())
}

func toEvents(msgs []llm.Message, final *llm.Response, elapsed time.Duration, parent string, fsResults map[string]agent.Result) []store.Event {
	out := make([]store.Event, 0, len(msgs))
	for _, m := range msgs {
		if m.Role == "tool" {
			if res, ok := fsResults[m.ToolCallID]; ok {
				if len(res.Todo) > 0 {
					todo := store.Event{Type: "todo", Dir: "in", ID: store.NewID(), Parent: parent, Items: res.Todo}
					parent = todo.ID
					out = append(out, todo)
				}
				for _, read := range res.Reads {
					ref := readRef(read)
					if ref.Call == "" {
						ref.Call = m.ToolCallID
					}
					ev := store.Event{Type: "read", Dir: "out", ID: store.NewID(), Parent: parent, Read: ref}
					parent = ev.ID
					out = append(out, ev)
				}
			}
		}
		ev := store.Event{
			Type: "message", Dir: direction(m.Role), ID: store.NewID(), Parent: parent,
			Role: m.Role, Content: m.Text,
			ToolCallID: m.ToolCallID,
		}
		parent = ev.ID
		if res, ok := fsResults[m.ToolCallID]; ok && m.Role == "tool" {
			ev.FsSeq = res.Seq
			ev.FsChanged = res.Changed
			ev.FsGroup = res.Group
			for _, atom := range res.Atoms {
				ev.FsAtoms = append(ev.FsAtoms, store.AtomRef{
					Stage: atom.Stage, Seq: atom.Seq, Exit: atom.Exit, Skipped: atom.Skipped,
				})
			}
		}
		for _, tc := range m.ToolCalls {
			ev.ToolCalls = append(ev.ToolCalls, store.ToolCall{ID: tc.ID, Name: tc.Name, Arguments: tc.Arguments})
		}
		out = append(out, ev)
	}
	if n := len(out); n > 0 {
		out[n-1].Ms = int(elapsed.Milliseconds())
		out[n-1].TTFTMs = int(final.TTFT.Milliseconds())
		out[n-1].Input = final.Usage.Input
		out[n-1].Cached = final.Usage.CacheRead
		out[n-1].CacheWrite = final.Usage.CacheWrite
		out[n-1].Output = final.Usage.Output
	}
	return out
}

func readRef(read filesystem.Read) *store.ReadRef {
	return &store.ReadRef{
		Path: read.Path, Digest: read.Digest, Bytes: read.Bytes, Lines: read.Lines,
		Offset: read.Offset, Limit: read.Limit, Via: read.Via, Call: read.Call, Dir: read.Dir,
	}
}

func direction(role string) string {
	if role == "assistant" {
		return "in"
	}
	return "out"
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		s = s[:i]
	}
	if len(s) > 100 {
		s = s[:100] + "…"
	}
	return s
}

func notices(tail world.Record, ok bool, lastFs int64, interrupt world.Interrupt, interrupted bool) []string {
	var out []string
	if text := rollbackNotice(tail, ok, lastFs); text != "" {
		out = append(out, text)
	}
	if text := interruptNotice(interrupt, interrupted); text != "" {
		out = append(out, text)
	}
	return out
}

func rollbackNotice(tail world.Record, ok bool, lastFs int64) string {
	if !ok || tail.Kind != world.KindUndo || tail.Seq <= lastFs {
		return ""
	}
	return fmt.Sprintf("世界在会话之后被回退过（链尾 #%d 是一次撤销）；不要假定上次改动还在。", tail.Seq)
}

func interruptNotice(interrupt world.Interrupt, interrupted bool) string {
	if !interrupted {
		return ""
	}
	return fmt.Sprintf(
		"上一次执行没走完就被打断了（%s，命令：%s）。世界可能已被改动而链上没有记录，那种改动撤不回来；先核对文件再动手。",
		interrupt.At.Format("01-02 15:04"), interrupt.Cmd)
}

func atomNote(res agent.Result) string {
	note := fmt.Sprintf("exit %d · %s", res.ExitCode, res.Wall.Round(10*time.Millisecond))
	if len(res.Atoms) > 1 {
		note += fmt.Sprintf(" · %d 段", len(res.Atoms))
	}
	if res.Seq > 0 {
		note += fmt.Sprintf(" · 链 #%d", res.Seq)
	}
	if res.Cwd != "" {
		note += " · 在 " + res.Cwd
	}
	if res.Truncated {
		note += " · 输出截断，全文 " + res.FullPath
	}
	return note
}

func tokPerSec(tokens int, d time.Duration) float64 {
	if d <= 0 {
		return 0
	}
	return float64(tokens) / d.Seconds()
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "msg: "+msg)
	os.Exit(1)
}

func resolveMount(owner, project, workspace string) (bash.Mount, error) {
	if owner == "" {
		owner = defaultOwner()
	}
	if project == "" {
		project = filepath.Base(filepath.Clean(workspace))
	}
	if !validMountName(owner) {
		return bash.Mount{}, fmt.Errorf("-owner %q 不合法：只允许字母数字、- 和 _，不能为空，也不能是 . 或 ..", owner)
	}
	if !validMountName(project) {
		return bash.Mount{}, fmt.Errorf("-project %q 不合法：只允许字母数字、- 和 _，不能为空，也不能是 . 或 ..", project)
	}
	return bash.Mount{Owner: owner, Project: project}, nil
}

func defaultOwner() string {
	if current, err := user.Current(); err == nil {
		name := current.Username
		if index := strings.LastIndexAny(name, `\/`); index >= 0 {
			name = name[index+1:]
		}
		if validMountName(name) {
			return name
		}
	}
	return "me"
}

func validMountName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func appendSystem(system, block string) string {
	if block == "" {
		return system
	}
	if system == "" {
		return block
	}
	return system + "\n\n" + block
}

func withTodo(system string, session *store.Session) string {
	items, ok := session.LastTodo()
	if !ok {
		return system
	}
	return appendSystem(system, "当前清单：\n"+store.RenderTodo(items))
}

func gatherInput(args []string) (string, error) {
	switch {
	case len(args) == 0:
		b, err := io.ReadAll(os.Stdin)
		return string(b), err
	case len(args) == 1 && args[0] == "-":
		b, err := io.ReadAll(os.Stdin)
		return string(b), err
	case len(args) == 1 && isFile(args[0]):
		b, err := os.ReadFile(args[0])
		return string(b), err
	default:
		return strings.Join(args, " "), nil
	}
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func loadDotEnv() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	root := store.Root(dir)
	b, err := os.ReadFile(filepath.Join(root, ".env"))
	if err != nil {
		return root
	}
	sc := bufio.NewScanner(strings.NewReader(string(b)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), "\"'")
		if k == "" || os.Getenv(k) != "" {
			continue
		}
		os.Setenv(k, v)
	}
	return root
}
