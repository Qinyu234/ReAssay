package main

import (
	"errors"
	"strings"
	"testing"
)

// The reversibility receipt: for every capability that can move the world, what
// is recorded as its inverse must be a command this binary can run again, and
// running it must put the world back exactly where it was.
//
// This is the third leg of the guarantee. cap_test.go pins the first two — an
// inverse is declared at registration, and it is command text in the same
// grammar — but only replaying the recorded text closes the loop. Without it
// "reversible" is a claim about a string, not about the world.

// inverseCase is one forward command that is meaningful in the demo world
// (a.md, b.md, c.md), plus the steps that have to happen before it.
type inverseCase struct {
	name  string
	given []inverseStep
	atom  string
	args  func(t *testing.T, s *Server) []string
}

type inverseStep struct {
	atom string
	args []string
}

var inverseCases = []inverseCase{
	{
		name: "write over an existing file",
		atom: "write@v1",
		args: func(*testing.T, *Server) []string { return []string{"a.md", "rewritten\n"} },
	},
	{
		name: "write creating a file",
		atom: "write@v1",
		args: func(*testing.T, *Server) []string { return []string{"d.md", "brand new\n"} },
	},
	{
		name: "write_blob over an existing file",
		atom: "write_blob@v1",
		args: func(t *testing.T, s *Server) []string {
			return []string{"b.md", mustPut(t, s, "stored bytes\n")}
		},
	},
	{
		name: "edit by string replace",
		atom: "edit@v1",
		args: func(*testing.T, *Server) []string { return []string{"c.md", "gamma", "GAMMA"} },
	},
	{
		name: "edit by line span",
		atom: "edit@v1",
		args: func(*testing.T, *Server) []string { return []string{"a.md", "2", "2", "ALPHA"} },
	},
	{
		name: "edit a span that produces two lines",
		atom: "edit@v1",
		args: func(*testing.T, *Server) []string { return []string{"a.md", "1", "1", "one\ntwo"} },
	},
	{
		name: "insert a line at the head",
		atom: "insert@v1",
		args: func(*testing.T, *Server) []string { return []string{"c.md", "1", "head"} },
	},
	{
		name: "append to a file ending in a newline",
		atom: "append@v1",
		args: func(*testing.T, *Server) []string { return []string{"b.md", "more"} },
	},
	{
		name: "append whole lines",
		atom: "append@v1",
		args: func(*testing.T, *Server) []string { return []string{"c.md", "\nmore"} },
	},
	{
		name: "append creating a file",
		atom: "append@v1",
		args: func(*testing.T, *Server) []string { return []string{"d.md", "first"} },
	},
	{
		name: "copy to a new name",
		atom: "copy_path@v1",
		args: func(*testing.T, *Server) []string { return []string{"a.md", "d.md"} },
	},
	{
		name: "copy over an existing file",
		atom: "copy_path@v1",
		args: func(*testing.T, *Server) []string { return []string{"a.md", "b.md"} },
	},
	{
		name: "move to a new name",
		atom: "move_path@v1",
		args: func(*testing.T, *Server) []string { return []string{"a.md", "d.md"} },
	},
	{
		name: "delete a file",
		atom: "delete_path@v1",
		args: func(*testing.T, *Server) []string { return []string{"a.md"} },
	},
	{
		name:  "restore a deleted file",
		given: []inverseStep{{atom: "delete_path@v1", args: []string{"c.md"}}},
		atom:  "restore_path@v1",
		args:  func(*testing.T, *Server) []string { return []string{"c.md"} },
	},
}

func TestEveryMutatingCapabilityExpressesAReplayableInverse(t *testing.T) {
	for _, tc := range inverseCases {
		t.Run(tc.name, func(t *testing.T) {
			server := newBareServer(t, t.TempDir())
			for _, step := range tc.given {
				out, err := runAtom(t, server, step.atom, step.args)
				if err != nil || !out.Permitted() {
					t.Fatalf("setup %s: %+v %v", step.atom, out, err)
				}
			}
			want := server.Journal.Projected()

			out, err := runAtom(t, server, tc.atom, tc.args(t, server))
			if err != nil {
				t.Fatal(err)
			}
			if !out.Permitted() {
				t.Fatalf("%s must be permitted: %+v", tc.atom, out)
			}
			if !out.Mutated || out.Frame == "" {
				t.Fatalf("%s must move the world and produce a frame: %+v", tc.atom, out)
			}
			// The text replayed below is the text the journal holds, not the
			// copy the executor handed back: a receipt has to come from the
			// record, or it proves nothing about what was written down.
			command := recordedInverse(t, server, out.Frame)
			// Judged by the same door production uses, so "the inverse is a
			// command in the grammar" is not a claim this test gets to soften:
			// the text this build writes must also be text it would admit.
			inst, err := server.Admit(command)
			if err != nil {
				t.Fatalf("the recorded inverse %q must pass the text door: %v", command, err)
			}
			back, err := server.invoke(Invocation{
				User: "local", Capability: inst.Capability, Manifest: inst.Manifest,
			}, "", inst.Args, inst.Meta)
			if err != nil {
				t.Fatalf("the recorded inverse %q must run: %v", command, err)
			}
			if !back.Permitted() {
				t.Fatalf("the recorded inverse %q was refused: %+v", command, back)
			}
			if got := server.Journal.Projected(); !sameFiles(got, want) {
				t.Fatalf("the inverse did not restore the world\ninverse %q\ngot  %v\nwant %v",
					command, got, want)
			}
		})
	}
}

// TestEveryObserverReadsWithoutWritingAFrame is the other half of the contract:
// an observer reports and records nothing. A read that grew the history would
// make the log a log of reading, not of change.
func TestEveryObserverReadsWithoutMovingTheWorld(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	blob := mustPut(t, server, "alpha line one\nalpha line two\n")

	cases := []struct {
		atom string
		args []string
		want string
	}{
		{"read@v1", []string{"a.md"}, "v1:alpha line one\nalpha line two\n"},
		{"read@v2", []string{"a.md"}, "v2:ALPHA LINE ONE\nALPHA LINE TWO\n"},
		{"read@v3", []string{"a.md"}, "v3:alpha line one\nalpha line two"},
		{"tool.fs_read@v1", []string{"a.md"}, "alpha line one\nalpha line two\n"},
		{"list_dir@v1", nil, "a.md\nb.md\nc.md"},
		{"list_dir@v1", []string{"."}, "a.md\nb.md\nc.md"},
		{"stat_path@v1", []string{"a.md"}, "file a.md blob " + ShortID(blob) + " size 30"},
		{"stat_path@v1", nil, "prefix . children 3"},
		{"stat_path@v1", []string{"nope"}, "absent nope"},
		{"stat_blob@v1", []string{blob}, "blob " + ShortID(blob) + " size 30"},
		{"stat_blob@v1", []string{"0000"}, "absent 0000"},
	}
	for _, tc := range cases {
		frames := len(server.Journal.Snapshots())
		out, err := runAtom(t, server, tc.atom, tc.args)
		if err != nil {
			t.Fatalf("%s: %v", tc.atom, err)
		}
		if !out.Permitted() {
			t.Fatalf("%s must be permitted: %+v", tc.atom, out)
		}
		if out.Mutated || out.Frame != "" {
			t.Fatalf("%s must not move the world: %+v", tc.atom, out)
		}
		if got := string(out.Out); got != tc.want {
			t.Fatalf("%s %v: got %q, want %q", tc.atom, tc.args, got, tc.want)
		}
		if got := len(server.Journal.Snapshots()); got != frames {
			t.Fatalf("%s must not record a frame, went from %d to %d", tc.atom, frames, got)
		}
	}
}

// TestArmsDifferOnlyInTheirTransform pins the AB premise: three arms over one
// fixed input give three different answers, and naming them different versions
// is the only thing that changes.
func TestArmsDifferOnlyInTheirTransform(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	seen := map[string]string{}
	for _, arm := range []string{"read@v1", "read@v2", "read@v3"} {
		out, err := runAtom(t, server, arm, []string{"a.md"})
		if err != nil || !out.Permitted() {
			t.Fatalf("%s: %+v %v", arm, out, err)
		}
		seen[arm] = string(out.Out)
	}
	if len(seen) != 3 || seen["read@v1"] == seen["read@v2"] || seen["read@v2"] == seen["read@v3"] {
		t.Fatalf("the three arms must differ over one input, got %v", seen)
	}
}

// TestCapabilityRefusals drives the refusal branches directly: each one is a
// refusal that must not reach the object store, so a bare Job is enough.
func TestCapabilityRefusals(t *testing.T) {
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	present := map[string]string{"a.md": strings.Repeat("0", 64), "b.md": strings.Repeat("1", 64)}
	cases := []struct {
		atom string
		req  Request
		why  string
	}{
		{"delete_path", Request{Target: "nope.md"}, "deleting an absent path"},
		{"copy_path", Request{Target: "nope.md", Args: []Arg{{Name: "to", Value: "b.md"}}}, "copying an absent source"},
		{"move_path", Request{Target: "a.md", Args: []Arg{{Name: "to", Value: "b.md"}}}, "moving onto an existing name"},
		{"restore_path", Request{Target: "a.md"}, "restoring a path that is present"},
		{"restore_path", Request{Target: "gone.md"}, "restoring a path with no tombstone"},
		{"write_blob", Request{Target: "a.md", Args: []Arg{{Name: "blob", Value: "0000"}}}, "writing a blob that is not stored"},
		{"edit", Request{Target: "nope.md", Args: []Arg{{Name: "line", Value: "1"}, {Name: "to", Value: "1"}}}, "editing an absent file"},
	}
	for _, tc := range cases {
		cap, err := CapabilityFor(tc.atom)
		if err != nil {
			t.Fatal(err)
		}
		job := Job{Request: tc.req, World: present, Store: store}
		if _, err := cap.Exec(job); err == nil {
			t.Fatalf("%s must be refused: %s", tc.atom, tc.why)
		}
	}
}

// runAtom sends one capability call through the executor under the demo grants.
func runAtom(t *testing.T, s *Server, atom string, args []string) (Outcome, error) {
	t.Helper()
	manifest, err := preManifests.Lookup(atom)
	if err != nil {
		return Outcome{}, err
	}
	return s.invoke(Invocation{
		User:       "local",
		Capability: capabilityOfManifest(manifest),
		Manifest:   atom,
	}, "", args, nil)
}

// recordedInverse reads the inverse off the frame the call produced.
func recordedInverse(t *testing.T, s *Server, frameID string) string {
	t.Helper()
	for _, frame := range s.Journal.Snapshots() {
		if frame.ID != frameID {
			continue
		}
		if frame.BackwardCmd == "" {
			t.Fatalf("frame %s recorded no inverse", ShortID(frameID))
		}
		return frame.BackwardCmd
	}
	t.Fatalf("frame %s is not in the journal", ShortID(frameID))
	return ""
}

// TestUndoReplaysTheRecordedInverse is the product path: the editor's undo goes
// through the recorded command text, not through a second guess at what the diff
// meant. Two undos in a row therefore redo, because the undo records its own
// inverse like any other call.
func TestUndoReplaysTheRecordedInverse(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	before := server.Journal.Projected()
	original := "alpha line one\nalpha line two\n"

	if _, err := runAtom(t, server, "write@v1", []string{"a.md", "rewritten\n"}); err != nil {
		t.Fatal(err)
	}
	edited := server.Journal.Projected()
	if edited["a.md"] == before["a.md"] {
		t.Fatal("the fixture must actually change a.md")
	}

	if _, err := server.dispatch("undo", "a.md", ""); err != nil {
		t.Fatalf("undo must replay the recorded inverse, got %v", err)
	}
	if got := server.Journal.Projected(); !sameFiles(got, before) {
		t.Fatalf("undo must restore the world\ngot  %v\nwant %v", got, before)
	}
	body, err := server.Store.Get(server.Journal.Projected()["a.md"])
	if err != nil || string(body) != original {
		t.Fatalf("undo must restore the exact bytes, got %q / %v", body, err)
	}

	// The undo recorded its own inverse, so the next undo redoes the edit.
	if _, err := server.dispatch("undo", "a.md", ""); err != nil {
		t.Fatalf("a second undo must replay the undo inverse, got %v", err)
	}
	if got := server.Journal.Projected(); !sameFiles(got, edited) {
		t.Fatalf("the second undo must redo the edit\ngot  %v\nwant %v", got, edited)
	}
}

// TestParseInstructionRefusesNonCommands keeps the grammar honest: text that is
// not an instruction is rejected before anything is authorized or recorded.
func TestParseInstructionRefusesNonCommands(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	cases := []struct{ text, why string }{
		{"", "empty text"},
		{"   ", "only whitespace"},
		{"nosuch a.md", "unknown prefix"},
		{`write a.md "unterminated`, "unterminated quote"},
		{`write a.md trailing\`, "trailing backslash"},
	}
	for _, tc := range cases {
		if _, err := server.ParseInstruction(tc.text); !errors.Is(err, ErrBadInstruction) {
			t.Fatalf("%q (%s) must be refused, got %v", tc.text, tc.why, err)
		}
	}
}

// TestParseInstructionPicksTheCanonicalManifest pins the prefix rule: an alias
// and the canonical name speak the same capability, and parsing always answers
// with the canonical one so a replay never depends on which alias was meant.
func TestParseInstructionPicksTheCanonicalManifest(t *testing.T) {
	server := newBareServer(t, t.TempDir())
	inst, err := server.ParseInstruction(`write a.md "hey"`)
	if err != nil {
		t.Fatal(err)
	}
	if inst.Manifest != "write@v1" || inst.Capability != "write" {
		t.Fatalf("write must resolve to the canonical manifest, got %+v", inst)
	}
	if len(inst.Args) != 2 || inst.Args[0] != "a.md" || inst.Args[1] != "hey" {
		t.Fatalf("the arguments must survive the round trip, got %v", inst.Args)
	}
	// Arms share the prefix, so the tie is broken by id rather than by iteration
	// order: the baseline arm is the stable answer.
	read, err := server.ParseInstruction("read a.md")
	if err != nil {
		t.Fatal(err)
	}
	if read.Manifest != "read@v1" {
		t.Fatalf("read must resolve to the baseline arm, got %q", read.Manifest)
	}
	// Meta is not positional.
	edit, err := server.ParseInstruction(`edit a.md 1 1 "x" @replace_all=true`)
	if err != nil {
		t.Fatal(err)
	}
	if len(edit.Args) != 4 || edit.Meta["replace_all"] != "true" {
		t.Fatalf("meta must be separated from positional arguments, got %+v", edit)
	}
}
