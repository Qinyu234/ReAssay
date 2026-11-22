// Package agent 是「模型 → 工具 → 模型」的那个循环。
//
// 它只做三件事：把工具定义放进请求、执行模型要求的调用、把结果接回消息。
// 具体怎么执行不在这个包里——执行器是接口，因为真正要接的是**可逆 bash**，
// 不是系统 bash。循环不关心命令怎么跑，只关心「要调什么」和「拿回什么」。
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

// Executor 是唯一执行工具的地方。
type Executor interface {
	// Run 执行一条命令。call 是模型这次工具调用的 id，执行器原样落到链上。
	// 它自己决定怎么截断输出、怎么保证可逆。
	Run(ctx context.Context, command, call string) Result
}

// FS 是接 FS manager 的执行器：只把事件递过去、把回复接回来，
// 不解析、不记账、不碰世界。
type FS struct {
	Manager *filesystem.Manager
}

// Run 把命令交给 FS manager。
//
// 出错时把错误接在已有输出后面：模型要看到「哪一段不认」，而不是一条空输出。
// 退出码照最后一段执行的结果。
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

// Result 是一次执行的结果。字段照 PI 的 bash 工具：output 是 stdout+stderr 合并。
type Result struct {
	Output    string
	ExitCode  int
	Truncated bool
	// FullPath 是截断时完整输出的宿主路径，只给人和调试用。
	// 为空表示没截断，或者溢写文件没写成。
	//
	// 它**不进模型可见文本**：那条路径在世界坐标里不存在，read 也解析
	// 不到，给模型只会既泄漏宿主目录又骗它反复去试。工具卡片、日志可以
	// 用它；formatForModel 不许用它。
	FullPath string
	Wall     time.Duration

	// Seq 是这次调用写进 FS 指令链的最后一条记录；0 表示没改世界。
	// 真正改了什么是链记的，这里只留指针。
	Seq int64
	// Changed 是这次调用动过的世界路径。
	Changed []string
	// Group 是这次调用的分组号。链里每个原子都带着它，会话日志也记它。
	Group string
	// Atoms 是按执行顺序拆出来的原子指令（含被 && / || 跳过的）。
	Atoms []filesystem.Atom
	// Cwd 是执行完的视角（世界相对路径，空＝根）。
	Cwd string
	// Reads 是这次调用读到的路径凭据。它属于会话，不进链，也不可撤销。
	Reads []filesystem.Read
	// Todo 只有 todo 调用才有：模型刚交上来的整张清单。
	// 它不落世界，由调用方跟着这一轮一起写进会话。
	Todo []TodoItem
}

// Runner 跑一轮完整的交互，直到模型不再要求调用工具。
type Runner struct {
	Client *llm.Client
	Exec   Executor
	// Tools 是 bash 之外的基础工具。为 nil 时调它们会报「没有这个工具」。
	Tools Toolbox
	// MaxSteps 是一次提问最多几个来回。0 用默认 24。
	MaxSteps int
	// MaxOutputTokens 是这一轮累计输出 token 的上限。0 用默认 32000。
	MaxOutputTokens int
	// OnText 收到模型文本片段时调用（可选）。
	OnText func(string)
	// OnTool 每次工具执行完调用（可选），用来打印给人看。
	OnTool func(call llm.ToolCall, res Result)

	// Transcript 是 Run 之后完整的消息序列（含开头的 user、中间的
	// assistant/tool 对、最后的 assistant）。要落盘就用它，别自己拼——
	// 工具调用必须是成对的，拼漏一条下一轮就还原不出历史。
	Transcript []llm.Message
}

// Run 从 req 开始，跑到模型给出一段不带工具调用的回答为止。
//
// 每轮的工具调用都追加成 assistant + tool 两条消息，所以下一轮模型看到的是
// 「我说过要调什么、结果是什么」。这不是可选的做法：协议要求成对出现。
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
			// 最后这段文本也要进 transcript：它是这一轮的回答，日志和
			// 下一轮的历史都要它。少了它，历史里只有「我要调工具」。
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
	// 走到上限也是一次完整的往返：把消息序列留下，调用方至少能记下来
	// 「它试过什么」，下次不会从零开始猜。
	r.Transcript = req.Messages
	return nil, fmt.Errorf("工具调用 %d 步还没结束，停下（防止无限循环）", steps)
}

// runOne 执行一次调用，再把它交给 OnTool。参数坏了不当成崩溃：把错误交给
// 模型，让它自己改。
func (r *Runner) runOne(ctx context.Context, call llm.ToolCall) Result {
	res := Execute(ctx, r.Exec, r.Tools, call)
	if r.OnTool != nil {
		r.OnTool(call, res)
	}
	return res
}

// Execute 执行一次工具调用。bash 走 Executor，其余四个走 Toolbox。
// 它不认识会话、不记账：那些都在调用方。
//
// 第二个调用方是 contextserver 的 /v1/exec：它自己驱动「模型要什么 → 执行 → 把
// 结果接回上下文」的循环，不能把 Runner 的整段逻辑抄一遍。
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

// executeTool 按名字分发 bash 之外的四个工具。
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

// badArguments 是「参数读不出来」的统一形状：原文也给模型看。
func badArguments(call llm.ToolCall, err error) Result {
	return Result{
		Output:   "参数读不出来：" + err.Error() + "\n原始参数：" + call.Arguments,
		ExitCode: -1,
	}
}

// parseCommand 从工具参数里取出 command。
//
// 只取这一个字段：多出来的字段（比如 timeout）现在不解释，
// 但也不拒绝——PI 的 bash 就这两个参数，多给的最多是噪音。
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

// FormatForModel 把结果串成模型看到的一段文字。
//
// 它导出给第二个调用方（contextserver 的 exec）：它在会话事件里记的是同一段
// 文字，模型下一轮看到的也必须是它，不能两边各拼一套。
func FormatForModel(res Result) string { return formatForModel(res) }

// formatForModel 把结果串成模型看到的一段文字。
//
// 退出码非零要说出来：PI 把它当成「这次调用失败」的信号，
// 藏起来模型会以为自己成功了。
//
// 这里只写模型能用的信息：截断时只说清留了多少、下一步怎么做，不写
// FullPath——那是宿主路径，模型的世界里没有它（见 Result.FullPath）。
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

// BashTool 是注册给模型的唯一工具，参数表照 PI 的 bash。
//
// 描述必须说清这是**被拦截的** bash：模型以为能跑任意程序就会一直试。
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
