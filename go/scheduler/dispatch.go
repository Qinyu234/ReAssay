package scheduler

import (
	"context"
	"fmt"
	"time"
)

func (e *Engine) dispatch(ctx context.Context, task Task, index int, done chan<- taskResult) {
	__ractx := &_ra769be7efCtx{v0: e, v1: ctx, v2: task, v3: index, v4: done}
	defer func() {
		value := recover()
		_ra769be7efRecoverReturn(value)
	}()
	defer func() {
		_ra769be7efRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra769be7efCtx struct {
	v0     *Engine
	v1     context.Context
	v2     Task
	v3     int
	v4     chan<- taskResult
	v5     time.Time
	v6     context.Context
	v7     func()
	v8     any
	v9     error
	v10    string
	v11    bool
	defers []func()
}

func (__ractx *_ra769be7efCtx) _ra769be7efStep1() {
	__ractx.v5 = time.Now()
	__ractx.v6 = __ractx.v1
	__ractx.v7 = func() {
	}
}
func (__ractx *_ra769be7efCtx) _ra769be7efCond3() bool {
	return __ractx.v0.limits.TaskTimeout > 0
}
func (__ractx *_ra769be7efCtx) _ra769be7efStep5() {
	__ractx.v6, __ractx.v7 = context.WithTimeout(__ractx.v1, __ractx.v0.limits.TaskTimeout)
}
func (__ractx *_ra769be7efCtx) _ra769be7efThen4() {
	__ractx._ra769be7efStep5()
}
func (__ractx *_ra769be7efCtx) _ra769be7efIf2() {
	if __ractx._ra769be7efCond3() {
		__ractx._ra769be7efThen4()
	}
}
func (__ractx *_ra769be7efCtx) _ra769be7efStep6() {
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				__ractx.v9 = fmt.Errorf("scheduler: task %q panicked: %v", __ractx.v2.ID, recovered)
				__ractx.v8 = nil
			}
		}()
		if __ractx.v2.Run == nil {
			__ractx.v9 = fmt.Errorf("scheduler: task %q has no run function", __ractx.v2.ID)
			return
		}
		__ractx.v8, __ractx.v9 = __ractx.v2.Run(__ractx.v6)
	}()
}
func (__ractx *_ra769be7efCtx) _ra769be7efCond8() bool {
	return __ractx.v0.limits.MaxOutputBytes > 0
}
func (__ractx *_ra769be7efCtx) _ra769be7efCond11() bool {
	return __ractx.v11
}
func (__ractx *_ra769be7efCtx) _ra769be7efIfInit12() {
	__ractx.v10, __ractx.v11 = __ractx.v8.(string)
}
func (__ractx *_ra769be7efCtx) _ra769be7efStep14() {
	__ractx.v8 = CapOutput(__ractx.v10, __ractx.v0.limits.MaxOutputBytes)
}
func (__ractx *_ra769be7efCtx) _ra769be7efThen13() {
	__ractx._ra769be7efStep14()
}
func (__ractx *_ra769be7efCtx) _ra769be7efIf10() {
	__ractx._ra769be7efIfInit12()
	if __ractx._ra769be7efCond11() {
		__ractx._ra769be7efThen13()
	}
}
func (__ractx *_ra769be7efCtx) _ra769be7efThen9() {
	__ractx._ra769be7efIf10()
}
func (__ractx *_ra769be7efCtx) _ra769be7efIf7() {
	if __ractx._ra769be7efCond8() {
		__ractx._ra769be7efThen9()
	}
}
