package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// TestCommandEndpointRunsAnInstruction is the transport for the capabilities that
// already exist: the body names one of the registered tools, and the executor does
// the rest. The endpoint adds no capability of its own.
func TestCommandEndpointRunsAnInstruction(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, payload := postJSON(t, ts.URL+"/v1/commands", `{"instruction":"write a.md \"hello\""}`)
	if status != 200 {
		t.Fatalf("a valid instruction must be accepted, got %d: %v", status, payload)
	}
	if payload["effect"] != EffectOK || payload["mutated"] != true {
		t.Fatalf("the write must be permitted and must have moved the world, got %v", payload)
	}
	frame, _ := payload["frame"].(string)
	if frame == "" {
		t.Fatalf("a world change must name its frame, got %v", payload)
	}

	body, err := server.Store.Get(server.Journal.Projected()["a.md"])
	if err != nil || string(body) != "hello" {
		t.Fatalf("the world must hold what the instruction said, got %q / %v", body, err)
	}
	commands := server.Journal.Commands()
	last := commands[len(commands)-1]
	if last.Origin != "api" {
		t.Fatalf("the call must say where it came from, got %q", last.Origin)
	}
	if last.Instruction != `write a.md "hello"` {
		t.Fatalf("the caller's own words must be recorded verbatim, got %q", last.Instruction)
	}
}

// TestCommandEndpointRejectsTextThatIsNotAnInstruction: a 400 means nothing was
// accepted, so nothing was recorded. A denial is not a 400 — it happened and it is
// in the log, so the caller gets it back with its class.
func TestCommandEndpointRejectsTextThatIsNotAnInstruction(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Commands())

	for _, body := range []string{
		`{}`,
		`{"instruction":"   "}`,
		`{"instruction":"nonsense a.md"}`,
		`not json`,
	} {
		status, _ := postJSON(t, ts.URL+"/v1/commands", body)
		if status != 400 {
			t.Fatalf("%s must be refused as a bad instruction, got %d", body, status)
		}
	}
	if got := len(server.Journal.Commands()); got != before {
		t.Fatalf("a refused instruction must not be recorded, went from %d to %d", before, got)
	}
}

func TestCommandEndpointReportsADenialAsAnOutcome(t *testing.T) {
	root := t.TempDir()
	world := filepath.Join(root, "world")
	if err := os.MkdirAll(world, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(world, "a.md"), []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Imported from a mount, so no grants are issued: every call is denied.
	server, err := OpenServer(filepath.Join(root, "state"), world, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	ts := httptest.NewServer(server.handler())
	t.Cleanup(ts.Close)

	status, payload := postJSON(t, ts.URL+"/v1/commands", `{"instruction":"write a.md \"y\""}`)
	if status != 200 {
		t.Fatalf("a recorded denial is an outcome, not a transport error, got %d", status)
	}
	if payload["effect"] != EffectDeny {
		t.Fatalf("an un-granted call must be denied, got %v", payload)
	}
	if payload["call_id"] == "" || payload["code"] == "" {
		t.Fatalf("the answer must name the recorded call and its class, got %v", payload)
	}
}

func TestCommandEndpointIsPostOnly(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, _ := getJSON(t, ts.URL+"/v1/commands")
	if status != 405 {
		t.Fatalf("GET must be refused, got %d", status)
	}
}
