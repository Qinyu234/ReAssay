package dag

import (
	"context"
	"sort"
)

type completion struct {
	name  string
	value any
	err   error
}

type execution struct {
	ctx         context.Context
	runCtx      context.Context
	cancel      context.CancelCauseFunc
	graph       *Graph
	task        Task
	limit       int
	nodes       []string
	indegree    map[string]int
	children    map[string][]string
	ready       []string
	results     map[string]any
	completions chan completion
	running     int
	finished    int
	firstErr    error
}

func newExecution(ctx context.Context, graph *Graph, limit int, task Task) *execution {
	runCtx, cancel := context.WithCancelCause(ctx)
	e := &execution{
		ctx: ctx, runCtx: runCtx, cancel: cancel, graph: graph, task: task, limit: limit,
		nodes: graph.Nodes(), indegree: make(map[string]int),
		children: make(map[string][]string), results: make(map[string]any),
		completions: make(chan completion, len(graph.Nodes())),
	}
	e.buildDependencies()
	return e
}

func (e *execution) buildDependencies() {
	for _, name := range e.nodes {
		e.indegree[name] = len(e.graph.dependencies[name])
		for _, dependency := range e.graph.dependencies[name] {
			e.children[dependency] = append(e.children[dependency], name)
		}
		sort.Strings(e.children[name])
		if e.indegree[name] == 0 {
			e.ready = append(e.ready, name)
		}
	}
}
