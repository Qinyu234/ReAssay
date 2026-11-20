// Command ask 把一段消息发给模型，把回答打到标准输出。
//
//	ask -model gpt-5.2 你好                          # 一次问答
//	ask -model gpt-5.2 msg.txt                       # 从消息文件读
//	ask -model gpt-5.2 - < msg.txt                   # 从 stdin 读
//	ask -s work 接着聊                                # 续一个会话
//	ask -provider anthropic -model claude-x hi
//	ask -provider http://127.0.0.1:8000/v1 -model local hi
//
// 消息文件：每段以 system: / user: / assistant: 开头，续行接在后面。
// 没有这些前缀时，整份文件当成一条 user 消息。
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

	"reassay/llm"
)

// projectRoot 是 .env 所在目录；会话也放这儿。
var projectRoot string

func main() {
	providerFlag := flag.String("provider", "", "厂商名，或 http(s) 地址（按 OpenAI 形状发）；默认 openai")
	modelFlag := flag.String("model", "", "模型名，原样传给厂商；也可在 .env 里设 LLM_MODEL")
	system := flag.String("system", "", "system 提示（只在新建会话时写入）")
	session := flag.String("s", "", "会话名：接着这个会话聊")
	maxTokens := flag.Int("max", 0, "最大输出 token，0 = 交给厂商默认")
	temperature := flag.Float64("temp", -1, "采样温度，负数 = 不传")
	raw := flag.Bool("raw", false, "把厂商原始回应打到 stderr")
	flag.Parse()

	// .env 从当前目录往上找第一个；已经在环境变量里的值优先。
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
	if strings.TrimSpace(text) == "" {
		fail("没有消息内容")
	}

	req := llm.Request{
		Provider:  provider,
		Model:     model,
		MaxTokens: *maxTokens,
	}
	if *temperature >= 0 {
		req.Temperature = temperature
	}

	if *session != "" {
		req.System = *system
		req.Messages = []llm.Message{{Role: "user", Text: strings.TrimSpace(text)}}
		runSession(*session, req, *raw)
		return
	}

	req.System, req.Messages = parseMessages(text)
	if *system != "" {
		req.System = *system
	}
	runOnce(req, *raw)
}

func runOnce(req llm.Request, raw bool) {
	resp, err := llm.Call(context.Background(), llm.NewClient(), req)
	if err != nil {
		fail(err.Error())
	}
	report(resp, raw)
}

// runSession 接着一个会话聊：读历史、发全量、成功后把这一轮追加进文件。
//
// 只在成功之后追加。失败不写——否则重试会在历史里留下一条没人回答的提问。
func runSession(name string, req llm.Request, raw bool) {
	path, err := sessionPath(name)
	if err != nil {
		fail(err.Error())
	}

	history, msgs, err := loadSession(path)
	if err != nil {
		fail(err.Error())
	}

	switch {
	case history == "" && req.System != "":
		// 新会话：把 system 作为第一行固定下来。
		if err := appendTurns(path, turn{Role: "system", Content: req.System}); err != nil {
			fail(err.Error())
		}
	case history != "" && req.System != "" && req.System != history:
		fmt.Fprintln(os.Stderr, "ask: 这个会话已经有 system 了，-system 被忽略（要改就改文件）")
		req.System = history
	default:
		req.System = history
	}
	req.Messages = append(msgs, req.Messages...)

	resp, err := llm.Call(context.Background(), llm.NewClient(), req)
	if err != nil {
		fail(err.Error())
	}
	if err := appendTurns(path,
		turn{Role: "user", Content: req.Messages[len(req.Messages)-1].Text},
		turn{Role: "assistant", Content: resp.Text}); err != nil {
		fail("回答拿到了，但写进会话失败：" + err.Error())
	}
	report(resp, raw)
}

func report(resp *llm.Response, raw bool) {
	fmt.Println(resp.Text)
	if raw {
		fmt.Fprintf(os.Stderr, "%s\n", resp.Raw)
	}
	fmt.Fprintf(os.Stderr, "— %s | 输入 %d（命中 %d）输出 %d\n",
		resp.Model, resp.Usage.Input, resp.Usage.CacheRead, resp.Usage.Output)
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "ask: "+msg)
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
//	没参数 / 只有一个 "-"        → 读 stdin
//	一个参数且是存在的文件        → 读那个文件
//	其余                        → 参数拼成一句话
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

// loadDotEnv 从当前目录往上找第一个 .env，把里面的变量塞进环境。
//
// 只做最基本的 KEY=VALUE：不展开变量、不处理 export 前缀。
// 已经在环境里的值不覆盖——临时覆盖只能从命令行来。
// 找不到文件就静默跳过：密钥也可以在环境里。
func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for {
		if b, err := os.ReadFile(filepath.Join(dir, ".env")); err == nil {
			projectRoot = dir
			applyDotEnv(string(b))
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func applyDotEnv(text string) {
	sc := bufio.NewScanner(strings.NewReader(text))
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
}

// parseMessages 把消息文件拆成 system + 对话。
func parseMessages(text string) (system string, msgs []llm.Message) {
	var sysParts []string
	var cur *llm.Message
	sawPrefix := false

	flush := func() {
		if cur == nil {
			return
		}
		body := strings.TrimSpace(cur.Text)
		if body == "" {
			cur = nil
			return
		}
		cur.Text = body
		if cur.Role == "system" {
			sysParts = append(sysParts, body)
		} else {
			msgs = append(msgs, *cur)
		}
		cur = nil
	}

	sc := bufio.NewScanner(strings.NewReader(text))
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		role, rest, ok := splitRole(line)
		if ok {
			sawPrefix = true
			flush()
			cur = &llm.Message{Role: role, Text: rest}
			continue
		}
		if cur == nil {
			continue
		}
		cur.Text += "\n" + line
	}
	flush()

	if !sawPrefix {
		whole := strings.TrimSpace(text)
		if whole != "" {
			msgs = []llm.Message{{Role: "user", Text: whole}}
		}
	}
	return strings.Join(sysParts, "\n"), msgs
}

func splitRole(line string) (role, rest string, ok bool) {
	for _, r := range []string{"system", "user", "assistant"} {
		if strings.HasPrefix(line, r+":") {
			return r, strings.TrimPrefix(line, r+":"), true
		}
	}
	return "", "", false
}
