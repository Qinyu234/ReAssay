package gateway

import (
	"fmt"
	"sort"

	"github.com/reassay/reassay/internal/manifest"
)

// SAFETY: PlaneAgent methods are authorised by the agent's principal_token and

type Plane int

const (
	PlaneUnknown Plane = iota

	PlaneHuman

	PlaneAgent
)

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

type Route struct {
	Method string
	Plane  Plane
}

type Routes struct {
	byMethod map[string]Route
	ordered  []Route
}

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

func (r *Routes) Lookup(method string) (Route, bool) {
	route, ok := r.byMethod[method]
	return route, ok
}

func (r *Routes) All() []Route {
	out := make([]Route, len(r.ordered))
	copy(out, r.ordered)
	return out
}

func (r *Routes) AgentMethods() []string {
	var out []string
	for _, route := range r.ordered {
		if route.Plane == PlaneAgent {
			out = append(out, route.Method)
		}
	}
	return out
}

func (r *Routes) HumanMethods() []string {
	var out []string
	for _, route := range r.ordered {
		if route.Plane == PlaneHuman {
			out = append(out, route.Method)
		}
	}
	return out
}

func (r *Routes) String() string {
	return fmt.Sprintf("routes: %d human, %d agent", len(r.HumanMethods()), len(r.AgentMethods()))
}
