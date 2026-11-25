package scheduler

import (
	"context"
	"fmt"
	"time"
)

func (e *Engine) dispatch(ctx context.Context, task Task, index int, done chan<- taskResult) {
	started := time.Now()
	taskContext := ctx
	cancel := func() {}
	if e.limits.TaskTimeout > 0 {
		taskContext, cancel = context.WithTimeout(ctx, e.limits.TaskTimeout)
	}
	defer cancel()
	var value any
	var err error
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("scheduler: task %q panicked: %v", task.ID, recovered)
				value = nil
			}
		}()
		if task.Run == nil {
			err = fmt.Errorf("scheduler: task %q has no run function", task.ID)
			return
		}
		value, err = task.Run(taskContext)
	}()
	if e.limits.MaxOutputBytes > 0 {
		if text, ok := value.(string); ok {
			value = CapOutput(text, e.limits.MaxOutputBytes)
		}
	}
	done <- taskResult{index: index, value: value, err: err, started: started, ended: time.Now()}
}
