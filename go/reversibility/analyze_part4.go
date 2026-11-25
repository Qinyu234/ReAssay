package reversibility

import "fmt"

func (__ractx *_rad48083ddCtx) _rad48083ddThen4() {
	__ractx._rad48083ddSwitch5()
}
func (__ractx *_rad48083ddCtx) _rad48083ddIf1() {
	__ractx._rad48083ddIfInit3()
	if __ractx._rad48083ddCond2() {
		__ractx._rad48083ddThen4()
	}
}
func (__ractx *_rad48083ddCtx) execute() {
	__ractx._rad48083ddIf1()
	{
		__ractx.t1, __ractx.t2 = Irreversible,
			fmt.Sprintf("unknown kind %q is not in the reversibility table; treating it as irreversible", __ractx.v0)
		panic(_rad48083ddReturn)
	}
}

var _rad48083ddReturn = &struct{}{}

type _rad48083ddLoop struct {
	id        int
	breakLoop bool
}

func _rad48083ddRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad48083ddRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad48083ddReturn {
		panic(value)
	}
}
func _rad48083ddRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad48083ddRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad48083ddRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad48083ddLoop)
	if !_rad48083ddLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad48083ddLoopMatches(signal _rad48083ddLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad48083ddAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad48083ddAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
