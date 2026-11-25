package agent

import "strings"

func (__ractx *_ra939c515cCtx) _ra939c515cCase2() bool {
	return _ra939c515cAny(func() bool {
		return __ractx.t4 == "pending"
	}, func() bool {
		return __ractx.t4 == "todo"
	}, func() bool {
		return __ractx.t4 == "open"
	})
}
func (__ractx *_ra939c515cCtx) _ra939c515cCaseBody3() {
	{
		__ractx.t1, __ractx.t2 = "pending", true
		panic(_ra939c515cReturn)
	}
}
func (__ractx *_ra939c515cCtx) _ra939c515cCase4() bool {
	return _ra939c515cAny(func() bool {
		return __ractx.t4 == "in_progress"
	}, func() bool {
		return __ractx.t4 == "in-progress"
	}, func() bool {
		return __ractx.t4 == "doing"
	}, func() bool {
		return __ractx.t4 == "active"
	})
}
func (__ractx *_ra939c515cCtx) _ra939c515cCaseBody5() {
	{
		__ractx.t1, __ractx.t2 = "in_progress", true
		panic(_ra939c515cReturn)
	}
}
func (__ractx *_ra939c515cCtx) _ra939c515cCase6() bool {
	return _ra939c515cAny(func() bool {
		return __ractx.t4 == "done"
	}, func() bool {
		return __ractx.t4 == "completed"
	}, func() bool {
		return __ractx.t4 == "complete"
	}, func() bool {
		return __ractx.t4 == "finished"
	})
}
func (__ractx *_ra939c515cCtx) _ra939c515cCaseBody7() {
	{
		__ractx.t1, __ractx.t2 = "done", true
		panic(_ra939c515cReturn)
	}
}
func (__ractx *_ra939c515cCtx) _ra939c515cSwitchEnd8() {
}
func (__ractx *_ra939c515cCtx) _ra939c515cCase9() {
	if __ractx._ra939c515cCase6() {
		__ractx._ra939c515cCaseBody7()
		return
	} else {
		__ractx._ra939c515cSwitchEnd8()
	}
}
func (__ractx *_ra939c515cCtx) _ra939c515cCase10() {
	if __ractx._ra939c515cCase4() {
		__ractx._ra939c515cCaseBody5()
		return
	} else {
		__ractx._ra939c515cCase9()
	}
}
func (__ractx *_ra939c515cCtx) _ra939c515cCase11() {
	if __ractx._ra939c515cCase2() {
		__ractx._ra939c515cCaseBody3()
		return
	} else {
		__ractx._ra939c515cCase10()
	}
}
func (__ractx *_ra939c515cCtx) _ra939c515cSwitch1() {
	__ractx.t4 = strings.ToLower(strings.TrimSpace(__ractx.v0))
	__ractx._ra939c515cCase11()
}
func (__ractx *_ra939c515cCtx) execute() {
	__ractx._ra939c515cSwitch1()
	{
		__ractx.t1, __ractx.t2 = "", false
		panic(_ra939c515cReturn)
	}
}

var _ra939c515cReturn = &struct{}{}

type _ra939c515cLoop struct {
	id        int
	breakLoop bool
}
