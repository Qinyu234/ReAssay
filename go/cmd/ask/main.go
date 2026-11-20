// Command ask 把一份消息文件发给模型，把回答打到标准输出。
//
//	ask -model gpt-5.2 msg.txt                      # 默认 openai
//	ask -provider anthropic -model claude-x msg.txt
//	ask -provider http://127.0.0.1:8000/v1 -model local msg.txt
//
// 消息文件：每段以 system: / user: / assistant: 开头，续行接在后面。
// 没有这些前缀时，整个文件当成一条 user 消息。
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

func main() {
	provider := flag.String("provider", "openai", "厂商名，或 http(s) 地址（按 OpenAI 形状发）")
	model := flag.String("model", "", "模型名，原样传给厂商")
	system := flag.String("system", "", "system 提示；给了就覆盖文件里的 system")
	maxTokens := flag.Int("max", 0, "最大输出 token，0 = 交给厂商默认")
	temperature := flag.Float64("temp", -1, "采样温度，负数 = 不传")
	raw := flag.Bool("raw", false, "把厂商原始回应打到 stderr")
	flag.Parse()

	// .env 从当前目录往上找第一个；已经在环境变量里的值优先，
	// 所以临时 $env:X=... 能盖住文件里的。
	loadDotEnv()

	if *model == "" {
		fail("必须给 -model")
	}
	if flag.NArg() != 1 {
		fail("需要恰好一个消息文件（- 表示标准输入）")
	}

	text, err := readAll(flag.Arg(0))
	if err != nil {
		fail(err.Error())
	}
	sys, msgs := parseMessages(text)
	if *system != "" {
		sys = *system
	}

	req := llm.Request{
		Provider:  *provider,
		Model:     *model,
		System:    sys,
		Messages:  msgs,
		MaxTokens: *maxTokens,
	}
	if *temperature >= 0 {
		req.Temperature = temperature
	}

	resp, err := llm.Call(context.Background(), llm.NewClient(), req)
	if err != nil {
		fail(err.Error())
	}
	fmt.Println(resp.Text)
	if *raw {
		fmt.Fprintf(os.Stderr, "%s\n", resp.Raw)
	}
	fmt.Fprintf(os.Stderr, "— %s | 输入 %d（命中 %d）输出 %d\n",
		resp.Model, resp.Usage.Input, resp.Usage.CacheRead, resp.Usage.Output)
}

func fail(msg string) {
	fmt.Fprintln(os.Stderr, "ask: "+msg)
	os.Exit(1)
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
		path := filepath.Join(dir, ".env")
		if b, err := os.ReadFile(path); err == nil {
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

func readAll(path string) (string, error) {
	if path == "-" {
		b, err := io.ReadAll(os.Stdin)
		return string(b), err
	}
	b, err := os.ReadFile(path)
	return string(b), err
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
		text := strings.TrimSpace(cur.Text)
		if text == "" {
			cur = nil
			return
		}
		cur.Text = text
		if cur.Role == "system" {
			sysParts = append(sysParts, text)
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
