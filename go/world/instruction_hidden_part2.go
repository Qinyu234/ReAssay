package world

import "os"

func (__ractx *_ra5f263175Ctx) _ra5f263175Range12() {
	__ractx._ra5f263175RangeValue13()
	for _, __ractx.v7 = range __ractx.t11 {
		if _ra5f263175RunLoop(2, func() {
			__ractx._ra5f263175Loop14()
		}) {
			return
		}
	}
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Cond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5f263175Ctx) _ra5f263175IfInit18() {
	__ractx.v8 = checkRegular(__ractx.v6)
}
func (__ractx *_ra5f263175Ctx) _ra5f263175Then19() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v8
		panic(_ra5f263175Return)
	}
}
func (__ractx *_ra5f263175Ctx) _ra5f263175If16() {
	__ractx._ra5f263175IfInit18()
	if __ractx._ra5f263175Cond17() {
		__ractx._ra5f263175Then19()
	}
}
func (__ractx *_ra5f263175Ctx) execute() {
	__ractx._ra5f263175Step1()
	__ractx._ra5f263175If2()
	__ractx._ra5f263175Range5()
	__ractx._ra5f263175Step11()
	__ractx._ra5f263175Range12()
	__ractx._ra5f263175If16()
	{
		__ractx.t2, __ractx.t3 = os.ReadFile(__ractx.v6)
		panic(_ra5f263175Return)
	}
}

var _ra5f263175Return = &struct{}{}

type _ra5f263175Loop struct {
	id        int
	breakLoop bool
}

func _ra5f263175RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5f263175RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5f263175Return {
		panic(value)
	}
}
func _ra5f263175RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5f263175RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5f263175RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5f263175Loop)
	if !_ra5f263175LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5f263175LoopMatches(signal _ra5f263175Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5f263175All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5f263175Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
