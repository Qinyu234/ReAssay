package cases

import "fmt"

func (__ractx *_raff88a9faCtx) _raff88a9faThen16() {
	{
		__ractx.t1 = fmt.Errorf("%s: timeout_seconds must be between 10 and 900", __ractx.v0.ID)
		panic(_raff88a9faReturn)
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faIf14() {
	if __ractx._raff88a9faCond15() {
		__ractx._raff88a9faThen16()
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faCond18() bool {
	return len(__ractx.v0.Commands) > 0 && len(__ractx.v0.Variants) > 0
}
func (__ractx *_raff88a9faCtx) _raff88a9faThen19() {
	{
		__ractx.t1 = fmt.Errorf("%s: use commands or variants, not both", __ractx.v0.ID)
		panic(_raff88a9faReturn)
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faIf17() {
	if __ractx._raff88a9faCond18() {
		__ractx._raff88a9faThen19()
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faCond21() bool {
	return len(__ractx.v0.variants()) == 0
}
func (__ractx *_raff88a9faCtx) _raff88a9faThen22() {
	{
		__ractx.t1 = fmt.Errorf("%s: no commands", __ractx.v0.ID)
		panic(_raff88a9faReturn)
	}
}
func (__ractx *_raff88a9faCtx) _raff88a9faIf20() {
	if __ractx._raff88a9faCond21() {
		__ractx._raff88a9faThen22()
	}
}
func (__ractx *_raff88a9faCtx) execute() {
	__ractx._raff88a9faIf1()
	__ractx._raff88a9faIf4()
	__ractx._raff88a9faIf8()
	__ractx._raff88a9faIf11()
	__ractx._raff88a9faIf14()
	__ractx._raff88a9faIf17()
	__ractx._raff88a9faIf20()
	{
		__ractx.t1 = nil
		panic(_raff88a9faReturn)
	}
}

var _raff88a9faReturn = &struct{}{}

type _raff88a9faLoop struct {
	id        int
	breakLoop bool
}

func _raff88a9faRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raff88a9faRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raff88a9faReturn {
		panic(value)
	}
}
func _raff88a9faRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raff88a9faRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raff88a9faRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raff88a9faLoop)
	if !_raff88a9faLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raff88a9faLoopMatches(signal _raff88a9faLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
