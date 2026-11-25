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

type fakeExec struct {
	commands []string
	calls    []string
	result   Result
}

func (f *fakeExec) Run(_ context.Context, command, call string) Result {
	f.commands = append(f.commands, command)
	f.calls = append(f.calls, call)
	return f.result
}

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

func TestRunExecutesToolAndContinues(t *testing.T) {
	srv, bodies := script(t, [][]string{
		toolCallRound("call_1", `{"comm`, `and":"echo hi"}`),
		textRound("done"),
	})
	exec := &fakeExec{result: Result{Output: "hi\n", ExitCode: 0}}
	r := newRunner(srv.URL, exec)

	resp, err := r.Run(context.Background(), llm.Request{
		Provider: srv.URL, Model: "m",
		Messages: []llm.Message{{Role: "user", Text: "look at the current directory"}},
		Tools:    []llm.Tool{BashTool()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "done" {
		t.Fatalf("final text = %q", resp.Text)
	}
	if len(exec.commands) != 1 || exec.commands[0] != "echo hi" {
		t.Fatalf("command was assembled incorrectly: %v", exec.commands)
	}

	if len(*bodies) != 2 {
		t.Fatalf("expected two requests, got %d", len(*bodies))
	}
	msgs := (*bodies)[1]["messages"].([]any)
	if len(msgs) != 3 {
		t.Fatalf("second round should have 3 messages, got %d: %v", len(msgs), msgs)
	}
	asst, _ := msgs[1].(map[string]any)
	if asst["role"] != "assistant" {
		t.Fatalf("message 2 should be assistant: %v", asst)
	}
	if _, ok := asst["tool_calls"]; !ok {
		t.Fatal("assistant message is missing tool_calls")
	}
	tool, _ := msgs[2].(map[string]any)
	if tool["role"] != "tool" || tool["tool_call_id"] != "call_1" {
		t.Fatalf("message 3 should be this call's result: %v", tool)
	}
	if !strings.Contains(tool["content"].(string), "hi") {
		t.Fatalf("result should contain output: %v", tool["content"])
	}
}

func TestRunReportsBadArguments(t *testing.T) {
	srv, bodies := script(t, [][]string{
		toolCallRound("c1", `{"comm`, `and":`),
		textRound("let me fix that"),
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
		t.Fatal("malformed arguments must not trigger execution")
	}
	msgs := (*bodies)[1]["messages"].([]any)
	tool, _ := msgs[2].(map[string]any)
	if !strings.Contains(tool["content"].(string), "cannot parse arguments") {
		t.Fatalf("error was not returned to the model: %v", tool["content"])
	}
}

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
	if err == nil || !strings.Contains(err.Error(), "3 tool-call steps") {
		t.Fatalf("should stop because of the step limit, got %v", err)
	}
}

func TestRunNeedsExecutor(t *testing.T) {
	r := &Runner{Client: &llm.Client{}}
	if _, err := r.Run(context.Background(), llm.Request{}); err == nil {
		t.Fatal("run proceeded without an executor")
	}
}

func TestFormatForModelShowsExitCode(t *testing.T) {
	got := formatForModel(Result{Output: "boom", ExitCode: 2})
	if !strings.Contains(got, "boom") || !strings.Contains(got, "exit code 2") {
		t.Fatalf("unexpected format: %q", got)
	}
}

func TestFormatForModelTruncationHidesHostPath(t *testing.T) {
	long := strings.Repeat("one line of output\n", maxLines+10)
	res := truncate(long)
	if !res.Truncated || res.FullPath == "" {
		t.Fatalf("should truncate and preserve full text: %+v", res)
	}
	t.Cleanup(func() { os.Remove(res.FullPath) })

	got := formatForModel(res)
	if strings.Contains(got, res.FullPath) {
		t.Fatalf("note contains FullPath: %q", got)
	}
	for _, part := range strings.FieldsFunc(os.TempDir(), func(r rune) bool {
		return r == '\\' || r == '/'
	}) {
		if len(part) < 4 {
			continue
		}
		if strings.Contains(got, part) {
			t.Fatalf("note leaked host temp directory fragment %q: %q", part, got)
		}
	}
	for _, want := range []string{"truncated", "2000", "50KB", "head", "tail", "sed"} {
		if !strings.Contains(got, want) {
			t.Fatalf("note is missing %q: %q", want, got)
		}
	}
}

func TestFormatForModelTruncatedWithoutFile(t *testing.T) {
	got := formatForModel(Result{Output: "trailing data", Truncated: true})
	if !strings.Contains(got, "truncated") || !strings.Contains(got, "tail") {
		t.Fatalf("without a path it should still explain truncation and next steps: %q", got)
	}
	if strings.Contains(got, "out-") || strings.Contains(got, ".log") {
		t.Fatalf("note must not contain a spill file name: %q", got)
	}
}

func TestFormatForModelNoNoteWhenNotTruncated(t *testing.T) {
	got := formatForModel(Result{Output: "short output"})
	if got != "short output" {
		t.Fatalf("should not add a note: %q", got)
	}
}

func TestTruncateManyLines(t *testing.T) {
	long := strings.Repeat("x\n", maxLines+100)
	res := truncate(long)
	if !res.Truncated || res.FullPath == "" {
		t.Fatalf("should truncate and save full text: %+v", res.Truncated)
	}
	if n := strings.Count(res.Output, "\n"); n > maxLines+1 {
		t.Fatalf("kept %d lines, over the limit", n)
	}
	b, err := os.ReadFile(res.FullPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != len(long) {
		t.Fatalf("full text was not saved completely: %d / %d", len(b), len(long))
	}
	t.Cleanup(func() { os.Remove(res.FullPath) })
}

func TestTruncateManyBytes(t *testing.T) {
	long := strings.Repeat("a", maxBytes*2)
	res := truncate(long)
	if !res.Truncated {
		t.Fatal("should truncate by bytes")
	}
	if len(res.Output) > maxBytes {
		t.Fatalf("kept %d bytes, over the limit", len(res.Output))
	}
	t.Cleanup(func() { os.Remove(res.FullPath) })
}

func TestTruncateKeepsShortOutput(t *testing.T) {
	res := truncate("short")
	if res.Truncated || res.Output != "short" || res.FullPath != "" {
		t.Fatalf("should not be modified: %+v", res)
	}
}
