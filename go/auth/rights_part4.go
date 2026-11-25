package auth

import "fmt"

func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCaseBody3() {
	{
		__ractx.t3 = nil
		panic(_radf5c7c7dReturn)
	}
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCase4() bool {
	return __ractx.v1 == unlimitedBudget
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCaseBody5() {
	{
		__ractx.t3 = fmt.Errorf("permission escalation: child %s is unlimited (-1) but the parent limit is %d",
			__ractx.v0, __ractx.v2)
		panic(_radf5c7c7dReturn)
	}
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCase6() bool {
	return __ractx.v1 > __ractx.v2
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCaseBody7() {
	{
		__ractx.t3 = fmt.Errorf("permission escalation: %s %d exceeds the parent limit %d",
			__ractx.v0, __ractx.v1, __ractx.v2)
		panic(_radf5c7c7dReturn)
	}
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dSwitchEnd8() {
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCase9() {
	if __ractx._radf5c7c7dCase6() {
		__ractx._radf5c7c7dCaseBody7()
		return
	} else {
		__ractx._radf5c7c7dSwitchEnd8()
	}
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCase10() {
	if __ractx._radf5c7c7dCase4() {
		__ractx._radf5c7c7dCaseBody5()
		return
	} else {
		__ractx._radf5c7c7dCase9()
	}
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dCase11() {
	if __ractx._radf5c7c7dCase2() {
		__ractx._radf5c7c7dCaseBody3()
		return
	} else {
		__ractx._radf5c7c7dCase10()
	}
}
func (__ractx *_radf5c7c7dCtx) _radf5c7c7dSwitch1() {
	__ractx._radf5c7c7dCase11()
}
func (__ractx *_radf5c7c7dCtx) execute() {
	__ractx._radf5c7c7dSwitch1()
	{
		__ractx.t3 = nil
		panic(_radf5c7c7dReturn)
	}
}

var _radf5c7c7dReturn = &struct{}{}

type _radf5c7c7dLoop struct {
	id        int
	breakLoop bool
}

func _radf5c7c7dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radf5c7c7dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radf5c7c7dReturn {
		panic(value)
	}
}
func _radf5c7c7dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radf5c7c7dRecoverLoop(id, recover())
	}()
	fn()
	return
}
