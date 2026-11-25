package dag

import (
	"strings"
	"testing"
)

func TestGraphValidation(t *testing.T) {
	graph := NewGraph()
	for _, name := range []string{"extract", "transform", "load"} {
		if err := graph.AddNode(name); err != nil {
			t.Fatal(err)
		}
	}
	if err := graph.AddEdge("transform", "extract"); err != nil {
		t.Fatal(err)
	}
	if err := graph.AddEdge("load", "transform"); err != nil {
		t.Fatal(err)
	}
	if err := graph.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := graph.Nodes(); strings.Join(got, ",") != "extract,load,transform" {
		t.Fatalf("unexpected sorted nodes: %v", got)
	}
	if err := graph.AddEdge("load", "extract"); err != nil {
		t.Fatal(err)
	}
	if err := graph.AddEdge("load", "extract"); err != nil {
		t.Fatalf("duplicate edge should be idempotent: %v", err)
	}
	if got := len(graph.Dependencies("load")); got != 2 {
		t.Fatalf("expected two dependencies, got %d", got)
	}
}

func TestGraphRejectsMissingNodesAndCycles(t *testing.T) {
	graph := NewGraph()
	if err := graph.AddNode("a"); err != nil {
		t.Fatal(err)
	}
	if err := graph.AddNode(""); err == nil {
		t.Fatal("empty node name was accepted")
	}
	if err := graph.AddNode("a"); err == nil {
		t.Fatal("duplicate node was accepted")
	}
	if err := graph.AddEdge("a", "missing"); err == nil {
		t.Fatal("missing dependency was accepted")
	}
	if err := graph.AddNode("b"); err != nil {
		t.Fatal(err)
	}
	if err := graph.AddEdge("a", "b"); err != nil {
		t.Fatal(err)
	}
	if err := graph.AddEdge("b", "a"); err != nil {
		t.Fatal(err)
	}
	if err := graph.Validate(); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("expected cycle error, got %v", err)
	}
}
