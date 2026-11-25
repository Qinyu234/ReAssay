package dag

import "context"

func (e *execution) dispatch() {
	if e.firstErr != nil {
		return
	}
	for len(e.ready) > 0 && e.running < e.limit {
		name := e.ready[0]
		e.ready = e.ready[1:]
		e.launch(name)
	}
}

func (e *execution) launch(name string) {
	e.running++
	go func() {
		value, err := e.task(e.runCtx, name)
		e.completions <- completion{name: name, value: value, err: err}
	}()
}

func (e *execution) waitNext() {
	select {
	case <-e.ctx.Done():
		if e.firstErr == nil {
			e.firstErr = context.Cause(e.ctx)
		}
		e.cancel(e.firstErr)
	case done := <-e.completions:
		e.accept(done)
	}
}
