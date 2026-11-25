package commentlint

import (
	"bytes"
	"unicode/utf8"
)

func _rad19f4a51RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad19f4a51RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad19f4a51Return {
		panic(value)
	}
}
func _rad19f4a51RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad19f4a51RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad19f4a51RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad19f4a51Loop)
	if !_rad19f4a51LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad19f4a51LoopMatches(signal _rad19f4a51Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad19f4a51All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad19f4a51Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isTextData(data []byte) bool {
	if bytes.IndexByte(data, 0) >= 0 {
		return false
	}
	return utf8.Valid(data)
}
func scanHan(path string, data []byte) (result1 []Finding) {
	__ractx := &_rab2a2a417Ctx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rab2a2a417RecoverReturn(value)
	}()
	defer func() {
		_rab2a2a417RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab2a2a417Ctx struct {
	v0     string
	v1     []byte
	t2     []Finding
	v3     []Finding
	v4     int
	v5     int
	v6     int
	v7     int
	v8     string
	v9     int
	v10    rune
	defers []func()
	t12    string
}

func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step1() {
	__ractx.v3 = make([]Finding, 0)
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step2() {
	__ractx.v4 = 1
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step3() {
	__ractx.v5 = 0
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Cond5() bool {
	return __ractx.v5 <= len(__ractx.v1)
}
