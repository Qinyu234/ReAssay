package main

import (
	"strings"
	"testing"
)

// A call is one instruction and everything that happened to it: the arrival, the
// attempts, and the conclusion. These tests pin the whole trace, because the
// point of the log is that a reader can reconstruct the call without asking the
// process that ran it.

// TestCallLifecycleIsFullyRecorded: accepted, authorized, completed, and the
// world change names the call. Nothing about this gesture is inferred.
func TestCallLifecycleIsFullyRecorded(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{"notes.txt"}, Origin: "edit",
	}, `write notes.txt "hello"`, []string{"notes.txt", "hello"}, map[string]string{"note": "x"})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() {
		t.Fatalf("the write must run, got %+v", out)
	}

	commands := server.Journal.Commands()
	if len(commands) != 1 {
		t.Fatalf("one instruction must be accepted once, got %d", len(commands))
	}
	cmd := commands[0]
	if cmd.CallID != out.CallID {
		t.Fatalf("the command must name the call: %q vs %q", cmd.CallID, out.CallID)
	}
	if cmd.Instruction != `write notes.txt "hello"` {
		t.Fatalf("the caller's own words must be kept, got %q", cmd.Instruction)
	}
	if len(cmd.Args) != 2 || cmd.Args[0] != "notes.txt" || cmd.Args[1] != "hello" {
		t.Fatalf("the arguments must be kept, got %v", cmd.Args)
	}
	if cmd.Meta["note"] != "x" {
		t.Fatalf("the meta arguments must be kept, got %v", cmd.Meta)
	}
	if cmd.User != "local" || cmd.Manifest != "write@v1" || cmd.Capability != CapabilityWrite {
		t.Fatalf("the command must name who asked and for what, got %+v", cmd)
	}
	if cmd.Origin != "edit" {
		t.Fatalf("the command must keep its origin, got %q", cmd.Origin)
	}

	records := server.Journal.Calls()
	if len(records) != 2 {
		t.Fatalf("a call that worked on the first attempt is a permit and a completion, got %d records", len(records))
	}
	if records[0].Effect != EffectPermit {
		t.Fatalf("the first record must be the permit, got %q", records[0].Effect)
	}
	if !records[1].Terminal() || !records[1].Succeeded() {
		t.Fatalf("the last record must conclude the call successfully, got %q", records[1].Effect)
	}
	if records[1].Attempt != 1 || records[0].Attempt != 1 {
		t.Fatalf("both records belong to attempt 1, got %d and %d", records[0].Attempt, records[1].Attempt)
	}

	frames := server.Journal.Snapshots()
	frame := frames[len(frames)-1]
	if frame.CallID != out.CallID {
		t.Fatalf("the frame must name its call, got %q", frame.CallID)
	}
	if out.Frame != frame.ID {
		t.Fatalf("the outcome must name its frame, got %q", out.Frame)
	}

	effective := server.Journal.EffectiveCalls()
	if len(effective) != 1 || !effective[0].Succeeded() {
		t.Fatalf("one call must fold to one successful record, got %+v", effective)
	}
}

// TestUnresolvableInstructionIsStillRecorded: the arrival is a fact even when
// the instruction names nothing this build can run. Recording the command before
// resolving is what makes "it was asked for" survive a failed lookup.
func TestUnresolvableInstructionIsStillRecorded(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	out, err := server.invoke(Invocation{
		User: "local", Capability: "nothing", Manifest: "nothing@v1",
	}, "nothing at all", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Effect != EffectDeny || out.RuleID != RuleNoManifest {
		t.Fatalf("an unknown manifest must be denied by name, got %+v", out)
	}

	commands := server.Journal.Commands()
	if len(commands) != 1 || commands[0].Manifest != "nothing@v1" {
		t.Fatalf("the arrival must be recorded before resolution, got %+v", commands)
	}
	records := server.Journal.Calls()
	if len(records) != 1 || records[0].Effect != EffectDeny {
		t.Fatalf("a denial is terminal and is the only call record, got %+v", records)
	}
	if !records[0].Terminal() {
		t.Fatal("a denial closes the call")
	}
}

// TestDenialHasNoCompletionRecord: nothing was authorized, so there is no
// attempt and nothing to close — a second record would invent one.
func TestDenialHasNoCompletionRecord(t *testing.T) {
	server := newGrantlessServer(t)

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
	}, "", []string{"a.md", "x"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Effect != EffectDeny {
		t.Fatalf("an un-granted write must be denied, got %+v", out)
	}
	records := server.Journal.Calls()
	if len(records) != 1 {
		t.Fatalf("a denial is exactly one record, got %d", len(records))
	}
	if records[0].Attempt != 1 {
		t.Fatalf("a denial happens on its first attempt, got %d", records[0].Attempt)
	}
}

// TestFailureClassIsRecordedNotProse: what a retry or a report reads is the
// class, a token, not a sentence that has to be parsed back into one.
func TestFailureClassIsRecordedNotProse(t *testing.T) {
	server, path := tombstonedServer(t)

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{path},
	}, "", []string{path, "replacement\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Code != CodeTombstoned {
		t.Fatalf("the outcome must carry the class, got %q", out.Code)
	}

	records := server.Journal.Calls()
	tail := records[len(records)-3:]
	want := []struct{ effect, code string }{
		{EffectPermit, ""},
		{EffectFail, CodeTombstoned},
		{EffectClosed, CodeTombstoned},
	}
	for i, want := range want {
		if tail[i].Effect != want.effect || tail[i].Code != want.code {
			t.Fatalf("record %d: effect %q code %q, want %q / %q",
				i, tail[i].Effect, tail[i].Code, want.effect, want.code)
		}
	}
	if tail[1].Detail == "" {
		t.Fatal("the class must keep its prose beside it")
	}
	if !strings.HasPrefix(tail[1].Detail, CodeTombstoned) {
		t.Fatalf("the detail must start with the class, got %q", tail[1].Detail)
	}
}

// TestDenialClassIsRecorded: a refusal is classified too, so "why was I not
// allowed" is answerable from the record without opening the code.
func TestDenialClassIsRecorded(t *testing.T) {
	grantless := newGrantlessServer(t)
	if _, err := grantless.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
	}, "", []string{"a.md", "x"}, nil); err != nil {
		t.Fatal(err)
	}
	records := grantless.Journal.Calls()
	if len(records) != 1 || records[0].Effect != EffectDeny {
		t.Fatalf("want one denial, got %+v", records)
	}
	if records[0].Code != string(DenialNoGrant) {
		t.Fatalf("the denial class must be recorded, got %q", records[0].Code)
	}

	server := newBareServer(t, t.TempDir())
	if _, err := server.invoke(Invocation{
		User: "local", Capability: "nothing", Manifest: "nothing@v1",
	}, "", nil, nil); err != nil {
		t.Fatal(err)
	}
	records = server.Journal.Calls()
	if len(records) != 1 || records[0].Code != CodeNoManifest {
		t.Fatalf("an unknown manifest is a no_manifest denial, got %+v", records)
	}
}

// TestInterruptedCallLooksInterrupted: a call whose last record is not terminal
// was cut off. Saying so is the reason permit and fail are not terminal.
func TestInterruptedCallLooksInterrupted(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	// Stand in for a process that died between the permit and the frame.
	for _, record := range []any{
		CommandRecord{
			V: FormatVersion, Kind: KindCommand,
			CallID: "c-crash", User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		},
		CallRecord{
			V: FormatVersion, Kind: KindCall,
			CallID: "c-crash", Attempt: 1, User: "local",
			Capability: CapabilityWrite, Manifest: "write@v1", Effect: EffectPermit,
			GrantID: "g-write@v1",
		},
	} {
		if err := server.Journal.Append(record); err != nil {
			t.Fatal(err)
		}
	}

	effective := server.Journal.EffectiveCalls()
	if len(effective) != 1 {
		t.Fatalf("want one call, got %d", len(effective))
	}
	if effective[0].Terminal() {
		t.Fatalf("a call cut off after its permit is not concluded, got %q", effective[0].Effect)
	}
	if effective[0].Succeeded() {
		t.Fatal("an interrupted call must not read as a success")
	}
	if used := server.usedUses("g-write@v1"); used != 0 {
		t.Fatalf("an interrupted call must not spend the grant, used=%d", used)
	}
}
