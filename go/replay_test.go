package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// The recorded history is the only source of instructions: a replay reads what
// entered after a checkpoint, runs it again through the same door and executor,
// and reports where two arms stop agreeing. These tests pin the three claims
// that make it worth having: it reproduces, it attributes, and it writes nothing.

func replayCommands(t *testing.T, url string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if status, payload := postInstruction(t, url, text); status != http.StatusOK {
			t.Fatalf("%q must be accepted, got %d: %v", text, status, payload)
		}
	}
}

func TestReplayComparesStateDigests(t *testing.T) {
	ts, server := testHTTPServer(t)
	checkpoint, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("the demo world must have a checkpoint")
	}
	replayCommands(t, ts.URL+"/v1/commands", `write r.md "one"`)

	report, err := server.runReplay(ReplayRequest{Checkpoint: checkpoint.ID})
	if err != nil {
		t.Fatal(err)
	}
	if report.Module != "fs" {
		t.Fatalf("the report must name the module it compared, got %q", report.Module)
	}
	if report.BaselineDigest == "" || report.VariantDigest == "" || report.RecordedDigest == "" {
		t.Fatalf("a replay must report three digests, got %+v", report)
	}
	if report.BaselineDigest != report.RecordedDigest {
		t.Fatalf("reproduced means the arm's digest equals the recorded one: %s vs %s",
			report.BaselineDigest, report.RecordedDigest)
	}
	if !report.Reproduced {
		t.Fatal("equal digests must be reported as reproduced")
	}

	// A swap that lands different bytes must move the variant's digest and leave
	// the baseline at the recorded one.
	diverged, err := server.runReplay(ReplayRequest{
		Checkpoint: checkpoint.ID,
		Swap:       &ReplaySwap{At: 0, Instruction: `write r.md "different"`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if diverged.VariantDigest == diverged.BaselineDigest || diverged.VariantDigest == diverged.RecordedDigest {
		t.Fatalf("a different state must have a different digest: %+v", diverged)
	}
	if !diverged.Reproduced {
		t.Fatal("the unswapped arm still reproduces history even when the swap diverges")
	}
}

func TestReplayReproducesRecordedHistory(t *testing.T) {
	ts, server := testHTTPServer(t)
	checkpoint, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("the demo world must have a checkpoint")
	}

	replayCommands(t, ts.URL+"/v1/commands",
		`write r.md "one"`, `append r.md "+two"`, `read r.md`)

	report, err := server.runReplay(ReplayRequest{Checkpoint: checkpoint.ID})
	if err != nil {
		t.Fatal(err)
	}
	if !report.Complete {
		t.Fatal("all recorded steps were replayed, so the report must say so")
	}
	if !report.Reproduced {
		t.Fatalf("the unswapped arm must end at the recorded world, got %+v", report)
	}
	if report.Diverged || len(report.Diff) != 0 {
		t.Fatalf("nothing was swapped, so nothing may differ: %+v", report.Diff)
	}
	if len(report.Steps) != 3 {
		t.Fatalf("three instructions were recorded, got %d steps", len(report.Steps))
	}
	for _, step := range report.Steps {
		if !step.Same {
			t.Fatalf("step %d must match between identical arms", step.Index)
		}
	}
}

func TestReplaySwapsOneStepAndAttributesIt(t *testing.T) {
	ts, server := testHTTPServer(t)
	checkpoint, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("the demo world must have a checkpoint")
	}

	replayCommands(t, ts.URL+"/v1/commands",
		`write r.md "one"`, `append r.md "+two"`, `read r.md`)

	report, err := server.runReplay(ReplayRequest{
		Checkpoint: checkpoint.ID,
		Swap:       &ReplaySwap{At: 1, Instruction: `append r.md "!"`},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !report.Diverged {
		t.Fatal("the swapped step changes the file, so the replay must diverge")
	}
	if report.FirstDivergence != 1 {
		t.Fatalf("the difference starts at the swapped step, got %d", report.FirstDivergence)
	}
	if !report.Steps[0].Same {
		t.Fatal("nothing changed before the swap, so step 0 must be identical")
	}
	if report.Steps[1].Same || !report.Steps[1].Swapped {
		t.Fatalf("step 1 is the swap and must be marked different: %+v", report.Steps[1])
	}
	if len(report.Diff) != 1 || report.Diff[0].Key != "r.md" {
		t.Fatalf("only r.md was touched, got %+v", report.Diff)
	}
	if !strings.Contains(report.Diff[0].BaselineText, "one+two") ||
		!strings.Contains(report.Diff[0].VariantText, "one!") {
		t.Fatalf("the diff must show the bytes, got %+v", report.Diff[0])
	}
}

func TestReplayRefusesASwapThatTheDoorRefuses(t *testing.T) {
	ts, server := testHTTPServer(t)
	checkpoint, _ := server.Journal.LatestSnapshot()
	replayCommands(t, ts.URL+"/v1/commands", `write r.md "one"`)

	_, err := server.runReplay(ReplayRequest{
		Checkpoint: checkpoint.ID,
		Swap:       &ReplaySwap{At: 0, Instruction: `write ../escape "x"`},
	})
	if !errors.Is(err, ErrReplay) {
		t.Fatalf("a replay that cannot start must be refused, got %v", err)
	}
	if !strings.Contains(err.Error(), "bad_instruction") {
		t.Fatalf("the refusal must come from the door, got %v", err)
	}
	if report, err := server.runReplay(ReplayRequest{Checkpoint: checkpoint.ID}); err != nil || !report.Reproduced {
		t.Fatalf("the history must be untouched by the refused replay: %v %+v", err, report)
	}
}

func TestReplayRefusesUnanswerableRequests(t *testing.T) {
	ts, server := testHTTPServer(t)
	checkpoint, _ := server.Journal.LatestSnapshot()
	replayCommands(t, ts.URL+"/v1/commands", `write r.md "one"`)

	cases := []struct {
		name    string
		request ReplayRequest
		want    string
	}{
		{"unknown checkpoint", ReplayRequest{Checkpoint: "no-such-frame"}, "no snapshot"},
		{"swap outside", ReplayRequest{Checkpoint: checkpoint.ID, Swap: &ReplaySwap{At: 5, Instruction: `read r.md`}}, "outside"},
		{"swap without text", ReplayRequest{Checkpoint: checkpoint.ID, Swap: &ReplaySwap{At: 0}}, "replacement text"},
		{"too many steps", ReplayRequest{Checkpoint: checkpoint.ID, Steps: 9}, "steps asked for"},
		{"negative steps", ReplayRequest{Checkpoint: checkpoint.ID, Steps: -1}, "steps asked for"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := server.runReplay(tc.request)
			if !errors.Is(err, ErrReplay) {
				t.Fatalf("%s must be refused, got %v", tc.name, err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("the refusal must say %q, got %q", tc.want, err)
			}
		})
	}
}

func TestReplayWritesNothingToTheRecordedJournal(t *testing.T) {
	ts, server := testHTTPServer(t)
	checkpoint, _ := server.Journal.LatestSnapshot()
	replayCommands(t, ts.URL+"/v1/commands", `write r.md "one"`, `append r.md "+two"`)

	before := recordCount(server)
	if _, err := server.runReplay(ReplayRequest{
		Checkpoint: checkpoint.ID,
		Swap:       &ReplaySwap{At: 1, Instruction: `append r.md "!"`},
	}); err != nil {
		t.Fatal(err)
	}
	if after := recordCount(server); after != before {
		t.Fatalf("a replay must write no records, %d -> %d", before, after)
	}
}

// TestReplayStartsAtTheCheckpointItIsGiven: the step list is not "all history",
// it is "what entered after this frame". A replay from a mid-history checkpoint
// must ignore the commands that produced that checkpoint.
func TestReplayStartsAtTheCheckpointItIsGiven(t *testing.T) {
	ts, server := testHTTPServer(t)
	seed, ok := server.Journal.LatestSnapshot()
	if !ok {
		t.Fatal("the demo world must have a checkpoint")
	}
	replayCommands(t, ts.URL+"/v1/commands", `write r.md "a"`)
	mid, ok := server.Journal.LatestSnapshot()
	if !ok || mid.ID == seed.ID {
		t.Fatal("the write must commit a frame to replay from")
	}
	replayCommands(t, ts.URL+"/v1/commands", `append r.md "b"`, `append r.md "c"`)

	report, err := server.runReplay(ReplayRequest{Checkpoint: mid.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Steps) != 2 {
		t.Fatalf("only the two instructions after %s belong here, got %d steps", ShortID(mid.ID), len(report.Steps))
	}
	if !report.Reproduced {
		t.Fatalf("the unswapped arm must still end at the recorded world: %+v", report)
	}

	// The same history from the seed has three steps, which is the other half of
	// the claim: the checkpoint decides where the replay begins.
	fromSeed, err := server.runReplay(ReplayRequest{Checkpoint: seed.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(fromSeed.Steps) != 3 {
		t.Fatalf("from the seed all three instructions must replay, got %d", len(fromSeed.Steps))
	}
}

// recordCount is every record the journal would replay, not just snapshots: a
// replay could leak a command or a call without changing the frame count.
func recordCount(s *Server) int {
	return len(s.Journal.Snapshots()) + len(s.Journal.Commands()) + len(s.Journal.EffectiveCalls()) +
		len(s.Journal.Grants()) + len(s.Journal.Runs()) + len(s.Journal.Conclusions())
}

func TestReplayEndpointAnswersAndRefuses(t *testing.T) {
	ts, server := testHTTPServer(t)
	checkpoint, _ := server.Journal.LatestSnapshot()
	replayCommands(t, ts.URL+"/v1/commands", `write r.md "one"`)

	body, err := json.Marshal(ReplayRequest{
		Checkpoint: checkpoint.ID,
		Swap:       &ReplaySwap{At: 0, Instruction: `write r.md "other"`},
	})
	if err != nil {
		t.Fatal(err)
	}
	status, payload := postJSON(t, ts.URL+"/v1/replay", string(body))
	if status != http.StatusOK {
		t.Fatalf("a legal replay must be answered, got %d: %v", status, payload)
	}
	if payload["diverged"] != true || payload["first_divergence"] != float64(0) {
		t.Fatalf("the answer must attribute the difference, got %v", payload)
	}

	// The door applies to the replacement exactly as it does to a live command.
	bad, _ := json.Marshal(ReplayRequest{
		Checkpoint: checkpoint.ID,
		Swap:       &ReplaySwap{At: 0, Instruction: `read ../x`},
	})
	status, payload = postJSON(t, ts.URL+"/v1/replay", string(bad))
	if status != http.StatusBadRequest || payload["error"] != "replay_refused" {
		t.Fatalf("an illegal replacement must be refused by name, got %d: %v", status, payload)
	}
}
