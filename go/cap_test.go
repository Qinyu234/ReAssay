package main

import (
	"errors"
	"strings"
	"testing"
)

// The capability contract, ported with the tools. These tests pin the two rules
// from the Python kernel's tools/base.py, because they are the part that is easy
// to lose in a rewrite: every world-changing capability declares an inverse, and
// the inverse is a command in the same grammar.

var wantCapabilities = []string{
	"read", "list_dir", "stat_path", "stat_blob", "grep", "glob", "exec",
	"compile", "process", "model",
	"write", "write_blob", "edit", "insert", "append",
	"copy_path", "move_path", "delete_path", "restore_path",
}

func TestEveryPortingToolIsRegistered(t *testing.T) {
	for _, name := range wantCapabilities {
		cap, err := CapabilityFor(name)
		if err != nil {
			t.Fatalf("capability %q must be registered: %v", name, err)
		}
		if cap.Prefix == "" || cap.Tool == "" || cap.Name == "" {
			t.Fatalf("capability %q must declare prefix, tool and name: %+v", name, cap)
		}
		if cap.Summary == "" {
			t.Fatalf("capability %q must say what it does", name)
		}
		if cap.Exec == nil {
			t.Fatalf("capability %q must be runnable", name)
		}
	}
}

// TestMutatingToolsDeclareAnInverse is rule 1: a capability that changes the
// world without an inverse is a registration failure, not a runtime surprise.
func TestMutatingToolsDeclareAnInverse(t *testing.T) {
	for _, name := range wantCapabilities {
		cap, err := CapabilityFor(name)
		if err != nil {
			t.Fatal(err)
		}
		if cap.Mutates && cap.Inverse == nil {
			t.Fatalf("mutating capability %q must declare an inverse", name)
		}
		if !cap.Mutates && cap.Inverse != nil {
			t.Fatalf("observer %q must not claim an inverse", name)
		}
		if cap.Mutates && cap.Permission != PermWrite {
			t.Fatalf("mutating capability %q must need write permission, has %q", name, cap.Permission)
		}
		if cap.Observes && cap.Permission != PermRead {
			t.Fatalf("observer %q must need read permission, has %q", name, cap.Permission)
		}
	}
}

// TestObserversAreTheReadTools pins which capabilities are pure observers:
// they never produce a frame, so the executor must not wait for one.
func TestObserversAreTheReadTools(t *testing.T) {
	want := map[string]bool{"read": true, "list_dir": true, "stat_path": true, "stat_blob": true, "grep": true, "glob": true}
	for _, name := range wantCapabilities {
		cap, _ := CapabilityFor(name)
		if cap.Observes != want[name] {
			t.Fatalf("capability %q observes=%v, want %v", name, cap.Observes, want[name])
		}
	}
}

// TestTranslateRejectsMalformedRequests checks the shapes the Python tools
// documented: a wrong argument count is an invalid request, not a denial.
func TestTranslateRejectsMalformedRequests(t *testing.T) {
	cases := []struct {
		cap  string
		args []string
		why  string
	}{
		{"read", nil, "read needs a path"},
		{"read", []string{"a", "1", "2", "3"}, "read takes at most three"},
		{"list_dir", []string{"a", "b"}, "list_dir takes at most one"},
		{"stat_blob", nil, "stat_blob needs a content address"},
		{"write", nil, "write needs a path"},
		{"write", []string{"a", "b", "c"}, "write takes at most two"},
		{"edit", nil, "edit needs a path"},
		{"insert", []string{"a"}, "insert needs three arguments"},
		{"insert", []string{"a", "x", "b"}, "insert line must be numeric"},
		{"append", []string{"a"}, "append needs text"},
		{"copy_path", []string{"a"}, "copy_path needs a destination"},
		{"move_path", []string{"a"}, "move_path needs a destination"},
		{"delete_path", []string{"a", "b"}, "delete_path takes one path"},
		{"restore_path", nil, "restore_path needs a path"},
		{"compile", nil, "compile needs a script path"},
		{"compile", []string{"a", "b"}, "compile takes one path"},
		{"process", nil, "process needs an artifact"},
		{"process", []string{"a", "b"}, "process takes one artifact"},
	}
	for _, tc := range cases {
		cap, err := CapabilityFor(tc.cap)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := cap.Translate(tc.args, nil); err == nil {
			t.Fatalf("%s (%v) must be rejected: %s", tc.cap, tc.args, tc.why)
		}
	}
}

// TestWriteRefusesTwoBodySources pins the conflicting_content rule: the body
// comes from the instruction or from @from, never both, because silently picking
// one would drop the other without saying so.
func TestWriteRefusesTwoBodySources(t *testing.T) {
	cap, _ := CapabilityFor("write")
	if _, err := cap.Translate([]string{"a.md", "inline"}, map[string]string{"from1": "b.md"}); err == nil {
		t.Fatal("a body plus @from must be refused")
	}
	request, err := cap.Translate([]string{"a.md"}, map[string]string{"from2": "b.md", "from1": "c.md"})
	if err != nil {
		t.Fatal(err)
	}
	if got := request.Args[0].Name; got != "from1" {
		t.Fatalf("@from must be ordered by ordinal, first is %q", got)
	}
}

// TestEditDistinguishesItsTwoForms pins the rule that a numeric second argument
// selects the line-span form, and @mode=text forces the string form back.
func TestEditDistinguishesItsTwoForms(t *testing.T) {
	cap, _ := CapabilityFor("edit")

	span, err := cap.Translate([]string{"a.md", "2", "3", "x"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if span.Get("line") != "2" || span.Get("to") != "3" || span.Get("data") != "x" {
		t.Fatalf("numeric second argument must select the span form, got %+v", span.Args)
	}

	// The escape hatch is for text that happens to be numeric: with two
	// arguments whose second is a number, @mode=text keeps the string form.
	text, err := cap.Translate([]string{"a.md", "2", "3"}, map[string]string{"mode": "text"})
	if err != nil {
		t.Fatal(err)
	}
	if !text.Has("old_string") || text.Get("old_string") != "2" {
		t.Fatalf("@mode=text must force the string form, got %+v", text.Args)
	}

	if _, err := cap.Translate([]string{"a.md", "1", "2", "x"}, map[string]string{"mode": "lines"}); err == nil {
		t.Fatal("@mode only accepts text")
	}
}

// TestInverseTextIsACommand is rule 2: an inverse is a command in the forward
// grammar, so it can be read, replayed and authorized again.
func TestInverseTextIsACommand(t *testing.T) {
	cases := []struct {
		cap  string
		m    Mutation
		want string
	}{
		{"write", Mutation{Path: "a.md", Before: "old\n", After: "new\n", BeforeBlob: "b1", AfterBlob: "b2"}, `write a.md "old\n"`},
		{"write", Mutation{Path: "a.md", Before: "", After: "new\n", BeforeBlob: "", AfterBlob: "b2"}, "delete_path a.md"},
		{"insert", Mutation{Path: "a.md", Before: "x\n", After: "y\nx\n", BeforeBlob: "b1", AfterBlob: "b2",
			Args: []Arg{{Name: "line", Value: "1"}}}, `edit a.md 1 1 ""`},
		{"delete_path", Mutation{Path: "a.md", Before: "x\n", After: "", BeforeBlob: "b1", AfterBlob: ""}, "restore_path a.md"},
		{"restore_path", Mutation{Path: "a.md", Before: "", After: "x\n", BeforeBlob: "", AfterBlob: "b1"}, "delete_path a.md"},
		{"move_path", Mutation{Path: "a.md", Args: []Arg{{Name: "to", Value: "b.md"}},
			BeforeBlob: "b1", AfterBlob: "", DestPath: "b.md", DestAfterBlob: "b1"},
			"move_path b.md a.md @over_tombstone=true"},
		{"copy_path", Mutation{Path: "a.md", Args: []Arg{{Name: "to", Value: "b.md"}},
			BeforeBlob: "b1", AfterBlob: "b1", DestPath: "b.md", DestBeforeBlob: "", DestAfterBlob: "b1"}, "delete_path b.md"},
	}
	for _, tc := range cases {
		cap, _ := CapabilityFor(tc.cap)
		got, err := cap.Inverse(tc.m)
		if err != nil {
			t.Fatalf("%s inverse: %v", tc.cap, err)
		}
		if got != tc.want {
			t.Fatalf("%s inverse = %q, want %q", tc.cap, got, tc.want)
		}
	}
}

// TestInverseIsNeverAbsentWhenTheWorldMoved pins the Python rule that an
// unexpressible inverse is an error rather than a feature: the writer switches
// container to a content address instead of giving up.
func TestInverseIsNeverAbsentWhenTheWorldMoved(t *testing.T) {
	cap, _ := CapabilityFor("write")
	// Text holding both quote styles has no string container in the grammar.
	m := Mutation{
		Path: "a.md", Before: `both " and '`, After: "x",
		BeforeBlob: "b1", AfterBlob: "b2",
	}
	got, err := cap.Inverse(m)
	if err != nil {
		t.Fatalf("an unexpressible body must fall back to a content address, got %v", err)
	}
	if !strings.HasPrefix(got, "write_blob a.md b1") {
		t.Fatalf("the fallback container must be write_blob, got %q", got)
	}
}

// TestNoChangeHasNoInverse pins the one meaning of an empty inverse: the world
// did not move.
func TestNoChangeHasNoInverse(t *testing.T) {
	for _, name := range []string{"write", "write_blob", "edit", "insert", "append", "delete_path", "restore_path"} {
		cap, _ := CapabilityFor(name)
		got, err := cap.Inverse(Mutation{Path: "a.md", Before: "same", After: "same", BeforeBlob: "b1", AfterBlob: "b1"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got != "" {
			t.Fatalf("%s: an unchanged mutation must have no inverse, got %q", name, got)
		}
	}
}

// TestCapabilityForTellsDeclaredFromUnknown separates a name the build knows but
// cannot run from a name nobody ever registered. Both refuse, but a client that
// cannot tell them apart cannot tell a roadmap from a typo.
func TestCapabilityForTellsDeclaredFromUnknown(t *testing.T) {
	if _, err := CapabilityFor("http"); !errors.Is(err, ErrNoImpl) || !strings.Contains(err.Error(), "declared") {
		t.Fatalf("a declared capability must refuse and say it is declared, got %v", err)
	}
	if _, err := CapabilityFor("nope"); !errors.Is(err, ErrNoImpl) || !strings.Contains(err.Error(), "not in the capability table") {
		t.Fatalf("an unknown capability must refuse by name, got %v", err)
	}
}

// TestQuoteArgumentChoosesAContainer pins the grammar's escape hatch: a value
// with one quote style moves to the other, and a value with both has no
// container at all — which is refused rather than silently degraded.
func TestQuoteArgumentChoosesAContainer(t *testing.T) {
	got, err := QuoteArgument(`say "hi"`)
	if err != nil || got != `'say "hi"'` {
		t.Fatalf(`a double-quoted value must move to single quotes, got %q / %v`, got, err)
	}
	if _, err := QuoteArgument(`both " and '`); !errors.Is(err, ErrInverse) {
		t.Fatalf("a value holding both quote styles has no container, got %v", err)
	}
	// With a content address the same value is still restorable, which is why
	// the refusal above is about the string container and not the change.
	restore, err := ContentRestore(Mutation{Path: "a.md", Before: `both " and '`, BeforeBlob: "b1"}, "")
	if err != nil || restore != "write_blob a.md b1" {
		t.Fatalf("an unquotable body must restore through its content address, got %q / %v", restore, err)
	}
	if _, err := ContentRestore(Mutation{Path: "a.md", Before: `both " and '`}, ""); !errors.Is(err, ErrInverse) {
		t.Fatalf("with no content address there is nothing to restore from, got %v", err)
	}
}

// TestCapabilityOfManifestFallsBackToTheID covers a manifest whose impl is not in
// the table: the id still says which capability family it belongs to.
func TestCapabilityOfManifestFallsBackToTheID(t *testing.T) {
	if got := capabilityOfManifest(Manifest{ID: "write.thing@v1", Body: Body{Impl: "nope"}}); got != CapabilityWrite {
		t.Fatalf("a write-named manifest must map to write, got %q", got)
	}
	if got := capabilityOfManifest(Manifest{ID: "other@v1", Body: Body{Impl: "nope"}}); got != CapabilityRead {
		t.Fatalf("an unnamed manifest must default to read, got %q", got)
	}
}

// TestUnbuildableVariantCarriesTheReason is why the unbuildable stand-in exists:
// a mistaken arm has to fail with a reason, not a nil pointer.
func TestUnbuildableVariantCarriesTheReason(t *testing.T) {
	variant := Variant{Name: "ghost@v1", Capability: "read",
		Manifest: Manifest{ID: "ghost@v1", Body: Body{Impl: "not.built"}}}
	tool := variant.Build()
	if tool.Name() != "ghost@v1" || tool.Capability() != "read" {
		t.Fatalf("the stand-in must keep the arm's identity, got %q/%q", tool.Name(), tool.Capability())
	}
	if _, err := tool.Run([]byte("x")); !errors.Is(err, ErrNoImpl) {
		t.Fatalf("running an unbuildable arm must say why, got %v", err)
	}
}

// TestApplyEditRefusesABadFlag keeps the flag parser honest: a typo is a
// rejected request, not a silent false.
func TestApplyEditRefusesABadFlag(t *testing.T) {
	_, err := ApplyEdit("aa", Request{Args: []Arg{
		{Name: "old_string", Value: "a"}, {Name: "new_string", Value: "b"},
		{Name: "replace_all", Value: "maybe"},
	}})
	if err == nil || !strings.Contains(err.Error(), "replace_all") {
		t.Fatalf("a misspelled flag must be refused by name, got %v", err)
	}
}
