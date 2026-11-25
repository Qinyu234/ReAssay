package main

func (__ractx *_rafdb3cfb8Ctx) execute() {
	__ractx._rafdb3cfb8If1()
	__ractx._rafdb3cfb8Step4()
	__ractx._rafdb3cfb8If5()
	__ractx._rafdb3cfb8Step8()
	__ractx._rafdb3cfb8If9()
	__ractx._rafdb3cfb8Step12()
	__ractx._rafdb3cfb8If13()
	__ractx._rafdb3cfb8If16()
	__ractx._rafdb3cfb8If19()
	__ractx._rafdb3cfb8Step40()
	__ractx._rafdb3cfb8If41()
	__ractx._rafdb3cfb8Range76()
	__ractx._rafdb3cfb8Step80()
	__ractx._rafdb3cfb8If81()
	__ractx._rafdb3cfb8Step84()
	{
		__ractx.t5 = nil
		panic(_rafdb3cfb8Return)
	}
}

var _rafdb3cfb8Return = &struct{}{}

type _rafdb3cfb8Loop struct {
	id        int
	breakLoop bool
}

func _rafdb3cfb8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafdb3cfb8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafdb3cfb8Return {
		panic(value)
	}
}
func _rafdb3cfb8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafdb3cfb8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafdb3cfb8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafdb3cfb8Loop)
	if !_rafdb3cfb8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafdb3cfb8LoopMatches(signal _rafdb3cfb8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafdb3cfb8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafdb3cfb8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
