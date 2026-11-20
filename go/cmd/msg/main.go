// Command msg 发一条消息，把回答打出来，再把这一轮追加到日志。
//
//	msg "你好"
//	msg -system "你是助手" "接着聊"
//	msg -provider anthropic -model claude-x "你好"
//	msg -provider http://127.0.0.1:8000/v1 -model local "你好"
//	msg - < msg.txt
//
// 会话不是参数，是算出来的：同一个 provider*model 连续的那一段。
// 换厂商、换模型、或者中间插了别的，就是新的一段。
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"reassay/agent"
	"reassay/bash"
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
	tools := flag.Bool("tools", false, "注册 bash 工具（执行器是系统 bash，临时脚手架）")
	flag.Parse()

	root := loadDotEnv()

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

	path := store.Path(root)
	events, err := store.Load(path)
	if err != nil {
		fail(err.Error())
	}

	// 工程目录就是当前目录。它会进事件，也是世界根（只有 -tools 时才开世界）。
	workspace, err := os.Getwd()
	if err != nil {
		fail(err.Error())
	}

	session, history := store.Current(events, provider, model, workspace)
	req := llm.Request{
		Provider:  provider,
		Model:     model,
		System:    *system,
		MaxTokens: *maxTokens,
	}
	if *temperature >= 0 {
		req.Temperature = temperature
	}
	for _, ev := range history {
		m := llm.Message{Role: ev.Role, Text: ev.Content, ToolCallID: ev.ToolCallID}
		for _, tc := range ev.ToolCalls {
			m.ToolCalls = append(m.ToolCalls, llm.ToolCall{ID: tc.ID, Name: tc.Name, Arguments: tc.Arguments})
		}
		req.Messages = append(req.Messages, m)
	}
	req.Messages = append(req.Messages, llm.Message{Role: "user", Text: text})

	client := llm.NewClient()
	start := time.Now()

	var resp *llm.Response
	var transcript []llm.Message
	fsResults := make(map[string]agent.Result)
	if *tools {
		w, err := world.Open(".")
		if err != nil {
			fail("打不开世界：" + err.Error())
		}
		chain, err := world.OpenChain(w.State())
		if err != nil {
			fail("打不开指令链：" + err.Error())
		}
		req.Tools = []llm.Tool{agent.BashTool()}
		fsByCall := make(map[string]agent.Result)
		runner := &agent.Runner{
			Client: client,
			Exec:   agent.Reversible{Shell: &bash.Shell{World: w, Chain: chain}},
			OnText: func(d string) { fmt.Print(d) },
			OnTool: func(call llm.ToolCall, res agent.Result) {
				fsByCall[call.ID] = res
				fmt.Fprintf(os.Stderr, "\n  ⟩ %s %s\n    exit %d · %s · %s\n",
					call.Name, firstLine(call.Arguments), res.ExitCode,
					res.Wall.Round(10*time.Millisecond), truncationNote(res))
			},
		}
		resp, err = runner.Run(context.Background(), req)
		transcript = runner.Transcript
		fsResults = fsByCall
		if err == nil {
			fmt.Println()
		}
	} else if *stream {
		resp, err = llm.Stream(context.Background(), client, req, func(d string) {
			fmt.Print(d)
		})
		if err == nil {
			fmt.Println()
		}
	} else {
		resp, err = llm.Call(context.Background(), client, req)
		if err == nil {
			fmt.Println(resp.Text)
		}
	}
	elapsed := time.Since(start)
	if err != nil {
		// 流到一半失败时，前面已经打出去的片段收不回来了。
		// 日志不写：半截回答比没有回答更坏。
		fail(err.Error())
	}
	if resp == nil {
		fail("这一轮没有拿到回答（resp 为空）")
	}
	if transcript == nil {
		transcript = []llm.Message{{Role: "user", Text: text}, {Role: "assistant", Text: resp.Text}}
	}

	if err := store.Append(path, toEvents(session, workspace, provider, model, transcript, resp, elapsed, store.LastID(events), fsResults)...); err != nil {
		fail("回答拿到了，但写日志失败：" + err.Error())
	}

	if *raw && len(resp.Raw) > 0 {
		fmt.Fprintf(os.Stderr, "%s\n", resp.Raw)
	}
	fmt.Fprintf(os.Stderr, "— %s [%s] | 输入 %d（命中 %d）输出 %d | TTFT %s | 总 %s | %.0f tok/s\n",
		resp.Model, session,
		resp.Usage.Input, resp.Usage.CacheRead, resp.Usage.Output,
		ms(resp.TTFT), ms(elapsed), tokPerSec(resp.Usage.Output, elapsed))
}

// ms 打印耗时；0 表示没测到，不打印成 0s 骗人。
func ms(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	return fmt.Sprintf("%dms", d.Milliseconds())
}

// toEvents 把这一轮的全部消息变成日志事件。
//
// 带工具的一轮会不止两条：assistant(要调工具) → tool(结果) → assistant(最终回答)。
// 少记一条，下一轮就还原不出「它要调什么、结果是什么」，模型会重复调同一个命令。
// 用量是**整轮合计**，挂在最后一条上。
func toEvents(session, workspace, provider, model string, msgs []llm.Message, final *llm.Response, elapsed time.Duration, parent string, fsResults map[string]agent.Result) []store.Event {
	now := time.Now()
	out := make([]store.Event, 0, len(msgs))
	for _, m := range msgs {
		ev := store.Event{
			Type: "message", ID: store.NewID(), Parent: parent,
			Session: session, Workspace: workspace, Provider: provider, Model: model,
			Role: m.Role, Content: m.Text, At: now,
			ToolCallID: m.ToolCallID,
		}
		parent = ev.ID
		// 工具结果只记指针：这次的改动在链的哪一条、动了哪些路径。
		if res, ok := fsResults[m.ToolCallID]; ok && m.Role == "tool" {
			ev.FsSeq = res.Seq
			ev.FsChanged = res.Changed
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

// firstLine 把工具参数压成一行给人看。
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

// truncationNote 说明这次输出有没有被截断。
func truncationNote(res agent.Result) string {
	if !res.Truncated {
		return fmt.Sprintf("%d 字节", len(res.Output))
	}
	return fmt.Sprintf("截断，全文 %s", res.FullPath)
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

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// gatherInput 决定这次要发什么。
//
//	没参数 / 只有一个 "-"   → 读 stdin
//	一个参数且是存在的文件   → 读那个文件
//	其余                    → 参数拼成一句话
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

// loadDotEnv 把项目根 .env 里的变量塞进环境，返回项目根。
//
// 只做最基本的 KEY=VALUE：不展开变量、不处理 export 前缀。
// 已经在环境里的值不覆盖——临时覆盖只能从命令行来。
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
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		if k == "" || os.Getenv(k) != "" {
			continue
		}
		os.Setenv(k, v)
	}
	return root
}
