package main

import (
	"strings"
	"testing"
)

// A grant's scope was declared and never read, which made "the permission has a
// range" a claim in the docs and nowhere in the code. These tests make the range
// real: prefixes, the whole world, and every key a single call touches.

func TestGrantScopeCoversPrefixesAndTheWorld(t *testing.T) {
	cases := []struct {
		name   string
		scopes []string
		paths  []string
		want   bool
	}{
		{"no scope declared", nil, []string{"any/path"}, true},
		{"empty scope list", []string{}, []string{"any/path"}, true},
		{"the whole world", []string{"**"}, []string{"a", "b/c"}, true},
		{"directory prefix", []string{"docs"}, []string{"docs/a.md", "docs/x/y.md"}, true},
		{"trailing slash", []string{"docs/"}, []string{"docs/a.md"}, true},
		{"exact key", []string{"a.md"}, []string{"a.md"}, true},
		{"outside", []string{"docs"}, []string{"go/a.go"}, false},
		{"a sibling prefix is not inside", []string{"docs"}, []string{"docsx/a"}, false},
		{"one key outside fails the call", []string{"docs"}, []string{"docs/a", "go/b"}, false},
		{"nothing to check", []string{"docs"}, nil, true},
	}
	for _, tc := range cases {
		grant := Grant{Paths: tc.scopes}
		if got := grant.Covers(tc.paths); got != tc.want {
			t.Fatalf("%s: covers(%v) with scope %v = %v, want %v",
				tc.name, tc.paths, tc.scopes, got, tc.want)
		}
	}
}

// TestScopeRefusesAWriteOutsideTheGrant drives it through the executor: the refusal
// is a denial with its own class, because the grant exists and is current — it just
// does not cover this key.
func TestScopeRefusesAWriteOutsideTheGrant(t *testing.T) {
	server := newGrantlessServer(t)
	if err := server.Journal.Append(Grant{
		V: FormatVersion, Kind: KindGrant, GrantID: "g-docs", User: "local",
		Capability: CapabilityWrite, Version: "write@v1", Paths: []string{"docs"},
		IssuedBy: "human:test", IssuedAt: 0,
	}); err != nil {
		t.Fatal(err)
	}

	outside, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
	}, "", []string{"go/x.go", "x"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if outside.Effect != EffectDeny {
		t.Fatalf("a write outside the granted directory must be denied, got %+v", outside)
	}
	if outside.Code != string(DenialScope) {
		t.Fatalf("the denial class must be scope, got %q", outside.Code)
	}
	if !strings.Contains(outside.Detail, "docs") {
		t.Fatalf("the denial must name the scope that refused it, got %q", outside.Detail)
	}

	inside, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
	}, "", []string{"docs/a.md", "hi"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !inside.Permitted() {
		t.Fatalf("a write inside the granted directory must be permitted, got %+v", inside)
	}
}

// TestScopeChecksEveryKeyTheCapabilityTouches is the reason Capability.Targets
// exists: a move writes two names, and a scope that covered only the source would
// let it write anywhere.
func TestScopeChecksEveryKeyTheCapabilityTouches(t *testing.T) {
	server := newGrantlessServer(t)
	if err := server.Journal.Append(Grant{
		V: FormatVersion, Kind: KindGrant, GrantID: "g-one-name", User: "local",
		Capability: "move_path", Version: "move_path@v1", Paths: []string{"a.md"},
		IssuedBy: "human:test", IssuedAt: 0,
	}); err != nil {
		t.Fatal(err)
	}

	out, err := server.invoke(Invocation{
		User: "local", Capability: "move_path", Manifest: "move_path@v1",
	}, "", []string{"a.md", "b.md"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Effect != EffectDeny || out.Code != string(DenialScope) {
		t.Fatalf("a move to a name outside the scope must be a scope denial, got %+v", out)
	}
	// The record names both keys, because the capability said so before anything
	// ran — not because the caller guessed.
	commands := server.Journal.Commands()
	last := commands[len(commands)-1]
	if len(last.Paths) != 2 || last.Paths[0] != "a.md" || last.Paths[1] != "b.md" {
		t.Fatalf("the record must name every key the call would touch, got %v", last.Paths)
	}
}
