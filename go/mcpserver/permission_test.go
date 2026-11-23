package mcpserver_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/auth"
	"reassay/executor"
	"reassay/modelserver"
	"reassay/perm"
	"reassay/store"
)

func readOnlyCapability(t *testing.T) perm.Capability {
	t.Helper()
	capability, err := perm.Grant(perm.Options{
		Kinds: []perm.Kind{perm.KindRead},
		Options: auth.Options{
			Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1,
		},
	})
	if err != nil {
		t.Fatalf("造只读能力：%v", err)
	}
	return capability
}

func pathScopedCapability(t *testing.T) perm.Capability {
	t.Helper()
	capability, err := perm.Grant(perm.Options{
		Scope: perm.Scope{PathPrefix: "src"},
		Kinds: []perm.Kind{perm.KindWrite, perm.KindExecute},
		Options: auth.Options{
			Write: []string{"src/**"}, MaxBytes: -1, MaxAtoms: -1,
		},
	})
	if err != nil {
		t.Fatalf("造路径范围能力：%v", err)
	}
	return capability
}

func TestSendDeniesPathScopedBashWrite(t *testing.T) {
	capability := pathScopedCapability(t)
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-scoped", Name: "bash", Arguments: `{"command":"echo hacked > a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "不写了。"},
	)
	f := newFixtureWith(t, withModel(fake), func(cfg *executor.Config) {
		cfg.Capability = &capability
	})

	response, raw := f.send(t, f.session.ID(), sendBody("写 a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 1 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if !execution.Denied || execution.Exit != -1 || execution.FsSeq != 0 {
		t.Fatalf("路径范围内的 bash 写没被拒：%+v", execution)
	}
	if execution.Operation == nil || !strings.Contains(execution.Operation.Reason, "作用域") {
		t.Fatalf("拒绝理由没说明写路径作用域：%+v", execution.Operation)
	}
	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	if string(content) != "one\n" {
		t.Fatalf("a.txt 被改了：%q", content)
	}
	if records := f.records(t); len(records) != 0 {
		t.Fatalf("链上有 %d 条记录，期望 0 条", len(records))
	}
	if len(fake.requests()) != 2 {
		t.Fatalf("模型被调了 %d 次，期望 2 次", len(fake.requests()))
	}
}

func TestSendDeniesPermissionDeniedWrite(t *testing.T) {
	capability := readOnlyCapability(t)
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"hacked\n"}`,
		}}},
		modelserver.ChatResponse{Text: "好吧。"},
	)
	f := newFixtureWith(t, withModel(fake), func(cfg *executor.Config) {
		cfg.Capability = &capability
	})

	response, raw := f.send(t, f.session.ID(), sendBody("改 a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Capability != capability.Digest() {
		t.Fatalf("capability 摘要 = %q，期望 %q", reply.Capability, capability.Digest())
	}
	if len(reply.Executions) != 1 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if !execution.Denied || execution.Exit != -1 {
		t.Fatalf("写没有被拒：%+v", execution)
	}
	if execution.Operation == nil || !execution.Operation.Denied {
		t.Fatalf("execution 没带被拒的 operation：%+v", execution.Operation)
	}
	if !strings.Contains(execution.Output, "权限拒绝") {
		t.Fatalf("拒绝理由 = %q", execution.Output)
	}

	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	if string(content) != "one\n" {
		t.Fatalf("a.txt 被改了：%q", content)
	}
	if records := f.records(t); len(records) != 0 {
		t.Fatalf("链上有 %d 条记录，期望 0 条", len(records))
	}

	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("重载会话：%v", err)
	}
	var tool *store.Event
	for index := range session.Events {
		if session.Events[index].ToolCallID == "call-write" && session.Events[index].Role == "tool" {
			tool = &session.Events[index]
			break
		}
	}
	if tool == nil {
		t.Fatalf("会话里没有 call-write 的 tool 事件")
	}
	if tool.Operation == nil || !tool.Operation.Denied {
		t.Fatalf("tool 事件的 operation 没标被拒：%+v", tool.Operation)
	}
	if len(fake.requests()) != 2 {
		t.Fatalf("模型被调了 %d 次，期望继续一轮后 2 次", len(fake.requests()))
	}
}

func TestSendDeniesIrreversibleBash(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-ext", Name: "bash", Arguments: `{"command":"git push"}`,
		}}},
		modelserver.ChatResponse{Text: "不跑了。"},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("跑个外部命令", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 1 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if !execution.Denied || execution.Exit != -1 || execution.FsSeq != 0 {
		t.Fatalf("外部命令没被拒：%+v", execution)
	}
	if execution.Operation == nil || execution.Operation.Reversibility != "irreversible" {
		t.Fatalf("operation = %+v", execution.Operation)
	}
	if !strings.Contains(execution.Operation.Reason, "检查点") {
		t.Fatalf("拒绝理由没说明检查点：%q", execution.Operation.Reason)
	}
	if records := f.records(t); len(records) != 0 {
		t.Fatalf("链上有 %d 条记录，期望 0 条", len(records))
	}
	if len(fake.requests()) != 2 {
		t.Fatalf("模型被调了 %d 次，期望 2 次", len(fake.requests()))
	}
}
