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
	"reassay/store"
)

func main() {
	providerFlag := flag.String("provider", "", "厂商名，或 http(s) 地址（按 OpenAI 形状发）；默认 openai")
	modelFlag := flag.String("model", "", "模型名，原样传给厂商；也可在 .env 里设 LLM_MODEL")
	system := flag.String("system", "", "system 提示，只作用于这一次调用，不写进日志")
	maxTokens := flag.Int("max", 0, "最大输出 token，0 = 交给厂商默认")
	temperature := flag.Float64("temp", -1, "采样温度，负数 = 不传")
	stream := flag.Bool("stream", true, "流式接收（只有 openai 形状支持；关掉就等整段）")
	raw := flag.Bool("raw", false, "把厂商原始回应打到 stderr（仅非流式）")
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

	session, history := store.Current(events, provider, model)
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
		req.Messages = append(req.Messages, llm.Message{Role: ev.Role, Text: ev.Content})
	}
	req.Messages = append(req.Messages, llm.Message{Role: "user", Text: text})

	client := llm.NewClient()
	start := time.Now()

	var resp *llm.Response
	if *stream {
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

	now := time.Now()
	if err := store.Append(path,
		store.Event{Session: session, Provider: provider, Model: model, Role: "user", Content: text, At: now},
		store.Event{Session: session, Provider: provider, Model: model, Role: "assistant", Content: resp.Text, At: now,
			Ms:         int(elapsed.Milliseconds()),
			TTFTMs:     int(resp.TTFT.Milliseconds()),
			Input:      resp.Usage.Input,
			Cached:     resp.Usage.CacheRead,
			CacheWrite: resp.Usage.CacheWrite,
			Output:     resp.Usage.Output,
		}); err != nil {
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
