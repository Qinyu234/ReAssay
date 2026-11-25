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
		t.Fatalf("create read-only capability: %v", err)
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
		t.Fatalf("create path-scoped capability: %v", err)
	}
	return capability
}

func TestSendDeniesPathScopedBashWrite(t *testing.T) {
	capability := pathScopedCapability(t)
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-scoped", Name: "bash", Arguments: `{"command":"echo hacked > a.txt"}`,
		}}},
		modelserver.ChatResponse{Text: "not writing."},
	)
	f := newFixtureWith(t, withModel(fake), func(cfg *executor.Config) {
		cfg.Capability = &capability
	})

	response, raw := f.send(t, f.session.ID(), sendBody("write a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 1 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if !execution.Denied || execution.Exit != -1 || execution.FsSeq != 0 {
		t.Fatalf("a bash write inside the path scope was not denied: %+v", execution)
	}
	if execution.Operation == nil || !strings.Contains(execution.Operation.Reason, "within scope") {
		t.Fatalf("the denial reason does not mention the write path scope: %+v", execution.Operation)
	}
	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "one\n" {
		t.Fatalf("a.txt was modified: %q", content)
	}
	if records := f.records(t); len(records) != 0 {
		t.Fatalf("chain has %d records, want 0", len(records))
	}
	if len(fake.requests()) != 2 {
		t.Fatalf("model was called %d times, want 2", len(fake.requests()))
	}
}

func TestSendDeniesPermissionDeniedWrite(t *testing.T) {
	capability := readOnlyCapability(t)
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"hacked\n"}`,
		}}},
		modelserver.ChatResponse{Text: "fine."},
	)
	f := newFixtureWith(t, withModel(fake), func(cfg *executor.Config) {
		cfg.Capability = &capability
	})

	response, raw := f.send(t, f.session.ID(), sendBody("change a.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Capability != capability.Digest() {
		t.Fatalf("capability digest = %q, want %q", reply.Capability, capability.Digest())
	}
	if len(reply.Executions) != 1 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if !execution.Denied || execution.Exit != -1 {
		t.Fatalf("the write was not denied: %+v", execution)
	}
	if execution.Operation == nil || !execution.Operation.Denied {
		t.Fatalf("the execution did not carry the denied operation: %+v", execution.Operation)
	}
	if !strings.Contains(execution.Output, "permission denied") {
		t.Fatalf("denial reason = %q", execution.Output)
	}

	content, err := os.ReadFile(filepath.Join(f.root, "a.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "one\n" {
		t.Fatalf("a.txt was modified: %q", content)
	}
	if records := f.records(t); len(records) != 0 {
		t.Fatalf("chain has %d records, want 0", len(records))
	}

	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("reload session: %v", err)
	}
	var tool *store.Event
	for index := range session.Events {
		if session.Events[index].ToolCallID == "call-write" && session.Events[index].Role == "tool" {
			tool = &session.Events[index]
			break
		}
	}
	if tool == nil {
		t.Fatalf("the session has no tool event for call-write")
	}
	if tool.Operation == nil || !tool.Operation.Denied {
		t.Fatalf("the tool event operation was not marked denied: %+v", tool.Operation)
	}
	if len(fake.requests()) != 2 {
		t.Fatalf("model was called %d times, want 2 after one continue round", len(fake.requests()))
	}
}

func TestSendDeniesIrreversibleBash(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-ext", Name: "bash", Arguments: `{"command":"git push"}`,
		}}},
		modelserver.ChatResponse{Text: "not running."},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("run an external command", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 1 {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if !execution.Denied || execution.Exit != -1 || execution.FsSeq != 0 {
		t.Fatalf("the external command was not denied: %+v", execution)
	}
	if execution.Operation == nil || execution.Operation.Reversibility != "irreversible" {
		t.Fatalf("operation = %+v", execution.Operation)
	}
	if !strings.Contains(execution.Operation.Reason, "checkpoint") {
		t.Fatalf("the denial reason does not mention a checkpoint: %q", execution.Operation.Reason)
	}
	if records := f.records(t); len(records) != 0 {
		t.Fatalf("chain has %d records, want 0", len(records))
	}
	if len(fake.requests()) != 2 {
		t.Fatalf("model was called %d times, want 2", len(fake.requests()))
	}
}
