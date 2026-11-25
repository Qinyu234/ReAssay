package scheduler

import (
	"context"
	"fmt"
)

type runState struct {
	tasks        []Task
	outcomes     []Outcome
	dependencies []int
	dependents   [][]int
	ready        []int
	done         chan taskResult
	limit        int
	running      int
	finished     int
	cancelled    bool
	cancelSignal <-chan struct{}
}

func (e *Engine) Run(ctx context.Context, tasks []Task) []Outcome {
	if ctx == nil {
		ctx = context.Background()
	}
	outcomes := make([]Outcome, len(tasks))
	for index := range outcomes {
		outcomes[index].Index = index
	}
	limit := len(tasks)
	if e.limits.MaxTasks > 0 && limit > e.limits.MaxTasks {
		limit = e.limits.MaxTasks
		for index := limit; index < len(tasks); index++ {
			outcomes[index].Err = ErrMaxTasks
		}
	}
	if limit == 0 {
		return outcomes
	}
	if err := ctx.Err(); err != nil {
		for index := 0; index < limit; index++ {
			outcomes[index].Err = err
		}
		return outcomes
	}
	dependencies, dependents := graph(tasks[:limit])
	ready := make([]int, 0, limit)
	for index, count := range dependencies {
		if count == 0 {
			ready = append(ready, index)
		}
	}
	state := &runState{
		tasks: tasks, outcomes: outcomes, dependencies: dependencies, dependents: dependents,
		ready: ready, done: make(chan taskResult, limit), limit: limit, cancelSignal: ctx.Done(),
	}
	e.runReady(ctx, state)
	state.fillUnscheduled(ctx)
	return outcomes
}

func (e *Engine) runReady(ctx context.Context, state *runState) {
	for state.finished < state.limit {
		if ctx.Err() != nil {
			state.cancelled = true
		}
		for !state.cancelled && state.running < e.limits.MaxParallel && len(state.ready) > 0 {
			index := state.ready[0]
			state.ready = state.ready[1:]
			state.running++
			go e.dispatch(ctx, state.tasks[index], index, state.done)
		}
		if state.running == 0 {
			break
		}
		select {
		case result := <-state.done:
			state.running--
			state.finished++
			state.record(result)
		case <-state.cancelSignal:
			state.cancelled = true
			state.cancelSignal = nil
		}
	}
}

func (s *runState) record(result taskResult) {
	s.outcomes[result.index] = Outcome{
		Index: result.index, Value: result.value, Err: result.err,
		Started: result.started, Ended: result.ended,
	}
	for _, dependent := range s.dependents[result.index] {
		s.dependencies[dependent]--
		if s.dependencies[dependent] == 0 {
			s.ready = append(s.ready, dependent)
		}
	}
}

func (s *runState) fillUnscheduled(ctx context.Context) {
	for index := 0; index < s.limit; index++ {
		if !s.outcomes[index].Started.IsZero() || s.outcomes[index].Err != nil {
			continue
		}
		if err := ctx.Err(); err != nil {
			s.outcomes[index].Err = err
		} else {
			s.outcomes[index].Err = fmt.Errorf("scheduler: task %q was not scheduled", s.tasks[index].ID)
		}
	}
}
