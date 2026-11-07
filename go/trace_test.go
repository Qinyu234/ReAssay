package main

import (
	"testing"
)

// A record says where it sits in a causal tree: every call belongs to a trace,
// and a call made on behalf of another names it as its parent. The shape is
// recorded now, before anything nests, so a trace never has to be retro-fitted
// onto history that did not carry it.

func TestRootCallIsItsOwnTrace(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{"trace.md"},
	}, "", []string{"trace.md", "x\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}

	commands := server.Journal.Commands()
	if len(commands) != 1 {
		t.Fatalf("want one arrival, got %d", len(commands))
	}
	if commands[0].TraceID != out.CallID {
		t.Fatalf("a root call is its own trace: trace %q, call %q", commands[0].TraceID, out.CallID)
	}
	if commands[0].ParentID != "" {
		t.Fatalf("a root call has no parent, got %q", commands[0].ParentID)
	}

	for _, call := range server.Journal.Calls() {
		if call.TraceID != out.CallID {
			t.Fatalf("record %q belongs to trace %q, want %q", call.Effect, call.TraceID, out.CallID)
		}
		if call.ParentID != "" {
			t.Fatalf("record %q must not invent a parent, got %q", call.Effect, call.ParentID)
		}
	}
}

// TestCompositeStepCarriesItsParent is the shape composition will use: a step
// names the composite's trace and the composite's call as its parent.
func TestCompositeStepCarriesItsParent(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{"step.md"}, Run: "composite-run", Step: 2,
		Trace: "composite-run", Parent: "composite-run",
	}, "", []string{"step.md", "y\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.CallID != "composite-run-s2" {
		t.Fatalf("a step is named after its run and position, got %q", out.CallID)
	}

	commands := server.Journal.Commands()
	if commands[0].TraceID != "composite-run" || commands[0].ParentID != "composite-run" {
		t.Fatalf("the step must join the composite's trace, got %+v", commands[0])
	}
	if commands[0].Run != "composite-run" || commands[0].Step != 2 {
		t.Fatalf("the step must keep its position, got %+v", commands[0])
	}
	for _, call := range server.Journal.Calls() {
		if call.TraceID != "composite-run" || call.ParentID != "composite-run" {
			t.Fatalf("every record of the step must carry the link, got %+v", call)
		}
	}
}
