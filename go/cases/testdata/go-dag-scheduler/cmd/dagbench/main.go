package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"dagbench/dag"
)

func main() {
	limit := flag.Int("limit", 4, "maximum concurrent nodes")
	flag.Parse()
	graph := dag.NewGraph()
	for _, name := range []string{"read", "normalize", "enrich", "write"} {
		if err := graph.AddNode(name); err != nil {
			fail(err)
		}
	}
	for _, edge := range [][2]string{{"normalize", "read"}, {"enrich", "normalize"}, {"write", "enrich"}} {
		if err := graph.AddEdge(edge[0], edge[1]); err != nil {
			fail(err)
		}
	}
	results, err := dag.Execute(context.Background(), graph, *limit, func(_ context.Context, name string) (any, error) {
		return name + ":done", nil
	})
	if err != nil {
		fail(err)
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(results); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
