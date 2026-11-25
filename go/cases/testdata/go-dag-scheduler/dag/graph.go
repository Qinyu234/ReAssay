package dag

import (
	"fmt"
	"sort"
)

type Graph struct {
	nodes        map[string]struct{}
	dependencies map[string][]string
}

func NewGraph() *Graph {
	return &Graph{
		nodes:        make(map[string]struct{}),
		dependencies: make(map[string][]string),
	}
}

func (g *Graph) AddNode(name string) error {
	if name == "" {
		return fmt.Errorf("node name cannot be empty")
	}
	if _, exists := g.nodes[name]; exists {
		return fmt.Errorf("duplicate node %q", name)
	}
	g.nodes[name] = struct{}{}
	g.dependencies[name] = nil
	return nil
}

func (g *Graph) AddEdge(node, dependency string) error {
	if _, exists := g.nodes[node]; !exists {
		return fmt.Errorf("unknown node %q", node)
	}
	if _, exists := g.nodes[dependency]; !exists {
		return fmt.Errorf("unknown dependency %q", dependency)
	}
	for _, existing := range g.dependencies[node] {
		if existing == dependency {
			return nil
		}
	}
	g.dependencies[node] = append(g.dependencies[node], dependency)
	sort.Strings(g.dependencies[node])
	return nil
}

func (g *Graph) Nodes() []string {
	nodes := make([]string, 0, len(g.nodes))
	for name := range g.nodes {
		nodes = append(nodes, name)
	}
	sort.Strings(nodes)
	return nodes
}

func (g *Graph) Dependencies(name string) []string {
	return append([]string(nil), g.dependencies[name]...)
}
