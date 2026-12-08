package gateway

import (
	"sort"
	"testing"

	"github.com/reassay/reassay/internal/manifest"
)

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

func TestPlaneAssignmentIsPinned(t *testing.T) {

	wantAgent := []string{"context.append", "context.send", "history.fork", "history.rollback_to"}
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

func TestUnknownMethodIsNotRoutable(t *testing.T) {
	r := NewRoutes()
	absent := []string{"", "history.query2", "HISTORY.QUERY", "history.query ", " tools/list", "meta.", "fs_cat\x00"}
	for _, name := range absent {
		if _, ok := r.Lookup(name); ok {
			t.Errorf("Lookup(%q) succeeded; an unknown method must not be routable", name)
		}
	}

	if route, ok := r.Lookup("history.query"); !ok || route.Plane != PlaneHuman {
		t.Fatalf("Lookup(history.query) = %v, %v; want human, true", route.Plane, ok)
	}
}
