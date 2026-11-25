package mcpserver_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

func TestSendScheduledToolCallsPreserveOrder(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{
			{ID: "call-read-1", Name: "read", Arguments: `{"path":"a.txt"}`},
			{ID: "call-todo", Name: "todo", Arguments: `{"items":[{"content":"finish","status":"pending"}]}`},
			{ID: "call-read-2", Name: "read", Arguments: `{"path":"a.txt"}`},
		}},
		modelserver.ChatResponse{Text: "done."},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("schedule several calls", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 3 {
		t.Fatalf("executions = %+v, want 3", reply.Executions)
	}
	wantCalls := []string{"call-read-1", "call-todo", "call-read-2"}
	wantTools := []string{"read", "todo", "read"}
	for index := range wantCalls {
		if reply.Executions[index].Call != wantCalls[index] || reply.Executions[index].Tool != wantTools[index] {
			t.Fatalf("execution %d = %+v, want call %s tool %s", index, reply.Executions[index], wantCalls[index], wantTools[index])
		}
	}

	var toolCalls []string
	for _, event := range f.files(t).Events {
		if event.Type == "message" && event.Role == "tool" {
			toolCalls = append(toolCalls, event.ToolCallID)
		}
	}
	if len(toolCalls) != 3 {
		t.Fatalf("session tool events = %v, want 3", toolCalls)
	}
	for index := range wantCalls {
		if toolCalls[index] != wantCalls[index] {
			t.Fatalf("session tool event %d = %q, want %q (%v)", index, toolCalls[index], wantCalls[index], toolCalls)
		}
	}

	requests := fake.requests()
	if len(requests) != 2 {
		t.Fatalf("model was called %d times, want 2", len(requests))
	}
	var fedBack []string
	for _, message := range requests[1].Messages {
		if message.Role == "tool" {
			fedBack = append(fedBack, message.ToolCallID)
		}
	}
	if len(fedBack) != 3 {
		t.Fatalf("tool results fed back = %v, want 3", fedBack)
	}
	for index := range wantCalls {
		if fedBack[index] != wantCalls[index] {
			t.Fatalf("tool result %d = %q, want %q (%v)", index, fedBack[index], wantCalls[index], fedBack)
		}
	}
}

func TestSendScheduledWriteThenReadSeesWrite(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{
			{ID: "call-write", Name: "write", Arguments: `{"path":"w.txt","content":"hello\n"}`},
			{ID: "call-read", Name: "read", Arguments: `{"path":"w.txt"}`},
		}},
		modelserver.ChatResponse{Text: "done."},
	)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.send(t, f.session.ID(), sendBody("write then read w.txt", 0))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("status code %d: %s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 2 {
		t.Fatalf("executions = %+v, want 2", reply.Executions)
	}
	if reply.Executions[0].Call != "call-write" || reply.Executions[0].Tool != "write" || reply.Executions[0].Exit != 0 {
		t.Fatalf("write execution = %+v", reply.Executions[0])
	}
	if reply.Executions[1].Call != "call-read" || reply.Executions[1].Tool != "read" || reply.Executions[1].Exit != 0 {
		t.Fatalf("read execution = %+v", reply.Executions[1])
	}
	if !strings.Contains(reply.Executions[1].Output, "hello") {
		t.Fatalf("read output does not contain the write: %q", reply.Executions[1].Output)
	}

	content, err := os.ReadFile(filepath.Join(f.root, "w.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "hello\n" {
		t.Fatalf("w.txt = %q, want hello\\n", content)
	}

	var receipt *store.ReadRef
	for _, event := range f.files(t).Events {
		if event.Type == "read" && event.Read != nil {
			receipt = event.Read
		}
	}
	if receipt == nil {
		t.Fatal("the session has no read receipt for w.txt")
	}
	if receipt.Path != "w.txt" || receipt.Call != "call-read" {
		t.Fatalf("read receipt = %+v, want w.txt from call-read", receipt)
	}
	if receipt.Digest != world.DigestOf([]byte("hello\n")) {
		t.Fatalf("read receipt digest = %q, want the digest of the written bytes", receipt.Digest)
	}
}
