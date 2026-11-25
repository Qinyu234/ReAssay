package world

import "strings"

type _raa52d07cbLoop struct {
	id        int
	breakLoop bool
}

func _raa52d07cbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa52d07cbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa52d07cbReturn {
		panic(value)
	}
}
func _raa52d07cbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa52d07cbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa52d07cbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa52d07cbLoop)
	if !_raa52d07cbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa52d07cbLoopMatches(signal _raa52d07cbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa52d07cbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa52d07cbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func reservedName(name string) (result1 bool) {
	__ractx := &_raf8757be2Ctx{v0: name}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf8757be2RecoverReturn(value)
	}()
	defer func() {
		_raf8757be2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf8757be2Ctx struct {
	v0     string
	t1     bool
	v2     string
	v3     string
	v4     string
	defers []func()
	t6     string
}

func (__ractx *_raf8757be2Ctx) _raf8757be2Step1() {
	__ractx.v2 = strings.ToUpper(__ractx.v0)
	__ractx.v3, _, _ = strings.Cut(__ractx.v2, ".")
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Case3() bool {
	return _raf8757be2Any(func() bool {
		return __ractx.t6 == "CON"
	}, func() bool {
		return __ractx.t6 == "PRN"
	}, func() bool {
		return __ractx.t6 == "AUX"
	}, func() bool {
		return __ractx.t6 == "NUL"
	}, func() bool {
		return __ractx.t6 == "CONIN$"
	}, func() bool {
		return __ractx.t6 == "CONOUT$"
	})
}
