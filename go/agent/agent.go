package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"reassay/filesystem"
	"reassay/llm"
)

type Executor interface {
	Run(ctx context.Context, command, call string) Result
}

type FS struct {
	Manager *filesystem.Manager
}

func (f FS) Run(ctx context.Context, command, call string) Result {
	reply := f.Manager.Run(ctx, command, call)
	res := truncate(reply.Output)
	res.Wall = reply.Wall
	res.ExitCode = reply.Exit
	res.Seq = reply.Seq
	res.Changed = reply.Changed
	res.Group = reply.Group
	res.Atoms = reply.Atoms
	res.Cwd = reply.Cwd
	res.Reads = reply.Reads
	if reply.Err != nil {
		if res.Output != "" && !strings.HasSuffix(res.Output, "\n") {
			res.Output += "\n"
		}
		res.Output += reply.Err.Error()
	}
	return res
}

type Result struct {
	Output    string
	ExitCode  int
	Truncated bool
	FullPath  string
	Wall      time.Duration

	Seq     int64
	Changed []string
	Group   string
	Atoms   []filesystem.Atom
	Cwd     string
	Reads   []filesystem.Read
	Todo    []TodoItem
}

type Runner struct {
	Client          *llm.Client
	Exec            Executor
	Tools           Toolbox
	MaxSteps        int
	MaxOutputTokens int
	OnText          func(string)
	OnTool          func(call llm.ToolCall, res Result)

	Transcript []llm.Message
}

func (r *Runner) Run(ctx context.Context, req llm.Request) (*llm.Response, error) {
	if r.Exec == nil {
		return nil, fmt.Errorf("没有执行器：工具调用接不进去")
	}
	steps := r.MaxSteps
	if steps <= 0 {
		steps = 24
	}
	budget := r.MaxOutputTokens
	if budget <= 0 {
		budget = 32000
	}

	var usage llm.Usage
	var ttft time.Duration
	for step := 0; step < steps; step++ {
		resp, err := llm.Stream(ctx, r.Client, req, r.OnText)
		if err != nil {
			return nil, err
		}
		usage.Input += resp.Usage.Input
		usage.CacheRead += resp.Usage.CacheRead
		usage.CacheWrite += resp.Usage.CacheWrite
		usage.Output += resp.Usage.Output
		if usage.Output > budget {
			r.Transcript = req.Messages
			return nil, fmt.Errorf("token 预算用完了")
		}
		if ttft == 0 {
			ttft = resp.TTFT
		}

		if len(resp.ToolCalls) == 0 {
			resp.Usage = usage
			resp.TTFT = ttft
			req.Messages = append(req.Messages, llm.Message{Role: "assistant", Text: resp.Text})
			r.Transcript = req.Messages
			return resp, nil
		}

		req.Messages = append(req.Messages, llm.Message{
			Role:      "assistant",
			Text:      resp.Text,
			ToolCalls: resp.ToolCalls,
		})
		for _, call := range resp.ToolCalls {
			res := r.runOne(ctx, call)
			req.Messages = append(req.Messages, llm.Message{
				Role:       "tool",
				ToolCallID: call.ID,
				Text:       formatForModel(res),
			})
		}
	}
	r.Transcript = req.Messages
	return nil, fmt.Errorf("工具调用 %d 步还没结束，停下（防止无限循环）", steps)
}

func (r *Runner) runOne(ctx context.Context, call llm.ToolCall) Result {
	res := Execute(ctx, r.Exec, r.Tools, call)
	if r.OnTool != nil {
		r.OnTool(call, res)
	}
	return res
}

func Execute(ctx context.Context, exec Executor, tools Toolbox, call llm.ToolCall) Result {
	start := time.Now()
	var res Result
	switch call.Name {
	case "bash":
		command, err := parseCommand(call.Arguments)
		switch {
		case err != nil:
			res = badArguments(call, err)
		case exec == nil:
			res = Result{Output: "没有执行器：bash 接不进去", ExitCode: -1}
		default:
			res = exec.Run(ctx, command, call.ID)
		}
	default:
		res = executeTool(ctx, tools, call)
	}
	if res.Wall == 0 {
		res.Wall = time.Since(start)
	}
	return res
}

func executeTool(ctx context.Context, tools Toolbox, call llm.ToolCall) Result {
	if tools == nil {
		return Result{Output: fmt.Sprintf("没有这个工具：%s", call.Name), ExitCode: -1}
	}
	switch call.Name {
	case "read":
		path, offset, limit, err := parseRead(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Read(ctx, path, offset, limit)
	case "write":
		path, content, err := parseWrite(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Write(ctx, call.ID, path, content)
	case "edit":
		path, old, new, err := parseEdit(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Edit(ctx, call.ID, path, old, new)
	case "todo":
		items, err := parseTodo(call.Arguments)
		if err != nil {
			return badArguments(call, err)
		}
		return tools.Todo(ctx, items)
	default:
		return Result{Output: fmt.Sprintf("没有这个工具：%s", call.Name), ExitCode: -1}
	}
}

func badArguments(call llm.ToolCall, err error) Result {
	return Result{
		Output:   "参数读不出来：" + err.Error() + "\n原始参数：" + call.Arguments,
		ExitCode: -1,
	}
}

func parseCommand(raw string) (string, error) {
	var args struct {
		Command string `json:"command"`
	}
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", err
	}
	if strings.TrimSpace(args.Command) == "" {
		return "", fmt.Errorf("command 是空的")
	}
	return args.Command, nil
}

func FormatForModel(res Result) string { return formatForModel(res) }

func formatForModel(res Result) string {
	var b strings.Builder
	b.WriteString(res.Output)
	if res.Truncated {
		b.WriteString("\n\n")
		b.WriteString(truncateNote)
	}
	if res.ExitCode != 0 {
		fmt.Fprintf(&b, "\n\n[退出码 %d]", res.ExitCode)
	}
	return b.String()
}

func BashTool() llm.Tool {
	return llm.Tool{
		Name: "bash",
		Description: "Run a command in the workspace. This is an intercepted bash subset, not a real shell: " +
			"it reads and writes files reversibly and every write is recorded with its inverse. " +
			"Supported: cat, ls, grep, head, tail, wc, find, diff, pwd, cd, echo, touch, cp, mv, rm, mkdir [-p], rmdir, sed -i, " +
			"pipes over cat/grep/sort/uniq/cut/head/tail/wc, redirects > and >>, " +
			"and the operators ; && || on one line. " +
			"External programs are allowed and their file changes are recorded too, but only six toolchains: " +
			"python3 (uv, pytest), TypeScript/JavaScript (node, npm, npx, pnpm, yarn, tsc), Go (go, gofmt), " +
			"Rust (cargo, rustc, rustup), Java (java, javac, jar), C/C++ (clang, clang++), plus git. " +
			"Anything else — dotnet, swift, kotlinc, make, cmake, gcc, curl, plain `python` — is refused; " +
			"./executables in the workspace are allowed. " +
			"Not supported: other programs, background &, command substitution, variable expansion, " +
			"and paths starting with a dot. " +
			"Returns stdout plus the exit code; output is truncated to the last 2000 lines or 50KB.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"command": {"type": "string", "description": "Command to execute"}
			},
			"required": ["command"]
		}`),
	}
}
