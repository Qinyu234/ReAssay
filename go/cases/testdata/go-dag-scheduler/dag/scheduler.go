package dag

import (
	"context"
	"fmt"
)

type Task func(context.Context, string) (any, error)

func Execute(ctx context.Context, graph *Graph, limit int, task Task) (map[string]any, error) {
	if graph == nil {
		return nil, fmt.Errorf("graph cannot be nil")
	}
	if task == nil {
		return nil, fmt.Errorf("task cannot be nil")
	}
	if limit < 1 {
		return nil, fmt.Errorf("concurrency limit must be positive")
	}
	if err := graph.Validate(); err != nil {
		return nil, err
	}
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	execution := newExecution(ctx, graph, limit, task)
	defer execution.cancel(nil)
	for execution.finished < len(execution.nodes) {
		execution.dispatch()
		if execution.running == 0 {
			break
		}
		execution.waitNext()
	}
	return execution.outcome()
}
