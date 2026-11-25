package scheduler

import "context"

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

func (e *Engine) Run(ctx context.Context, tasks []Task) (result1 []Outcome) {
	__ractx := &_ra5a3d2a17Ctx{v0: e, v1: ctx, v2: tasks}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra5a3d2a17RecoverReturn(value)
	}()
	defer func() {
		_ra5a3d2a17RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5a3d2a17Ctx struct {
	v0     *Engine
	v1     context.Context
	v2     []Task
	t3     []Outcome
	v4     []Outcome
	v5     int
	v6     int
	v7     int
	v8     error
	v9     int
	v10    []int
	v11    [][]int
	v12    []int
	v13    int
	v14    int
	v15    *runState
	defers []func()
	t17    []Outcome
	t18    []int
}

func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Cond2() bool {
	return __ractx.v1 == nil
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step4() {
	__ractx.v1 = context.Background()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Then3() {
	__ractx._ra5a3d2a17Step4()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17If1() {
	if __ractx._ra5a3d2a17Cond2() {
		__ractx._ra5a3d2a17Then3()
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step5() {
	__ractx.v4 = make([]Outcome, len(__ractx.v2))
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17RangeValue7() {
	__ractx.t17 = __ractx.v4
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step9() {
	__ractx.v4[__ractx.v5].Index = __ractx.v5
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Loop8() {
	__ractx._ra5a3d2a17Step9()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Range6() {
	__ractx._ra5a3d2a17RangeValue7()
	for __ractx.v5 = range __ractx.t17 {
		if _ra5a3d2a17RunLoop(1, func() {
			__ractx._ra5a3d2a17Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step10() {
	__ractx.v6 = len(__ractx.v2)
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Cond12() bool {
	return __ractx.v0.limits.MaxTasks > 0 && __ractx.v6 > __ractx.v0.limits.MaxTasks
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step14() {
	__ractx.v6 = __ractx.v0.limits.MaxTasks
}
