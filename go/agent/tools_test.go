package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"reassay/llm"
)

// fakeToolbox 记录收到的调用与 call id，回一个可辨认的结果。
type fakeToolbox struct {
	calls   []string
	callIDs []string
}

func (f *fakeToolbox) Read(_ context.Context, path string, _, _ int) Result {
	f.calls = append(f.calls, "read:"+path)
	return Result{Output: "read " + path}
}

func (f *fakeToolbox) Write(_ context.Context, call, path, content string) Result {
	f.calls = append(f.calls, "write:"+path)
	f.callIDs = append(f.callIDs, call)
	return Result{Output: "wrote " + path + " " + content}
}

func (f *fakeToolbox) Edit(_ context.Context, call, path, old, new string) Result {
	f.calls = append(f.calls, "edit:"+path)
	f.callIDs = append(f.callIDs, call)
	return Result{Output: "edited " + path}
}

func (f *fakeToolbox) Todo(_ context.Context, items []TodoItem) Result {
	f.calls = append(f.calls, "todo")
	return Result{Output: "清单"}
}

// 模型写 completed 是习惯：认下来，存成规范值。
func TestTodoNormalizesStatusAliases(t *testing.T) {
	files := Files{}
	res := files.Todo(context.Background(), []TodoItem{
		{Content: "a", Status: "completed"},
		{Content: "b", Status: "in-progress"},
		{Content: "c", Status: "TODO"},
		{Content: "d", Status: "finished"},
	})
	if res.ExitCode != 0 {
		t.Fatalf("rejected aliases: %s", res.Output)
	}
	want := []string{"done", "in_progress", "pending", "done"}
	for index, status := range want {
		if res.Todo[index].Status != status {
			t.Errorf("item %d status = %q, want %q", index, res.Todo[index].Status, status)
		}
	}
	if res := files.Todo(context.Background(), []TodoItem{{Content: "x", Status: "完成"}}); res.ExitCode == 0 {
		t.Fatal("unknown status accepted")
	}
}

// 五个工具都注册了。
func TestToolsIncludesAllFive(t *testing.T) {
	got := map[string]bool{}
	for _, tool := range Tools() {
		got[tool.Name] = true
	}
	for _, name := range []string{"bash", "read", "write", "edit", "todo"} {
		if !got[name] {
			t.Errorf("缺少工具 %s：%v", name, got)
		}
	}
	if len(Tools()) != 5 {
		t.Fatalf("应当注册 5 个工具，得到 %d", len(Tools()))
	}
}

// schema 必须是合法的 JSON object。
func TestToolSchemasAreJSONObjects(t *testing.T) {
	for _, tool := range Tools() {
		var schema map[string]any
		if err := json.Unmarshal(tool.Parameters, &schema); err != nil {
			t.Errorf("%s 的 schema 不是合法 JSON：%v", tool.Name, err)
			continue
		}
		if schema["type"] != "object" {
			t.Errorf("%s 的 schema type = %v，应当是 object", tool.Name, schema["type"])
		}
	}
}

// 按名字分发：bash 走 Executor，另外四个走 Toolbox。
func TestRunOneDispatchesEveryTool(t *testing.T) {
	exec := &fakeExec{}
	toolbox := &fakeToolbox{}
	r := &Runner{Exec: exec, Tools: toolbox}

	run := func(name, args string) Result {
		return r.runOne(context.Background(), llm.ToolCall{Name: name, Arguments: args})
	}
	if res := run("bash", `{"command":"echo hi"}`); res.Output != "" && res.ExitCode != 0 {
		t.Fatalf("bash: %+v", res)
	}
	if len(exec.commands) != 1 || exec.commands[0] != "echo hi" {
		t.Fatalf("bash 没走 Executor：%v", exec.commands)
	}
	run("read", `{"path":"a.txt"}`)
	run("write", `{"path":"a.txt","content":"hi"}`)
	run("edit", `{"path":"a.txt","old":"a","new":"b"}`)
	run("todo", `{"items":[{"content":"x","status":"pending"}]}`)

	want := []string{
		"read:a.txt",
		"write:a.txt",
		"edit:a.txt",
		"todo",
	}
	if strings.Join(toolbox.calls, ",") != strings.Join(want, ",") {
		t.Fatalf("分发错了：%v", toolbox.calls)
	}
}

// 模型给的 tool call id 必须原样到达 Executor 和 Toolbox。
func TestRunOnePassesToolCallID(t *testing.T) {
	exec := &fakeExec{}
	toolbox := &fakeToolbox{}
	r := &Runner{Exec: exec, Tools: toolbox}

	r.runOne(context.Background(), llm.ToolCall{ID: "call_bash", Name: "bash", Arguments: `{"command":"echo hi"}`})
	r.runOne(context.Background(), llm.ToolCall{ID: "call_write", Name: "write", Arguments: `{"path":"a.txt","content":"hi"}`})
	r.runOne(context.Background(), llm.ToolCall{ID: "call_edit", Name: "edit", Arguments: `{"path":"a.txt","old":"a","new":"b"}`})

	if len(exec.calls) != 1 || exec.calls[0] != "call_bash" {
		t.Fatalf("Executor 收到的 call = %v, want [call_bash]", exec.calls)
	}
	want := []string{"call_write", "call_edit"}
	if strings.Join(toolbox.callIDs, ",") != strings.Join(want, ",") {
		t.Fatalf("Toolbox 收到的 call = %v, want %v", toolbox.callIDs, want)
	}
}

// 参数坏了不当崩溃，也不真的执行。
func TestRunOneBadArgumentsDoNotPanic(t *testing.T) {
	exec := &fakeExec{}
	toolbox := &fakeToolbox{}
	r := &Runner{Exec: exec, Tools: toolbox}
	for _, name := range []string{"bash", "read", "write", "edit", "todo"} {
		res := r.runOne(context.Background(), llm.ToolCall{Name: name, Arguments: `{`})
		if !strings.Contains(res.Output, "参数读不出来") {
			t.Errorf("%s 的坏参数没有交回给模型：%q", name, res.Output)
		}
	}
	if len(exec.commands) != 0 || len(toolbox.calls) != 0 {
		t.Fatalf("坏参数却执行了：%v %v", exec.commands, toolbox.calls)
	}
}

// 不认识的工具照旧报错。
func TestRunOneUnknownTool(t *testing.T) {
	r := &Runner{Exec: &fakeExec{}, Tools: &fakeToolbox{}}
	res := r.runOne(context.Background(), llm.ToolCall{Name: "wat", Arguments: `{}`})
	if !strings.Contains(res.Output, "没有这个工具：wat") {
		t.Fatalf("output = %q", res.Output)
	}
}

// 没有 Toolbox 时，四个工具都报「没有这个工具」。
func TestRunOneWithoutToolbox(t *testing.T) {
	r := &Runner{Exec: &fakeExec{}}
	for _, name := range []string{"read", "write", "edit", "todo"} {
		res := r.runOne(context.Background(), llm.ToolCall{Name: name, Arguments: `{}`})
		if !strings.Contains(res.Output, "没有这个工具："+name) {
			t.Errorf("%s: %q", name, res.Output)
		}
	}
}
