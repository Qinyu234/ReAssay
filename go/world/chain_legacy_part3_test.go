package world

import "bytes"

func (__ractx *_radf101357Ctx) _radf101357If37() {
	if __ractx._radf101357Cond38() {
		__ractx._radf101357Then39()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Cond42() bool {
	return !bytes.Equal(__ractx.v6, __ractx.v10)
}
func (__ractx *_radf101357Ctx) _radf101357Step44() {
	__ractx.v0.Fatal("Append modified a legacy chain")
}
func (__ractx *_radf101357Ctx) _radf101357Then43() {
	__ractx._radf101357Step44()
}
func (__ractx *_radf101357Ctx) _radf101357If41() {
	if __ractx._radf101357Cond42() {
		__ractx._radf101357Then43()
	}
}
func (__ractx *_radf101357Ctx) execute() {
	__ractx._radf101357Step1()
	__ractx._radf101357If2()
	__ractx._radf101357Step6()
	__ractx._radf101357If7()
	__ractx._radf101357If11()
	__ractx._radf101357Step16()
	__ractx._radf101357If17()
	__ractx._radf101357If21()
	__ractx._radf101357If26()
	__ractx._radf101357If31()
	__ractx._radf101357Step36()
	__ractx._radf101357If37()
	__ractx._radf101357If41()
}

var _radf101357Return = &struct{}{}

type _radf101357Loop struct {
	id        int
	breakLoop bool
}

func _radf101357RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radf101357RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radf101357Return {
		panic(value)
	}
}
func _radf101357RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radf101357RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radf101357RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radf101357Loop)
	if !_radf101357LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radf101357LoopMatches(signal _radf101357Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radf101357All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radf101357Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
