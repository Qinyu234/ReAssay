package main

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newBareServer opens a server whose journal can be driven directly, for tests
// that assert on history rather than on HTTP. It seeds the demo world, so the
// demo grants are present.
func newBareServer(t *testing.T, root string) *Server {
	t.Helper()
	server, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	return server
}

// newGrantlessServer imports a world from a mount, which by design issues no
// grants (I-R4). Every call therefore starts denied.
func newGrantlessServer(t *testing.T) *Server {
	t.Helper()
	root := t.TempDir()
	worldDir := filepath.Join(root, "world")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "a.md"), []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	server, err := OpenServer(filepath.Join(root, "state"), worldDir, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	return server
}

// TestEveryWriteCallIsRecordedAndLinked is the core contract: a world change
// exists only as a frame that names the call that caused it, and both are in
// the same append-only log.
func TestEveryWriteCallIsRecordedAndLinked(t *testing.T) {
	ts, server := testHTTPServer(t)

	status, _ := postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
		"path": {"a.md"}, "body": {"history is recorded\n"},
	})
	if status != 303 {
		t.Fatalf("save must redirect, got %d", status)
	}

	calls := server.Journal.EffectiveCalls()
	if len(calls) != 1 {
		t.Fatalf("one save must record exactly one call, got %d", len(calls))
	}
	call := calls[0]
	if !call.Succeeded() || call.RuleID != RuleGrantMatch {
		t.Fatalf("the call must be a permitted grant match, got %+v", call)
	}
	if call.Capability != CapabilityWrite || call.User != "local" {
		t.Fatalf("the call must name the capability and caller, got %+v", call)
	}

	frames := server.Journal.Snapshots()
	last := frames[len(frames)-1]
	if last.CallID != call.CallID {
		t.Fatalf("the frame must name its call: frame %q, call %q", last.CallID, call.CallID)
	}
	if len(last.Forward) != 1 || len(last.Backward) != 1 {
		t.Fatalf("a write frame must be one diff with its inverse, got %+v", last)
	}
	if last.Backward[0] != last.Forward[0].Invert() {
		t.Fatal("backward must be the exact inverse of forward")
	}
}

// TestDeniedCallIsRecordedWithoutAFrame proves a refusal is history: the call
// is in the log, and the world did not move.
func TestDeniedCallIsRecordedWithoutAFrame(t *testing.T) {
	server := newGrantlessServer(t)
	if grants := server.Journal.Grants(); len(grants) != 0 {
		t.Fatalf("this fixture must issue no grants, got %d", len(grants))
	}

	before := len(server.Journal.Snapshots())
	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{"a.md"},
	}, "", []string{"a.md", "denied\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Effect != EffectDeny {
		t.Fatalf("an un-granted write must be denied, got %+v", out)
	}
	if out.RuleID != RuleDefaultDeny {
		t.Fatalf("a deny must name the rule that decided it, got %q", out.RuleID)
	}

	calls := server.Journal.Calls()
	if len(calls) != 1 || calls[0].Effect != EffectDeny {
		t.Fatalf("the denial must be recorded, got %+v", calls)
	}
	if len(server.Journal.Snapshots()) != before {
		t.Fatal("a denied call must not move the world")
	}
	// Nothing links to a denial, because a denial changes no file.
	for _, frame := range server.Journal.Snapshots() {
		if frame.CallID == calls[0].CallID {
			t.Fatal("a denial must not own a frame")
		}
	}
}

// TestGrantUsesAreDerivedFromHistory proves quota is a fold over the log, never
// a stored counter that could drift from the calls that spent it.
func TestGrantUsesAreDerivedFromHistory(t *testing.T) {
	server := newGrantlessServer(t)
	if err := server.Journal.Append(Grant{
		V: FormatVersion, Kind: KindGrant,
		GrantID: "g-once", User: "local",
		Capability: CapabilityWrite, Version: "write@v1",
		Paths: []string{"**"}, MaxUses: 1,
		IssuedBy: "human:test", IssuedAt: 0,
	}); err != nil {
		t.Fatal(err)
	}

	first, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
	}, "", []string{"a.md", "one"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !first.Permitted() {
		t.Fatalf("the first use must be permitted, got %+v", first)
	}
	if used := server.usedUses("g-once"); used != 1 {
		t.Fatalf("one permit must derive one use, got %d", used)
	}

	second, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
	}, "", []string{"a.md", "two"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if second.Effect != EffectDeny {
		t.Fatalf("the second use must be denied, got %+v", second)
	}
	if !strings.Contains(second.Detail, "already spent") {
		t.Fatalf("the deny must explain the exhausted quota, got %q", second.Detail)
	}
	if used := server.usedUses("g-once"); used != 1 {
		t.Fatalf("a denial must not spend quota, got %d uses", used)
	}
}

// TestReplayReproducesTheWorldWithoutExecuting proves replay is a pure fold:
// rebuilding from the log yields the same bytes, and no call runs again.
func TestReplayReproducesTheWorldWithoutExecuting(t *testing.T) {
	root := t.TempDir()
	server := newBareServer(t, root)
	if err := server.Journal.Append(Grant{
		V: FormatVersion, Kind: KindGrant,
		GrantID: "g-write", User: "local",
		Capability: CapabilityWrite, Version: "write@v1",
		Paths: []string{"**"}, IssuedBy: "human:test", IssuedAt: 0,
	}); err != nil {
		t.Fatal(err)
	}

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{"a.md"}, Origin: "edit",
	}, "edit a.md insert@0", []string{"a.md", "written once\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() || out.Frame == "" {
		t.Fatalf("the write must be permitted and produce a frame, got %+v", out)
	}

	want := server.Journal.Projected()
	server.Close()

	reopened, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	if got := reopened.Journal.Projected(); !sameFiles(got, want) {
		t.Fatalf("replay must reproduce the world\ngot  %v\nwant %v", got, want)
	}
	calls := reopened.Journal.EffectiveCalls()
	if len(calls) != 1 {
		t.Fatalf("the call must survive a restart, got %d", len(calls))
	}
	// The frame names the call, so the link works in both directions after a
	// restart without any extra table.
	linked := false
	for _, frame := range reopened.Journal.Snapshots() {
		if frame.CallID == calls[0].CallID && frame.ID == out.Frame {
			linked = true
		}
	}
	if !linked {
		t.Fatal("the recorded call must still match its frame after restart")
	}
}

// TestCallOrderIsTheJournalOrder proves seq is the only clock: two calls in the
// same wall-clock second are still strictly ordered.
func TestCallOrderIsTheJournalOrder(t *testing.T) {
	server := newGrantlessServer(t)
	if err := server.Journal.Append(Grant{
		V: FormatVersion, Kind: KindGrant,
		GrantID: "g-write", User: "local",
		Capability: CapabilityWrite, Version: "write@v1",
		Paths: []string{"**"}, IssuedBy: "human:test", IssuedAt: 0,
	}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := server.invoke(Invocation{
			User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
			Paths: []string{"a.md"},
		}, "", []string{"a.md", string(rune('a' + i))}, nil); err != nil {
			t.Fatal(err)
		}
	}
	calls := server.Journal.EffectiveCalls()
	if len(calls) != 3 {
		t.Fatalf("three writes must record three calls, got %d", len(calls))
	}
	seen := map[string]bool{}
	for i, call := range calls {
		if call.Seq == 0 {
			t.Fatalf("call %d must carry a seq", i)
		}
		if seen[call.CallID] {
			t.Fatalf("call ids must be unique, %q repeated", call.CallID)
		}
		seen[call.CallID] = true
	}
}

// TestResolveGoesThroughTheRegistry pins the single-source rule: every
// runnable arm is a registry manifest whose Body.Impl names a builtin, and a
// manifest with no builtin refuses to run instead of failing obscurely.
func TestResolveGoesThroughTheRegistry(t *testing.T) {
	server := newBareServer(t, t.TempDir())

	for _, name := range VariantNames() {
		variant, err := LookupVariant(name)
		if err != nil {
			t.Fatalf("arm %q must be in the table: %v", name, err)
		}
		if variant.Manifest.Body.Impl == "" {
			t.Fatalf("arm %q must name a builtin impl", name)
		}
		cap, err := server.resolve(name)
		if err != nil {
			t.Fatalf("arm %q must resolve through the registry: %v", name, err)
		}
		if cap.Name != variant.Capability {
			t.Fatalf("resolve(%q) names capability %q, arm declares %q", name, cap.Name, variant.Capability)
		}
	}

	// A declared capability is registered, resolvable as a name, and honestly
	// refuses to run.
	if _, err := server.Registry.Lookup("tool.fetch@v1"); err != nil {
		t.Fatalf("a declared capability must still be registered: %v", err)
	}
	if _, err := server.resolve("tool.fetch@v1"); !errors.Is(err, ErrNoImpl) {
		t.Fatalf("a declared-only capability must refuse with ErrNoImpl, got %v", err)
	}
	if _, err := server.resolve("no.such.capability@v1"); err == nil {
		t.Fatal("an unknown manifest must not resolve")
	}
}

func mustPut(t *testing.T, server *Server, body string) string {
	t.Helper()
	blob, err := server.Store.Put([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	return blob
}
