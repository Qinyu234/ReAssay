package preset

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
)

type recordingExecutor struct{ called []Lowering }

func (r *recordingExecutor) Execute(_ context.Context, lowered Lowering) (Result, error) {
	r.called = append(r.called, lowered)
	return Result{Output: lowered.Operator}, nil
}

func TestPinnedSixToolsAndInvoke(t *testing.T) {
	want := []string{"Read", "Edit", "Write", "Grep", "Glob", "Command"}
	if got := Names(); !reflect.DeepEqual(got, want) {
		t.Fatalf("names=%v", got)
	}
	defs := ToolDefs()
	if len(defs) != len(want) {
		t.Fatalf("defs=%d", len(defs))
	}
	for i, name := range want {
		if defs[i].Type != "function" || defs[i].Function.Name != name || !json.Valid(defs[i].Function.Parameters) {
			t.Fatalf("bad def %d: %+v", i, defs[i])
		}
	}
	calls := []Call{
		{Name: "Read", Arguments: json.RawMessage(`{"path":"a.txt"}`)},
		{Name: "Edit", Arguments: json.RawMessage(`{"path":"a.txt","old_string":"a","new_string":"b"}`)},
		{Name: "Write", Arguments: json.RawMessage(`{"path":"a.txt","content":"a\n"}`)},
		{Name: "Grep", Arguments: json.RawMessage(`{"pattern":"a"}`)},
		{Name: "Glob", Arguments: json.RawMessage(`{"dir_path":"","pattern":"*.txt"}`)},
		{Name: "Command", Arguments: json.RawMessage(`{"command":"fs_ls ."}`)},
	}
	executor := &recordingExecutor{}
	for _, call := range calls {
		if _, err := Invoke(context.Background(), executor, call); err != nil {
			t.Fatalf("%s: %v", call.Name, err)
		}
	}
	if len(executor.called) != len(want) {
		t.Fatalf("called=%d", len(executor.called))
	}
	for i, name := range want {
		if executor.called[i].Name != name {
			t.Fatalf("called[%d]=%s", i, executor.called[i].Name)
		}
	}
	t.Logf("preset.Invoke called all %d tools: %v", len(executor.called), want)
}

func TestStrictSchemaAndNoFuzzyEdit(t *testing.T) {
	bad := []Call{
		{Name: "Read", Arguments: json.RawMessage(`{"path":"a","unknown":1}`)},
		{Name: "Read", Arguments: json.RawMessage(`{"path":"a","start_line":2,"end_line":1}`)},
		{Name: "Read", Arguments: json.RawMessage(`{"path":"a","start_line":1,"end_line":2001}`)},
		{Name: "Edit", Arguments: json.RawMessage(`{"path":"a","old_string":"","new_string":"b"}`)},
		{Name: "Edit", Arguments: json.RawMessage(`{"path":"a","old_string":"a","new_string":"b","fuzzy":true}`)},
		{Name: "Command", Arguments: json.RawMessage(`{"command":"fs_ls . | cat"}`)},
		{Name: "Command", Arguments: json.RawMessage(`{"command":"fs_tee x > y"}`)},
		{Name: "Command", Arguments: json.RawMessage(`{"command":"$(fs_ls .)"}`)},
		{Name: "Unknown", Arguments: json.RawMessage(`{}`)},
	}
	for _, call := range bad {
		if err := ValidateCall(call); err == nil {
			t.Fatalf("accepted %+v", call)
		}
	}
}

func TestStringReplaceAliasLowersToEdit(t *testing.T) {
	lowered, err := Lower(Call{Name: "StringReplace", Arguments: json.RawMessage(`{"path":"a","old_string":"a","new_string":"b"}`)})
	if err != nil || lowered.Name != ToolEdit || lowered.Operator != "fs_sed" {
		t.Fatalf("lowered=%+v err=%v", lowered, err)
	}
}
