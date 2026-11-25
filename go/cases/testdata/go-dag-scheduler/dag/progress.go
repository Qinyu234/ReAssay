package dag

import (
	"fmt"
	"sort"
)

func (e *execution) accept(done completion) {
	e.running--
	e.finished++
	if done.err != nil {
		if e.firstErr == nil {
			e.firstErr = done.err
			e.cancel(done.err)
		}
		return
	}
	e.results[done.name] = done.value
	for _, child := range e.children[done.name] {
		e.indegree[child]--
		if e.indegree[child] == 0 && e.firstErr == nil {
			e.ready = append(e.ready, child)
		}
	}
	sort.Strings(e.ready)
}

func (e *execution) outcome() (map[string]any, error) {
	if e.firstErr != nil {
		return nil, e.firstErr
	}
	if e.finished != len(e.nodes) {
		return nil, fmt.Errorf("scheduler stopped before completing the graph")
	}
	return e.results, nil
}
