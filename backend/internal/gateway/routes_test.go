package gateway

import (
	"sort"
	"testing"

	"github.com/reassay/reassay/internal/manifest"
)

// This file pins the routing table — the security kill-zone — in BOTH directions
// for every rule: a permitted call must pass AND the mirror-image call must fail.
// A one-directional test here would let a mutation that widens a plane survive.

// TestRoutingTableMatchesManifest asserts the table is derived, not hand-written:
// every manifest method is routable and every routable method is contracted.
func TestRoutingTableMatchesManifest(t *testing.T) {
	r := NewRoutes()
	var got, want []string
	for _, route := range r.All() {
		got = append(got, route.Method)
	}
	for _, name := range manifest.Names() {
		want = append(want, name)
	}
	sort.Strings(got)
	sort.Strings(want)
	if len(got) != len(want) {
		t.Fatalf("route count %d != manifest count %d\n got=%v\nwant=%v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("route set differs at %d: got %q want %q", i, got[i], want[i])
		}
	}
}

// TestPlaneAssignmentIsPinned states the expected plane of every method explicitly,
// so a generator change cannot silently move a method across the boundary.
func TestPlaneAssignmentIsPinned(t *testing.T) {
	// The three agent-plane methods are exactly those whose contract signature
	// carries principal_token: eh.fork, eh.rollback_to, context.append,
	// context.send.
	wantAgent := []string{"context.append", "context.send", "eh.fork", "eh.rollback_to"}
	r := NewRoutes()
	gotAgent := r.AgentMethods()
	sort.Strings(wantAgent)
	if len(gotAgent) != len(wantAgent) {
		t.Fatalf("agent-plane methods = %v, want %v", gotAgent, wantAgent)
	}
	for i := range wantAgent {
		if gotAgent[i] != wantAgent[i] {
			t.Fatalf("agent-plane set differs at %d: got %q want %q", i, gotAgent[i], wantAgent[i])
		}
	}
	// Every other method must be human-plane: this is the both-directions half.
	for _, route := range r.All() {
		isAgent := false
		for _, a := range wantAgent {
			if route.Method == a {
				isAgent = true
			}
		}
		wantPlane := PlaneHuman
		if isAgent {
			wantPlane = PlaneAgent
		}
		if route.Plane != wantPlane {
			t.Errorf("%s: plane = %v, want %v", route.Method, route.Plane, wantPlane)
		}
	}
}

// TestUnknownMethodIsNotRoutable asserts an absent method has no default plane. A
// "default to human" mutation would let an agent-reachable-looking name inherit the
// weaker gate, so this must fail closed.
func TestUnknownMethodIsNotRoutable(t *testing.T) {
	r := NewRoutes()
	absent := []string{"", "eh.query2", "EH.QUERY", "eh.query ", " tools/list", "meta.", "fs_cat\x00"}
	for _, name := range absent {
		if _, ok := r.Lookup(name); ok {
			t.Errorf("Lookup(%q) succeeded; an unknown method must not be routable", name)
		}
	}
	// The positive control: the real name, byte-identical, IS routable.
	if route, ok := r.Lookup("eh.query"); !ok || route.Plane != PlaneHuman {
		t.Fatalf("Lookup(eh.query) = %v, %v; want human, true", route.Plane, ok)
	}
}
