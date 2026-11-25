package bash

func (__ractx *_ra8cb62600Ctx) _ra8cb62600If12() {
	if __ractx._ra8cb62600Cond13() {
		__ractx._ra8cb62600Then14()
	}
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Cond17() bool {
	return __ractx.v7 != nil || __ractx.v6 != "two\n"
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600IfInit18() {
	__ractx.v6, __ractx.v7 = __ractx.v1.Read("d/b.txt")
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Step20() {
	__ractx.v0.Fatalf("d/b.txt = %q, %v", __ractx.v6, __ractx.v7)
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600Then19() {
	__ractx._ra8cb62600Step20()
}
func (__ractx *_ra8cb62600Ctx) _ra8cb62600If16() {
	__ractx._ra8cb62600IfInit18()
	if __ractx._ra8cb62600Cond17() {
		__ractx._ra8cb62600Then19()
	}
}
func (__ractx *_ra8cb62600Ctx) execute() {
	__ractx._ra8cb62600Step1()
	__ractx._ra8cb62600Step2()
	__ractx._ra8cb62600Step3()
	__ractx._ra8cb62600If4()
	__ractx._ra8cb62600If8()
	__ractx._ra8cb62600If12()
	__ractx._ra8cb62600If16()
}

var _ra8cb62600Return = &struct{}{}

type _ra8cb62600Loop struct {
	id        int
	breakLoop bool
}

func _ra8cb62600RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8cb62600RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8cb62600Return {
		panic(value)
	}
}
func _ra8cb62600RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8cb62600RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8cb62600RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8cb62600Loop)
	if !_ra8cb62600LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8cb62600LoopMatches(signal _ra8cb62600Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8cb62600All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8cb62600Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
