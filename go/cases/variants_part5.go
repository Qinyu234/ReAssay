package cases

import "fmt"

func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eThen23() {
	{
		__ractx.t3 = fmt.Errorf("%s: only the optional TypeScript compiler may be optional", __ractx.v0.ID)
		panic(_ra9bea1a3eReturn)
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eIf21() {
	if __ractx._ra9bea1a3eCond22() {
		__ractx._ra9bea1a3eThen23()
	}
}
func (__ractx *_ra9bea1a3eCtx) execute() {
	__ractx._ra9bea1a3eIf1()
	__ractx._ra9bea1a3eIf4()
	__ractx._ra9bea1a3eStep7()
	__ractx._ra9bea1a3eIf8()
	__ractx._ra9bea1a3eIf11()
	__ractx._ra9bea1a3eRange15()
	__ractx._ra9bea1a3eIf21()
	{
		__ractx.t3 = nil
		panic(_ra9bea1a3eReturn)
	}
}

var _ra9bea1a3eReturn = &struct{}{}

type _ra9bea1a3eLoop struct {
	id        int
	breakLoop bool
}

func _ra9bea1a3eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9bea1a3eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9bea1a3eReturn {
		panic(value)
	}
}
func _ra9bea1a3eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9bea1a3eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9bea1a3eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9bea1a3eLoop)
	if !_ra9bea1a3eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9bea1a3eLoopMatches(signal _ra9bea1a3eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9bea1a3eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9bea1a3eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
