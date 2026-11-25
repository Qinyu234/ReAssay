package bash

import "strings"

func _ra235871a6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isTextCommand(script string) (result1 bool) {
	__ractx := &_ra8f52b657Ctx{v0: script}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra8f52b657RecoverReturn(value)
	}()
	defer func() {
		_ra8f52b657RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8f52b657Ctx struct {
	v0     string
	t1     bool
	v2     int
	defers []func()
}

func (__ractx *_ra8f52b657Ctx) _ra8f52b657Step1() {
	__ractx.v2 = 0
}
func (__ractx *_ra8f52b657Ctx) _ra8f52b657Cond3() bool {
	return __ractx.v2 < len(__ractx.v0) && (__ractx.v0[__ractx.v2] >=
		'0' && __ractx.v0[__ractx.v2] <= '9' || __ractx.v0[__ractx.v2] == ',')
}
func (__ractx *_ra8f52b657Ctx) _ra8f52b657Step5() {
	__ractx.v2++
}
func (__ractx *_ra8f52b657Ctx) _ra8f52b657Loop4() {
	__ractx._ra8f52b657Step5()
}
func (__ractx *_ra8f52b657Ctx) _ra8f52b657For2() {
	for __ractx._ra8f52b657Cond3() {
		if _ra8f52b657RunLoop(1, func() {
			__ractx._ra8f52b657Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra8f52b657Ctx) execute() {
	__ractx._ra8f52b657Step1()
	__ractx._ra8f52b657For2()
	{
		__ractx.t1 = __ractx.v2 < len(__ractx.v0) && strings.ContainsRune("cai", rune(__ractx.v0[__ractx.v2]))
		panic(_ra8f52b657Return)
	}
}

var _ra8f52b657Return = &struct{}{}

type _ra8f52b657Loop struct {
	id        int
	breakLoop bool
}

func _ra8f52b657RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8f52b657RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8f52b657Return {
		panic(value)
	}
}
func _ra8f52b657RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8f52b657RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8f52b657RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8f52b657Loop)
	if !_ra8f52b657LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
