package cases

import "os"

func (__ractx *_ra170c095aCtx) _ra170c095aCond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra170c095aCtx) _ra170c095aThen14() {
	{
		__ractx.t3 = __ractx.v5
		panic(_ra170c095aReturn)
	}
}
func (__ractx *_ra170c095aCtx) _ra170c095aIf12() {
	if __ractx._ra170c095aCond13() {
		__ractx._ra170c095aThen14()
	}
}
func (__ractx *_ra170c095aCtx) execute() {
	__ractx._ra170c095aStep1()
	__ractx._ra170c095aIf2()
	__ractx._ra170c095aIf5()
	__ractx._ra170c095aIf8()
	__ractx._ra170c095aStep11()
	__ractx._ra170c095aIf12()
	{
		__ractx.t3 = os.WriteFile(__ractx.v1, __ractx.v6, 0o644)
		panic(_ra170c095aReturn)
	}
}

var _ra170c095aReturn = &struct{}{}

type _ra170c095aLoop struct {
	id        int
	breakLoop bool
}

func _ra170c095aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra170c095aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra170c095aReturn {
		panic(value)
	}
}
func _ra170c095aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra170c095aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra170c095aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra170c095aLoop)
	if !_ra170c095aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra170c095aLoopMatches(signal _ra170c095aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra170c095aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra170c095aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func excludedDirectory(name string) bool {
	switch name {
	case ".git", ".reassay-build", "target", "build", "__pycache__", "node_modules", ".pytest_cache":
		return true
	default:
		return false
	}
}
