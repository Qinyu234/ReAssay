package scheduler

func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17If24() {
	__ractx._ra5a3d2a17IfInit26()
	if __ractx._ra5a3d2a17Cond25() {
		__ractx._ra5a3d2a17Then27()
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step34() {
	__ractx.v10, __ractx.v11 = graph(__ractx.v2[:__ractx.v6])
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step35() {
	__ractx.v12 = make([]int, 0, __ractx.v6)
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17RangeValue37() {
	__ractx.t18 = __ractx.v10
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Cond40() bool {
	return __ractx.v14 == 0
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step42() {
	__ractx.v12 = append(__ractx.v12, __ractx.v13)
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Then41() {
	__ractx._ra5a3d2a17Step42()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17If39() {
	if __ractx._ra5a3d2a17Cond40() {
		__ractx._ra5a3d2a17Then41()
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Loop38() {
	__ractx._ra5a3d2a17If39()
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Range36() {
	__ractx._ra5a3d2a17RangeValue37()
	for __ractx.v13, __ractx.v14 = range __ractx.t18 {
		if _ra5a3d2a17RunLoop(4, func() {
			__ractx._ra5a3d2a17Loop38()
		}) {
			return
		}
	}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step43() {
	__ractx.v15 = &runState{tasks: __ractx.v2, outcomes: __ractx.v4,
		dependencies: __ractx.v10, dependents: __ractx.v11,
		ready: __ractx.v12, done: make(chan taskResult, __ractx.v6), limit: __ractx.v6, cancelSignal: __ractx.v1.Done()}
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step44() {
	__ractx.v0.runReady(__ractx.v1, __ractx.v15)
}
func (__ractx *_ra5a3d2a17Ctx) _ra5a3d2a17Step45() {
	__ractx.v15.fillUnscheduled(__ractx.v1)
}
func (__ractx *_ra5a3d2a17Ctx) execute() {
	__ractx._ra5a3d2a17If1()
	__ractx._ra5a3d2a17Step5()
	__ractx._ra5a3d2a17Range6()
	__ractx._ra5a3d2a17Step10()
	__ractx._ra5a3d2a17If11()
	__ractx._ra5a3d2a17If21()
	__ractx._ra5a3d2a17If24()
	__ractx._ra5a3d2a17Step34()
	__ractx._ra5a3d2a17Step35()
	__ractx._ra5a3d2a17Range36()
	__ractx._ra5a3d2a17Step43()
	__ractx._ra5a3d2a17Step44()
	__ractx._ra5a3d2a17Step45()
	{
		__ractx.t3 = __ractx.v4
		panic(_ra5a3d2a17Return)
	}
}

var _ra5a3d2a17Return = &struct{}{}

type _ra5a3d2a17Loop struct {
	id        int
	breakLoop bool
}

func _ra5a3d2a17RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
