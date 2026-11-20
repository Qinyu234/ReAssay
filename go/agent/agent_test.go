package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"reassay/llm"
)

// fakeExec 记录收到的命令，回固定结果。
type fakeExec struct {
	commands []string
	result   Result
}

func (f *fakeExec) Run(_ context.Context, command string) Result {
	f.commands = append(f.commands, command)
	return f.result
}

// script 起一个按顺序回放的假厂商：第 n 次请求回 rounds[n]。
func script(t *testing.T, rounds [][]string) (*httptest.Server, *[]map[string]any) {
	t.Helper()
	var bodies []map[string]any
	i := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		bodies = append(bodies, m)

		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		frames := []string{"data: [DONE]\n\n"}
		if i < len(rounds) {
			frames = rounds[i]
		}
		i++
		for _, f := range frames {
			fmt.Fprint(w, f)
			if fl != nil {
				fl.Flush()
			}
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &bodies
}

func toolCallRound(id, args1, args2 string) []string {
	return []string{
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"` + id + `","type":"function","function":{"name":"bash","arguments":` + quote(args1) + `}}]}}]}` + "\n\n",
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":` + quote(args2) + `}}]}}]}` + "\n\n",
		"data: [DONE]\n\n",
	}
}

func textRound(text string) []string {
	return []string{
		`data: {"choices":[{"delta":{"content":` + quote(text) + `}}]}` + "\n\n",
		"data: [DONE]\n\n",
	}
}

func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func newRunner(srvURL string, exec Executor) *Runner {
	return &Runner{
		Client: &llm.Client{HTTP: http.DefaultClient, Key: func(string) (string, error) { return "k", nil }},
		Exec:   exec,
	}
}

// 一轮工具调用之后拿到文本：消息必须成对（assistant 带调用、tool 带结果）。
func TestRunExecutesToolAndContinues(t *testing.T) {
	srv, bodies := script(t, [][]string{
		toolCallRound("call_1", `{"comm`, `and":"echo hi"}`),
		textRound("做完了"),
	})
	exec := &fakeExec{result: Result{Output: "hi\n", ExitCode: 0}}
	r := newRunner(srv.URL, exec)

	resp, err := r.Run(context.Background(), llm.Request{
		Provider: srv.URL, Model: "m",
		Messages: []llm.Message{{Role: "user", Text: "看看当前目录"}},
		Tools:    []llm.Tool{BashTool()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "做完了" {
		t.Fatalf("最终文本 = %q", resp.Text)
	}
	if len(exec.commands) != 1 || exec.commands[0] != "echo hi" {
		t.Fatalf("命令拼错了：%v", exec.commands)
	}

	// 第二次请求里必须能看到「我说要调什么」和「结果是什么」。
	if len(*bodies) != 2 {
		t.Fatalf("应当请求两次，得到 %d", len(*bodies))
	}
	msgs := (*bodies)[1]["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("第二轮应当有 3 条消息，得到 %d：%v", len(msgs), msgs)
	}
	asst, _ := msgs[1].(map[string]any)
	if asst["role"] != "assistant" {
		t.Fatalf("第 2 条应当是 assistant：%v", asst)
	}
	if _, ok := asst["tool_calls"]; !ok {
		t.Fatal("assistant 消息没带 tool_calls")
	}
	tool, _ := msgs[2].(map[string]any)
	if tool["role"] != "tool" || tool["tool_call_id"] != "call_1" {
		t.Fatalf("第 3 条应当是这次调用的结果：%v", tool)
	}
	if !strings.Contains(tool["content"].(string), "hi") {
		t.Fatalf("结果里应当有输出：%v", tool["content"])
	}
}

// 参数坏了不能崩，要把错误交回给模型。
func TestRunReportsBadArguments(t *testing.T) {
	srv, bodies := script(t, [][]string{
		toolCallRound("c1", `{"comm`, `and":`), // 半个 JSON
		textRound("我改一下"),
	})
	exec := &fakeExec{}
	r := newRunner(srv.URL, exec)

	if _, err := r.Run(context.Background(), llm.Request{
		Provider: srv.URL, Model: "m",
		Messages: []llm.Message{{Role: "user", Text: "x"}},
		Tools:    []llm.Tool{BashTool()},
	}); err != nil {
		t.Fatal(err)
	}
	if len(exec.commands) != 0 {
		t.Fatal("参数坏了不该真的执行")
	}
	msgs := (*bodies)[1]["messages"].([]any)
	tool, _ := msgs[2].(map[string]any)
	if !strings.Contains(tool["content"].(string), "参数读不出来") {
		t.Fatalf("错误没交回给模型：%v", tool["content"])
	}
}

// 一直要工具就停下，别死循环。
func TestRunStopsAfterMaxSteps(t *testing.T) {
	rounds := make([][]string, 10)
	for i := range rounds {
		rounds[i] = toolCallRound("c", `{"command":`, `"echo x"}`)
	}
	srv, _ := script(t, rounds)
	r := newRunner(srv.URL, &fakeExec{})
	r.MaxSteps = 3

	_, err := r.Run(context.Background(), llm.Request{
		Provider: srv.URL, Model: "m",
		Messages: []llm.Message{{Role: "user", Text: "x"}},
		Tools:    []llm.Tool{BashTool()},
	})
	if err == nil || !strings.Contains(err.Error(), "3 步") {
		t.Fatalf("应当因为步数停下，得到 %v", err)
	}
}

// 没有执行器就不该装成能跑。
func TestRunNeedsExecutor(t *testing.T) {
	r := &Runner{Client: &llm.Client{}}
	if _, err := r.Run(context.Background(), llm.Request{}); err == nil {
		t.Fatal("没有执行器却跑起来了")
	}
}

// 退出码非零要告诉模型。
func TestFormatForModelShowsExitCode(t *testing.T) {
	got := formatForModel(Result{Output: "boom", ExitCode: 2})
	if !strings.Contains(got, "boom") || !strings.Contains(got, "退出码 2") {
		t.Fatalf("格式不对：%q", got)
	}
}

// —— 截断 ——

// 行数超了就截断，并且完整内容能找回来。
func TestTruncateManyLines(t *testing.T) {
	long := strings.Repeat("x\n", maxLines+100)
	res := truncate(long)
	if !res.Truncated || res.FullPath == "" {
		t.Fatalf("应当截断并保存全文：%+v", res.Truncated)
	}
	if n := strings.Count(res.Output, "\n"); n > maxLines+1 {
		t.Fatalf("留下 %d 行，超过上限", n)
	}
	b, err := os.ReadFile(res.FullPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != len(long) {
		t.Fatalf("全文没存全：%d / %d", len(b), len(long))
	}
	t.Cleanup(func() { os.Remove(res.FullPath) })
}

// 字节超了也要截，哪怕行数不多。
func TestTruncateManyBytes(t *testing.T) {
	long := strings.Repeat("a", maxBytes*2)
	res := truncate(long)
	if !res.Truncated {
		t.Fatal("应当按字节截断")
	}
	if len(res.Output) > maxBytes {
		t.Fatalf("留下 %d 字节，超过上限", len(res.Output))
	}
	t.Cleanup(func() { os.Remove(res.FullPath) })
}

// 没超就原样返回，不要多此一举。
func TestTruncateKeepsShortOutput(t *testing.T) {
	res := truncate("短的")
	if res.Truncated || res.Output != "短的" || res.FullPath != "" {
		t.Fatalf("不该动：%+v", res)
	}
}
