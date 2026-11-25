package dag

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func diamond() *Graph {
	graph := NewGraph()
	for _, name := range []string{"root", "left", "right", "join"} {
		if err := graph.AddNode(name); err != nil {
			panic(err)
		}
	}
	for _, edge := range [][2]string{{"left", "root"}, {"right", "root"}, {"join", "left"}, {"join", "right"}} {
		if err := graph.AddEdge(edge[0], edge[1]); err != nil {
			panic(err)
		}
	}
	return graph
}
func TestExecuteRespectsDependencies(t *testing.T) {
	graph := diamond()
	var mu sync.Mutex
	done := make(map[string]bool)
	results, err := Execute(context.Background(), graph, 2, func(_ context.Context, name string) (any, error) {
		mu.Lock()
		defer mu.Unlock()
		for _, dependency := range graph.Dependencies(name) {
			if !done[dependency] {
				return nil, fmt.Errorf("%s started before %s", name, dependency)
			}
		}
		done[name] = true
		return stringsUpper(name), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if results["join"] != "JOIN" || len(results) != 4 {
		t.Fatalf("unexpected results: %v", results)
	}
}
func stringsUpper(value string) string {
	output := []byte(value)
	for index, character := range output {
		if character >= 'a' && character <= 'z' {
			output[index] = character - 'a' + 'A'
		}
	}
	return string(output)
}
func TestExecuteBoundsConcurrency(t *testing.T) {
	graph := NewGraph()
	for _, name := range []string{"a", "b", "c", "d"} {
		if err := graph.AddNode(name); err != nil {
			t.Fatal(err)
		}
	}
	started := make(chan string, 4)
	release := make(chan struct{})
	var current atomic.Int32
	var maximum atomic.Int32
	type outcome struct {
		results map[string]any
		err     error
	}
	finished := make(chan outcome, 1)
	go func() {
		results, err := Execute(context.Background(), graph, 2, func(ctx context.Context, name string) (any, error) {
			value := current.Add(1)
			for {
				previous := maximum.Load()
				if value <= previous || maximum.CompareAndSwap(previous, value) {
					break
				}
			}
			started <- name
			select {
			case <-release:
			case <-ctx.Done():
				current.Add(-1)
				return nil, ctx.Err()
			}
			current.Add(-1)
			return name, nil
		})
		finished <- outcome{results: results, err: err}
	}()
	first := <-started
	second := <-started
	if first == second {
		t.Fatalf("same node started twice: %q", first)
	}
	select {
	case third := <-started:
		t.Fatalf("concurrency limit exceeded by %q", third)
	default:
	}
	close(release)
	result := <-finished
	if result.err != nil {
		t.Fatal(result.err)
	}
	if got := maximum.Load(); got != 2 {
		t.Fatalf("expected maximum concurrency 2, got %d", got)
	}
	if len(result.results) != 4 {
		t.Fatalf("expected four results, got %v", result.results)
	}
}
