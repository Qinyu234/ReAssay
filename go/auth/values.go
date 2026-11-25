package auth

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

func validExecName(name string) (result1 bool) {
	__ractx := &_raf4f10607Ctx{v0: name}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf4f10607RecoverReturn(value)
	}()
	defer func() {
		_raf4f10607RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf4f10607Ctx struct {
	v0     string
	t1     bool
	defers []func()
}

func (__ractx *_raf4f10607Ctx) _raf4f10607Cond2() bool {
	return _raAny(func() bool {
		return __ractx.v0 == ""
	}, func() bool {
		return __ractx.v0 == "."
	}, func() bool {
		return __ractx.v0 == ".."
	}, func() bool {
		return !utf8.ValidString(__ractx.v0)
	})
}
func (__ractx *_raf4f10607Ctx) _raf4f10607Then3() {
	{
		__ractx.t1 = false
		panic(_raf4f10607Return)
	}
}
func (__ractx *_raf4f10607Ctx) _raf4f10607If1() {
	if __ractx._raf4f10607Cond2() {
		__ractx._raf4f10607Then3()
	}
}
func (__ractx *_raf4f10607Ctx) _raf4f10607Cond5() bool {
	return strings.ContainsAny(__ractx.v0, `/\:`)
}
func (__ractx *_raf4f10607Ctx) _raf4f10607Then6() {
	{
		__ractx.t1 = false
		panic(_raf4f10607Return)
	}
}
func (__ractx *_raf4f10607Ctx) _raf4f10607If4() {
	if __ractx._raf4f10607Cond5() {
		__ractx._raf4f10607Then6()
	}
}
func (__ractx *_raf4f10607Ctx) execute() {
	__ractx._raf4f10607If1()
	__ractx._raf4f10607If4()
	{
		__ractx.t1 = strings.IndexFunc(__ractx.v0, unicode.IsControl) < 0
		panic(_raf4f10607Return)
	}
}

var _raf4f10607Return = &struct{}{}

type _raf4f10607Loop struct {
	id        int
	breakLoop bool
}

func _raf4f10607RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf4f10607RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf4f10607Return {
		panic(value)
	}
}
func _raf4f10607RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf4f10607RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf4f10607RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf4f10607Loop)
	if !_raf4f10607LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf4f10607LoopMatches(signal _raf4f10607Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
