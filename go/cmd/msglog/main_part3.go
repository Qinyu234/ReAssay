package main

import "flag"

func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then34() {
	__ractx._ra38fd3808Step35()
	__ractx._ra38fd3808If36()
	__ractx._ra38fd3808Step40()
	{
		panic(_ra38fd3808Return)
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If32() {
	if __ractx._ra38fd3808Cond33() {
		__ractx._ra38fd3808Then34()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Cond42() bool {
	return flag.NArg() > 1
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step44() {
	fail("at most one session name may be given")
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Then43() {
	__ractx._ra38fd3808Step44()
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808If41() {
	if __ractx._ra38fd3808Cond42() {
		__ractx._ra38fd3808Then43()
	}
}
func (__ractx *_ra38fd3808Ctx) _ra38fd3808Step45() {
	list(__ractx.v7)
}
func (__ractx *_ra38fd3808Ctx) execute() {
	__ractx._ra38fd3808Step1()
	__ractx._ra38fd3808If2()
	{
		deferFn := __ractx.v2.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra38fd3808If6()
	__ractx._ra38fd3808Step23()
	__ractx._ra38fd3808If24()
	__ractx._ra38fd3808If28()
	__ractx._ra38fd3808If32()
	__ractx._ra38fd3808If41()
	__ractx._ra38fd3808Step45()
}

var _ra38fd3808Return = &struct{}{}

type _ra38fd3808Loop struct {
	id        int
	breakLoop bool
}

func _ra38fd3808RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra38fd3808RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra38fd3808Return {
		panic(value)
	}
}
func _ra38fd3808RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra38fd3808RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra38fd3808RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra38fd3808Loop)
	if !_ra38fd3808LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra38fd3808LoopMatches(signal _ra38fd3808Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra38fd3808All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
