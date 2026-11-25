package filesystem

import (
	"reassay/bash"
	"strings"
)

func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Range2() {
	__ractx._rabfbdfbe3RangeValue3()
	for _, __ractx.v7 = range __ractx.t13 {
		if _rabfbdfbe3RunLoop(1, func() {
			__ractx._rabfbdfbe3Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rabfbdfbe3Ctx) execute() {
	__ractx._rabfbdfbe3Step1()
	__ractx._rabfbdfbe3Range2()
	{
		__ractx.t4 = __ractx.v6
		panic(_rabfbdfbe3Return)
	}
}

var _rabfbdfbe3Return = &struct{}{}

type _rabfbdfbe3Loop struct {
	id        int
	breakLoop bool
}

func _rabfbdfbe3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabfbdfbe3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabfbdfbe3Return {
		panic(value)
	}
}
func _rabfbdfbe3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabfbdfbe3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabfbdfbe3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabfbdfbe3Loop)
	if !_rabfbdfbe3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabfbdfbe3LoopMatches(signal _rabfbdfbe3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabfbdfbe3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabfbdfbe3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func readVia(atom bash.Atom) (result1 string) {
	__ractx := &_ra7ce34d2bCtx{v0: atom}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra7ce34d2bRecoverReturn(value)
	}()
	defer func() {
		_ra7ce34d2bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7ce34d2bCtx struct {
	v0     bash.Atom
	t1     string
	v2     []string
	defers []func()
}

func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bStep1() {
	__ractx.v2 = strings.Fields(__ractx.v0.Text)
}
