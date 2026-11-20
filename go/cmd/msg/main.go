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

	"reassay/llm"
)

// projectRoot 是 .env 所在目录；日志也放这儿。
var projectRoot string

func main() {
	providerFlag := flag.String("provider", "", "厂商名，或 http(s) 地址（按 OpenAI 形状发）；默认 openai")
	modelFlag := flag.String("model", "", "模型名，原样传给厂商；也可在 .env 里设 LLM_MODEL")
	system := flag.String("system", "", "system 提示，只作用于这一次调用，不写进日志")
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
	text = strings.TrimSpace(text)
	if text == "" {
		fail("没有消息内容")
	}

	path, err := eventsPath()
	if err != nil {
		fail(err.Error())
	}
	events, err := loadEvents(path)
	if err != nil {
		fail(err.Error())
	}

	session, history := currentSession(events, provider, model)
	req := llm.Request{
		Provider:  provider,
		Model:     model,
		System:    *system,
		Messages:  append(history, llm.Message{Role: "user", Text: text}),
		MaxTokens: *maxTokens,
	}
	if *temperature >= 0 {
		req.Temperature = temperature
	}

	start := time.Now()
	resp, err := llm.Call(context.Background(), llm.NewClient(), req)
	elapsed := time.Since(start)
	if err != nil {
		fail(err.Error())
	}

	now := time.Now()
	if err := appendEvents(path,
		Event{Session: session, Provider: provider, Model: model, Role: "user", Content: text, At: now},
		Event{Session: session, Provider: provider, Model: model, Role: "assistant", Content: resp.Text, At: now},
	); err != nil {
		fail("回答拿到了，但写日志失败：" + err.Error())
	}

	fmt.Println(resp.Text)
	if *raw {
		fmt.Fprintf(os.Stderr, "%s\n", resp.Raw)
	}
	fmt.Fprintf(os.Stderr, "— %s [%s] | 输入 %d（命中 %d）输出 %d | %.2fs | %.0f tok/s\n",
		resp.Model, session,
		resp.Usage.Input, resp.Usage.CacheRead, resp.Usage.Output,
		elapsed.Seconds(), tokPerSec(resp.Usage.Output, elapsed))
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

// loadDotEnv 从当前目录往上找第一个 .env，把里面的变量塞进环境。
//
// 只做最基本的 KEY=VALUE：不展开变量、不处理 export 前缀。
// 已经在环境里的值不覆盖——临时覆盖只能从命令行来。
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
