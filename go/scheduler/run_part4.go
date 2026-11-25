package scheduler

import "context"

func _ra5a3d2a17RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5a3d2a17Return {
		panic(value)
	}
}
func _ra5a3d2a17RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5a3d2a17RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5a3d2a17RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5a3d2a17Loop)
	if !_ra5a3d2a17LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5a3d2a17LoopMatches(signal _ra5a3d2a17Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5a3d2a17All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5a3d2a17Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (e *Engine) runReady(ctx context.Context, state *runState) {
	for state.finished < state.limit {
		if ctx.Err() != nil {
			state.cancelled = true
		}
		for _raAll(func() bool {
			return !state.cancelled
		}, func() bool {
			return state.running < e.limits.MaxParallel
		}, func() bool {
			return len(state.ready) > 0
		}) {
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
	s.outcomes[result.index] = Outcome{Index: result.index,
		Value: result.value, Err: result.err, Started: result.started, Ended: result.ended}
	for _, dependent := range s.dependents[result.index] {
		s.dependencies[dependent]--
		if s.dependencies[dependent] == 0 {
			s.ready = append(s.ready, dependent)
		}
	}
}
func (s *runState) fillUnscheduled(ctx context.Context) {
	__ractx := &_ra10fcced5Ctx{v0: s, v1: ctx}
	defer func() {
		value := recover()
		_ra10fcced5RecoverReturn(value)
	}()
	defer func() {
		_ra10fcced5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra10fcced5Ctx struct {
	v0     *runState
	v1     context.Context
	v2     int
	v3     error
	defers []func()
}
