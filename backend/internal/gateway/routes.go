package gateway

import (
	"fmt"
	"sort"

	"github.com/reassay/reassay/internal/manifest"
)

// This file is the method→plane routing table: the security kill-zone. It is
// derived from the manifest (itself generated from api_contract.md), so the
// contract is the only place a method's plane can be widened.
//
// invariant: a method is routable only if the manifest names it. There is no
// default plane — an unknown method is refused before any credential is looked
// at, so a new contract method cannot accidentally inherit the weaker plane.
//
// SAFETY: PlaneAgent methods are authorised by the agent's principal_token and
// must never be reachable with the admin token; PlaneHuman methods are the
// reverse. route() is the only function allowed to decide this, and every branch
// is asserted in both directions by routes_test.go.

// Plane is the credential plane a method belongs to.
type Plane int

const (
	// PlaneUnknown is the zero value: no method owns this name. It must never be
	// used for dispatch — route() returns an error instead.
	PlaneUnknown Plane = iota
	// PlaneHuman methods require the per-boot admin token (meta_*, approvals,
	// workspace listing, session reads, fs reads from the UI).
	PlaneHuman
	// PlaneAgent methods require a principal_token, passed through to the backend
	// for exec-ticket consumption. The gateway never interprets it.
	PlaneAgent
)

// String renders the plane for logs and error details.
func (p Plane) String() string {
	switch p {
	case PlaneHuman:
		return manifest.PlaneHuman
	case PlaneAgent:
		return manifest.PlaneAgent
	default:
		return "unknown"
	}
}

// Route is one dispatch-table entry.
type Route struct {
	Method string
	Plane  Plane
}

// Routes is the routing table: immutable at boot, extended only through
// Router.Register (the MCP adapter seam).
type Routes struct {
	byMethod map[string]Route
	ordered  []Route
}

// NewRoutes builds the routing table from the embedded manifest.
//
// A manifest entry whose plane is outside the closed set is an internal
// invariant violation (the generator emits only human/agent), so it panics with
// the invariant named rather than silently downgrading to human.
func NewRoutes() *Routes {
	tools := manifest.Tools()
	if len(tools) == 0 {
		panic("gateway: invariant violated: embedded manifest is empty or unparsable")
	}
	r := &Routes{byMethod: make(map[string]Route, len(tools)), ordered: make([]Route, 0, len(tools))}
	for _, t := range tools {
		plane, ok := planeFromManifest(t.Plane)
		if !ok {
			panic("gateway: invariant violated: manifest plane " + t.Plane + " for method " + t.Name + " is outside {human,agent}")
		}
		route := Route{Method: t.Name, Plane: plane}
		r.byMethod[t.Name] = route
		r.ordered = append(r.ordered, route)
	}
	sort.Slice(r.ordered, func(i, j int) bool { return r.ordered[i].Method < r.ordered[j].Method })
	return r
}

// planeFromManifest maps the manifest's string plane onto the internal type.
func planeFromManifest(s string) (Plane, bool) {
	switch s {
	case manifest.PlaneHuman:
		return PlaneHuman, true
	case manifest.PlaneAgent:
		return PlaneAgent, true
	default:
		return PlaneUnknown, false
	}
}

// Lookup returns the route for a method.
func (r *Routes) Lookup(method string) (Route, bool) {
	route, ok := r.byMethod[method]
	return route, ok
}

// All returns every route, sorted by method name, for boot-time logging and the
// tools/list response.
func (r *Routes) All() []Route {
	out := make([]Route, len(r.ordered))
	copy(out, r.ordered)
	return out
}

// AgentMethods returns the agent-plane method names, sorted. Used by tests and by
// the README's routing table.
func (r *Routes) AgentMethods() []string {
	var out []string
	for _, route := range r.ordered {
		if route.Plane == PlaneAgent {
			out = append(out, route.Method)
		}
	}
	return out
}

// HumanMethods returns the human-plane method names, sorted.
func (r *Routes) HumanMethods() []string {
	var out []string
	for _, route := range r.ordered {
		if route.Plane == PlaneHuman {
			out = append(out, route.Method)
		}
	}
	return out
}

// String renders the table for a one-line boot log.
func (r *Routes) String() string {
	return fmt.Sprintf("routes: %d human, %d agent", len(r.HumanMethods()), len(r.AgentMethods()))
}

// add installs a runtime-registered route. It is unexported so only Router can
// extend the table, and it keeps the sorted order intact.
func (r *Routes) add(route Route) {
	if _, exists := r.byMethod[route.Method]; exists {
		return
	}
	r.byMethod[route.Method] = route
	r.ordered = append(r.ordered, route)
	sort.Slice(r.ordered, func(i, j int) bool { return r.ordered[i].Method < r.ordered[j].Method })
}
